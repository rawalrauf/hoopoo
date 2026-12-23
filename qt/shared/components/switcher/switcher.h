#ifndef SWITCHER_H
#define SWITCHER_H

#include <QHash>
#include <QJsonArray>
#include <QObject>
#include <QSet>
#include <QString>
#include <QVariantList>
#include <functional>

class SwitcherController : public QObject {
    Q_OBJECT
public:
    using ActivateFn = std::function<void(const QString &)>;
    using AddFn = std::function<void()>;
    using SecondaryFn = std::function<void()>;
    using SwatchesFn = std::function<QJsonArray(const QString &)>;

    explicit SwitcherController(ActivateFn onActivate,
                                AddFn onAdd,
                                SecondaryFn onSecondary,
                                SwatchesFn swatchesFor,
                                QObject *parent = nullptr);

    Q_INVOKABLE void activate(const QString &id);
    Q_INVOKABLE void add();
    Q_INVOKABLE void secondary();
    Q_INVOKABLE void cancel();
    Q_INVOKABLE void requestSwatches(const QString &id);

signals:
    void swatchesReady(const QString &id, const QVariantList &swatches);

private:
    ActivateFn m_onActivate;
    AddFn m_onAdd;
    SecondaryFn m_onSecondary;
    SwatchesFn m_swatchesFor;
    QHash<QString, QVariantList> m_swatchesCache;
    QSet<QString> m_pendingSwatches;
};

namespace Switcher {

struct Options {
    QJsonArray items;
    QString scope;
    QString searchPlaceholder;
    QString addLabel;
    QString secondaryTooltip;
    std::function<void(const QString &)> onActivate;
    std::function<void()> onAdd;
    std::function<void()> onSecondary;
    std::function<QJsonArray(const QString &)> swatchesFor;
};

int run(const Options &options);

}

#endif // SWITCHER_H
