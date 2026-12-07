# Hoopoo Project Context

## Project Overview

Hoopoo is an Arch Linux-based distribution focused on performance and user experience. This repository contains the core system commands and utilities.

## Critical Bash Command Rules

**pkill usage:** NEVER use pkill in a way that blocks command execution. Always use non-blocking patterns:
```bash
# ✅ CORRECT - returns immediately
pkill -f "pattern" 2>/dev/null || true

# ✅ CORRECT - with verification
if pgrep -f "pattern" >/dev/null 2>&1; then
  pkill -f "pattern" 2>/dev/null
fi
sleep 1  # Optional wait after kill

# ❌ WRONG - can hang indefinitely
pkill -f "pattern" && sleep 1
```

**Always use `|| true` or conditional checks with pkill to prevent blocking on non-existent processes.**

**Build output:** NEVER suppress build output with `tail`, `head`, `grep`, or ANY redirection. Always run build commands directly:
```bash
# ✅ CORRECT - see all output, stderr shows naturally
make qt
make install-qt

# ❌ WRONG - hides errors and warnings
make qt 2>&1 | tail -10
make install-qt 2>&1 | tail -3
make qt 2>&1
```

**C++ compilation is poor at catching errors at the right place - always review full build logs. No `2>&1`, no piping, no filtering.**

## Repository Structure

### Development Repositories (`~/.local/share/hoopoo-repos/`)

**hoopoo/** (this repo)
- Main development repository for core commands and utilities
- Currently on `go` branch doing bash → Go migration
- 282 total commands, migrating and testing one by one
- Source code only - all binaries built to external directory (`~/.local/share/hoopoo-build/`)
- Commands live in `cmd/hoopoo-*/main.go` (Go source)
- Shared Go libraries in `pkg/` with professional sub-package architecture:
  - `pkg/notification/` - desktop notifications (mako integration; `Send`, `SendWithID`, `SendAndWaitForAction`)
    - `pkg/notification/progress/` - long-running operation progress: in-place updates, dismiss detection, waybar state + restore
  - `pkg/battery/` - battery-related operations
  - `pkg/hardware/` - hardware detection (restructured with sub-packages)
    - `pkg/hardware/cpu/` - CPU detection
    - `pkg/hardware/dmi/` - DMI/SMBIOS queries
    - `pkg/hardware/gpu/` - GPU detection
    - `pkg/hardware/input/` - input device detection
    - `pkg/hardware/audio/` - audio device detection
    - `pkg/hardware/webcam/` - webcam device detection
  - `pkg/ytdlp/` - yt-dlp download operations
  - `pkg/media/` - media processing
    - `pkg/media/video/` - video thumbnail generation and processing
    - `pkg/media/transcode/` - picture and video transcoding
    - `pkg/media/recorder/` - screen recording with webcam overlay
  - `pkg/portal/` - XDG Desktop Portal integration via D-Bus
    - `pkg/portal/fileselect.go` - native file/folder picker (replaces fzf/walker for file selection)
  - `pkg/niri/` - niri compositor operations (GetWindows, GetInternalDisplay, FocusWindow, EventStream, etc.)
    - `pkg/niri/config/` - KDL config editor with comment preservation
  - `pkg/toggle/` - generic toggle state management (Enabled, Disabled, Clear, Write)
  - `pkg/font/` - font detection and management (state file-based)
  - `pkg/walker/` - font-aware walker dimensions and launcher utilities
  - `pkg/browser/` - browser detection and default management
  - `pkg/terminal/` - terminal detection and default management
  - `pkg/editor/` - editor detection and default management
  - `pkg/system/paths/` - path utilities (UserConfig, State, Hoopoo, etc.)
  - `pkg/system/process/` - process management (IsRunning, Kill, KillForce, KillByPattern, Start, SendSignal)
  - `pkg/system/hooks/` - hook execution
  - `pkg/system/systemd/` - systemd service management
  - `pkg/system/power/` - power and session management (GetCurrentProfile, IsHibernationAvailable)
  - `pkg/system/channels/` - update channel and git branch management
  - `pkg/system/env/` - environment variable management (hybrid Get/Set with systemctl integration)

### Qt GUI Infrastructure (`qt/`)

Hoopoo uses Qt/QML for graphical dialogs and future GUI applications. All Qt apps are built as subcommands of a single `hoopoo-qt` binary.

**Architecture:**
- Single binary with command dispatcher pattern (like Git, Docker, systemd)
- Commands registered in static table (no if/else chains)
- Help text auto-generated from command metadata
- Clean separation: main.cpp (dispatcher) + commands.cpp (registry) + feature dirs

**Directory Structure:**
```
qt/
├── main.cpp              # Clean dispatcher (25 lines, never changes)
├── commands.h            # Command structure definition
├── commands.cpp          # Command registry table (add commands here)
├── hoopoo-qt.pro         # qmake build configuration
├── resources.qrc         # Embeds QML files into binary
│
├── shared/               # Shared utilities
│   ├── common/           # Common utilities (Theme, Colors, Fonts)
│   │   └── theme.cpp/h   # Reads ~/.config/hoopoo/current/theme/qt.toml
│   └── components/       # Reusable UI components (future: Button, Slider, etc.)
│
└── dialogs/              # Dialog implementations
    └── confirm/          # Confirmation dialog
        ├── confirm.cpp/h # Dialog setup, CLI parsing
        └── Confirm.qml   # UI implementation
