# Hoopoo Project Context

> **Purpose:** Single source of truth for the Hoopoo codebase — architecture,
> conventions, development workflow, and live migration status. This file will
> become the foundation of Hoopoo's OS documentation, so keep it accurate,
> well-structured, and up to date.
>
> **Maintenance rules:**
> - Keep the section structure stable — add content under existing headings
>   rather than inventing new top-level sections.
> - Put *things that change* (command counts, menu progress, TODOs) only in
>   **Part IV — Status**. Never bury status inside architecture sections.
> - Put *stable knowledge* (how subsystems work, conventions, APIs) in
>   **Parts I–III** and **Part V**.
> - One fact lives in exactly one place. Cross-reference instead of duplicating.

---

# 🎯 ABSOLUTE PRIORITY: CLEAN CODE

**This is the #1 rule that overrides everything else.**

## Code Must Be Self-Documenting

- **Write descriptive code, not comments**
- Variable names, function names, and structure should explain intent
- Comments are a code smell — refactor instead
- If you need a comment to explain what code does, the code is wrong

## Rules

1. **NO comments explaining what code does**
   ```go
   // ❌ WRONG
   // Check if file exists
   if _, err := os.Stat(path); err == nil {
   
   // ✅ RIGHT
   fileExists := os.Stat(path) == nil
   if fileExists {
   ```

2. **NO comments for obvious operations**
   ```go
   // ❌ WRONG
   // Start sudo keepalive in background
   sudoCmd := exec.Command("hoopoo", "sudo", "keepalive")
   if err := sudoCmd.Start(); err != nil {
       // Show warning if keepalive fails
       fmt.Fprintf(os.Stderr, "warning: %v\n", err)
   }
   
   // ✅ RIGHT
   sudoCmd := exec.Command("hoopoo", "sudo", "keepalive")
   if err := sudoCmd.Start(); err != nil {
       fmt.Fprintf(os.Stderr, "warning: failed to start sudo keepalive: %v\n", err)
   }
   ```

3. **ONLY comment when absolutely necessary:**
   - WHY something non-obvious is done (not WHAT)
   - Security/safety considerations
   - Workarounds for external bugs
   - Complex algorithms that can't be simplified

   ```go
   // ✅ ACCEPTABLE (explains WHY)
   // pkexec sanitizes environment, so preserve TERM for TUI rendering
   cmd := exec.Command("pkexec", "/usr/bin/env", "TERM="+term, "lazydocker")
   ```

4. **Keep functions small and focused**
   - One function = one responsibility
   - If it needs comments to explain sections, split it
   - Descriptive function names replace comments

5. **Use descriptive names**
   ```go
   // ❌ WRONG
   // Get package list
   cmd := exec.Command("yay", "-Qqe")
   
   // ✅ RIGHT
   listExplicitPackagesCmd := exec.Command("yay", "-Qqe")
   // OR keep short if context is obvious:
   cmd := exec.Command("yay", "-Qqe")  // No comment needed in a function called listExplicitPackages()
   ```

## Enforcement

- Code reviews must reject excessive comments
- If you write a comment, ask: "Can I make the code clearer instead?"
- Comments about WHAT = refactor needed
- Comments about WHY = acceptable when truly necessary

---

## Contents

