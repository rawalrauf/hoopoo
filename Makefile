.PHONY: all go qt clean install test bench

# Build directory
BUILD_DIR = $(HOME)/.local/share/hoopoo-build

# Build everything
all: go qt

# Build the single hoopoo binary
go:
	@echo "Building hoopoo..."
	@mkdir -p $(BUILD_DIR)/bin
	@go build -ldflags="-s -w" -o $(BUILD_DIR)/bin/hoopoo .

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
	@if [ -f "$(BUILD_DIR)/bin/hoopoo" ]; then \
		install -m755 "$(BUILD_DIR)/bin/hoopoo" ~/.local/share/hoopoo/bin/hoopoo; \
		echo "  Installed hoopoo"; \
		shims=$$("$(BUILD_DIR)/bin/hoopoo" commands --all --json | sed -n 's/^      "binary": "\([^"]*\)",$$/\1/p'); \
		for name in $$shims; do \
			ln -sfn hoopoo ~/.local/share/hoopoo/bin/$$name; \
		done; \
		echo "  Installed command symlinks"; \
	fi
	@for bin in ~/.local/share/hoopoo/bin/hoopoo-*; do \
		[ -e "$$bin" ] || [ -L "$$bin" ] || continue; \
		name=$$(basename "$$bin"); \
		case "$$name" in \
			hoopoo-qt) continue ;; \
		esac; \
		if [ ! -L "$$bin" ]; then \
			rm -f "$$bin"; \
			echo "  Removed old $$name"; \
		fi; \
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

# Test the CLI
test: go
	@HOOPOO_BIN=$(BUILD_DIR)/bin/hoopoo bash test/hoopoo-cli-test.sh
