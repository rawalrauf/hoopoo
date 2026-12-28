// hoopoo:summary=Switch unlock screen
// hoopoo:group=switch
// hoopoo:name=unlock
// hoopoo:examples=hoopoo-qt switchunlock | hoopoo-qt switch unlock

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

const QString defaultUnlockId = "__default__";

QString shellQuote(const QString &value) {
    QString quoted = value;
    quoted.replace("'", "'\\''");
    return "'" + quoted + "'";
}

QString unlockPreview(const QString &themePath) {
    const QString preview = themePath + "/preview-unlock.png";
    if (QFileInfo::exists(preview)) {
        return preview;
    }
    return "";
}

QString defaultUnlockPreview() {
    return Themes::hoopooPath() + "/default/plymouth/preview-unlock.png";
}

QJsonArray scanUnlocks() {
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

            const QString preview = unlockPreview(entry.absoluteFilePath());
            if (preview.isEmpty()) {
                continue;
            }

            QJsonObject item;
            item["id"] = name;
            item["title"] = Themes::formatDisplayName(name);
            item["detail"] = "";
            item["badge"] = directory.custom ? "Custom" : "Default";
            item["swatches"] = QJsonArray();
            item["status"] = "";
            item["statusActive"] = false;
            item["preview"] = QUrl::fromLocalFile(preview).toString();
            items.append(item);
        }
    }

    const QString defaultPreview = defaultUnlockPreview();
    QJsonObject defaultItem;
    defaultItem["id"] = defaultUnlockId;
    defaultItem["title"] = "Default";
    defaultItem["detail"] = "";
    defaultItem["badge"] = "Built-in";
    defaultItem["swatches"] = QJsonArray();
    defaultItem["status"] = "";
    defaultItem["statusActive"] = false;
    defaultItem["preview"] = QFileInfo::exists(defaultPreview)
        ? QUrl::fromLocalFile(defaultPreview).toString()
        : "";
    items.append(defaultItem);

    return items;
}

}

namespace cmd_switchunlock {

int run(int argc, char *argv[]) {
    Q_UNUSED(argc);
    Q_UNUSED(argv);

    int qtArgc = 1;
    char appName[] = "hoopoo-qt-switchunlock";
    char *qtArgv[] = {appName, nullptr};
    QGuiApplication app(qtArgc, qtArgv);
    app.setApplicationName("hoopoo-qt.switchunlock");
    app.setDesktopFileName("hoopoo-qt.switchunlock");

    // Kill other switcher instances (exclude our PID)
    const QString myPid = QString::number(QCoreApplication::applicationPid());
    system(QString("pgrep -f 'hoopoo-qt.switch' | grep -v %1 | xargs -r kill 2>/dev/null || true").arg(myPid).toUtf8().constData());

    Switcher::Options options;
    options.items = scanUnlocks();
    options.scope = "hoopoo-switchunlock-overlay";
    options.searchPlaceholder = "Search unlock screens...";
    options.addLabel = "";
    options.onActivate = [](const QString &id) {
        const QString command = id == defaultUnlockId
            ? QString("hoopoo plymouth reset")
            : "hoopoo plymouth set by theme " + shellQuote(id);
        QProcess::startDetached("hoopoo", {"launch", "floating", "terminal", "with", "presentation", command});
    };
    options.swatchesFor = [](const QString &id) {
        if (id == defaultUnlockId) {
            return Swatches::extract(defaultUnlockPreview());
        }
        return Swatches::extract(Themes::path(id) + "/preview-unlock.png");
    };

    return Switcher::run(options);
}

}
