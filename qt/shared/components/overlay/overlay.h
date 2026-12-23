#ifndef OVERLAY_H
#define OVERLAY_H

#include <QQuickWindow>
#include <QString>
#include <QObject>
#include <LayerShellQt/Window>

namespace Overlay {

enum class Position {
    TopLeft,
    TopRight,
    BottomLeft,
    BottomRight,
    Center
};

enum class Layer {
    Background,
    Bottom,
    Top,
    Overlay
};

enum class Keyboard {
    None,
    OnDemand,
    Exclusive
};

struct Config {
    Position position = Position::BottomRight;
    int marginX = 40;
    int marginY = 40;
    QString scope = "hoopoo-overlay";
    Layer layer = Layer::Overlay;
    Keyboard keyboard = Keyboard::None;
};

// Configure layer-shell for a QML root object (extracts QQuickWindow automatically)
bool configure(QObject* rootObject, const Config& config);

// Configure layer-shell for a QQuickWindow directly
bool configureWindow(QQuickWindow* window, const Config& config);

} // namespace Overlay

#endif // OVERLAY_H
