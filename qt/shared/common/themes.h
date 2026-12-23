#ifndef THEMES_H
#define THEMES_H

#include <QList>
#include <QString>

namespace Themes {

struct Directory {
    QString path;
    bool custom;
};

QString hoopooPath();
QString userDir();
QString defaultDir();
QList<Directory> directories();
QString path(const QString &name);
QString formatDisplayName(const QString &raw);

}

#endif // THEMES_H
