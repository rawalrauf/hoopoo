// hoopoo:summary=Switch desktop theme
// hoopoo:group=switch
// hoopoo:name=theme
// hoopoo:examples=hoopoo-qt switchtheme | hoopoo-qt switch theme

#include <QCoreApplication>
#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QGuiApplication>
#include <QJsonArray>
#include <QJsonObject>
#include <QProcess>
#include <QSet>
#include <QUrl>
#include "shared/common/swatches.h"
#include "shared/common/themes.h"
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

QString firstImageInDir(const QString &dirPath) {
    const QDir dir(dirPath);
    const QFileInfoList files = dir.entryInfoList(imageFilters, QDir::Files | QDir::Readable, QDir::Name);
    if (files.isEmpty()) {
        return "";
    }
    return files.first().absoluteFilePath();
}

QString findPreview(const QString &themePath) {
    const QString png = themePath + "/preview.png";
    if (QFileInfo::exists(png)) {
        return png;
    }
    const QString jpg = themePath + "/preview.jpg";
    if (QFileInfo::exists(jpg)) {
        return jpg;
    }
    return firstImageInDir(themePath + "/backgrounds");
}

QString previewForTheme(const QString &name) {
    QString preview = findPreview(Themes::path(name));
    if (preview.isEmpty()) {
        preview = findPreview(Themes::defaultDir() + "/" + name);
    }
    return preview;
}

QJsonArray scanThemes() {
    const QString currentTheme = readTrimmedFile(QDir::homePath() + "/.config/hoopoo/current/theme.name");

    QSet<QString> seen;
    QJsonArray items;

    for (const Themes::Directory &directory : Themes::directories()) {
        const QDir dir(directory.path);
        if (!dir.exists()) {
            continue;
        }
        const QFileInfoList entries = dir.entryInfoList(QDir::Dirs | QDir::NoDotAndDotDot, QDir::Name);
        for (const QFileInfo &entry : entries) {
            if (!entry.isDir()) {
                continue;
            }
            const QString name = entry.fileName();
            if (seen.contains(name)) {
                continue;
            }
            seen.insert(name);

            const QString preview = previewForTheme(name);
            if (preview.isEmpty()) {
                continue;
            }

            const bool applied = name == currentTheme;
            QJsonObject item;
            item["id"] = name;
            item["title"] = Themes::formatDisplayName(name);
            item["detail"] = "";
            item["badge"] = directory.custom ? "Custom" : "Default";
            item["swatches"] = QJsonArray();
            item["status"] = applied ? "Applied" : "Installed";
            item["statusActive"] = applied;
            item["preview"] = QUrl::fromLocalFile(preview).toString();
            items.append(item);
        }
    }

    return items;
}

}

namespace cmd_switchtheme {

int run(int argc, char *argv[]) {
    Q_UNUSED(argc);
    Q_UNUSED(argv);

    int qtArgc = 1;
    char appName[] = "hoopoo-qt-switchtheme";
    char *qtArgv[] = {appName, nullptr};
    QGuiApplication app(qtArgc, qtArgv);
    app.setApplicationName("hoopoo-qt.switchtheme");
    app.setDesktopFileName("hoopoo-qt.switchtheme");

    // Kill other switcher instances (exclude our PID)
    const QString myPid = QString::number(QCoreApplication::applicationPid());
    system(QString("pgrep -f 'hoopoo-qt.switch' | grep -v %1 | xargs -r kill 2>/dev/null || true").arg(myPid).toUtf8().constData());

    Switcher::Options options;
    options.items = scanThemes();
    options.scope = "hoopoo-switchtheme-overlay";
    options.searchPlaceholder = "Search themes...";
    options.addLabel = "Install Theme";
    options.secondaryTooltip = "Manage Custom Themes";
    options.onActivate = [](const QString &theme) {
        QProcess::startDetached("hoopoo", {"theme", "set", theme});
    };
    options.onAdd = [] {
        QProcess::startDetached("hoopoo", {"launch", "floating", "terminal", "with", "presentation", "hoopoo theme install"});
    };
    options.onSecondary = [] {
        QProcess::startDetached("hoopoo", {"launch", "floating", "terminal", "with", "presentation", "hoopoo theme manage"});
    };
    options.swatchesFor = [](const QString &id) {
        return Swatches::extract(previewForTheme(id));
    };

    return Switcher::run(options);
}

}