```

**Adding New Features:**
To add a new Qt dialog/feature:
1. Create directory: `qt/dialogs/my-feature/` or `qt/panels/my-panel/`
2. Add handler: `commands.h` - Add `extern int runMyFeature(int, char**);`
3. Register command: `commands.cpp` - Add `{"my-feature", runMyFeature, "Description"},`
4. Add sources: `hoopoo-qt.pro` - Add to SOURCES and HEADERS
5. Add QML: `resources.qrc` - Add QML file path
6. Build: `make install-qt`

**Build System:**
- **External build directory:** `~/.local/share/hoopoo-build/` (outside repo, keeps source clean)
- `make go` - Builds Go binaries to `hoopoo-build/bin/`
- `make qt` - Builds Qt binary to `hoopoo-build/bin/` (shadow build, no artifacts in source)
- `make all` - Builds both Go and Qt
- `make install` - Installs binaries from build dir to `~/.local/share/hoopoo/bin/` (user PATH)
- `make install-qt` - Fast iteration: rebuilds and installs Qt only (skips Go)
- `make clean` - Removes entire build directory
- Build artifacts never touch source tree (`.gitignore` prevents accidents)
- **Waybar taskbar module:** `lib/waybar/taskbar/` builds to `hoopoo-build/lib/waybar/`, installs to `/usr/lib/hoopoo/` (system-wide)

**Theme Integration:**
- Template: `default/themed/qt.toml.tpl` with color placeholders
- Generated: `~/.config/hoopoo/current/theme/qt.toml` (auto-populated by theme script)
- Theme.cpp reads qt.toml and provides colors to QML via context properties
- Only colors are read from file (hardcoded dimensions for fast startup)

**Installation:**
- Qt binary installs to: `~/.local/share/hoopoo/bin/hoopoo-qt` (user PATH)
- Go binaries install to: `~/.local/share/hoopoo/bin/hoopoo-*` (user PATH)
- Waybar module installs to: `/usr/lib/hoopoo/hoopoo-waybar-taskbar.so` (system-wide, requires sudo)

**Dependencies (required packages):**
- `qt5-base` - Qt core libraries
- `qt5-declarative` - QtQuick/QML engine
- `qt5-quickcontrols2` - Material/Fusion controls
- `qt5-wayland` - Wayland support
- Added to `install/hoopoo-base.packages` for new installations

**App ID Convention:**
- Dot notation for hierarchy: `hoopoo-qt.confirm`, `hoopoo-qt.input`, `hoopoo-qt.panel-audio`
- Set via `app.setDesktopFileName("hoopoo-qt.confirm")` in C++
- Enables Niri window rules: `match app-id=r#"^hoopoo-qt\..*"#`

**Usage Pattern:**
```bash
# From Go commands
exec.Command("hoopoo-qt", "confirm",
  "--title", "Keep Resolution?",
  "--message", "1920x1080 @ 60Hz",
  "--progress-time", "10",
  "--close-after", "10",
  "--icon", "󰹑",
).Run()

# Exit codes: 0 = OK/Apply, 1 = Cancel/Revert/Timeout/Window Close
```

**Confirm Dialog Features:**
- Optional icon (emoji/nerd font glyph), title (wraps to 2 lines), message (scrollable)
- Optional progress bar (time countdown with animated fill or percentage placeholder)
- Independent auto-close timer
- Keyboard navigation: Enter = Apply, Escape = Cancel, window close (Mod+Q) = Cancel
- Apply button focused by default
- Theme colors from Hoopoo config
- Niri handles window floating via window rules

**Current Features:**
- `hoopoo-qt confirm` - Universal confirmation dialog with progress bar

**Planned Features:**
- `hoopoo-qt input` - Text input dialog
- `hoopoo-qt notify` - Info notification with single OK button
- Audio/Network/Bluetooth panels (inspired by Omarchy but adapted for Niri)
- Settings GUI
- All use shared theme system and components

**Note:** Long-running operation progress (downloads, transcodes, copy, install) is handled by the notification + waybar system documented under "Notification API" below, not a Qt overlay. An earlier Qt progress-overlay attempt was removed.

