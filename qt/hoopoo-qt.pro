QT += quick quickcontrols2
CONFIG += c++17

TARGET = hoopoo-qt

SOURCES += main.cpp \
           commands.cpp \
           shared/common/theme.cpp \
           dialogs/confirm/confirm.cpp

HEADERS += commands.h \
           shared/common/theme.h \
           dialogs/confirm/confirm.h

RESOURCES += resources.qrc

# Install to build directory
target.path = $$OUT_PWD
INSTALLS += target
