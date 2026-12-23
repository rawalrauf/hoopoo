QT += quick quickcontrols2 multimedia
CONFIG += c++17

TARGET = hoopoo-qt

# LayerShellQt via direct linking
LIBS += -L/usr/lib -lLayerShellQtInterface
INCLUDEPATH += /usr/include

SOURCES += main.cpp \
           commands.cpp \
           shared/common/theme.cpp \
           shared/components/overlay/overlay.cpp \
           shared/components/switcher/switcher.cpp \
           dialogs/confirm/confirm.cpp \
           overlays/webcam/webcam.cpp \
           overlays/hibernation/hibernation.cpp \
           overlays/switchbg/switchbg.cpp \
           overlays/switchtheme/switchtheme.cpp

HEADERS += commands.h \
           shared/common/theme.h \
           shared/components/overlay/overlay.h \
           shared/components/switcher/switcher.h \
           dialogs/confirm/confirm.h \
           overlays/webcam/webcam.h \
           overlays/hibernation/hibernation.h \
           overlays/switchbg/switchbg.h \
           overlays/switchtheme/switchtheme.h

RESOURCES += resources.qrc

# Install to build directory
target.path = $$OUT_PWD
INSTALLS += target