**hoopoo-bash/**
- Reference copy of bash scripts (on `dev` branch)
- Used for benchmarking Go binaries against original bash implementations
- Reference for fixing/debugging migrated commands
- Keep this on `dev` or `master` branch, never switch to `go` branch

**hoopoo-pkgs/**
- Package definitions for Hoopoo-specific packages
- Build system for AUR and custom packages

**hoopoo-iso/**
- ISO builder and installer
- Live environment configuration

### Installed Version (`~/.local/share/hoopoo/`)

- Production installation (currently v1.0.0)
- Live system running bash commands
- Used for local testing: after building Go binaries in `hoopoo-repos/hoopoo/`, we copy them here to test
- Testing workflow: `make all` in dev repo → copy to `bin/` → test commands

### Upstream Reference (`~/.local/share/omarchy-repos/`)

Hoopoo was originally forked from an older version of Omarchy. Upstream has since grown significantly.

**omarchy/** - Current upstream Omarchy (reference for better approaches)
**old-omarchy/** - The version Hoopoo was based on
**omarchy-iso/** and **omarchy-pkgs/** - Their build repositories

## Migration Goals

**Why Go?**
1. **Performance** - 10-100x faster than bash for system queries
2. **Optimization** - Parallel execution, efficient sysfs reads, minimal overhead
3. **Full-scale distro** - More robust, maintainable codebase for production use
4. **Type safety** - Catch errors at compile time
5. **Single binary** - No shell interpreter dependencies

## Go Migration Workflow (Bash → Go)

When porting bash commands to Go, follow this workflow:

### 1. Analysis Phase

**For each command to port:**

1. Read the hoopoo bash implementation in `bin/hoopoo-<command>`
2. Read the omarchy bash implementation in `~/.local/share/omarchy-repos/omarchy/bin/omarchy-<command>` (if exists)
3. Compare approaches and identify:
   - Edge cases handled by omarchy but missing in hoopoo
   - Better algorithms or optimizations
   - Hardware compatibility issues (Apple Silicon, Chromebooks, Framework)
   - Multi-device scenarios (multiple batteries, monitors, audio sinks)
4. **Choose the better approach** - prefer omarchy's robustness if it handles more edge cases

### 2. Implementation Phase

**Design the Go version:**

1. Create shared library code in `pkg/` packages for reusable logic, using sub-packages for organization
2. Keep command entry points in `cmd/hoopoo-<command>/main.go` minimal (~15-30 lines)
3. **Package organization:**
   - Use professional `pkg/` structure with sub-packages (e.g., `pkg/notification/progress/`)
   - Group by domain functionality (notification, battery, hardware, media, system utilities)
   - Use short function names (`battery.IsPresent()` not `battery.BatteryIsPresent()`)
   - Commands call each other via dispatcher: `exec.Command("hoopoo", "group", "command")`
4. **Use goroutines where beneficial:**
   - Parallel file reads (multiple sysfs files)
   - Concurrent API calls (D-Bus, IPC)
   - Multi-device queries (all batteries, all audio sinks)
   - Background tasks (monitoring, watching for changes)
5. Avoid goroutines for single operations (overhead > benefit)
6. Apply performance optimizations:
   - Cache expensive lookups (device discovery, file paths)
   - Minimize allocations (buffer reuse, manual parsing)
   - Direct system calls where possible (sysfs > upower, PipeWire > pulseaudio)

### 3. Verification Phase

**Test correctness before benchmarking:**

1. Build: `make all` (builds all Go commands)
2. Copy to test environment: `cp bin/hoopoo-* ~/.local/share/hoopoo/bin/`
3. Copy metadata sources: `cp -r cmd/hoopoo-* ~/.local/share/hoopoo/cmd/`
4. Run both bash and Go versions side-by-side with same inputs
5. Compare outputs - they must match exactly (unless fixing a bug)
6. Test edge cases:
   - No hardware present (no battery, no audio)
   - Multiple devices (BAT0 + BAT1, multiple monitors)
   - Missing sysfs files (older kernels, different hardware)
   - Invalid inputs (empty strings, out of range values)
7. **Only proceed to benchmarks when output is identical**

### 4. Benchmark Phase

**Measure performance improvements:**

1. Use `hyperfine --warmup 3 --runs 50` for accurate measurements
2. Compare bash vs Go versions
3. Document speedup ratio and memory usage
4. Verify the Go version is actually faster (no regressions)

### 5. Final Review Phase

**Critical - analyze the code you just wrote:**

1. Read all Go files you created (`cmd/` and `internal/`)
2. Look for:
   - **Concurrency opportunities missed** - can goroutines speed this up?
   - Logic errors or off-by-one bugs
   - Missing error handling
   - Unnecessary allocations or string conversions
   - Hardcoded paths that should be configurable
   - Edge cases not handled
   - Code duplication that should be extracted
3. Apply any improvements found
4. Rebuild and re-benchmark if changes are significant

### 6. Integration Phase

**After all checks pass:**

1. Update `Makefile` to build the new Go command
2. Build and copy to test environment
3. Verify with `hoopoo commands --check` (should show 282 commands)
4. Test the command through dispatcher: `hoopoo <group> <command>`
5. Commit to `go` branch with descriptive message

## Goroutine Guidelines

**Use goroutines for:**
- Reading multiple independent sysfs files in parallel
- Querying multiple devices concurrently (all batteries, all audio sinks)
- D-Bus calls that can run in parallel
- Watch/monitor commands that need event loops

**Avoid goroutines for:**
- Single file reads (overhead > benefit)
- Sequential operations with dependencies
- Commands that run once and exit immediately
- Simple data transformations

**Pattern for parallel file reads:**
```go
type result struct {
  value int
  err   error
}

ch := make(chan result, len(files))
for _, file := range files {
  go func(f string) {
    val, err := readInt(f)
    ch <- result{val, err}
  }(file)
}

for range files {
  r := <-ch
  // handle result
}
```

## Command Metadata System

Commands use `// hoopoo:` comments for metadata (both bash `#` and Go `//` styles supported):

```go
// hoopoo:summary=Short description ending with period.
// hoopoo:args=<required> [optional]
// hoopoo:examples=hoopoo cmd example1 | hoopoo cmd example2
// hoopoo:hidden=true
```

The dispatcher (`bin/hoopoo`) reads metadata directly from source files in `cmd/*/main.go` to build help and routing.

## Command Format Rules

**CRITICAL: All commands MUST use fully space-separated format with NO dashes in subcommands:**

✅ **Correct:**
```go
exec.Command("hoopoo", "notification", "send", ...)
exec.Command("hoopoo", "launch", "or", "focus", ...)
exec.Command("hoopoo", "niri", "toggle", "disabled", ...)
exec.Command("hoopoo", "swayosd", "kbd", "brightness", ...)
```

❌ **Wrong:**
```go
exec.Command("hoopoo", "notification-send", ...)           // NO dashes in subcommands
exec.Command("hoopoo", "launch-or-focus", ...)            // NO dashes in subcommands
exec.Command("hoopoo", "niri-toggle-disabled", ...)       // NO dashes in subcommands
exec.Command("hoopoo", "swayosd", "kbd-brightness", ...)  // NO dashes in subcommands
```

**Why:** The bash dispatcher automatically converts spaces to dashes when finding binaries:
- User types: `hoopoo notification send "Title"`
- Dispatcher finds: `hoopoo-notification-send` binary
- This prepares for single-binary migration where subcommands are naturally space-separated

**Usage messages:** Always show space-separated format to match what users type:
```go
fmt.Fprintln(os.Stderr, "Usage: hoopoo notification send <headline> [description]")
```

**Binary names:** Keep dashes in actual binary names (`hoopoo-notification-send`) until single-binary migration.

## Single Binary Migration Plan (Final Phase)

**After all bash scripts are migrated and tested, consolidate into a single `hoopoo` binary.**

### Architecture:

**Current (multi-binary):**
```
bin/hoopoo-notification-send    (standalone binary, 2MB)
bin/hoopoo-launch-or-focus      (standalone binary, 2MB)
bin/hoopoo-brightness-keyboard  (standalone binary, 2MB)
... (38 binaries × 2-5MB = 100-200MB total)
```

**Future (single binary):**
```
bin/hoopoo                      (single binary, 5-10MB)
```

### Migration Steps:

1. **Rename all cmd directories** (remove `hoopoo-` prefix):
   ```bash
   cmd/hoopoo-notification-send/ → cmd/notification-send/
   cmd/hoopoo-launch-or-focus/   → cmd/launch-or-focus/
   cmd/hoopoo-brightness-keyboard/ → cmd/brightness-keyboard/
   ```

2. **Convert all commands from `main()` to `Run(args []string)`:**
   ```go
   // Before:
   package main
   func main() {
     args := os.Args[1:]
     // ... logic
   }
   
   // After:
   package notification_send
   func Run(args []string) {
     // ... same logic, use args parameter
   }
   ```

3. **Create smart dispatcher** (`main.go` at repo root):
   ```go
   package main
   
   import (
     "os"
     "strings"
     // Auto-import all cmd packages
   )
   
   func main() {
     args := os.Args[1:]
     
     // Auto-discover and route to commands based on directory scan
     // Convert space-separated args to package names
     // Call appropriate Run() function
   }
   ```

4. **Smart dispatcher features:**
   - Auto-discovers all packages in `cmd/` directory
   - Converts space-separated args to command routing (e.g., `notification send` → `notification_send.Run()`)
   - No manual route registration needed - reads from `cmd/` structure
   - Supports multi-level commands (e.g., `niri toggle disabled` → `niri_toggle_disabled.Run()`)
   - Parses metadata from command files for help generation

5. **Build single binary:**
   ```bash
   go build -ldflags="-s -w" -o bin/hoopoo main.go
   ```

### Benefits:

- ✅ **Size:** 5-10MB instead of 100-200MB (90-95% reduction)
- ✅ **Speed:** No exec overhead between commands (10-100x faster for chained operations)
- ✅ **Distribution:** Single file to deploy
- ✅ **Maintenance:** One binary to build, test, and version
- ✅ **Natural routing:** Space-separated commands work natively without bash dispatcher

### Timeline:

- **Phase 1 (current):** Migrate all bash scripts to Go, test individually
- **Phase 2 (testing):** Verify all 282 commands work perfectly with multi-binary approach
- **Phase 3 (consolidation):** Execute single-binary migration (1-2 hours, mostly mechanical)

### Notes:

- Keep bash dispatcher during migration for compatibility
- All space-separated command format already matches single-binary architecture
- Package names use underscores (Go requirement): `launch_or_focus`, `notification_send`
- Directory names keep dashes for readability: `cmd/launch-or-focus/`

## Module Information

- **Module path:** `hoopoo` (changed from `hoopoo.net`)
- **Architecture:** Professional pkg/ structure with sub-packages for organization
- **Command execution:** Commands call each other via dispatcher: `exec.Command("hoopoo", "notification", "send", ...)`
- **Build:** `make all` compiles all Go commands to `bin/hoopoo-*`
- **Binary stripping:** `-ldflags="-s -w"` for smaller binaries

## Current Migration Status

**Completed command groups:**
- `battery-*` (3 commands: present, remaining, monitor)
- `hw-*` (21 commands: hardware detection, GPU checks, input devices, monitor recovery, cleanup)
- `niri-*` (15 commands: monitor control, window management, toggle utilities, event stream)
- `toggle-*` (5 commands: touchpad, touchscreen, generic toggle utilities)
- `notification-*` (2 commands: send, dismiss - desktop notifications; `send -p` drives the generic progress system)
- `version-*` (3 commands: version, branch, pkgs)
- `restart-*` (17 commands: mako, niri, waybar, swayosd, etc.)
- `refresh-*` (14 commands: config file refresh utilities)
- `launch-*` (15 commands: application launchers with focus logic, walker integration)
- `font-*` (3 commands: current, list, set - state file-based font management)
- `menu-*` (3 commands: menu, keybindings, tmux-keybindings - interactive search menus with walker)
  - **Status:** hoopoo-menu is IN PROGRESS (partial migration)
  - **Completed menus:** Main, Learn, Trigger, Reminder, Capture, Screenshot, Screenrecord, Webcam, Share, Toggles, Hardware, Appearance, Windows, TopBar, WaybarPosition, Font, Setup (complete with Keybindings/Input), Monitors, MonitorScale, MonitorResolution, MonitorTransform, PowerProfile, SystemSleep, Defaults (Browser/Terminal/Editor), Security, Config, System
  - **TODO:** InstallMenu, RemoveMenu, UpdateMenu (placeholders)
- `sudo-reset` (1 command: reset faillock)
- `capture-*` (5 commands: screenshot with satty, screenrecording with webcam, text extraction OCR, color picker, transcode)
- `share-*` (3 commands: clipboard, file, folder - LocalSend integration with portal file picker)
- `transcode` (1 command: picture/video transcoding with portal file picker)
- `file-select` (1 command: native file/folder picker using XDG Desktop Portal)
- `default-*` (3 commands: browser, terminal, editor - default application management)
- `hibernation-*` (3 commands: available, setup, remove - hibernation configuration)
- `setup-*` (3 commands: dns, security-fingerprint, security-fido2 - system setup and security)

**Total:** 133 Go commands migrated

**Install Menu Status (COMPLETE):**
- ✅ Package - direct pipe (pacman -Slq | fzf)
- ✅ AUR - direct pipe (yay -Slqa | fzf)
- ✅ Web App - hoopoo-webapp-install (gum prompts, icon download, desktop file creation)
- ✅ TUI - hoopoo-tui-install (gum prompts, float/tile selection, desktop file creation)
- ✅ Development - hoopoo-install-dev-env (19 languages), hoopoo-install-docker-dbs (6 databases)
- ✅ Editor - 7 editors (VSCode, Cursor, Zed, Sublime, Helix, Vim, Emacs) with 3 custom installers
- ✅ Terminal - hoopoo-install-terminal (4 terminals: Alacritty, Foot, Ghostty, Kitty)
- ✅ Browser - hoopoo-install-browser (6 browsers: Chrome, Edge, Brave, Brave Origin, Firefox, Zen)
- ✅ AI - 4 items (Dictation with hoopoo-voxtype-install, LM Studio, Ollama with GPU detection, Crush)
- ❌ Service - **REMOVED** (Dropbox, Tailscale, NordVPN, ONCE, Bitwarden, Chromium Google Account - niche/manual install)
- ❌ Style - **REMOVED** (not migrating)
- ❌ Gaming - **REMOVED** (not for resource-limited productivity system)
- ❌ Windows - **REMOVED** (not for resource-limited productivity system)

**Chromium Google Account OAuth:**
- Enabled by default during installation (install/config/chromium-google-account.sh)
- Runs after config.sh (after chromium-flags.conf is copied)
- Adds OAuth credentials to enable browser sync
- Users can still choose "Stay signed out" - non-invasive default

**Setup Menu Status (COMPLETE - 10 items, optimized for walker):**
- ✅ Audio (hoopoo-launch-audio)
- ✅ Wifi (hoopoo-launch-wifi)
- ✅ Bluetooth (hoopoo-launch-bluetooth)
- ✅ Monitors (resolution, scale, transform - no longer has "Edit Config")
- ✅ Power Profile (uses powerprofilesctl)
- ✅ System Sleep (suspend toggle, hibernation setup/remove)
- ✅ Defaults (Browser/Terminal/Editor selection)
- ✅ DNS (hoopoo-setup-dns with floating terminal)
- ✅ Security (fingerprint, fido2 with floating terminal)
- ✅ Advanced (renamed from Config - edit config files + restart services)

**Advanced Menu (Config editors):**
- ✅ Niri (submenu with 6 conditional configs: autostart, input, keybindings, looknfeel, monitors, window-rules)
- ✅ Swayidle, Hyprlock, Swayosd, Walker, Waybar, Compose Shortcuts

**Menu Improvements:**
- Keybindings and Input moved from Setup top-level to Advanced > Niri
- Monitors "Edit Config" moved to Advanced > Niri > Monitors
- Setup menu now has exactly 10 items (no scroll in walker, max 11 supported)
- All Niri configs centralized in Advanced > Niri submenu

## Architecture Principles

**Domain-focused organization:**
- Organize by what (battery, hw, notification) not how (sysfs, dbus)
- Commands call binaries instead of internal functions when possible
- Internal packages provide reusable functionality
- Clean separation between infrastructure and domain logic

**Binary vs Package usage (CRITICAL):**
- **NEVER call hoopoo binaries from pkg/** - pkg/ is pure logic only
- **In cmd/, prefer binaries over pkg when available:**
  - Use `exec.Command("hoopoo", "notification", "send", ...)` instead of `notification.Send()`
  - Use `exec.Command("hoopoo", "restart", "waybar")` instead of direct systemd calls
  - Use `exec.Command("hoopoo", "file", "select", ...)` for interactive file picking instead of walker/fzf
  - Exception: When pkg provides the ONLY interface (e.g., `niri.GetWindows()`, `font.Current()`, `portal.SelectFiles()`)
- **Use packages directly for:**
  - System infrastructure (paths, toggle, process, hooks)
  - Complex operations with no binary equivalent (niri.GetWindows, niri.EventStream)
  - State file operations (toggle.Write, font.StateFile)
  - Reading configuration (font.Current, walker dimensions)
  - Portal file selection when calling from pkg context (rare, prefer binary in cmd/)
- **Rule:** pkg/ should only call system tools (fc-list, niri msg, notify-send), never hoopoo binaries
- **Exception:** Low-level operations that form the foundation for binaries use pkg directly

**Examples of correct usage:**
```go
// ✅ CORRECT in cmd/
exec.Command("hoopoo", "notification", "send", "Title").Run()
exec.Command("hoopoo", "restart", "waybar").Run()
exec.Command("hoopoo", "file", "select", "--multiple").Output() // Interactive file picking
fontName := font.Current() // No binary equivalent, pkg is source
dims := walker.Get() // Reading config, not executing action
paths, _ := portal.SelectFiles(...) // Direct pkg usage when binary call is awkward

