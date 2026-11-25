.PHONY: all go qt clean install test bench

# Build everything
all: go qt

# Build all Go binaries
go:
	@echo "Building Go binaries..."
	@mkdir -p bin
	@for cmd in cmd/hoopoo-*; do \
		if [ -d "$$cmd" ]; then \
			name=$$(basename $$cmd); \
			echo "  Building $$name..."; \
			go build -ldflags="-s -w" -o bin/$$name ./$$cmd; \
		fi \
	done

# Build Qt GUI utilities
qt:
	@echo "Building Qt GUI utilities..."
	@$(MAKE) -C qt
	@cp qt/hoopoo-qt bin/ 2>/dev/null || true

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -f bin/hoopoo-* 2>/dev/null || true
	@find bin -type f -executable -exec file {} \; | grep ELF | cut -d: -f1 | xargs rm -f
	@$(MAKE) -C qt clean 2>/dev/null || true

# Install binaries to ~/.local/share/hoopoo/bin/ (no sudo needed)
install: all
	@echo "Installing binaries to ~/.local/share/hoopoo/bin/..."
	@mkdir -p ~/.local/share/hoopoo/bin
	@for bin in bin/hoopoo-*; do \
		if [ -f "$$bin" ] && file "$$bin" | grep -q ELF; then \
			install -m755 "$$bin" ~/.local/share/hoopoo/bin/$$(basename $$bin); \
			echo "  Installed $$(basename $$bin)"; \
		fi \
	done
	@if [ -f "bin/hoopoo-qt" ]; then \
		install -m755 bin/hoopoo-qt ~/.local/share/hoopoo/bin/hoopoo-qt; \
		echo "  Installed hoopoo-qt"; \
	fi

# Install only Qt binary (fast, no Go rebuild)
install-qt: qt
	@echo "Installing hoopoo-qt to ~/.local/share/hoopoo/bin/..."
	@mkdir -p ~/.local/share/hoopoo/bin
	@if [ -f "bin/hoopoo-qt" ]; then \
		install -m755 bin/hoopoo-qt ~/.local/share/hoopoo/bin/hoopoo-qt; \
		echo "  Installed hoopoo-qt"; \
	else \
		echo "  Error: bin/hoopoo-qt not found"; \
		exit 1; \
	fi

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	@echo "Benchmark targets removed (stale battery commands cleaned up)"

# Test a single command
test:
	@echo "Testing Go binaries..."
	@for bin in bin/hoopoo-*; do \
		if [ -f "$$bin" ] && file "$$bin" | grep -q ELF; then \
			echo "Testing $$(basename $$bin)..."; \
			$$bin || true; \
		fi \
	done
