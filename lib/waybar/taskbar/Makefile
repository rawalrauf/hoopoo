# Makefile for Hoopoo Waybar Taskbar CFFI Module

CXX = g++
CXXFLAGS = -std=c++17 -fPIC -Wall -Wextra
LIBS = `pkg-config --cflags --libs gtk+-3.0 json-glib-1.0`
TARGET = hoopoo-waybar-taskbar.so
INSTALL_DIR_USER = $(HOME)/.local/lib/hoopoo
INSTALL_DIR_SYSTEM = /usr/lib/hoopoo

all: $(TARGET)

$(TARGET): taskbar.cpp
	$(CXX) $(CXXFLAGS) -shared -o $(TARGET) taskbar.cpp $(LIBS)

install-user: $(TARGET)
	mkdir -p $(INSTALL_DIR_USER)
	install -m 755 $(TARGET) $(INSTALL_DIR_USER)/

install-system: $(TARGET)
	mkdir -p $(INSTALL_DIR_SYSTEM)
	install -m 755 $(TARGET) $(INSTALL_DIR_SYSTEM)/

clean:
	rm -f $(TARGET)

.PHONY: all install-user install-system clean
