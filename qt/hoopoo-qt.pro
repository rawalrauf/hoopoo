QT += quick quickcontrols2 multimedia
CONFIG += c++17

TARGET = hoopoo-qt

# LayerShellQt via direct linking
LIBS += -L/usr/lib -lLayerShellQtInterface
INCLUDEPATH += /usr/include

SOURCES += main.cpp \
           commands.cpp \
           shared/common/theme.cpp \
           dialogs/confirm/confirm.cpp \
           overlays/webcam/webcam.cpp

HEADERS += commands.h \
           shared/common/theme.h \
           dialogs/confirm/confirm.h \
           overlays/webcam/webcam.h

RESOURCES += resources.qrc

# Install to build directory
target.path = $$OUT_PWD
INSTALLS += target
