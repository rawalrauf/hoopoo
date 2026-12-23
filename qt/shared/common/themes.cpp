#include "themes.h"
#include <QDir>
#include <QFileInfo>

namespace Themes {

QString hoopooPath() {
    const QString envPath = qEnvironmentVariable("HOOPOO_PATH");
    if (!envPath.isEmpty()) {
        return envPath;
    }
    return QDir::homePath() + "/.local/share/hoopoo";
}

QString userDir() {
    return QDir::homePath() + "/.config/hoopoo/themes";
}

QString defaultDir() {
    return hoopooPath() + "/themes";
}

QList<Directory> directories() {
    return {{userDir(), true}, {defaultDir(), false}};
}

QString path(const QString &name) {
    const QString userPath = userDir() + "/" + name;
    if (QFileInfo(userPath).isDir()) {
        return userPath;
    }
    return defaultDir() + "/" + name;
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

}
