#include "switchtheme.h"
#include <QDir>
#include <QFile>
#include <QFileInfo>
#include <QGuiApplication>
#include <QHash>
#include <QJsonArray>
#include <QJsonObject>
#include <QProcess>
#include <QRegularExpression>
#include <QSet>
#include <QTextStream>
#include <QUrl>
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

QJsonArray themeSwatches(const QString &themePath) {
    QHash<QString, QString> colors;
    QFile file(themePath + "/colors.toml");
    if (file.open(QIODevice::ReadOnly | QIODevice::Text)) {
        QTextStream in(&file);
        const QRegularExpression keyValue("^([a-z0-9_]+)\\s*=\\s*[\"']?(#[0-9A-Fa-f]{3,8})[\"']?");
        while (!in.atEnd()) {
            const QString line = in.readLine().trimmed();
            if (line.isEmpty() || line.startsWith("#")) {
                continue;
            }
            const QRegularExpressionMatch match = keyValue.match(line);
            if (match.hasMatch()) {
                colors.insert(match.captured(1), match.captured(2));
            }
        }
    }

    const QStringList keys = {"background", "foreground", "accent", "color2", "color5"};
    QJsonArray swatches;
    for (const QString &key : keys) {
        const QString value = colors.value(key);
        if (!value.isEmpty() && !swatches.contains(value)) {
            swatches.append(value);
        }
    }
    return swatches;
}

QString userThemeDir() {
    return QDir::homePath() + "/.config/hoopoo/themes";
}

QString defaultThemeDir() {
    QString hoopooPath = qEnvironmentVariable("HOOPOO_PATH");
    if (hoopooPath.isEmpty()) {
        hoopooPath = QDir::homePath() + "/.local/share/hoopoo";
    }
    return hoopooPath + "/themes";
}

QJsonArray themeSwatchesForId(const QString &id) {
    QJsonArray swatches = themeSwatches(userThemeDir() + "/" + id);
    if (swatches.isEmpty()) {
        swatches = themeSwatches(defaultThemeDir() + "/" + id);
    }
    return swatches;
}

QJsonArray scanThemes() {
    const QString home = QDir::homePath();
    const QString currentTheme = readTrimmedFile(home + "/.config/hoopoo/current/theme.name");

    QSet<QString> seen;
    QJsonArray items;

    auto addThemesFromDir = [&](const QString &themeDir, bool custom) {
        const QDir dir(themeDir);
        if (!dir.exists()) {
            return;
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

            QString preview = findPreview(entry.absoluteFilePath());
            if (preview.isEmpty()) {
                preview = findPreview(defaultThemeDir() + "/" + name);
            }
            if (preview.isEmpty()) {
                continue;
            }

            const bool applied = name == currentTheme;
            QJsonObject item;
            item["id"] = name;
            item["title"] = formatDisplayName(name);
            item["detail"] = "";
            item["badge"] = custom ? "Custom" : "Default";
            item["swatches"] = QJsonArray();
            item["status"] = applied ? "Applied" : "Installed";
            item["statusActive"] = applied;
            item["preview"] = QUrl::fromLocalFile(preview).toString();
            items.append(item);
        }
    };

    addThemesFromDir(userThemeDir(), true);
    addThemesFromDir(defaultThemeDir(), false);

    return items;
}

}

int runSwitchTheme(int argc, char *argv[]) {
    Q_UNUSED(argc);
    Q_UNUSED(argv);

    int qtArgc = 1;
    char appName[] = "hoopoo-qt-switchtheme";
    char *qtArgv[] = {appName, nullptr};
    QGuiApplication app(qtArgc, qtArgv);
    app.setApplicationName("hoopoo-qt.switchtheme");
    app.setDesktopFileName("hoopoo-qt.switchtheme");

    Switcher::Options options;
    options.items = scanThemes();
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
        return themeSwatchesForId(id);
    };

    return Switcher::run(options);
}
