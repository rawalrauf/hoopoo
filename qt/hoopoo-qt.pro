QT += quick quickcontrols2 multimedia
CONFIG += c++17 object_parallel_to_source

TARGET = hoopoo-qt

# LayerShellQt via direct linking
LIBS += -L/usr/lib -lLayerShellQtInterface
INCLUDEPATH += /usr/include

SOURCES += main.cpp \
           dispatch/registry.cpp \
           dispatch/help.cpp \
           dispatch/json.cpp \
           dispatch/registry_gen.cpp \
           shared/common/theme.cpp \
           shared/components/overlay/overlay.cpp \
           shared/components/switcher/switcher.cpp \
           shared/common/themes.cpp \
           shared/common/swatches.cpp

command_dirs = $$files($$PWD/commands/*)
for(command_dir, command_dirs) {
    exists($$command_dir/main.cpp): SOURCES += $$command_dir/main.cpp
}

HEADERS += dispatch/metadata.h \
           dispatch/registry.h \
           shared/common/theme.h \
           shared/common/themes.h \
           shared/common/swatches.h \
           shared/components/overlay/overlay.h \
           shared/components/switcher/switcher.h

RESOURCES += resources.qrc

# Install to build directory
target.path = $$OUT_PWD
INSTALLS += target
