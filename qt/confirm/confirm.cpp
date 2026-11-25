#include "confirm.h"
#include "../shared/theme.h"
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQuickStyle>
#include <QCommandLineParser>

int runConfirmDialog(int argc, char *argv[]) {
    QGuiApplication app(argc, argv);
    app.setApplicationName("hoopoo-qt-confirm");
    
    // Set Fusion style (cross-platform, works without KDE)
    QQuickStyle::setStyle("Fusion");
    
    // Parse arguments
    QCommandLineParser parser;
    parser.addHelpOption();
    parser.addOption({{"t", "title"}, "Dialog title", "title", "Confirmation"});
    parser.addOption({{"m", "message"}, "Dialog message", "message", "Are you sure?"});
    parser.addOption({"timeout", "Auto-revert timeout in seconds", "seconds", "10"});
    parser.addOption({"ok-label", "OK button label", "label", "Apply"});
    parser.addOption({"cancel-label", "Cancel button label", "label", "Revert"});
    parser.process(app);
    
    QString title = parser.value("title");
    QString message = parser.value("message");
    int timeout = parser.value("timeout").toInt();
    QString okLabel = parser.value("ok-label");
    QString cancelLabel = parser.value("cancel-label");
    
    // Load theme colors
    QString font = Theme::fontFamily();
    QString bg = Theme::background();
    QString fg = Theme::foreground();
    QString accent = Theme::accent();
    QString cursor = Theme::cursor();
    QString selBg = Theme::selectionBackground();
    QString selFg = Theme::selectionForeground();
    
    // Setup QML engine
    QQmlApplicationEngine engine;
    
    // Expose theme data to QML
    engine.rootContext()->setContextProperty("dialogTitle", title);
    engine.rootContext()->setContextProperty("dialogMessage", message);
    engine.rootContext()->setContextProperty("dialogTimeout", timeout);
    engine.rootContext()->setContextProperty("okButtonLabel", okLabel);
    engine.rootContext()->setContextProperty("cancelButtonLabel", cancelLabel);
    engine.rootContext()->setContextProperty("themeFontFamily", font);
    engine.rootContext()->setContextProperty("themeBackground", bg);
    engine.rootContext()->setContextProperty("themeForeground", fg);
    engine.rootContext()->setContextProperty("themeAccent", accent);
    engine.rootContext()->setContextProperty("themeCursor", cursor);
    engine.rootContext()->setContextProperty("themeSelectionBackground", selBg);
    engine.rootContext()->setContextProperty("themeSelectionForeground", selFg);
    engine.rootContext()->setContextProperty("themeColor0", Theme::color0());
    engine.rootContext()->setContextProperty("themeColor1", Theme::color1());
    engine.rootContext()->setContextProperty("themeColor2", Theme::color2());
    engine.rootContext()->setContextProperty("themeColor3", Theme::color3());
    engine.rootContext()->setContextProperty("themeColor4", Theme::color4());
    engine.rootContext()->setContextProperty("themeColor5", Theme::color5());
    engine.rootContext()->setContextProperty("themeColor6", Theme::color6());
    engine.rootContext()->setContextProperty("themeColor7", Theme::color7());
    engine.rootContext()->setContextProperty("themeColor8", Theme::color8());
    engine.rootContext()->setContextProperty("themeColor9", Theme::color9());
    engine.rootContext()->setContextProperty("themeColor10", Theme::color10());
    engine.rootContext()->setContextProperty("themeColor11", Theme::color11());
    engine.rootContext()->setContextProperty("themeColor12", Theme::color12());
    engine.rootContext()->setContextProperty("themeColor13", Theme::color13());
    engine.rootContext()->setContextProperty("themeColor14", Theme::color14());
    engine.rootContext()->setContextProperty("themeColor15", Theme::color15());
    
    // Load QML
    engine.load(QUrl(QStringLiteral("qrc:/confirm/Confirm.qml")));
    
    if (engine.rootObjects().isEmpty()) {
        qWarning() << "Error: Failed to load QML file qrc:/confirm/Confirm.qml";
        return 1;
    }
    
    return app.exec();
}
