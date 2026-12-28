// hoopoo:summary=Show confirmation dialog with optional progress bar
// hoopoo:args=[--title <title>] [--message <message>] [options]
// hoopoo:examples=hoopoo-qt confirm --title "Keep resolution?" --message "Reverting in 10s" | hoopoo-qt confirm --help

#include "shared/common/theme.h"
#include <QGuiApplication>
#include <QCommandLineParser>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQuickStyle>
#include <vector>

namespace cmd_confirm {

int run(int argc, char *argv[]) {
    // Set Wayland app ID before creating QGuiApplication
    qputenv("QT_WAYLAND_SHELL_INTEGRATION", "xdg-shell");
    qputenv("QT_QPA_PLATFORM", "wayland");

    std::vector<char *> qtArgv;
    char appName[] = "hoopoo-qt confirm";
    qtArgv.push_back(appName);
    for (int i = 0; i < argc; ++i) {
        qtArgv.push_back(argv[i]);
    }
    qtArgv.push_back(nullptr);
    int qtArgc = static_cast<int>(qtArgv.size()) - 1;

    QGuiApplication app(qtArgc, qtArgv.data());
    app.setApplicationName("hoopoo-qt.confirm");
    app.setDesktopFileName("hoopoo-qt.confirm");
    
    // Set Fusion style (cross-platform, works without KDE)
    QQuickStyle::setStyle("Fusion");
    
    // Parse arguments
    QCommandLineParser parser;
    parser.addHelpOption();
    parser.addOption({{"t", "title"}, "Dialog title", "title", "Confirmation"});
    parser.addOption({{"m", "message"}, "Dialog message", "message"});
    parser.addOption({{"i", "icon"}, "Icon character or emoji", "icon", "?"});
    parser.addOption({{"w", "width"}, "Dialog width in pixels", "width", "400"});
    parser.addOption({"close-after", "Auto-close dialog after N seconds", "seconds"});
    parser.addOption({"progress-time", "Show progress bar counting down from N seconds", "seconds"});
    parser.addOption({"progress-percent", "Show progress bar with percentage (for external control)"});
    parser.addOption({"ok-label", "OK button label", "label", "Apply"});
    parser.addOption({"cancel-label", "Cancel button label", "label", "Cancel"});
    parser.process(app);
    
    QString title = parser.value("title");
    QString message = parser.value("message");
    bool hasMessage = parser.isSet("message");
    QString icon = parser.value("icon");
    int dialogWidth = parser.value("width").toInt();
    int closeAfter = parser.isSet("close-after") ? parser.value("close-after").toInt() : 0;
    int progressTime = parser.isSet("progress-time") ? parser.value("progress-time").toInt() : 0;
    bool hasProgressPercent = parser.isSet("progress-percent");
    QString okLabel = parser.value("ok-label");
    QString cancelLabel = parser.value("cancel-label");
    
    // Load theme colors
    QString font = Theme::fontFamily();
    QString bg = Theme::background();
    QString fg = Theme::foreground();
    QString accent = Theme::accent();
    
    // Setup QML engine
    QQmlApplicationEngine engine;
    
    // Expose theme data to QML
    engine.rootContext()->setContextProperty("dialogTitle", title);
    engine.rootContext()->setContextProperty("dialogMessage", message);
    engine.rootContext()->setContextProperty("hasMessage", hasMessage);
    engine.rootContext()->setContextProperty("dialogIcon", icon);
    engine.rootContext()->setContextProperty("dialogWidth", dialogWidth);
    engine.rootContext()->setContextProperty("closeAfter", closeAfter);
    engine.rootContext()->setContextProperty("progressTime", progressTime);
    engine.rootContext()->setContextProperty("hasProgressPercent", hasProgressPercent);
    engine.rootContext()->setContextProperty("okButtonLabel", okLabel);
    engine.rootContext()->setContextProperty("cancelButtonLabel", cancelLabel);
    engine.rootContext()->setContextProperty("themeFontFamily", font);
    engine.rootContext()->setContextProperty("themeBackground", bg);
    engine.rootContext()->setContextProperty("themeForeground", fg);
    engine.rootContext()->setContextProperty("themeAccent", accent);
    engine.rootContext()->setContextProperty("themeColor8", Theme::color8());
    
    // Load QML
    engine.load(QUrl(QStringLiteral("qrc:/commands/confirm/Confirm.qml")));
    
    if (engine.rootObjects().isEmpty()) {
        qWarning() << "Error: Failed to load QML file qrc:/commands/confirm/Confirm.qml";
        return 1;
    }
    
    return app.exec();
}

}
