.PHONY: all go qt clean install test fixtures generate

# Build directory
BUILD_DIR = $(HOME)/.local/share/hoopoo-build

# Generate command registries
generate:
	@echo "Generating command registries..."
	@go run ./tools/gengoregistry
	@go run ./tools/genqtregistry
	@echo "  Registries generated"

# Build everything
all: generate go qt

# Build the single hoopoo binary
go: generate
	@echo "Building hoopoo..."
	@mkdir -p $(BUILD_DIR)/bin
	@go build -ldflags="-s -w" -o $(BUILD_DIR)/bin/hoopoo .

# Build Qt GUI utilities (shadow build)
qt: generate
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
install: all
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
		shims_space=$$(echo $$shims); \
		for bin in ~/.local/share/hoopoo/bin/hoopoo-*; do \
			[ -L "$$bin" ] || continue; \
			name=$$(basename "$$bin"); \
			case "$$name" in \
				hoopoo-qt|hoopoo-qt-*) continue ;; \
			esac; \
			case " $$shims_space " in \
				*" $$name "*) ;; \
				*) rm -f "$$bin"; echo "  Removed stale $$name";; \
			esac; \
		done; \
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
		qt_shims=$$("$(BUILD_DIR)/bin/hoopoo-qt" commands --all --json | sed -n 's/^      "binary": "\([^"]*\)",$$/\1/p'); \
		for name in $$qt_shims; do \
			ln -sfn hoopoo-qt ~/.local/share/hoopoo/bin/$$name; \
		done; \
		echo "  Installed Qt command symlinks"; \
		qt_shims_space=$$(echo $$qt_shims); \
		for bin in ~/.local/share/hoopoo/bin/hoopoo-qt-*; do \
			[ -L "$$bin" ] || continue; \
			name=$$(basename "$$bin"); \
			case " $$qt_shims_space " in \
				*" $$name "*) ;; \
				*) rm -f "$$bin"; echo "  Removed stale $$name";; \
			esac; \
		done; \
	else \
		echo "  Error: $(BUILD_DIR)/bin/hoopoo-qt not found"; \
		exit 1; \
	fi

# Test the CLI
test: generate go
	@HOOPOO_BIN=$(BUILD_DIR)/bin/hoopoo bash test/hoopoo-cli-test.sh

# Regenerate golden fixtures after adding or removing commands
fixtures: generate go
	@HOOPOO_BIN=$(BUILD_DIR)/bin/hoopoo UPDATE_FIXTURES=1 bash test/hoopoo-cli-test.sh
