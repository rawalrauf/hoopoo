#include "overlay.h"
#include <iostream>

namespace Overlay {

bool configureWindow(QQuickWindow* window, const Config& config) {
    if (!window) {
        std::cerr << "Warning: Null window passed to Overlay::configureWindow\n";
        return false;
    }

    auto layerWindow = LayerShellQt::Window::get(window);
    if (!layerWindow) {
        std::cerr << "Warning: Failed to get LayerShellQt::Window\n";
        return false;
    }

    // Set layer
    LayerShellQt::Window::Layer layerEnum;
    switch (config.layer) {
        case Layer::Background:
            layerEnum = LayerShellQt::Window::LayerBackground;
            break;
        case Layer::Bottom:
            layerEnum = LayerShellQt::Window::LayerBottom;
            break;
        case Layer::Top:
            layerEnum = LayerShellQt::Window::LayerTop;
            break;
        case Layer::Overlay:
        default:
            layerEnum = LayerShellQt::Window::LayerOverlay;
            break;
    }
    layerWindow->setLayer(layerEnum);

    LayerShellQt::Window::KeyboardInteractivity kbdInteractivity;
    switch (config.keyboard) {
        case Keyboard::OnDemand:
            kbdInteractivity = LayerShellQt::Window::KeyboardInteractivityOnDemand;
            break;
        case Keyboard::Exclusive:
            kbdInteractivity = LayerShellQt::Window::KeyboardInteractivityExclusive;
            break;
        case Keyboard::None:
        default:
            kbdInteractivity = LayerShellQt::Window::KeyboardInteractivityNone;
            break;
    }
    layerWindow->setKeyboardInteractivity(kbdInteractivity);

    // Set anchors and margins based on position
    LayerShellQt::Window::Anchors anchors;
    QMargins margins;

    switch (config.position) {
        case Position::TopLeft:
            anchors = LayerShellQt::Window::Anchors(
                LayerShellQt::Window::AnchorTop | LayerShellQt::Window::AnchorLeft);
            margins = {config.marginX, config.marginY, 0, 0}; // left, top, right, bottom
            break;
        case Position::TopRight:
            anchors = LayerShellQt::Window::Anchors(
                LayerShellQt::Window::AnchorTop | LayerShellQt::Window::AnchorRight);
            margins = {0, config.marginY, config.marginX, 0};
            break;
        case Position::BottomLeft:
            anchors = LayerShellQt::Window::Anchors(
                LayerShellQt::Window::AnchorBottom | LayerShellQt::Window::AnchorLeft);
            margins = {config.marginX, 0, 0, config.marginY};
            break;
        case Position::BottomRight:
            anchors = LayerShellQt::Window::Anchors(
                LayerShellQt::Window::AnchorBottom | LayerShellQt::Window::AnchorRight);
            margins = {0, 0, config.marginX, config.marginY};
            break;
        case Position::Center:
            anchors = LayerShellQt::Window::AnchorNone;
            margins = {0, 0, 0, 0};
            break;
    }

    layerWindow->setAnchors(anchors);
    layerWindow->setMargins(margins);
    layerWindow->setScope(config.scope);

    return true;
}

bool configure(QObject* rootObject, const Config& config) {
    if (!rootObject) {
        std::cerr << "Warning: Null rootObject passed to Overlay::configure\n";
        return false;
    }

    // Try to extract QQuickWindow from root object
    QQuickWindow* window = qobject_cast<QQuickWindow*>(rootObject);
    
    if (!window) {
        window = rootObject->property("contentItem").value<QQuickWindow*>();
    }
    
    if (!window) {
        window = rootObject->findChild<QQuickWindow*>();
    }
    
    if (!window) {
        std::cerr << "Warning: Failed to extract QQuickWindow from root object\n";
        return false;
    }

    return configureWindow(window, config);
}

} // namespace Overlay