// ✅ CORRECT in pkg/
exec.Command("fc-list", ":spacing=100").Output() // System tool
exec.Command("niri", "msg", "action", "quit").Run() // System tool
exec.Command("notify-send", "Title").Run() // System tool

// ❌ WRONG in pkg/
exec.Command("hoopoo", "restart", "waybar").Run() // Never call hoopoo from pkg
exec.Command("hoopoo", "notification", "send").Run() // Never call hoopoo from pkg
exec.Command("hoopoo", "file", "select").Run() // Never call hoopoo from pkg
```

## Code Style

**Go conventions:**
- Two spaces for indentation
- Short, clear function names without package stuttering
- One-line package comments only (no function docs in internal packages)
- Minimal comments in cmd files (just metadata)
- No "Get" prefixes (`Level()` not `GetLevel()`)

**Toggle API (generic package for all toggle operations):**
```go
// Generic toggles (works with any path relative to toggles/)
toggle.Enabled("waybar-off")                    → ~/.local/state/hoopoo/toggles/waybar-off
toggle.Enabled("niri/gaps-enabled.kdl")         → ~/.local/state/hoopoo/toggles/niri/gaps-enabled.kdl
toggle.Disabled("waybar-off")                   → inverse of Enabled
toggle.Clear("waybar-off")                      → removes toggle file
toggle.Write("waybar-off", "content")           → writes toggle file

