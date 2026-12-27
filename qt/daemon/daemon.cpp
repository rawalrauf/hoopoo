#include "daemon.h"
#include <QGuiApplication>
#include <QQmlApplicationEngine>
#include <iostream>

int runDaemon(int argc, char *argv[]) {
  Q_UNUSED(argc);
  Q_UNUSED(argv);

  // Silence portal and other Qt warnings
  qputenv("QT_LOGGING_RULES", "qt.qpa.*=false");
  
  int qtArgc = 1;
  char appName[] = "hoopoo-qt-daemon";
  char *qtArgv[] = {appName, nullptr};
  QGuiApplication app(qtArgc, qtArgv);
  app.setApplicationName("hoopoo-qt.daemon");
  app.setDesktopFileName("hoopoo-qt.daemon");
  
  // Preload QML engine - the expensive part (1100ms)
  // Once loaded, all Qt overlays reuse the loaded libraries
  QQmlApplicationEngine engine;
  
  // Silent startup (no output)
  
  return app.exec();
}
