// hoopoo:summary=Show fullscreen hibernation overlay
// hoopoo:examples=hoopoo-qt hibernation

#include <QGuiApplication>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQuickWindow>
#include <QProcess>
#include <QFile>
#include <QTextStream>
#include <QRegularExpression>
#include <QJsonDocument>
#include <QJsonObject>
#include <iostream>
#include "shared/components/overlay/overlay.h"

QString readSddmBackground() {
    QFile file("/usr/share/sddm/themes/hoopoo/Main.qml");
    (void)file.open(QIODevice::ReadOnly | QIODevice::Text);
    
    QTextStream in(&file);
    QRegularExpression re("color:\\s*\"(#[0-9a-fA-F]{6})\"");
    
    while (!in.atEnd()) {
        QString line = in.readLine();
        QRegularExpressionMatch match = re.match(line);
        if (match.hasMatch()) {
            file.close();
            return match.captured(1);
        }
    }
    
    file.close();
    return "#1a1b26";
}

namespace cmd_hibernation {

int run(int, char *[]) {
    qputenv("QT_LOGGING_RULES", "qt.qpa.services=false");
    
    int dummyArgc = 1;
    char appName[] = "hoopoo-qt-hibernation";
    char* dummyArgv[] = {appName, nullptr};
    QGuiApplication app(dummyArgc, dummyArgv);

    QProcess niri;
    niri.start("niri", QStringList() << "msg" << "--json" << "focused-output");
    niri.waitForFinished();
    
    QJsonDocument doc = QJsonDocument::fromJson(niri.readAllStandardOutput());
    QJsonObject obj = doc.object();
    QJsonObject logical = obj["logical"].toObject();
    
    int screenWidth = logical["width"].toInt();
    int screenHeight = logical["height"].toInt();
    double scale = logical["scale"].toDouble();

    QString sddmBackground = readSddmBackground();

    QQmlApplicationEngine engine;
    engine.rootContext()->setContextProperty("backgroundColor", sddmBackground);
    engine.rootContext()->setContextProperty("logoPath", "file:///usr/share/sddm/themes/hoopoo/logo.png");
    engine.rootContext()->setContextProperty("displayScale", scale);

    engine.load(QUrl("qrc:/commands/hibernation/Hibernation.qml"));

    QObject *rootObject = engine.rootObjects().first();
    QQuickWindow* window = qobject_cast<QQuickWindow*>(rootObject);

    window->setWidth(screenWidth);
    window->setHeight(screenHeight);

    auto layerWindow = LayerShellQt::Window::get(window);

    layerWindow->setScope("hoopoo-hibernation-overlay");
    layerWindow->setLayer(LayerShellQt::Window::LayerOverlay);
    layerWindow->setAnchors(
        LayerShellQt::Window::Anchors(
            LayerShellQt::Window::AnchorTop |
            LayerShellQt::Window::AnchorBottom |
            LayerShellQt::Window::AnchorLeft |
            LayerShellQt::Window::AnchorRight
        )
    );
    layerWindow->setExclusiveZone(-1);
    layerWindow->setKeyboardInteractivity(LayerShellQt::Window::KeyboardInteractivityNone);

    window->show();

    return app.exec();
}

}
