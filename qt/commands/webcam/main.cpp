// hoopoo:summary=Webcam overlay for screen recording
// hoopoo:args=[start|stop] [options]
// hoopoo:examples=hoopoo-qt webcam start | hoopoo-qt webcam stop

#include <QGuiApplication>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQuickWindow>
#include <QProcess>
#include <QRegularExpression>
#include <iostream>
#include "shared/common/theme.h"
#include "shared/components/overlay/overlay.h"

void printWebcamUsage() {
    std::cerr << "Usage: hoopoo-qt webcam [start|stop] [options]\n"
              << "\nCommands:\n"
              << "  start                 Start webcam overlay\n"
              << "  stop                  Stop webcam overlay\n"
              << "\nOptions (start only):\n"
              << "  --device <path>       Video device path (default: /dev/video0)\n"
              << "  --width <px>          Window width (default: 200)\n"
              << "  --height <px>         Window height (default: 150)\n"
              << "  --x <px>              X position (default: 1700)\n"
              << "  --y <px>              Y position (default: 900)\n"
              << "\nExamples:\n"
              << "  hoopoo-qt webcam start\n"
              << "  hoopoo-qt webcam start --device /dev/video2 --width 300\n"
              << "  hoopoo-qt webcam stop\n";
}

namespace cmd_webcam {

int run(int argc, char *argv[]) {
    if (argc < 1) {
        printWebcamUsage();
        return 1;
    }

    QString command = argv[0];

    // Handle stop command
    if (command == "stop") {
        QProcess::execute("pkill", QStringList() << "-f" << "hoopoo-qt webcam start");
        return 0;
    }

    // Handle start command  
    if (command != "start") {
        std::cerr << "Error: Unknown command '" << command.toStdString() << "'\n\n";
        printWebcamUsage();
        return 1;
    }

    // Parse options
    QString device = "/dev/video0";
    int width = 0;   // Will calculate based on screen
    int height = 0;  // Will calculate based on screen
    int x = 40;      // 40px from right edge (bottom-right)
    int y = 40;      // 40px from bottom edge

    for (int i = 1; i < argc; i++) {
        QString arg = argv[i];
        if (arg == "--device" && i + 1 < argc) {
            device = argv[++i];
        } else if (arg == "--width" && i + 1 < argc) {
            width = QString(argv[++i]).toInt();
        } else if (arg == "--height" && i + 1 < argc) {
            height = QString(argv[++i]).toInt();
        } else if (arg == "--x" && i + 1 < argc) {
            x = QString(argv[++i]).toInt();
        } else if (arg == "--y" && i + 1 < argc) {
            y = QString(argv[++i]).toInt();
        } else {
            std::cerr << "Error: Unknown option '" << arg.toStdString() << "'\n\n";
            printWebcamUsage();
            return 1;
        }
    }
    
    // Calculate size if not specified (match mpv behavior: detect camera aspect ratio)
    if (width == 0 || height == 0) {
        QProcess niri;
        niri.start("niri", QStringList() << "msg" << "--json" << "focused-output");
        niri.waitForFinished();
        QString output = niri.readAllStandardOutput();
        
        // Simple JSON parsing to get physical height (matches mpv logic)
        int physicalHeight = 1080; // Fallback
        int heightPos = output.indexOf("\"height\":");
        if (heightPos != -1) {
            int start = output.indexOf(":", heightPos) + 1;
            int end = output.indexOf(",", start);
            if (end == -1) end = output.indexOf("\n", start);
            QString heightStr = output.mid(start, end - start).trimmed();
            physicalHeight = heightStr.toInt();
        }
        
        // Detect camera's native resolution for aspect ratio
        int cameraWidth = 0, cameraHeight = 0;
        QProcess v4l2;
        v4l2.start("v4l2-ctl", QStringList() << "--list-formats-ext" << "-d" << device);
        v4l2.waitForFinished();
        QString v4l2Output = v4l2.readAllStandardOutput();
        
        // Parse first resolution from output (e.g., "Size: 1280x720")
        QStringList lines = v4l2Output.split('\n');
        for (const QString &line : lines) {
            if (line.contains("Size:")) {
                // Extract "1280x720" pattern
                QRegularExpression re("(\\d+)x(\\d+)");
                QRegularExpressionMatch match = re.match(line);
                if (match.hasMatch()) {
                    cameraWidth = match.captured(1).toInt();
                    cameraHeight = match.captured(2).toInt();
                    break;
                }
            }
        }
        
        // Fallback to 16:9 if detection fails (to distinguish from 4:3 camera)
        if (cameraWidth == 0 || cameraHeight == 0) {
            cameraWidth = 16;
            cameraHeight = 9;
        }
        
        // 24% of screen height (match mpv)
        height = physicalHeight * 24 / 100;
        // Use camera's detected aspect ratio
        width = height * cameraWidth / cameraHeight;
    }

    // Create Qt application
    int dummyArgc = 1;
    char appName[] = "hoopoo-qt-webcam";
    char* dummyArgv[] = {appName, nullptr};
    QGuiApplication app(dummyArgc, dummyArgv);

    // Load QML
    QQmlApplicationEngine engine;
    engine.rootContext()->setContextProperty("devicePath", device);
    engine.rootContext()->setContextProperty("windowWidth", width);
    engine.rootContext()->setContextProperty("windowHeight", height);
    engine.rootContext()->setContextProperty("accentColor", Theme::accent());

    engine.load(QUrl("qrc:/commands/webcam/Webcam.qml"));

    if (engine.rootObjects().isEmpty()) {
        std::cerr << "Error: Failed to load Webcam.qml\n";
        return 1;
    }

    // Configure overlay using shared system (handles window extraction + layer-shell)
    QObject *rootObject = engine.rootObjects().first();
    
    Overlay::Config config;
    config.position = Overlay::Position::BottomRight;
    config.marginX = x;
    config.marginY = y;
    config.scope = "hoopoo-webcam-overlay";
    config.layer = Overlay::Layer::Overlay;
    
    if (!Overlay::configure(rootObject, config)) {
        std::cerr << "Error: Failed to configure overlay\n";
        return 1;
    }
    
    // Don't show window here - QML will show it when camera is ready

    return app.exec();
}

}
