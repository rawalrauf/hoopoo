// hoopoo:summary=Switch desktop background
// hoopoo:group=switch
// hoopoo:name=bg
// hoopoo:examples=hoopoo-qt switchbg | hoopoo-qt switch bg

#include <QCoreApplication>
#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QGuiApplication>
#include <QImageReader>
#include <QJsonArray>
#include <QJsonObject>
#include <QProcess>
#include <QRegularExpression>
#include <QSet>
#include <QUrl>
#include "shared/common/swatches.h"
#include "shared/components/switcher/switcher.h"

namespace {

const QStringList imageFilters = {
    "*.jpg", "*.jpeg", "*.png", "*.gif", "*.bmp", "*.webp", "*.avif"
};

QString readTrimmedFile(const QString &path) {
    QFile file(path);
    if (!file.open(QIODevice::ReadOnly | QIODevice::Text)) {
        return "";
    }
    return QString::fromUtf8(file.readAll()).trimmed();
}

QString formatDisplayName(const QString &raw) {
    QString spaced = raw;
    spaced.replace('_', ' ');
    spaced.replace('-', ' ');
    QStringList words = spaced.split(' ', Qt::SkipEmptyParts);
    for (QString &word : words) {
        word = word.left(1).toUpper() + word.mid(1).toLower();
    }
    return words.join(' ');
}

QString formatBackgroundName(const QString &fileName) {
    QString stem = QFileInfo(fileName).completeBaseName();
    stem.remove(QRegularExpression("^\\d+"));
    stem.remove(QRegularExpression("^-"));
    return formatDisplayName(stem);
}

QString formatSize(qint64 bytes) {
    if (bytes >= 1024 * 1024) {
        return QString::number(bytes / (1024.0 * 1024.0), 'f', 1) + " MB";
    }
    return QString::number(qMax<qint64>(1, bytes / 1024)) + " KB";
}

QJsonArray scanBackgrounds() {
    const QString home = QDir::homePath();
    const QString currentTheme = readTrimmedFile(home + "/.config/hoopoo/current/theme.name");

    QStringList dirs = { home + "/.config/hoopoo/current/theme/backgrounds" };
    if (!currentTheme.isEmpty()) {
        dirs << home + "/.config/hoopoo/backgrounds/" + currentTheme;
    }

    const QString backgroundLink = home + "/.config/hoopoo/current/background";
    const QFileInfo linkInfo(backgroundLink);
    const QString currentBackground = linkInfo.isSymLink()
        ? QFileInfo(linkInfo.symLinkTarget()).canonicalFilePath()
        : QString();

    QSet<QString> seen;
    QJsonArray items;

    for (const QString &dirPath : dirs) {
        const QDir dir(dirPath);
        const QFileInfoList files = dir.entryInfoList(imageFilters, QDir::Files | QDir::Readable, QDir::Name);
        for (const QFileInfo &file : files) {
            if (seen.contains(file.fileName())) {
                continue;
            }
            seen.insert(file.fileName());

            const QSize resolution = QImageReader(file.absoluteFilePath()).size();
            const QString badge = resolution.isValid()
                ? QString("%1 × %2").arg(resolution.width()).arg(resolution.height())
                : QString();

            const bool applied = !currentBackground.isEmpty()
                && file.canonicalFilePath() == currentBackground;
            const QString sizeText = formatSize(file.size());

            QJsonObject item;
            item["id"] = file.absoluteFilePath();
            item["title"] = formatBackgroundName(file.fileName());
            item["detail"] = "";
            item["badge"] = badge;
            item["swatches"] = QJsonArray();
            item["status"] = applied ? QString("Applied · %1").arg(sizeText) : sizeText;
            item["statusActive"] = applied;
            item["preview"] = QUrl::fromLocalFile(file.absoluteFilePath()).toString();
            items.append(item);
        }
    }

    return items;
}

}

namespace cmd_switchbg {

int run(int argc, char *argv[]) {
    Q_UNUSED(argc);
    Q_UNUSED(argv);

    int qtArgc = 1;
    char appName[] = "hoopoo-qt-switchbg";
    char *qtArgv[] = {appName, nullptr};
    QGuiApplication app(qtArgc, qtArgv);
    app.setApplicationName("hoopoo-qt.switchbg");
    app.setDesktopFileName("hoopoo-qt.switchbg");

    // Kill other switcher instances (exclude our PID)
    const QString myPid = QString::number(QCoreApplication::applicationPid());
    system(QString("pgrep -f 'hoopoo-qt.switch' | grep -v %1 | xargs -r kill 2>/dev/null || true").arg(myPid).toUtf8().constData());

    Switcher::Options options;
    options.items = scanBackgrounds();
    options.scope = "hoopoo-switchbg-overlay";
    options.searchPlaceholder = "Search wallpapers...";
    options.addLabel = "Add Background";
    options.onActivate = [](const QString &id) {
        QProcess::startDetached("hoopoo", {"theme", "bg", "set", id});
    };
    options.onAdd = [] {
        QProcess::startDetached("hoopoo", {"theme", "bg", "install"});
    };
    options.swatchesFor = [](const QString &id) {
        return Swatches::extract(id);
    };

    return Switcher::run(options);
}

}
