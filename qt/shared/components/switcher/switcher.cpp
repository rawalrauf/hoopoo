#include "switcher.h"
#include <QCoreApplication>
#include <QGuiApplication>
#include <QJsonDocument>
#include <QMetaObject>
#include <QPointer>
#include <QProcess>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQuickStyle>
#include <QQuickWindow>
#include <QRunnable>
#include <QScreen>
#include <QThreadPool>
#include <iostream>
#include <utility>
#include "shared/common/theme.h"
#include "shared/components/overlay/overlay.h"

namespace {

class SwatchesTask : public QRunnable {
public:
    explicit SwatchesTask(std::function<void()> work) : m_work(std::move(work)) {}

    void run() override {
        m_work();
    }

private:
    std::function<void()> m_work;
};

}

SwitcherController::SwitcherController(ActivateFn onActivate,
                                       AddFn onAdd,
                                       SecondaryFn onSecondary,
                                       SwatchesFn swatchesFor,
                                       QObject *parent)
    : QObject(parent),
      m_onActivate(std::move(onActivate)),
      m_onAdd(std::move(onAdd)),
      m_onSecondary(std::move(onSecondary)),
      m_swatchesFor(std::move(swatchesFor)) {}

void SwitcherController::activate(const QString &id) {
    if (m_onActivate) {
        m_onActivate(id);
    }
    QCoreApplication::quit();
}

void SwitcherController::add() {
    if (m_onAdd) {
        m_onAdd();
    }
    QCoreApplication::quit();
}

void SwitcherController::secondary() {
    if (m_onSecondary) {
        m_onSecondary();
    }
    QCoreApplication::quit();
}

void SwitcherController::cancel() {
    QCoreApplication::quit();
}

void SwitcherController::requestSwatches(const QString &id) {
    if (id.isEmpty() || !m_swatchesFor) {
        return;
    }
    if (m_swatchesCache.contains(id)) {
        emit swatchesReady(id, m_swatchesCache.value(id));
        return;
    }
    if (m_pendingSwatches.contains(id)) {
        return;
    }
    m_pendingSwatches.insert(id);

    SwatchesFn loadSwatches = m_swatchesFor;
    QPointer<SwitcherController> self(this);
    QThreadPool::globalInstance()->start(new SwatchesTask([self, loadSwatches, id]() {
        const QJsonArray jsonSwatches = loadSwatches(id);
        QVariantList swatches;
        for (const QJsonValue &value : jsonSwatches) {
            swatches.append(value.toString());
        }
        if (!self) {
            return;
        }
        QMetaObject::invokeMethod(self, [self, id, swatches]() {
            if (!self) {
                return;
            }
            self->m_pendingSwatches.remove(id);
            self->m_swatchesCache.insert(id, swatches);
            emit self->swatchesReady(id, swatches);
        }, Qt::QueuedConnection);
    }));
}

namespace Switcher {

int run(const Options &options) {
    QQuickStyle::setStyle("Fusion");

    const QScreen *screen = QGuiApplication::primaryScreen();
    const QRect available = screen ? screen->availableGeometry() : QRect(0, 0, 1920, 1080);
    const int panelWidth = qMin(1220, int(available.width() * 0.75));
    const int panelHeight = qMin(640, int(available.height() * 0.70));

    SwitcherController controller(options.onActivate, options.onAdd, options.onSecondary, options.swatchesFor);

    QQmlApplicationEngine engine;
    QQmlContext *context = engine.rootContext();
    context->setContextProperty("controller", &controller);
    context->setContextProperty("itemsJson", QString::fromUtf8(QJsonDocument(options.items).toJson(QJsonDocument::Compact)));
    context->setContextProperty("searchPlaceholder", options.searchPlaceholder);
    context->setContextProperty("addLabel", options.addLabel);
    context->setContextProperty("hasSecondaryAction", static_cast<bool>(options.onSecondary));
    context->setContextProperty("secondaryTooltip", options.secondaryTooltip);
    context->setContextProperty("panelWidth", panelWidth);
    context->setContextProperty("panelHeight", panelHeight);
    context->setContextProperty("themeFontFamily", Theme::fontFamily());
    context->setContextProperty("themeBackground", Theme::background());
    context->setContextProperty("themeForeground", Theme::foreground());
    context->setContextProperty("themeAccent", Theme::accent());
    context->setContextProperty("themeSelectionBackground", Theme::selectionBackground());
    context->setContextProperty("themeSelectionForeground", Theme::selectionForeground());
    context->setContextProperty("themeColor0", Theme::color0());
    context->setContextProperty("themeColor2", Theme::color2());
    context->setContextProperty("themeColor8", Theme::color8());

    engine.load(QUrl("qrc:/shared/components/switcher/Switcher.qml"));
    if (engine.rootObjects().isEmpty()) {
        std::cerr << "Error: Failed to load Switcher.qml\n";
        return 1;
    }

    QObject *rootObject = engine.rootObjects().first();
    Overlay::Config config;
    config.position = Overlay::Position::Center;
    config.scope = options.scope;
    config.layer = Overlay::Layer::Overlay;
    config.keyboard = Overlay::Keyboard::Exclusive;

    if (!Overlay::configure(rootObject, config)) {
        std::cerr << "Error: Failed to configure overlay\n";
        return 1;
    }

    QQuickWindow *window = qobject_cast<QQuickWindow *>(rootObject);
    if (window) {
        window->show();
        window->requestActivate();
    }

    return QCoreApplication::exec();
}

}
