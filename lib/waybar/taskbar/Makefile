# Makefile for Hoopoo Waybar Taskbar CFFI Module

CXX = g++
CXXFLAGS = -std=c++17 -fPIC -Wall -Wextra
LIBS = `pkg-config --cflags --libs gtk+-3.0 json-glib-1.0`
TARGET = hoopoo-waybar-taskbar.so
BUILD_DIR = $(HOME)/.local/share/hoopoo-build/lib/waybar
INSTALL_DIR_SYSTEM = /usr/lib/hoopoo

all: $(TARGET)

$(TARGET): taskbar.cpp
	@echo "Building waybar taskbar module..."
	@mkdir -p $(BUILD_DIR)
	$(CXX) $(CXXFLAGS) -shared -o $(BUILD_DIR)/$(TARGET) taskbar.cpp $(LIBS)
	@echo "  Built to $(BUILD_DIR)/$(TARGET)"

install-system:
	@echo "Installing waybar taskbar module to $(INSTALL_DIR_SYSTEM)..."
	@if [ ! -f "$(BUILD_DIR)/$(TARGET)" ]; then \
		echo "  Error: $(BUILD_DIR)/$(TARGET) not found. Run 'make' first."; \
		exit 1; \
	fi
	@sudo mkdir -p $(INSTALL_DIR_SYSTEM)
	@sudo install -m 755 $(BUILD_DIR)/$(TARGET) $(INSTALL_DIR_SYSTEM)/
	@echo "  Installed $(INSTALL_DIR_SYSTEM)/$(TARGET)"

clean:
	@echo "Cleaning waybar taskbar module..."
	@rm -f $(BUILD_DIR)/$(TARGET)
	@echo "  Removed $(BUILD_DIR)/$(TARGET)"

.PHONY: all install-system clean
