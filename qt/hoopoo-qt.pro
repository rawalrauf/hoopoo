QT += quick quickcontrols2
CONFIG += c++17

TARGET = hoopoo-qt

SOURCES += main.cpp \
           shared/theme.cpp \
           confirm/confirm.cpp

HEADERS += shared/theme.h \
           confirm/confirm.h

RESOURCES += resources.qrc

# Install to build directory
target.path = $$OUT_PWD
INSTALLS += target
