#ifndef SWITCHER_H
#define SWITCHER_H

#include <QJsonArray>
#include <QObject>
#include <QString>
#include <functional>

class SwitcherController : public QObject {
    Q_OBJECT
public:
    explicit SwitcherController(std::function<void(const QString &)> onActivate,
                                std::function<void()> onAdd,
                                QObject *parent = nullptr);

    Q_INVOKABLE void activate(const QString &id);
    Q_INVOKABLE void add();
    Q_INVOKABLE void cancel();

private:
    std::function<void(const QString &)> m_onActivate;
    std::function<void()> m_onAdd;
};

namespace Switcher {

struct Options {
    QJsonArray items;
    QString searchPlaceholder;
    QString addLabel;
    std::function<void(const QString &)> onActivate;
    std::function<void()> onAdd;
};

int run(const Options &options);

}

#endif // SWITCHER_H