// Niri wrappers (convenience functions for niri toggles)
niri.StateEnabled("gaps-enabled.kdl")           → toggle.Enabled("niri/gaps-enabled.kdl")
niri.StateDisabled("gaps-enabled.kdl")          → toggle.Disabled("niri/gaps-enabled.kdl")
niri.ClearState("gaps-enabled.kdl")             → toggle.Clear("niri/gaps-enabled.kdl")
niri.WriteState("gaps-enabled.kdl", "content")  → toggle.Write("niri/gaps-enabled.kdl", "content")
```

**Architecture principle:**
- `pkg/toggle/` is generic infrastructure (system-level)
- `pkg/niri/` wraps toggle for niri-specific convenience
- Commands use niri wrappers when working with niri toggles
- Commands use toggle directly for non-niri toggles

**Notification API:**

```go
// Command-line usage (flags: -g -u -i -t -s -p -r -A -w --print-id --restore-progress)
exec.Command("hoopoo", "notification", "send", "-g", "󰔛", "Headline", "Description", "-u", "critical").Run()

// Package usage:
notification.Send(notification.Options{
  Glyph:       "🔋",
  Headline:    "Battery Low",
  Description: "15% remaining",
  Urgency:     "critical",
  Icon:        "battery-caution",
  Timeout:     5000,
  SoundFile:   "/usr/share/sounds/freedesktop/stereo/suspend-error.oga",
  ReplaceID:   "",   // replace an existing notification by ID
  Actions:     nil,  // action buttons (e.g. "default=Open"); auto-waits
})