- **Part I — Overview**
  - [1. What is Hoopoo](#1-what-is-hoopoo)
  - [2. Repository Ecosystem](#2-repository-ecosystem)
  - [3. Why Go (Migration Goal)](#3-why-go-migration-goal)
- **Part II — Architecture**
  - [4. Design Principles](#4-design-principles)
  - [5. Directory & Package Layout](#5-directory--package-layout)
  - [6. Command System](#6-command-system)
  - [7. Subsystems](#7-subsystems)
    - [7.1 Toggle System](#71-toggle-system)
    - [7.2 Notification & Progress](#72-notification--progress)
    - [7.3 Portal File Selection](#73-portal-file-selection)
    - [7.4 Qt GUI Infrastructure](#74-qt-gui-infrastructure)
    - [7.5 Waybar Taskbar CFFI Module](#75-waybar-taskbar-cffi-module)
    - [7.6 Floating Window System](#76-floating-window-system)
    - [7.7 Environment Management](#77-environment-management)
- **Part III — Development**
  - [8. Build System](#8-build-system)
  - [9. Go Migration Workflow](#9-go-migration-workflow)
  - [10. Goroutine Guidelines](#10-goroutine-guidelines)
  - [11. Code Style](#11-code-style)
  - [12. Success Criteria](#12-success-criteria)
- **Part IV — Status**
  - [13. Migration Status](#13-migration-status)
  - [14. Menu Status](#14-menu-status)
  - [15. TODO Summary](#15-todo-summary)
- **Part V — Plans & Reference**
  - [16. Single Binary Migration Plan](#16-single-binary-migration-plan)
  - [17. Critical Rules & Pitfalls](#17-critical-rules--pitfalls)
  - [18. API Quick Reference](#18-api-quick-reference)

---

# Part I — Overview

## 1. What is Hoopoo

Hoopoo is an Arch Linux-based distribution focused on performance and user
experience. This repository contains the core system commands and utilities.

- **Current work:** migrating the command set from bash to Go on the `go` branch.
- **Total commands:** 245 Go commands, migrated and tested individually.
- **Source-only repo:** all binaries build to an external directory
  (`~/.local/share/hoopoo-build/`), never into the source tree.

## 2. Repository Ecosystem

### Development repositories (`~/.local/share/hoopoo-repos/`)

**`hoopoo/`** — this repo
- Main development repository for core commands and utilities.
- On the `go` branch, doing the bash → Go migration.
- Source lives in `cmd/hoopoo-*/main.go` (Go) and shared libs in `pkg/`.
- Binaries are built to `~/.local/share/hoopoo-build/`, never committed.

**`hoopoo-bash/`**
- Reference copy of the original bash scripts (on `dev`/`master`).
- Used for benchmarking Go binaries against bash and for debugging ports.
- **Never switch this repo to the `go` branch.**

**`hoopoo-pkgs/`**
- Package definitions for Hoopoo-specific packages.
- Build system for AUR and custom packages.

**`hoopoo-iso/`**
- ISO builder and installer.
- Live-environment configuration.

### Installed version (`~/.local/share/hoopoo/`)

- Production installation (currently v1.0.0 on `master` branch), **running bash commands**.
- **This is a full git repo** tracking both `bin/` (bash scripts) and `cmd/` (source for metadata).
- **Testing workflow for Go commands:**
  1. Build in dev repo: `make all` (or `make go`)
  2. Copy binary: `cp ~/.local/share/hoopoo-build/bin/hoopoo-<cmd> ~/.local/share/hoopoo/bin/`
  3. Copy cmd source: `cp -r cmd/hoopoo-<cmd> ~/.local/share/hoopoo/cmd/`
  4. Test: `hoopoo <group> <command>` (dispatcher reads metadata from `$HOOPOO_PATH/cmd/*/main.go`)
- **Why copy cmd source?** The bash dispatcher in `~/.local/share/hoopoo/bin/hoopoo` reads
  metadata (summary, args, examples) from `$HOOPOO_PATH/cmd/hoopoo-*/main.go` to build help
  and validate commands.
- **PATH:** `~/.local/share/hoopoo/bin` is in PATH via `/etc/profile.d/hoopoo.sh`, so Go
  binaries are immediately available after copying.
- **HOOPOO_PATH:** points to `~/.local/share/hoopoo` (the installed bash repo).

### Upstream reference (`~/.local/share/omarchy-repos/`)

Hoopoo was originally forked from an older version of Omarchy; upstream has
since grown significantly.

- `omarchy/` — current upstream (reference for better approaches).
- `old-omarchy/` — the version Hoopoo was based on.
- `omarchy-iso/`, `omarchy-pkgs/` — their build repositories.

## 3. Why Go (Migration Goal)

1. **Performance** — 10–100× faster than bash for system queries.
2. **Optimization** — parallel execution, efficient sysfs reads, minimal overhead.
3. **Full-scale distro** — robust, maintainable codebase for production use.
4. **Type safety** — catch errors at compile time.
5. **Single binary** — no shell interpreter dependencies (see §16).

---

# Part II — Architecture

## 4. Design Principles

### 4.1 Domain-focused organization

- Organize by **what** (battery, hw, notification) not **how** (sysfs, dbus).
- Commands call other binaries instead of internal functions when possible.
- Internal packages provide reusable functionality.
- Clean separation between infrastructure and domain logic.

### 4.2 Binary vs package usage (CRITICAL)

**Priority order in `cmd/` (top to bottom):**

1. **Prefer Hoopoo binaries** (if they exist)
   - Use `exec.Command("hoopoo", "notification", "send", ...)`
   - Use `exec.Command("hoopoo", "restart", "waybar")`
   - Use `exec.Command("hoopoo", "file", "select", ...)`
   
2. **Fall back to packages** (if no binary exists)
   - Use `font.Current()` (no `hoopoo font current` for internal use)
   - Use `niri.GetWindows()` (no binary equivalent)
   - Use `paths.Runtime()`, `toggle.Enabled()` (infrastructure)
   
3. **Last resort: create new logic**
   - If reusable → create domain package (`pkg/battery/`, `pkg/hardware/`)
   - If general-purpose → add to system package (`pkg/system/process/`, `pkg/system/paths/`)
   - If one-off → keep in `cmd/` only

**Rule:** `pkg/` may ONLY call system tools (`fc-list`, `niri msg`, `notify-send`), 
NEVER Hoopoo binaries. This prevents circular dependencies and keeps packages pure.

```go
// ✅ CORRECT in cmd/ - prefer binary
exec.Command("hoopoo", "notification", "send", "Title").Run()
exec.Command("hoopoo", "restart", "waybar").Run()
exec.Command("hoopoo", "file", "select", "--multiple").Output()

// ✅ CORRECT in cmd/ - no binary exists, use pkg
fontName := font.Current()           // no binary for internal font query
dims := walker.Get()                 // reading config
paths, _ := portal.SelectFiles(...)  // no binary for portal

// ✅ CORRECT in pkg/ - system tools only
exec.Command("fc-list", ":spacing=100").Output()
exec.Command("niri", "msg", "action", "quit").Run()
exec.Command("notify-send", "Title").Run()

// ❌ WRONG in pkg/ - never call hoopoo binaries
exec.Command("hoopoo", "restart", "waybar").Run()
exec.Command("hoopoo", "notification", "send").Run()
exec.Command("hoopoo", "file", "select").Run()
```

## 5. Directory & Package Layout

### 5.1 Commands

- Entry points: `cmd/hoopoo-<command>/main.go` (~15–30 lines each).
- Package names use underscores (Go requirement): `launch_or_focus`,
  `notification_send`.
- Directory names keep dashes (readability): `cmd/launch-or-focus/`.
- Commands call each other via the dispatcher: `exec.Command("hoopoo", group, command, ...)`.

### 5.2 Shared packages (`pkg/`)

Professional package structure with sub-packages grouped by domain:

| Package | Responsibility |
| --- | --- |
| `pkg/notification/` | Desktop notifications (mako). `Send`, `SendWithID`, `SendAndWaitForAction`. |
| `pkg/notification/progress/` | Long-running progress: in-place updates, dismiss detection, waybar state + restore. |
| `pkg/battery/` | Battery operations. |
| `pkg/hardware/` | Hardware detection, with sub-packages: |
| &nbsp;&nbsp;`pkg/hardware/cpu/` | CPU detection. |
| &nbsp;&nbsp;`pkg/hardware/dmi/` | DMI/SMBIOS queries. |
| &nbsp;&nbsp;`pkg/hardware/gpu/` | GPU detection. |
| &nbsp;&nbsp;`pkg/hardware/input/` | Input device detection. |
| `pkg/ytdlp/` | yt-dlp download operations. |
| `pkg/media/` | Media processing: |
| &nbsp;&nbsp;`pkg/media/video/` | Video thumbnail generation/processing. |
| &nbsp;&nbsp;`pkg/media/transcode/` | Picture and video transcoding. |
| &nbsp;&nbsp;`pkg/media/recorder/` | Screen recording with webcam overlay. |
| `pkg/portal/` | XDG Desktop Portal integration via D-Bus (`fileselect.go` = native picker). |
| `pkg/niri/` | Niri operations (`GetWindows`, `GetInternalDisplay`, `FocusWindow`, `EventStream`, `DoScreenTransition`, …). |
| &nbsp;&nbsp;`pkg/niri/config/` | KDL config editor with comment preservation. |
| `pkg/toggle/` | Generic toggle state management (`Enabled`, `Disabled`, `Clear`, `Write`). |
| `pkg/font/` | Font detection & management (state-file based). |
| `pkg/walker/` | Font-aware walker dimensions and launcher utilities. |
| `pkg/browser/` | Browser detection & default management. |
| `pkg/terminal/` | Terminal detection & default management. |
| `pkg/editor/` | Editor detection & default management. |
| `pkg/theme/` | Theme management (install/remove/update/list/set, backgrounds, swatches). |
| `pkg/flatpak/` | Flatpak helpers. |
| `pkg/backlight/` | Keyboard backlight config cache (`pkg/backlight/config/`, `keyboard/`). |
| `pkg/brightness/` | Display brightness helpers. |
| `pkg/menu/` | Shared menu item / action types for `hoopoo-menu`. |
| `pkg/system/paths/` | Path utilities (`UserConfig`, `State`, `Hoopoo`, `Runtime`). |
| `pkg/system/pattern/` | Unified pattern matching (regex / wildcard / exact) for app-id and title filtering. |
| `pkg/system/process/` | Process management (`IsRunning`, `Kill`, `KillForce`, `KillByPattern`, `Start`, `SendSignal(signal, name)`, `SendSignalPattern(signal, pattern)`). RT signals: `SendSignal("RTMIN+7", "waybar")`. |
| `pkg/system/hooks/` | Hook execution. |
| `pkg/system/systemd/` | systemd service management (`Stop`, `Restart`, `IsEnabled`, `IsActive`, `DaemonReload`, `Enable`, `EnableNow`, `ResetFailed`). |
| `pkg/system/power/` | Power/session (`GetCurrentProfile`, `IsHibernationAvailable`). |
| `pkg/system/channels/` | Update channel and git branch management. |
| `pkg/system/env/` | Environment variable management (hybrid Get/Set with systemctl). |

## 6. Command System

### 6.1 Format rules (space-separated, no dashes)

**All commands MUST use fully space-separated format with NO dashes in
subcommands.**

```go
// ✅ Correct
exec.Command("hoopoo", "notification", "send", ...)
exec.Command("hoopoo", "launch", "or", "focus", ...)
exec.Command("hoopoo", "niri", "toggle", "disabled", ...)
exec.Command("hoopoo", "swayosd", "kbd", "brightness", ...)
exec.Command("hoopoo", "system", "reboot")
exec.Command("hoopoo", "hook", "post-sleep")

// ❌ Wrong - NEVER use dashed binary names
exec.Command("hoopoo-notification-send", ...)
exec.Command("hoopoo-launch-or-focus", ...)
exec.Command("hoopoo-system-reboot")
exec.Command("hoopoo-hook", "post-sleep")
```

**CRITICAL:** Never call `hoopoo-*` binaries directly in Go code. Always use
`exec.Command("hoopoo", ...)` with space-separated args. This is mandatory because:
1. After single-binary migration, dashed binaries won't exist
2. All code calling `hoopoo-*` will break
3. The dispatcher handles routing to the correct command

**Why:** the bash dispatcher converts spaces to dashes when locating binaries
(`hoopoo notification send` → `hoopoo-notification-send`). This prepares for the
single-binary migration, where subcommands are naturally space-separated.

**Exceptions:**
- **`hoopoo-qt`** - separate C++ binary with its own dispatcher (not migrated to Go)
- Systemd unit names (e.g., `hoopoo-reminder-*.timer`)
- Searching strings in OLD desktop files created by bash (e.g., `"hoopoo-launch-webapp"`)
  - Note: NEW desktop files use space-separated format (`hoopoo launch webapp`)

- **Usage messages:** always show space-separated format:
  `Usage: hoopoo notification send <headline> [description]`.
- **Binary names:** keep dashes in actual binaries until single-binary migration.

### 6.2 Metadata system

Commands declare CLI metadata in `// hoopoo:` comments (bash `#` and Go `//`
both supported). The dispatcher (`bin/hoopoo`) reads metadata from
`cmd/*/main.go` to build help and routing.

```go
// hoopoo:summary=Short description ending with period.
// hoopoo:args=<required> [optional]
// hoopoo:examples=hoopoo cmd example1 | hoopoo cmd example2
// hoopoo:hidden=true
```

Supported keys: `summary`, `group`, `name`, `args`, `examples`, `alias`/`aliases`,
`hidden=true`, `requires-sudo=true`.

## 7. Subsystems

### 7.1 Toggle System

Generic, path-based toggle state. Works with any path relative to the toggles
directory (`~/.local/state/hoopoo/toggles/`).

```go
// Generic toggles
toggle.Enabled("waybar-off")                    // ~/.local/state/hoopoo/toggles/waybar-off
toggle.Enabled("niri/gaps-enabled.kdl")         // ~/.local/state/hoopoo/toggles/niri/gaps-enabled.kdl
toggle.Disabled("waybar-off")                   // inverse of Enabled
toggle.Clear("waybar-off")                      // removes toggle file
toggle.Write("waybar-off", "content")           // writes toggle file

// Niri wrappers (convenience for niri toggles)
niri.StateEnabled("gaps-enabled.kdl")           // toggle.Enabled("niri/gaps-enabled.kdl")
niri.StateDisabled("gaps-enabled.kdl")          // toggle.Disabled("niri/gaps-enabled.kdl")
niri.ClearState("gaps-enabled.kdl")             // toggle.Clear("niri/gaps-enabled.kdl")
niri.WriteState("gaps-enabled.kdl", "content")  // toggle.Write("niri/gaps-enabled.kdl", "content")
```

**Architecture:** `pkg/toggle/` is generic infrastructure; `pkg/niri/` wraps it
for niri convenience. Commands use niri wrappers for niri toggles and `toggle`
directly for everything else. A toggle's presence = enabled; absence = disabled
(the default).

### 7.2 Notification & Progress

**Notification API** (flags: `-g -u -i -t -s -p -r -A -w --print-id --restore-progress`):

```go
// CLI
exec.Command("hoopoo", "notification", "send", "-g", "󰔛", "Headline", "Description", "-u", "critical").Run()

// Package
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
- Normal notifications: `-g` and `-i` are independent and both display.
- Progress notifications: if `-i` is given, the glyph is **waybar-only** (hidden
  from notification text) so the icon isn't duplicated; if only `-g`, the glyph
  shows in both; if neither, waybar falls back to `󰦖`.

**Generic progress notifications** (`pkg/notification/progress/`):

When `notification send` receives `-p <percent>` it routes entirely to the
progress package. Any long-running operation uses the same API:

```go
id, _ := progress.StartProgress(glyph, icon, title)                  // initial (no -r)
id, _ = progress.SendProgressUpdate(id, glyph, icon, title, percent) // each tick; capture returned id
progress.CompleteProgress(id, glyph, icon, title)                    // 100%; clears waybar state
```

Behavior:
- **Visible** notification: updated in place via `--replace-id` (same ID, no pop-back).
- **Dismissed** notification: update is NOT resurrected; instead one `.state` file
  is written to `$XDG_RUNTIME_DIR/hoopoo/progress/` and waybar is signalled (`SIGRTMIN+11`).
  The operation then lives only in waybar.
- Waybar indicator (`default/waybar/indicators/progress.sh`, module
  `custom/progress-indicator`, `signal: 11`, `interval: 1`) shows the most
  recently started operation (highest `notif_id` wins, stable — never based on
  mtime) as `<glyph> N%` (single) or `<glyph> count` (multiple).
- **Restore:** waybar `on-click` runs `hoopoo notification send
  --restore-progress` → `progress.RestoreAll()` recreates each dismissed
  notification in ascending-ID order and writes `<old-id>.signal` =
  `{"notifID":"<new-id>"}`. The running process consumes that signal on its next
  tick and follows the new ID.
- At 100% the state/signal files are always cleared (visible or dismissed).
- Progress bar (`Format`) is 200 `▎` blocks (theme-color filled, `#888888` empty)
  plus the percent; `FormatNoPercent` omits the percent.

Consumer example: `cmd/hoopoo-chromium-ytdlp-host` (yt-dlp) — captures the
returned ID each tick with glyph `󰇚` and uses `-i` for the image icon.

### 7.3 Portal File Selection

**ALWAYS use the portal for interactive file selection** — provides a native
file-manager dialog across all desktop environments. It replaces walker/fzf for
file picking.

```go
// Binary usage (from any command):
cmd := exec.Command("hoopoo", "file", "select",
  "--title", "Select files to transcode",
  "--extensions", "mp4 mov mkv jpg png",
  "--multiple",
)
output, err := cmd.Output() // newline-separated file paths

// Directories:
cmd = exec.Command("hoopoo", "file", "select", "--title", "Select folder", "--directory")

// Package usage:
paths, err := portal.SelectFiles(portal.FileSelectOptions{
  Title:      "Select media files",
  Extensions: []string{"mp4", "mov", "mkv", "jpg", "png"},
  Multiple:   true,
  Directory:  false,
})
```

**When to use:**
- ✅ Any interactive file/folder selection; transcode, share, uploads, media.
- ✅ Replaces walker file menus and fzf file pickers.
- ❌ Config file paths (use `paths.UserConfig`).
- ❌ Programmatic file discovery (use `filepath.Walk`).

**Error handling:**
```go
if err != nil {
  if errors.Is(err, portal.ErrNoFilesSelected) || errors.Is(err, portal.ErrSelectionCancelled) {
    os.Exit(0) // user cancelled — exit silently
  }
  fmt.Fprintf(os.Stderr, "error: %v\n", err)
  os.Exit(1)
}
```

**Benefits:** native file-manager integration (GNOME Files, Dolphin), works in
GNOME/KDE/wlroots, Flatpak-safe, better UX than terminal pickers, built-in type
filtering.

### 7.4 Qt GUI Infrastructure

Hoopoo uses Qt/QML for graphical dialogs and future GUI apps. All Qt apps are
subcommands of a single `hoopoo-qt` binary.

**Architecture:** single binary with a command dispatcher pattern (like Git,
Docker, systemd) — commands in a static table (no if/else chains), auto-generated
help from metadata, clean separation (`main.cpp` = dispatcher, `commands.cpp` =
registry, feature dirs).

**Directory structure:**
```
qt/
├── main.cpp              # Clean dispatcher (25 lines, never changes)
├── commands.h            # Command structure definition
├── commands.cpp          # Command registry table (add commands here)
├── hoopoo-qt.pro         # qmake build configuration
├── resources.qrc         # Embeds QML files into binary
├── shared/
│   ├── common/           # Theme, Colors, Fonts (theme.cpp reads qt.toml)
│   └── components/       # Reusable UI components (switcher/, …)
└── overlays/
    ├── hibernation/      # fullscreen hibernation overlay
    ├── switchtheme/      # theme switcher
    ├── switchbg/         # background switcher
    ├── switchunlock/     # unlock screen switcher
    └── webcam/           # webcam preview overlay
```

**Adding a new feature:**
1. Create `qt/dialogs/my-feature/` or `qt/panels/my-panel/`.
2. `commands.h` — `extern int runMyFeature(int, char**);`
3. `commands.cpp` — `{"my-feature", runMyFeature, "Description"},`
4. `hoopoo-qt.pro` — add to `SOURCES` and `HEADERS`.
5. `resources.qrc` — add the QML path.
6. Build with `make install-qt`.

**Theme integration:**
- Template `default/themed/qt.toml.tpl`; generated
  `~/.config/hoopoo/current/theme/qt.toml` (auto-populated by the theme script).
- `theme.cpp` reads only colors (hardcoded dimensions for fast startup) and
  exposes them to QML via context properties.

**Installation:** `hoopoo-qt` → `~/.local/share/hoopoo/bin/` (user PATH); the
waybar module → `/usr/lib/hoopoo/` (system-wide, requires sudo).

**Dependencies:** `qt6-base`, `qt6-declarative`, `qt6-multimedia`,
`qt6-imageformats`, `qt6-wayland`, `layer-shell-qt` (added to
`install/hoopoo-base.packages`). Strictly Qt6 — no `Qt5Compat.GraphicalEffects`.

**App ID convention:** dot notation (`hoopoo-qt.confirm`, `hoopoo-qt.input`,
`hoopoo-qt.panel-audio`), set via `app.setDesktopFileName(...)`, enabling Niri
window rules: `match app-id=r#"^hoopoo-qt\..*"#`.

**Usage / exit codes:**
```bash
exec.Command("hoopoo-qt", "confirm",
  "--title", "Keep Resolution?",
  "--message", "1920x1080 @ 60Hz",
  "--progress-time", "10",
  "--close-after", "10",
  "--icon", "󰹑",
).Run()
# Exit codes: 0 = OK/Apply, 1 = Cancel/Revert/Timeout/Window Close
```

**Confirm dialog features:** optional icon/glyph, wrapping title (2 lines),
scrollable message, optional progress bar (countdown or percentage), independent
auto-close timer, Enter=Apply / Escape=window-close=Cancel, Apply focused by
default, theme colors, Niri floats the window via window rules.

**Current commands:** 
- `hoopoo-qt confirm` - confirmation dialogs with optional progress/countdown
- `hoopoo-qt hibernation` - fullscreen Plymouth-style overlay during hibernation
- `hoopoo-qt switchtheme` - theme switcher overlay
- `hoopoo-qt switchbg` - background switcher overlay
- `hoopoo-qt switchunlock` - unlock screen switcher overlay
- `hoopoo-qt webcam` - webcam preview overlay

**Planned:** `hoopoo-qt input`, `hoopoo-qt notify`, audio/network/bluetooth
panels, settings GUI.

> **Note:** long-running operation progress (downloads, transcodes, copy,
> install) is handled by the notification + waybar system (§7.2), **not** a Qt
> overlay. An earlier Qt progress-overlay attempt was removed.

**Hibernation overlay details:**
- Reads background color from `/usr/share/sddm/themes/hoopoo/Main.qml` (syncs with SDDM/Plymouth)
- Reads logo from `/usr/share/sddm/themes/hoopoo/logo.png`
- Scale-aware: divides logo dimensions (800×150) by display scale for consistent visual size
- Timing: overlay shown 0.5s before hibernation, killed 1.5s after launch (during freeze)
- Brief flash on resume unavoidable (Linux frozen process restore behavior)
- No portal warnings: `qputenv` before `QGuiApplication` creation
- Robust JSON parsing: `QJsonDocument` for Niri output (`logical.scale`)
- LayerShellQt with `setExclusiveZone(-1)` appears above waybar

### 7.5 Waybar Taskbar CFFI Module

Custom waybar module for Niri (`lib/waybar/taskbar/`).

**Features:** window grouping by app_id with badge counts; active-first/last
ordering; active-window title with auto-truncation; signal-driven updates
(`SIGRTMIN+12`) from `hoopoo-niri-event-stream`; performance-optimized filter
hierarchy (ignore-list → active-only → all-outputs); lazy workspace queries;
multi-monitor support; vertical orientation; click-to-focus; middle-click-close;
custom tooltips.

**Build & install:**
```bash
cd lib/waybar/taskbar
make                 # builds to ~/.local/share/hoopoo-build/lib/waybar/
make install-system  # installs to /usr/lib/hoopoo/ (requires sudo)
```

**Config (`config.jsonc`):**
```json
"cffi/taskbar": {
  "module_path": "/usr/lib/hoopoo/hoopoo-waybar-taskbar.so",
  "orientation": "horizontal",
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

**CSS:**
```css
#taskbar button { }          /* all window buttons */
#taskbar button.active { }   /* active window button */
#taskbar #active-title { }   /* active-window title label */
```

**Signals:** `hoopoo-niri-event-stream` sends `SIGRTMIN+12` on window/workspace
changes; the module filters by its configured `signal` (RT offsets valid range
1–30, `SIGRTMIN`=34).

**Performance:** filter hierarchy (O(1) set → O(1) bool → lazy query); workspace
query only when windows pass cheap filters and `all-outputs=false`; widgets
(buttons/overlays/badges) reused across updates.

### 7.6 Floating Window System

Two cooperating pieces:

- **`hoopoo-niri-window-floating-toggle`** — toggles between scrolling and
  floating layouts, writing state to
  `~/.local/state/hoopoo/toggles/niri/floating-layout.kdl` (file present =
  floating, absent = scrolling). Uses `niri.DoScreenTransition(250)` for a
  smooth transition. When enabling floating it resizes any window larger than
  **70% of the screen dimensions** down to fit (aspect-ratio preserved, minimal
  reduction only — never a fixed amount).
- **`hoopoo-niri-event-stream`** — floating-window handler positions new
  floating windows.

**Positioning behavior:**
- **Single** floating window on the **focused** workspace → stays centered (no
  movement), but is still resized if needed.
- **2nd+** floating windows → randomized position within safe bounds.
- Uses the *current* set of floating windows on the focused workspace (queried
  live) — not a first-seen counter — so closing the first app and opening
  another keeps the new one centered.
- `safeMargin` = 5px; `topBarReserve` = 38px.

**Scale awareness:** screen dimensions are cached and invalidated on
`OutputsChanged` **and** `WindowLayoutsChanged` (the latter fires on scale
changes). Positions from niri are in **physical pixels**; convert with the
current scale when reasoning in logical units.

**Ignore rules** (via `pkg/system/pattern/`): `org.hoopoo.X` apps (not `.tile`
variants), PiP windows by title, system dialogs, mpv, calculator.

**Performance:** screen cache, workspace counts in memory, direct JSON parsing,
no subprocess calls per window (~2–4ms per window).

**Menu integration:** Appearance → Windows → Floating Layout (conditional icon).

### 7.7 Environment Management

Hoopoo uses a multi-layer environment system following Arch standards,
completely independent of uwsm.

**Layers (development mode):**

1. **`/etc/profile.d/hoopoo.sh`** (system-wide, login shells)
   - Adds `~/.local/share/hoopoo/bin` to PATH; sets `HOOPOO_PATH`.
   - Follows Arch convention (like `perlbin.sh`, `flatpak.sh`).
   - **Temporary:** removed after single-binary migration.
2. **`~/.config/environment.d/90-hoopoo.conf`** (systemd user environment)
   - `HOOPOO_PATH=$HOME/.local/share/hoopoo` (dev mode), `EDITOR=nvim`,
     `TERMINAL=xdg-terminal-exec`.
   - Loaded by the systemd environment generator at login.
   - **Permanent:** `HOOPOO_PATH` needed even after single-binary.
3. **`default/bash/envs`** (bash-specific)
   - `SUDO_EDITOR="$EDITOR"`, `BAT_THEME`, `MANPAGER`.
   - No PATH / HOOPOO_PATH duplication (handled by layers 1–2).
4. **`default/bash/init`** (shell init)
   - `eval "$(mise activate bash)"`, `starship`, `zoxide`, `fzf` integrations.

**Why it works:**

```
Login shells (SSH, terminals):
  /etc/profile → profile.d/hoopoo.sh (PATH, HOOPOO_PATH)
    → ~/.bashrc → default/bash/envs → default/bash/init (mise)

GUI apps, systemd services:
  systemd user session → environment.d/90-hoopoo.conf (HOOPOO_PATH, EDITOR, TERMINAL)

Interactive shells:
  ~/.bashrc → default/bash/rc → default/bash/envs → default/bash/init
```

**After single-binary migration (§16):**
1. Delete `/etc/profile.d/hoopoo.sh` (binary in `/usr/bin`).
2. Set `HOOPOO_PATH=/usr/share/hoopoo` in `environment.d/90-hoopoo.conf`.
3. Keep `default/bash/envs` and `default/bash/init` as-is.

**Variable management (`pkg/system/env`):** hybrid for performance —
`env.Get(key)` checks process env → file → systemctl only if different (8.6μs
fast path); `env.Set(key, value)` updates `90-hoopoo.conf` + systemctl;
`env.SetMultiple(vars)` batches. ≈546× faster than always calling systemctl
(8.6μs vs 4.7ms). Used by `pkg/editor/` (EDITOR) and `pkg/terminal/` (TERMINAL;
actual default is `xdg-terminals.list`).

**uwsm status:** completely removed. PATH and HOOPOO_PATH handled by
profile.d + environment.d; EDITOR/TERMINAL by environment.d + `pkg/system/env`;
mise by `default/bash/init`. Old `~/.config/uwsm/env` is disabled
(`.env.disabled`) and `~/.config/uwsm/default` is obsolete.

### 7.8 Theme System

Theme commands are fully Go (`cmd/hoopoo-theme-*`, shared logic in `pkg/theme/`).

**Sources:** built-in themes in `themes/<name>/colors.toml`; user themes in
`~/.config/hoopoo/themes/<name>/` (installed via git clone or local directory).
`colors.toml` defines `accent`, `background`, `foreground`, `color0-15`.

**Templates:** `default/themed/*.tpl` contain `{{ variable }}` placeholders,
rendered into `~/.config/hoopoo/current/theme/` by `hoopoo theme set-templates`
during theme set. `default/themed/qt.toml.tpl` → `qt.toml` (Qt colors, §7.4).

**Switching:** `hoopoo theme set <name>` updates `current/theme` + `theme.name`,
renders templates, runs the theme-set hook, and restarts affected components.
Background management (`bg-install`, `bg-set`, `bg-next`) handles wallpapers
(with AVIF support). `theme-colors-from-alacritty` derives theme colors from an
Alacritty palette.

**Note:** `aether` is still in `install/hoopoo-base.packages` but is not invoked
by the Go theme commands.

### 7.9 System Power & Session Management

Complete power/session control system integrated with Niri, swayidle, and hyprlock.

**Commands:**
- `hoopoo system hibernate` - hibernation with Qt overlay (§7.4)
- `hoopoo system sleep` - before-sleep hook (turns off keyboard backlight, locks screen)
- `hoopoo system lock` - lock screen with KeePassXC integration
- `hoopoo system wake` - after-resume hook (restores brightness)
- `hoopoo system logout` - close all windows, quit Niri (no uwsm dependency)
- `hoopoo system reboot` - reboot system
- `hoopoo system shutdown` - shutdown system

**Lock Modes:**
- **Normal mode** (manual lock / idle timeout): Launches hyprlock in subshell, auto-restores brightness after unlock
- **LOCK_ONLY mode** (before suspend): Launches hyprlock in background, no auto-restore (swayidle handles it)

**Environment variable isolation:**
```go
// Pass HOOPOO_LOCK_ONLY=true to subprocess only (doesn't pollute parent)
cmd := exec.Command("hoopoo", "system", "lock")
cmd.Env = append(os.Environ(), "HOOPOO_LOCK_ONLY=true")
cmd.Run()
```

**Hibernation flag system:**
- `hoopoo system hibernate` creates `/tmp/hoopoo-hibernating` flag before calling systemctl
- `hoopoo system sleep` (swayidle before-sleep hook) checks flag:
  - Flag exists → remove it, skip hyprlock (hibernation saves unlocked session state)
  - Flag absent → lock with HOOPOO_LOCK_ONLY=true (normal suspend)

**Brightness management:**
- `hoopoo brightness display` - device detection (amdgpu_bl* > intel_backlight > acpi_video*), monitor power control, smart steps (1% below 5%, 5% above), SwayOSD integration
- `hoopoo brightness keyboard` - keyboard backlight with state save/restore

**Swayidle integration:**
```bash
# Lock after 2.5 minutes
timeout 150 'hoopoo system lock'

# Display off after 5 minutes
timeout 300 'hoopoo brightness keyboard off && hoopoo brightness display off' 
resume 'hoopoo system wake'

# Before suspend/hibernate
before-sleep 'hoopoo system sleep'
after-resume 'sleep 1 && hoopoo system wake'
```

**SDDM theme sync:** Hibernation overlay reads background color and logo from SDDM (`/usr/share/sddm/themes/hoopoo/Main.qml`) for perfect visual consistency across Plymouth (boot), SDDM (login), and hibernation overlay.

---

# Part III — Development

## 8. Build System

- **External build directory:** `~/.local/share/hoopoo-build/` (outside the repo).
- `make go` — build Go binaries to `hoopoo-build/bin/`.
- `make qt` — build Qt binary (shadow build, no in-source artifacts).
- `make all` — build both Go and Qt.
- `make install` — install binaries to `~/.local/share/hoopoo/bin/` (user PATH).
- `make install-qt` — fast iteration: rebuild + install Qt only.
- `make clean` — remove the entire build directory.
- Build artifacts never touch the source tree (`.gitignore`).
- **Waybar taskbar module:** `lib/waybar/taskbar/` → `hoopoo-build/lib/waybar/`,
  installs to `/usr/lib/hoopoo/` (system-wide).
- **Stripping:** `-ldflags="-s -w"` for smaller binaries.

**Module/paths:** module path is `hoopoo` (was `hoopoo.net`); commands call each
other via the dispatcher `exec.Command("hoopoo", group, command, ...)`.

## 9. Go Migration Workflow

For each command being ported:

### 9.1 Analysis
1. Read the Hoopoo bash implementation in `hoopoo-bash/bin/hoopoo-<command>`.
2. Read the Omarchy bash implementation (`omarchy-repos/omarchy/bin/...`) if it
   exists.
3. Compare and identify: edge cases Omarchy handles, better algorithms, hardware
   compatibility (Apple Silicon, Chromebooks, Framework), multi-device scenarios
   (batteries, monitors, audio sinks).
4. **Choose the better approach** — prefer Omarchy's robustness when it handles
   more edge cases.

### 9.2 Implementation
1. Put reusable logic in `pkg/` (use sub-packages for organization).
2. Keep `cmd/hoopoo-<command>/main.go` minimal (~15–30 lines).
3. Short function names (`battery.IsPresent()`, not `BatteryIsPresent()`).
4. Commands call each other via the dispatcher.
5. Use goroutines only where beneficial (§10).
6. Optimize: cache expensive lookups, minimize allocations, prefer direct system
   calls (sysfs > upower, PipeWire > pulseaudio).

### 9.3 Verification
1. Build: `make all`.
2. Copy to test env: `cp ~/.local/share/hoopoo-build/bin/hoopoo-* ~/.local/share/hoopoo/bin/` and
   `cp -r cmd/hoopoo-* ~/.local/share/hoopoo/cmd/`.
3. Run bash and Go side-by-side with identical inputs; outputs must match
   exactly (unless fixing a known bug).
4. Test edge cases: no hardware, multiple devices, missing sysfs files, invalid
   input.
5. Only proceed to benchmarks when output is identical.

### 9.4 Benchmark
1. `hyperfine --warmup 3 --runs 50`.
2. Compare bash vs Go; document speedup and memory.
3. Confirm no regressions.

### 9.5 Final review
Re-read the Go code (`cmd/` + `pkg/`) looking for: missed concurrency, logic /
off-by-one bugs, missing error handling, unnecessary allocations, hardcoded
paths, unhandled edge cases, extractable duplication. Apply fixes; rebuild and
re-benchmark if significant.

### 9.6 Integration
1. Update the `Makefile` to build the new command.
2. Build and copy to the test environment.
3. Verify with `hoopoo commands --check`.
4. Test through the dispatcher: `hoopoo <group> <command>`.
5. Commit to `go` with a descriptive message.

## 10. Goroutine Guidelines

**Use goroutines for:** parallel independent sysfs reads; concurrent
multi-device queries; parallel D-Bus calls; watch/monitor event loops.

**Avoid goroutines for:** single file reads; sequential ops with dependencies;
one-shot commands; simple transformations.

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

## 11. Code Style

**Bash style:**
- Two-space indentation, no tabs.
- `[[ ]]` for string/file tests, `(( ))` for numeric tests.
- Don't quote variables inside `[[ ]]`; quote string literals when comparing.
- Prefer `(( count < 50 ))` over `[[ $count -lt 50 ]]`.
- Quote paths with spaces rather than escaping.
- Shebangs: `#!/bin/bash` (never `#!/usr/bin/env bash`).
- Scripts under `install/` and `migrations/` may omit shebangs (sourced).

**Go style:**
- Two spaces for indentation.
- Short, clear names without package stuttering; no `Get` prefixes
  (`Level()`, not `GetLevel()`).
- One-line package comments only; minimal comments in `cmd/` (just metadata).

> Full bash conventions (command naming, metadata, install scripts, migrations)
> also live in `AGENTS.md` and remain authoritative for those workflows.

## 12. Success Criteria

A command port is complete when:
- ✅ Output matches the bash version exactly (or fixes a known bug).
- ✅ All edge cases tested and handled.
- ✅ Benchmarks show significant speedup (>2×).
- ✅ Final code review completed with no issues found.
- ✅ Goroutines used where beneficial.
- ✅ Works through the dispatcher in the test environment.

---

# Part IV — Status

> **This is the living section.** Update it every time work completes. Keep the
> counts and checkmarks current; move detail into Parts II/III when it becomes
> stable knowledge.

## 13. Migration Status

**Bash → Go migration: COMPLETE.** All commands are Go. Zero bash scripts
remain (`file bin/hoopoo-*` confirms 0 shell scripts). The single `hoopoo`
dispatcher in `bin/hoopoo` remains (bash) until the single-binary step (§16).

**Completed command groups (245 Go commands in `cmd/hoopoo-*`):**

| Group | Commands |
| --- | --- |
| `audio-*` | input-mute, output-mute, output-switch |
| `battery-*` | present, remaining, monitor (low-battery hook) |
| `brightness-*` | display, keyboard |
| `capture-*` | screenshot (satty), screenrecord (webcam), text OCR, color picker |
| `cmd-*` | present, missing, terminal-cwd |
| `config-*` | direct-boot |
| `debug` | debug info collector (uploads to logs.hoopoo.net) |
| `default-*` | browser, terminal, editor |
| `dev-*` | add-migration |
| `drive-*` | info, password, select |
| `file-select` | native file/folder picker (XDG portal) |
| `first-run` | first-run setup |
| `font-*` | current, list, set |
| `hibernation-*` | available, setup, remove |
| `hook`, `hook-install` | hook system (5 active hooks) |
| `hw-*` | 16 (asus ROG/expertbook/zenbook, dell-xps-oled, framework16, intel/ntl, hybrid-gpu, nvidia gsp, surface, touchpad, touchscreen, vulkan, external-monitors, match) |
| `install-*` | browser, terminal, dev-env, docker-dbs, helix, vscode, zed, chromium-ytdlp |
| `kbd-*` | backlight-detect, backlight-regenerate-config, track-inotify, track-polling (config cache) |
| `launch-*` | 13 (about, audio, bluetooth, browser, docker-tui, editor, floating-terminal-with-presentation, or-focus, or-focus-tui, or-focus-webapp, tui, walker, webapp) |
| `menu-*` | menu, input, keybindings, tmux-keybindings (see §14) |
| `migrate` | migration runner (flat timestamped migrations) |
| `niri-*` | 15 (monitors, resolution/scale/transform, window toggles, event-stream, floating/gaps/roundcorners/transparency) |
| `notification-*` | send, dismiss (`send -p` drives progress system) |
| `npx-*` | install, remove (interactive gum multi-select) |
| `pkg-*` | present, missing, add, remove, aur-add, aur-install, aur-accessible, flatpak-install, flatpak-remove, install, drop |
| `plymouth-*` | preview, reset, set, set-by-theme |
| `powerprofiles-set` | power profile |
| `refresh-*` | 16 (applications, chromium, config, fastfetch, hyprlock, limine, niri, pacman, plymouth, sddm, swayidle, swayosd, tmux, walker, waybar) |
| `reinstall` | subcommands: all, git, pkgs, configs (consolidated from 4 bash scripts) |
| `reminder` | reminders |
| `remove-*` | browser, dev-env, security-fido2, security-fingerprint |
| `restart-*` | 17 (app, bluetooth, btop, helix, mako, niri, opencode, pipewire, swayidle, swayosd, terminal, tmux, trackpad, walker, waybar, wifi, xcompose) |
| `setup-*` | dns, security-fingerprint, security-fido2 |
| `share` | clipboard/file/folder sharing (LocalSend + portal) |
| `show-*` | done, logo |
| `snapshot` | snapshot creation |
| `state` | state helpers |
| `sudo-*` | reset, keepalive, docker, passwordless |
| `swayosd-*` | brightness, client, kbd-brightness |
| `system-*` | hibernate, sleep, lock, wake, logout, reboot, shutdown |
| `terminal-confirm` | unified confirmation UX |
| `theme-*` | 21 (bg-install, bg-next, bg-set, colors-from-alacritty, current, install, list, manage, refresh, remove, set, set-browser, set-foot, set-gnome, set-keyboard, set-keyboard-asus-rog, set-keyboard-f16, set-obsidian, set-templates, set-vscode, update) |
| `toggle`, `toggle-*` | 12 (generic + clear/disabled/enabled, hybrid-gpu, idle, notification-silencing, suspend, touchpad, touchscreen, waybar, waybar-position, waybar-transparency) |
| `transcode` | picture/video transcoding + portal picker |
| `tui-*` | install, remove |
| `tz-select` | timezone |
| `update-*` | 15 (analyze-logs, aur-pkgs, available, available-reset, branch, confirm, firmware, flatpak-pkgs, git, keyring, mirrors, orphan-pkgs, perform, restart, system-pkgs, time) |
| `upload-log` | log uploader (install/this-boot/last-boot/installed/system-info) |
| `version-*` | version, branch, channel, pkgs |
| `voxtype-*` | install, remove, status |
| `waybar-taskbar` | taskbar CFFI module helper |
| `webapp-*` | install, remove |
| `wifi-powersave` | wifi powersave toggle |

**Total:** 245 Go commands — 100% of bash scripts migrated.

## 14. Menu Status

`hoopoo-menu` is the largest single port and is **COMPLETE**.

### 14.1 Completed menus
Main, Learn, Trigger, Reminder, Capture, Screenshot, Screenrecord, Webcam, Share,
Toggles, Hardware, Appearance, Windows, TopBar, WaybarPosition, Font, Setup
(complete with Keybindings/Input), Monitors, MonitorScale, MonitorResolution,
MonitorTransform, PowerProfile, SystemSleep, Defaults (Browser/Terminal/Editor),
Security, Advanced, Install, Remove, Update, System (all complete).

### 14.2 Install menu — COMPLETE
- ✅ Package — direct pipe (`pacman -Slq | fzf`).
- ✅ AUR — direct pipe (`yay -Slqa | fzf`).
- ✅ Flatpak.
- ✅ Web App — `hoopoo-webapp-install` (gum prompts, icon download, desktop file).
- ✅ TUI — `hoopoo-tui-install` (gum prompts, float/tile selection, desktop file).
- ✅ Development — `hoopoo-install-dev-env` (19 languages), `hoopoo-install-docker-dbs` (6 DBs).
- ✅ Editor — 7 editors (VSCode, Cursor, Zed, Sublime, Helix, Vim, Emacs).
- ✅ Terminal — 4 terminals (Alacritty, Foot, Ghostty, Kitty).
- ✅ Browser — 6 browsers (Chrome, Edge, Brave, Brave Origin, Firefox, Zen).
- ✅ AI — 4 items (Dictation via `hoopoo-voxtype-install`, LM Studio, Ollama with GPU detect, Crush).
- ❌ Service — **REMOVED** (niche/manual installs).
- ❌ Style — **REMOVED** (not migrating).
- ❌ Gaming — **REMOVED** (not for a resource-limited productivity system).
- ❌ Windows — **REMOVED** (same reason).

**Chromium Google Account OAuth:** enabled by default at install
(`install/config/chromium-google-account.sh`, runs after `config.sh`); adds OAuth
credentials for sync. "Stay signed out" remains available (non-invasive).

### 14.3 Setup menu — COMPLETE (10 items, optimized for walker)
Audio, Wifi, Bluetooth, Monitors (resolution/scale/transform), Power Profile
(`powerprofilesctl`), System Sleep (suspend toggle, hibernation setup/remove),
Defaults (Browser/Terminal/Editor), DNS (`hoopoo-setup-dns` in floating
terminal), Security (fingerprint, fido2 in floating terminal), Advanced
(edit configs + restart services).

**Advanced menu:** Niri (submenu: autostart, input, keybindings, looknfeel,
monitors, window-rules), plus Swayidle, Hyprlock, Swayosd, Walker, Waybar,
Compose Shortcuts.

**Menu improvements made:**
- Keybindings & Input moved from Setup top-level → Advanced → Niri.
- Monitors "Edit Config" moved → Advanced → Niri → Monitors.
- Setup kept at exactly 10 items (no scroll in walker; max ~11 supported).
- All Niri configs centralized under Advanced → Niri.

### 14.4 Remove menu — COMPLETE
- ✅ Package — Go port with fzf, red pointers/markers, preview `yay -Qi`, `sudo pacman -Rns`.
- ✅ Flatpak — Go port, 12 metadata fields, conditional (only if flatpaks installed), rich descriptions.
- ✅ Web App — Go port, gum choose multi-select, removes desktop file + icon + browser-specific files.
- ✅ TUI — Go port, gum choose, searches space-separated format only.
- ✅ Development — Go port, 19 languages (JavaScript/PHP/More submenus), conditional display, parallel detection, dynamic confirmation.
- ✅ Browser — Go port, 6 browsers (Chrome, Edge, Brave, Brave Origin, Firefox, Zen), conditional, chromium protected, dynamic confirmation.
- ✅ Dictation (voxtype-remove) — Go port, conditional (only if Voxtype installed).
- ✅ Security — fingerprint/fido2 removal via dedicated commands.

**Confirmation System:** All install/remove/reset operations use `hoopoo-terminal-confirm` for unified UX:
- Menu: `hoopoo terminal confirm <Action> '<Subject>' && hoopoo <command>`
- CLI: Direct command execution (no confirmation, scriptable)
- 78+ menu items migrated to this pattern

### 14.5 Update menu — COMPLETE
- ✅ Hoopoo (floating terminal) - `hoopoo update`
- ✅ Config (submenu: 8 items) - niri, swayidle, hyprlock, plymouth, swayosd, tmux, walker, waybar
- ✅ Process (submenu) - process restarts
- ✅ Hardware (submenu) - hardware restarts
- ✅ Firmware - `hoopoo update firmware`
- ✅ Password (submenu) - password/sudo management
- ✅ Timezone - `hoopoo tz select`
- ✅ Time (floating terminal) - `hoopoo update time`

### 14.6 Floating Window System — COMPLETE
See [§7.6](#76-floating-window-system) for the design. Menu entry:
Appearance → Windows → Floating Layout (conditional icon showing current mode).

### 14.7 Docker Integration — COMPLETE
- ✅ `hoopoo-install-docker-dbs` - Install MySQL, PostgreSQL, Redis, MongoDB, MariaDB, MSSQL in containers
- ✅ `hoopoo-launch-docker-tui` - Lazydocker TUI with security-aware elevation
- ✅ `hoopoo-sudo-docker` - Helper to detect if Docker needs sudo (checks socket writability + group membership)
- Pattern: User not in docker group → pkexec elevation → polkit password prompt
- Security-first: docker group = root-equivalent, so gate access behind polkit by default

## 15. TODO Summary

1. **Single binary migration** — cut over to one `hoopoo` executable (§16).
   Commands are library packages, the dispatcher and generated registry live in
   Go (`internal/dispatch`, `tools/genregistry`), and repository command
   references use space format. Remaining: migrate live user configs still
   referencing dashed names, then drop the 245 compatibility symlinks
   (`bin/hoopoo-*` → `hoopoo`).

2. **Remove Key prefix (future ISO build)** — After live user configs are migrated
   to space format (`hoopoo system lock` instead of `hoopoo-system-lock`), remove
   the `hoopoo-` prefix from registry Keys in `tools/genregistry/main.go`:
   ```go
   // Current (compatibility):
   key := "hoopoo-" + name  // "hoopoo-system-lock"
   
   // Future (clean):
   key := name              // "system-lock"
   ```
   This will change symlink names from `hoopoo-system-lock` to `system-lock` and
   break any remaining dashed references. Do this as part of new ISO creation when
   all configs use space format.

3. Keep §13/§14 counts and checkmarks current as work lands.

**Recently completed:**
- ✅ Renamed all 245 cmd directories: `cmd/hoopoo-*` → `cmd/*` (cleaner source code)
- ✅ Bash → Go dispatcher migration with metadata registry and legacy fixture parity
- ✅ Swept dashed command references in configs, hooks, and install scripts to space format
- ✅ Single-binary cutover with compatibility symlinks and sandbox-verified install
- ✅ All system power/session commands (hibernate, sleep, lock, wake, logout, reboot, shutdown)
- ✅ Brightness control (display with smart steps, keyboard with state save/restore)
- ✅ Qt hibernation overlay with SDDM theme sync and robust layer detection
- ✅ Removed uwsm dependency from logout (pure Niri integration)
- ✅ Environment variable isolation for HOOPOO_LOCK_ONLY flag
- ✅ All 6 package helper commands (present, missing, add, aur-add, drop, aur-accessible)
- ✅ All theme commands (21) including background install/set/next
- ✅ Qt switchers: theme, background, unlock; styling + instance-kill fix
- ✅ Keyboard backlight config cache (inotify + polling trackers)
- ✅ Hook system (5 active hooks) and migration system ported to Go
- ✅ reinstall consolidated into one Go command (all|git|pkgs|configs)
- ✅ debug, upload-log, snapshot, npx, first-run, wifi-powersave ported to Go
- ✅ 100% of bash scripts migrated to Go (0 remaining)

---

# Part V — Plans & Reference

## 16. Single Binary Migration Plan

**Final-phase goal:** replace the 245 `cmd/hoopoo-*` binaries and the bash
dispatcher with a single `hoopoo` binary.

**Before (multi-binary):** 245 standalone binaries × 2–5MB ≈ 500–1000MB total.
**After (single binary):** one `hoopoo`, ~10–20MB.

**Starting state:**
- 245 `cmd/hoopoo-*/main.go` files, each `package main` with `func main()`;
  94 files use `os.Args` (259 uses). `os.Args[0]` is used for self-re-exec in
  `hoopoo-update` and `hoopoo-chromium-ytdlp-host`.
- The dispatcher is **not in the dev repo** (`bin/` is gitignored). It is the
  1070-line bash script at `~/.local/share/hoopoo/bin/hoopoo` (in the installed
  repo on `master`). It scans metadata from `cmd/*/main.go` (first 80 lines),
  builds route tables (group/name, fallback, aliases), renders help, handles
  `commands [--json|--check|--all]`, prefix suggestions, `--help`/`--json`,
  `requires-sudo`/`hidden`, route-collision checks, then `exec`s the binary.
- 86 distinct Go commands are invoked by dashed name in non-Go files
  (`default/`, `config/`, `install/`, `applications/`).
- Special cases: `hoopoo-chromium-ytdlp-host` is a native-messaging host whose
  manifest `path` cannot pass args; `hoopoo-update` re-execs itself under
  `script`; `hoopoo-qt` (C++) and `hoopoo-waybar-taskbar.so` stay separate.

**Revised steps:**

1. **Capture the legacy contract (Phase 0).** Keep the bash dispatcher as the
   parity reference; capture golden outputs (`--help`, `commands`,
   `commands --json`, `commands --check`, group helps, alias resolutions) using
   the dev `cmd/` metadata.
2. **Convert commands mechanically (Phase 1a).** Keep directory names
   (`cmd/hoopoo-*/`; dashes are valid in import paths). Rewrite:
   - `package main` → unique package name (`package cmd_theme_set`).
   - `func main()` → `func Run(args []string)` where `args` is the remaining
     args after the route (equivalent to `os.Args[1:]` of the old binary).
   - `os.Args[N]`/`os.Args[N:]` (N ≥ 1) → `args[N-1]`; `len(os.Args)` →
     `len(args)+1`; keep `os.Args[0]` (self-re-exec path).
   - Special-case helper functions that use `os.Args` (`dev-add-migration`
     `parseArgs`, `update` `reexecWithLogging`).
3. **Generate the registry + metadata (Phase 1b).** Go cannot auto-discover
   packages at runtime. Add `go:generate` tool `tools/genregistry` that scans
   the `// hoopoo:` headers (same source of truth as the bash dispatcher) and
   emits a committed registry file with imports, routes, aliases, metadata
   fields, and `Run` funcs. CI/test verifies the generated file is in sync.
4. **Port the dispatcher to Go (Phase 1c).** Root `main.go` (package `main`)
   plus `internal/dispatch` reproduce the bash contract exactly: longest-prefix
   route resolution (aliases + fallback routes), main/group/command/prefix help,
   `--help`/`-h`/`--json`, `commands [--json|--check|--all]`, prefix
   suggestions, requires-args check, `requires-sudo`/`hidden`, route-collision
   checks, and `argv[0]` basename routing (for `hoopoo-chromium-ytdlp-host`).
   Do not mutate `os.Args`; the dispatcher invokes `Run(remaining)` in-process.
   Commands calling each other via `exec.Command("hoopoo", ...)` keep working
   because the binary spawns itself.
5. **Sweep non-Go references (Phase 2).** Convert every real command reference
   from dashed to space form (`hoopoo-system-lock` → `hoopoo system lock`) in:
   `default/niri/**/*.kdl`, `config/niri/**`, `config/swayidle/swayidle.conf`,
   `config/waybar/config.jsonc`, `config/walker/config.toml`, waybar indicator
   scripts, `default/systemd/**/*.service`,
   `config/systemd/user/hoopoo-battery-monitor.service`, `install/**/*.sh`,
   `install/helpers/*`, `config/hoopoo/hooks/*.sample`,
   `config/hoopoo/extensions/menu.sh`, and `applications/` if needed.
   Leave non-command dashed names alone (package names, unit names, file/dir
   paths, `hoopoo-qt`, icons). `hoopoo-install-chromium-ytdlp` keeps a
   `hoopoo-chromium-ytdlp-host` wrapper/symlink or relies on `argv[0]` routing.
   Update `Makefile` (single `go build -o .../bin/hoopoo .`), `make install`,
   `test/hoopoo-cli-test.sh` CLI path, and any `bin/hoopoo-*` path references.
   Add a guard test that no known-command dashed references remain.
6. **Build, parity, cutover (Phase 3).** Build to
   `~/.local/share/hoopoo-build/bin/hoopoo`, diff against Phase 0 fixtures,
   smoke-run representative commands, install as `bin/hoopoo`, remove old
   `bin/hoopoo-*` binaries. Optional short-term shim: symlinks
   `bin/hoopoo-*` → `hoopoo` (argv[0] routing) so nothing breaks mid-transition.

**Notes:** renaming `cmd/hoopoo-*` dirs to drop the prefix is cosmetic and
deferred; the build uses the root package (`go build -o bin/hoopoo .`), not
`main.go` alone. Keep the bash dispatcher and old binaries until parity passes.

## 17. Critical Rules & Pitfalls

### 17.1 Sudo keepalive pattern

**SAFE PATTERN (for long operations):**
```go
sudoCmd := exec.Command("hoopoo", "sudo", "keepalive")
if err := sudoCmd.Start(); err != nil {  // Start() not Run()!
  fmt.Fprintf(os.Stderr, "warning: failed to start sudo keepalive: %v\n", err)
}
defer func() {
  if sudoCmd.Process != nil {
    sudoCmd.Process.Kill()  // cleanup on exit
  }
}()
```

**WRONG PATTERN (creates zombies):**
```go
// ❌ NEVER DO THIS
exec.Command("hoopoo", "sudo", "keepalive").Run()  // blocks forever!
```

**When to use:**
- ✅ Long operations (updates, AUR compilation)
- ❌ Fast operations (remove package, install package via pacman)

**Safety features:**
- Use `Start()` not `Run()` (non-blocking)
- Always `defer Kill()` for cleanup
- Keepalive has parent-death detection (auto-exits if parent dies)

### 17.2 Never block on pkill

```bash
# ✅ returns immediately
pkill -f "pattern" 2>/dev/null || true

# ✅ with verification
if pgrep -f "pattern" >/dev/null 2>&1; then
  pkill -f "pattern" 2>/dev/null
fi
sleep 1  # optional wait after kill

# ❌ can hang indefinitely
pkill -f "pattern" && sleep 1
```

Always use `|| true` or a conditional guard so a non-existent process can't
block execution.

### 17.3 Never suppress build output

```bash
# ✅ see everything
make qt
make install-qt

# ❌ hides errors/warnings
make qt 2>&1 | tail -10
make qt 2>&1
```

C++ compilation reports errors poorly-placed; **always review the full build log.
No `2>&1`, no piping, no filtering.**

### 17.4 Terminal prompts use gum, not Qt

Inside a (floating) terminal, use `gum confirm` with stdin/stdout/stderr wired
up — exactly like the dev-env installers:

```go
cmd := exec.Command("gum", "confirm", "message")
cmd.Stdin = os.Stdin
cmd.Stdout = os.Stdout
cmd.Stderr = os.Stderr
if err := cmd.Run(); err != nil { os.Exit(0) } // cancelled
```

Qt confirm is for GUI contexts, not terminal prompts.

## 18. API Quick Reference

- **Paths:** `paths.State()`, `paths.Hoopoo()`, `paths.Runtime()`,
  `paths.UserConfig()`.
- **Toggle:** `toggle.Enabled/Disabled/Clear/Write`; niri wrappers
  `niri.StateEnabled/Disabled`, `niri.ClearState`, `niri.WriteState` (§7.1).
- **Notification:** `notification.Send/SendWithID/SendAndWaitForAction`;
  progress `StartProgress/SendProgressUpdate/CompleteProgress` (§7.2).
- **Files:** `portal.SelectFiles(...)` or `hoopoo file select ...` (§7.3).
- **Niri:** `niri.GetWindows`, `GetFocusedOutputInfo`, `SetWindowSize`,
  `MoveFloatingWindow`, `DoScreenTransition`, `EventStream`.
- **Process:** `process.IsRunning`, `Kill`, `KillForce`, `KillByPattern`,
  `Start`, `SendSignal(signal, name)`, `SendSignalPattern(signal, pattern)`.
  RT signals supported (e.g., `SendSignal("RTMIN+7", "waybar")`).
- **Systemd:** `systemd.Stop`, `Restart`, `IsEnabled`, `IsActive`, `DaemonReload`,
  `Enable`, `EnableNow`, `ResetFailed`.
- **Patterns:** `pkg/system/pattern` — regex (`r^...$`), wildcard (`*`), exact;
  matches app-id and title.
- **Environment:** `env.Get/Set/SetMultiple` (§7.7).

**Common patterns:**
- Resolve paths with `paths.*` (never hardcode).
- Use the portal for interactive file/folder selection.
- Call Hoopoo binaries via the dispatcher from `cmd/`.
- Put reusable logic in `pkg/`; keep `cmd/` entry points tiny.
- Commands are modular and call each other, designed for eventual single-binary consolidation.
