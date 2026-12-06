.PHONY: all go qt clean install test bench

# Build directory
BUILD_DIR = $(HOME)/.local/share/hoopoo-build

# Build everything
all: go qt

# Build all Go binaries
go:
	@echo "Building Go binaries..."
	@mkdir -p $(BUILD_DIR)/bin
	@for cmd in cmd/hoopoo-*; do \
		if [ -d "$$cmd" ]; then \
			name=$$(basename $$cmd); \
			echo "  Building $$name..."; \
			go build -ldflags="-s -w" -o $(BUILD_DIR)/bin/$$name ./$$cmd; \
		fi \
	done

# Build Qt GUI utilities (shadow build)
qt:
	@echo "Building Qt GUI utilities..."
	@mkdir -p $(BUILD_DIR)/qt
	@cd $(BUILD_DIR)/qt && qmake6 $(CURDIR)/qt/hoopoo-qt.pro && $(MAKE)
	@echo "  Copying hoopoo-qt to $(BUILD_DIR)/bin/"
	@mkdir -p $(BUILD_DIR)/bin
	@cp $(BUILD_DIR)/qt/hoopoo-qt $(BUILD_DIR)/bin/

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@echo "  Removed $(BUILD_DIR)"

# Install binaries to ~/.local/share/hoopoo/bin/ (no sudo needed)
# Only copies from build dir, doesn't rebuild
install:
	@echo "Installing binaries to ~/.local/share/hoopoo/bin/..."
	@mkdir -p ~/.local/share/hoopoo/bin
	@for bin in $(BUILD_DIR)/bin/hoopoo-*; do \
		if [ -f "$$bin" ] && file "$$bin" | grep -q ELF; then \
			install -m755 "$$bin" ~/.local/share/hoopoo/bin/$$(basename $$bin); \
			echo "  Installed $$(basename $$bin)"; \
		fi \
	done
	@if [ -f "$(BUILD_DIR)/bin/hoopoo-qt" ]; then \
		install -m755 $(BUILD_DIR)/bin/hoopoo-qt ~/.local/share/hoopoo/bin/hoopoo-qt; \
		echo "  Installed hoopoo-qt"; \
	fi

# Install only Qt binary (doesn't rebuild)
install-qt:
	@echo "Installing hoopoo-qt to ~/.local/share/hoopoo/bin/..."
	@mkdir -p ~/.local/share/hoopoo/bin
	@if [ -f "$(BUILD_DIR)/bin/hoopoo-qt" ]; then \
		install -m755 $(BUILD_DIR)/bin/hoopoo-qt ~/.local/share/hoopoo/bin/hoopoo-qt; \
		echo "  Installed hoopoo-qt"; \
	else \
		echo "  Error: $(BUILD_DIR)/bin/hoopoo-qt not found"; \
		exit 1; \
	fi

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	@echo "Benchmark targets removed (stale battery commands cleaned up)"

# Test a single command
test:
	@echo "Testing Go binaries..."
	@for bin in $(BUILD_DIR)/bin/hoopoo-*; do \
		if [ -f "$$bin" ] && file "$$bin" | grep -q ELF; then \
			echo "Testing $$(basename $$bin)..."; \
			$$bin || true; \
		fi \
	done