// SendWithID returns the (monotonic) notification ID for later replace/restore.
// Send wraps SendWithID and discards the ID; SendAndWaitForAction waits for a click.
id, _ := notification.SendWithID(opts)
```

All fields are optional.

**Glyph vs icon rules:**
- Normal notifications: `-g` and `-i` are independent and both display (glyph text + image icon).
- Progress notifications: if `-i` is given, the glyph is **waybar-only** (hidden from the notification text) so the icon isn't duplicated; if only `-g`, the glyph shows in both; if neither, waybar falls back to `󰦖`.

**Generic progress notifications (`pkg/notification/progress/`):**

When `notification send` receives `-p <percent>` it routes entirely to the progress package. Any long-running operation (download, transcode, copy, install) uses the same API:

```go
id, _ := progress.StartProgress(glyph, icon, title)                  // initial (no -r)
id, _ = progress.SendProgressUpdate(id, glyph, icon, title, percent) // each tick; capture returned id
progress.CompleteProgress(id, glyph, icon, title)                    // 100%; clears waybar state
```

Behavior:
- **Visible** notification: updated in place via `--replace-id` (same ID, no pop-back).
- **Dismissed** notification: update is NOT resurrected; instead one `.state` file is written to `/tmp/hoopoo-progress/` and waybar is signalled (`SIGRTMIN+11`). The operation then lives only in waybar.
- Waybar indicator (`default/waybar/indicators/progress.sh`, module `custom/progress-indicator`, `signal: 11`, `interval: 1`) shows the most recently started operation (highest `notif_id` wins, stable — never based on mtime) as `<glyph> N%` (single) or `<glyph> count` (multiple).
- **Restore**: waybar `on-click` runs `hoopoo notification send --restore-progress` → `progress.RestoreAll()` recreates each dismissed notification in ascending-ID order and writes `<old-id>.signal` = `{"notifID":"<new-id>"}`. The running process consumes that signal on its next tick and follows the new ID.
- At 100% the state/signal files are always cleared (visible or dismissed).
- Progress bar (`Format`) is 200 `▎` blocks (theme-color filled, `#888888` empty) plus the percent; `FormatNoPercent` omits the percent.

The consumer example is `cmd/hoopoo-chromium-ytdlp-host` (yt-dlp): it captures the returned ID each tick with glyph `󰇚` and uses `-i` for the image icon.

**Portal file selection (replaces walker/fzf for file picking):**

**ALWAYS use portal for interactive file selection** - provides native file manager dialog across all desktop environments.

```go
// Binary usage (from any command):
cmd := exec.Command("hoopoo", "file", "select",
  "--title", "Select files to transcode",
  "--extensions", "mp4 mov mkv jpg png",
  "--multiple",  // Allow multiple selection
)
output, err := cmd.Output()
// Returns newline-separated file paths

// For directories:
cmd := exec.Command("hoopoo", "file", "select",
  "--title", "Select folder to share",
  "--directory",
)

// Package usage (direct API):
import "hoopoo/pkg/portal"

paths, err := portal.SelectFiles(portal.FileSelectOptions{
  Title:      "Select media files",
  Extensions: []string{"mp4", "mov", "mkv", "jpg", "png"},
  Multiple:   true,     // Allow multiple files
  Directory:  false,    // false for files, true for folders
})
```

**When to use portal:**
- ✅ Any interactive file/folder selection in commands
- ✅ Transcode, share, file uploads, media selection
- ✅ Replaces walker file menus and fzf file pickers
- ❌ Don't use for config file paths (use paths.UserConfig)
- ❌ Don't use for programmatic file discovery (use filepath.Walk)

**Portal error handling:**
```go
if err != nil {
  if errors.Is(err, portal.ErrNoFilesSelected) || errors.Is(err, portal.ErrSelectionCancelled) {
    os.Exit(0) // User cancelled - exit silently
  }
  fmt.Fprintf(os.Stderr, "error: %v\n", err)
  os.Exit(1)
}
```

**Benefits:**
- Native file manager integration (GNOME Files, Dolphin, etc.)
- Works in all desktop environments (GNOME, KDE, wlroots)
- Sandboxed app support (Flatpak-safe)
- Better UX than terminal-based pickers
- File type filtering built-in

**Common patterns:**
- Use `paths.State()`, `paths.Hoopoo()`, `paths.Runtime()` for path resolution
- Use `portal.SelectFiles()` for interactive file/folder selection (replaces walker/fzf)
- Call external binaries with `exec.Command("hoopoo", "group", "command")` via dispatcher
- Use pkg/ packages for reusable logic, organize with sub-packages when needed
- Commands are modular and call each other, designed for eventual single-binary consolidation

## Success Criteria

A command port is complete when:
- ✅ Output matches bash version exactly (or fixes a known bug)
- ✅ All edge cases tested and handled
- ✅ Benchmarks show significant speedup (>2x minimum)
- ✅ Final code review completed with no issues found
- ✅ Goroutines used where beneficial for performance
- ✅ Command works through dispatcher in test environment

## Environment Management

Hoopoo uses a **multi-layer environment system** following Arch Linux standards, completely independent of uwsm.

### **Architecture (Development Mode):**

1. **`/etc/profile.d/hoopoo.sh`** (System-wide, login shells)
   - Adds `~/.local/share/hoopoo/bin` to PATH
   - Sets `HOOPOO_PATH` for shell sessions
   - Follows Arch convention (like perlbin.sh, flatpak.sh)
   - **Temporary:** Removed after single binary migration

2. **`~/.config/environment.d/90-hoopoo.conf`** (systemd user environment)
   - `HOOPOO_PATH=$HOME/.local/share/hoopoo` (dev mode)
   - `EDITOR=nvim`
   - `TERMINAL=xdg-terminal-exec`
   - Loaded by systemd-environment-d-generator at login
   - **Permanent:** HOOPOO_PATH needed even after single binary

3. **`default/bash/envs`** (Bash-specific environment)
   - `SUDO_EDITOR="$EDITOR"` (inherits from environment.d)
   - `BAT_THEME`, `MANPAGER` (shell-specific configs)
   - No PATH or HOOPOO_PATH duplication (handled by layers 1-2)

4. **`default/bash/init`** (Shell initialization)
   - `eval "$(mise activate bash)"` (dev tools version manager)
   - `starship`, `zoxide`, `fzf` integrations
   - User-specific tool activation

### **Why This Works:**

**Login shells (SSH, terminals):**
```
/etc/profile sources /etc/profile.d/hoopoo.sh
  → Sets PATH and HOOPOO_PATH
  → ~/.bashrc sources default/bash/envs
  → default/bash/init activates mise
```

**GUI apps, systemd services:**
```
systemd user session loads environment.d/90-hoopoo.conf
  → Sets HOOPOO_PATH, EDITOR, TERMINAL
  → Apps inherit from systemd environment
```

**Interactive shells:**
```
~/.bashrc sources default/bash/rc
  → default/bash/rc sources default/bash/envs
  → default/bash/envs inherits HOOPOO_PATH from environment
  → default/bash/init activates mise
```

### **After Single Binary Migration:**

**Changes needed:**
1. Delete `/etc/profile.d/hoopoo.sh` (binary in /usr/bin, PATH not needed)
2. Update `environment.d/90-hoopoo.conf`:
   ```bash
   HOOPOO_PATH=/usr/share/hoopoo  # Static system path
   EDITOR=nvim
   TERMINAL=xdg-terminal-exec
   ```
3. Keep `default/bash/envs` as-is (already clean)
4. Keep `default/bash/init` as-is (mise still needed)

### **Environment Variable Management (pkg/system/env):**

**Hybrid optimization for performance:**
- `env.Get(key)`: Check process env → check file → systemctl if different (8.6μs fast path)
- `env.Set(key, value)`: Update `~/.config/environment.d/90-hoopoo.conf` + systemctl
- `env.SetMultiple(vars)`: Batch updates
- 546x faster than always calling systemctl (8.6μs vs 4.7ms)

**Used by:**
- `pkg/editor/`: Manages EDITOR variable
- `pkg/terminal/`: Manages TERMINAL variable (but actual default is xdg-terminals.list)
- Future packages needing persistent environment vars

**Note:** TERMINAL variable is set to `xdg-terminal-exec` (static), actual terminal selection managed via `~/.local/share/applications/xdg-terminals.list`

### **uwsm Status:**

**Completely removed** - Hoopoo no longer depends on uwsm for environment management:
- ✅ PATH: Handled by /etc/profile.d/hoopoo.sh (login shells)
- ✅ HOOPOO_PATH: Handled by environment.d (systemd) + /etc/profile.d/ (shells)
- ✅ EDITOR/TERMINAL: Handled by environment.d + pkg/system/env
- ✅ mise: Handled by default/bash/init (user-specific)

**Old uwsm files:**
- `~/.config/uwsm/env` → Disabled (.env.disabled)
- `~/.config/uwsm/default` → Obsolete (only had commented screenshot paths)



### Waybar Taskbar CFFI Module (`lib/waybar/taskbar/`)

Custom waybar module for Niri compositor with advanced features.

**Features:**
- Window grouping by app_id with badge counts
- Active window ordering (active-first/active-last)
- Active window title display with auto-truncation
- Signal-driven updates (SIGRTMIN+12) via hoopoo-niri-event-stream
- Performance-optimized filter hierarchy (ignore-list → active-only → all-outputs)
- Lazy workspace queries (only when needed)
- Multi-monitor support (all-outputs filter)
- Vertical bar orientation support
- Click-to-focus, middle-click-to-close
- Tooltips with custom format

**Build & Install:**
```bash
cd lib/waybar/taskbar
make                    # Builds to ~/.local/share/hoopoo-build/lib/waybar/
make install-system     # Installs to /usr/lib/hoopoo/ (requires sudo)
```

**Configuration (waybar config.jsonc):**
```json
"cffi/taskbar": {
  "module_path": "/usr/lib/hoopoo/hoopoo-waybar-taskbar.so",
  "orientation": "horizontal",  // or "vertical" for vertical bars
  "max-icons": 15,
  "icon-size": 18,
  "group-windows": true,
  "show-window-count": true,
  "active-first": false,
  "active-last": true,
  "show-active-title": true,
  "tooltip": true,
  "tooltip-format": "{title}",
  "click-activate": true,
  "middle-click-close": true,
  "signal": 12,
  "ignore-list": ["ffplay", "polkit-gnome-authentication-agent-1"],
  "active-only": false,
  "all-outputs": false
}
```

**CSS Styling:**
```css
#taskbar button { }              /* All window buttons */
#taskbar button.active { }       /* Active window button */
#taskbar #active-title { }       /* Active window title label */
```

**Signal Integration:**
- hoopoo-niri-event-stream sends SIGRTMIN+12 on window/workspace changes
- Module filters updates by signal number (configurable via "signal" option)
- RT signal offsets: +12 for taskbar (valid range: 1-30, SIGRTMIN=34)

**Performance:**
- Filter hierarchy: ignore-list (O(1) set) → active-only (O(1) bool) → all-outputs (lazy query)
- Workspace query only called when windows pass cheap filters AND all-outputs=false
- Widget reuse: buttons/overlays/badges reused across updates (no recreation)
