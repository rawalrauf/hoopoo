# Hoopoo Project Context

> **Purpose:** Single source of truth for the Hoopoo codebase — architecture,
> conventions, development workflow, and live status. This file will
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
  - [3. Why Go](#3-why-go)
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
    - [7.8 Theme System](#78-theme-system)
    - [7.9 System Power & Session Management](#79-system-power--session-management)
    - [7.10 Supported Scope & Removed Features](#710-supported-scope--removed-features)
- **Part III — Development**
  - [8. Build System](#8-build-system)
  - [9. Go Command Workflow](#9-go-command-workflow)
  - [10. Goroutine Guidelines](#10-goroutine-guidelines)
  - [11. Code Style](#11-code-style)
  - [12. Success Criteria](#12-success-criteria)
- **Part IV — Status**
  - [13. Command Status](#13-command-status)
  - [14. Menu Status](#14-menu-status)
  - [15. TODO Summary](#15-todo-summary)
- **Part V — Plans & Reference**
  - [16. Single Binary Architecture](#16-single-binary-architecture)
  - [17. Critical Rules & Pitfalls](#17-critical-rules--pitfalls)
  - [18. API Quick Reference](#18-api-quick-reference)

---

# Part I — Overview

## 1. What is Hoopoo

Hoopoo is an Arch Linux-based distribution built on Niri, focused on
performance, clarity, and a curated English-first desktop experience. This
repository contains the core system commands and utilities.

- **Current phase:** the bash → Go migration and single-binary cutover are
  complete. The Go command core builds as one `hoopoo` binary; the Qt/QML
  utilities use one `hoopoo-qt` binary with the same metadata-driven dispatcher.
- **Command surface:** 243 Go commands under `cmd/*` and 6 Qt commands under
  `qt/commands/*`.
- **In progress / upcoming:** installer and ISO rewrite; continued cleanup of
  features not maintained for the current scope.
- **Scope:** English-first. Multilingual input (Fcitx5), XCompose, and CJK
  fonts were removed; Niri still provides native multi-keyboard layouts.
- **Source-only repo:** all artifacts build to an external directory
  (`~/.local/share/hoopoo-build/`), never into the source tree.

## 2. Repository Ecosystem

### Development repositories (`~/.local/share/hoopoo-repos/`)

**`hoopoo/`** — this repo
- Main development repository for core commands and utilities on the `go` branch.
- Go core: root `main.go`, `internal/dispatch/`, `internal/metadata/`,
  `cmd/<name>/main.go`, shared libraries in `pkg/`.
- Qt/QML: `qt/main.cpp`, `qt/dispatch/`, `qt/commands/<name>/`,
  `qt/shared/{common,components}/`.
- Builds go to `~/.local/share/hoopoo-build/`, never committed.

**`hoopoo-bash/`**
- Reference copy of the original bash scripts (on `dev`/`master`).
- Used for historical behavior comparison and debugging older behavior.
- **Never switch this repo to the `go` branch.**

**`hoopoo-pkgs/`**
- Package definitions for Hoopoo-specific packages.
- Build system for AUR and custom packages.

**`hoopoo-iso/`**
- ISO builder and installer.
- Live-environment configuration; installer/ISO work is currently being revamped.

### Installed version (`~/.local/share/hoopoo/`)

- Live user installation (currently based on the legacy `master` checkout, with
  current Go binaries installed during development).
- **Single-binary install workflow:** `make install` builds and installs
  `~/.local/share/hoopoo/bin/hoopoo` and `hoopoo-qt`, then creates compatibility
  symlinks (`hoopoo-*` → `hoopoo`, `hoopoo-qt-*` → `hoopoo-qt`) for legacy
  configs and removes stale standalone binaries. Command metadata is compiled
  into the binary; no source copy step is needed.
- **PATH:** `~/.local/share/hoopoo/bin` is in PATH via `/etc/profile.d/hoopoo.sh`
  in development mode; future production installs will use `/usr/bin` and
  `HOOPOO_PATH=/usr/share/hoopoo`.
- **HOOPOO_PATH:** points to `~/.local/share/hoopoo` for dev installs.

### Upstream reference (`~/.local/share/omarchy-repos/`)

Hoopoo was originally forked from an older version of Omarchy; upstream has
since grown significantly.

- `omarchy/` — current upstream (reference for better approaches).
- `old-omarchy/` — the version Hoopoo was based on.
- `omarchy-iso/`, `omarchy-pkgs/` — their build repositories.

## 3. Why Go

1. **Performance** — 10–100× faster than bash for system queries.
2. **Optimization** — parallel execution, efficient sysfs reads, minimal overhead.
3. **Full-scale distro** — robust, maintainable codebase for production use.
4. **Type safety** — catch errors at compile time.
5. **Single binary** — one `hoopoo` executable with no shell interpreter
   dependencies; subcommands run in-process through the generated registry
   (§16).

---

# Part II — Architecture

## 4. Design Principles

### 4.1 Domain-focused organization

- Organize by **what** (battery, hw, notification) not **how** (sysfs, dbus).
- Commands call other Hoopoo commands through the dispatcher instead of
  duplicating command logic; reusable logic lives in packages.
- Internal packages provide reusable functionality.
- Clean separation between infrastructure and domain logic.

### 4.2 Binary vs package usage (CRITICAL)

**Priority order in `cmd/` (top to bottom):**

1. **Prefer Hoopoo commands** (if they exist)
   - Use `exec.Command("hoopoo", "notification", "send", ...)`
   - Use `exec.Command("hoopoo", "restart", "waybar")`
   - Use `exec.Command("hoopoo", "file", "select", ...)`
   
2. **Fall back to packages** (if no command exists)
   - Use `font.Current()` (no `hoopoo font current` for internal use)
   - Use `niri.GetWindows()` (no command equivalent)
   - Use `paths.Runtime()`, `toggle.Enabled()` (infrastructure)
   
3. **Last resort: create new logic**
   - If reusable → create domain package (`pkg/battery/`, `pkg/hardware/`)
   - If general-purpose → add to system package (`pkg/system/process/`, `pkg/system/paths/`)
   - If one-off → keep in `cmd/` only

**Rule:** `pkg/` may ONLY call system tools (`fc-list`, `niri msg`, `notify-send`), 
NEVER Hoopoo commands. This prevents circular dependencies and keeps packages pure.

```go
// ✅ CORRECT in cmd/ - prefer command
exec.Command("hoopoo", "notification", "send", "Title").Run()
exec.Command("hoopoo", "restart", "waybar").Run()
exec.Command("hoopoo", "file", "select", "--multiple").Output()

// ✅ CORRECT in cmd/ - no command exists, use pkg
fontName := font.Current()           // no command for internal font query
dims := walker.Get()                 // reading config
paths, _ := portal.SelectFiles(...)  // no command for portal

// ✅ CORRECT in pkg/ - system tools only
exec.Command("fc-list", ":spacing=100").Output()
exec.Command("niri", "msg", "action", "quit").Run()
exec.Command("notify-send", "Title").Run()

// ❌ WRONG in pkg/ - never call hoopoo commands
exec.Command("hoopoo", "restart", "waybar").Run()
exec.Command("hoopoo", "notification", "send").Run()
exec.Command("hoopoo", "file", "select").Run()
```

## 5. Directory & Package Layout

### 5.1 Commands

- Entry points: `cmd/<name>/main.go` (~15–30 lines each), package
  `cmd_<name_with_underscores>`.
- Each command exposes `func Run(argv []string)` instead of `package main` /
  `func main()`; all commands compile into the single `hoopoo` binary.
- Directory names keep dashes (readability): `cmd/launch-or-focus/`.
- Commands call each other via `exec.Command("hoopoo", group, command, ...)`
  (the dispatcher spawns the single binary in-process for the subcommand).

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

**CRITICAL:** Never call `hoopoo-*` names directly in Go code or new configs.
Always use `exec.Command("hoopoo", ...)` with space-separated args. The single
`hoopoo` binary resolves routes through `internal/dispatch` and invokes the
selected `Run` function in-process; compatibility symlinks exist only as a
migration shim for legacy live configs.

**Exceptions:**
- **`hoopoo-qt`** — separate C++ binary with its own metadata-driven dispatcher;
  `hoopoo qt ...` delegates to it.
- **Compatibility symlinks** — `make install` still creates `hoopoo-*` →
  `hoopoo` and `hoopoo-qt-*` → `hoopoo-qt` for legacy configs until the future
  ISO cleanup (§15/§16).
- Systemd unit names (e.g., `hoopoo-reminder-*.timer`).
- Searching strings in OLD desktop files created by the previous shell binaries
  (e.g., `"hoopoo-launch-webapp"`); NEW desktop files use space-separated format.

- **Usage messages:** always show space-separated format:
  `Usage: hoopoo notification send <headline> [description]`.
- **Binary names:** the user-facing binaries are `hoopoo` (Go core) and
  `hoopoo-qt` (Qt/QML utilities).

### 6.2 Metadata system

Commands declare CLI metadata in `// hoopoo:` comments (Go `//` and Qt C++ `//`;
legacy bash `#` is also supported by the parser). Headers are scanned in the
first 80 lines.

```go
// hoopoo:summary=Short description ending with period.
// hoopoo:args=<required> [optional]
// hoopoo:examples=hoopoo cmd example1 | hoopoo cmd example2
// hoopoo:hidden=true
```

Supported keys: `summary`, `group`, `name`, `args`, `examples`, `alias`/`aliases`,
`hidden=true`, `requires-sudo=true`.

- **Go registry:** `tools/gengoregistry` scans `cmd/*/main.go` and writes
  `internal/dispatch/registry_gen.go`; `internal/metadata` parses headers and
  derives fallback routes from directory names. Registry keys currently keep a
  `hoopoo-` prefix for compatibility.
- **Qt registry:** `tools/genqtregistry` scans `qt/commands/*/main.cpp` and
  writes `qt/dispatch/registry_gen.cpp`.
- `make generate` updates both; the CLI test runs `gengoregistry -check` and
  `genqtregistry -check` and fails if generated files are stale.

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

Consumer example: `cmd/chromium-ytdlp-host` (yt-dlp) — captures the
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

Hoopoo uses Qt6/QML for graphical dialogs and overlays. All Qt apps are
single-level subcommands of the `hoopoo-qt` binary; `hoopoo qt ...` delegates to
it through `internal/dispatch/qt.go`.

**Architecture:** one binary with a metadata-driven dispatcher matching the Go
command system. Command metadata comes from `// hoopoo:` headers in
`qt/commands/<name>/main.cpp`; `tools/genqtregistry` generates
`qt/dispatch/registry_gen.cpp`. `qt/main.cpp` handles basename routing,
`qt/dispatch/` provides registry/help/JSON rendering, and feature code lives in
`qt/commands/`.

**Directory structure:**
```
qt/
├── main.cpp              # Dispatcher and argv[0] routing
├── hoopoo-qt.pro         # qmake build configuration
├── resources.qrc         # Embeds QML files into binary
├── dispatch/
│   ├── metadata.h        # Spec/Command structs and helpers
│   ├── registry.h/.cpp   # Route resolution, dispatch, collisions
│   ├── help.cpp          # Help/table rendering
│   ├── json.cpp          # JSON output
│   └── registry_gen.cpp  # Generated by tools/genqtregistry
├── commands/
│   ├── confirm/          # Confirm.qml + main.cpp
│   ├── hibernation/      # Hibernation.qml + main.cpp
│   ├── switchbg/         # main.cpp
│   ├── switchtheme/      # main.cpp
│   ├── switchunlock/     # main.cpp
│   └── webcam/           # Webcam.qml + main.cpp
└── shared/
    ├── common/           # Theme, themes, swatches (read theme qt.toml)
    └── components/       # Reusable overlay and switcher components
```

**Adding a new command:**
1. Create `qt/commands/<name>/main.cpp` (and `<Name>.qml` if needed).
2. Add `// hoopoo:summary=`, optional `args`/`examples`, and put the handler in
   `namespace cmd_<name>` with `int run(int argc, char *argv[])`.
3. Add QML files to `resources.qrc`; qmake automatically includes
   `qt/commands/*/main.cpp`.
4. Run `make generate` (regenerates both registries) and `make qt` (or
   `make install`).
5. Verify with `hoopoo-qt <name> --help` and `hoopoo-qt commands --check`.

**Theme integration:**
- Template `default/themed/qt.toml.tpl`; generated
  `~/.config/hoopoo/current/theme/qt.toml` (auto-populated by the theme script).
- `shared/common/theme.cpp` reads only colors (hardcoded dimensions for fast
  startup) and exposes them to QML via context properties; `themes.cpp` and
  `swatches.cpp` provide theme switching support.

**Installation:** `hoopoo-qt` → `~/.local/share/hoopoo/bin/` (user PATH);
`make install` also creates `hoopoo-qt-*` compatibility symlinks for legacy
configs.

**Dependencies:** `qt6-base`, `qt6-declarative`, `qt6-multimedia`,
`qt6-imageformats`, `qt6-wayland`, `layer-shell-qt` (added to
`install/hoopoo-base.packages`). Strictly Qt6/C++17 — no
`Qt5Compat.GraphicalEffects`.

**App ID convention:** dot notation (`hoopoo-qt.confirm`, `hoopoo-qt.hibernation`),
set via `app.setDesktopFileName(...)`, enabling Niri window rules:
`match app-id=r#"^hoopoo-qt\..*"#`.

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
- `hoopoo-qt confirm` — confirmation dialogs with optional progress/countdown
- `hoopoo-qt hibernation` — fullscreen Plymouth-style overlay during hibernation
- `hoopoo-qt switchtheme` — theme switcher overlay
- `hoopoo-qt switchbg` — background switcher overlay
- `hoopoo-qt switchunlock` — unlock screen switcher overlay
- `hoopoo-qt webcam` — webcam preview overlay

**Planned:** additional panels/settings GUI. Long-running operation progress
(downloads, transcodes, copy, install) remains in the notification + waybar
system (§7.2), **not** a Qt overlay.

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

Hoopoo uses a multi-layer environment system following Arch standards.

**Layers (development mode):**

1. **`/etc/profile.d/hoopoo.sh`** (system-wide, login shells)
   - Adds `~/.local/share/hoopoo/bin` to PATH; sets `HOOPOO_PATH`.
   - Follows Arch convention (like `perlbin.sh`, `flatpak.sh`).
   - Used by dev installs; production ISO installs should use `/usr/bin` and
     `HOOPOO_PATH=/usr/share/hoopoo`.
2. **`~/.config/environment.d/90-hoopoo.conf`** (systemd user environment)
   - `HOOPOO_PATH=$HOME/.local/share/hoopoo` (dev mode), `EDITOR=nvim`,
     `TERMINAL=foot.desktop`, `XCURSOR_THEME=breeze_cursors`,
     `XCURSOR_SIZE=20`.
   - Loaded by the systemd environment generator at login.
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

**Single-binary and session status:** `make install` places the single `hoopoo`
and `hoopoo-qt` binaries in `~/.local/share/hoopoo/bin/` with compatibility
symlinks. `uwsm` has been removed: `config/uwsm/` is deleted, SDDM selects the
native `Session=niri`, and `default/niri/autostart.kdl` starts apps directly.
Dynamic session variables (`WAYLAND_DISPLAY`, `DISPLAY`, `NIRI_SOCKET`,
`XDG_CURRENT_DESKTOP`) are imported into the user manager by `niri-session`.

**Variable management (`pkg/system/env`):** hybrid for performance —
`env.Get(key)` checks process env → file → systemctl only if different (8.6μs
fast path); `env.Set(key, value)` updates `90-hoopoo.conf` + systemctl;
`env.SetMultiple(vars)` batches. ≈546× faster than always calling systemctl
(8.6μs vs 4.7ms). Used by `pkg/editor/` (EDITOR) and `pkg/terminal/` (TERMINAL;
actual default is `xdg-terminals.list`).

### 7.8 Theme System

Theme commands are fully Go (`cmd/theme-*`, shared logic in `pkg/theme/`).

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

### 7.10 Supported Scope & Removed Features

- **English-first scope:** only English is the target for the current release.
  Niri provides native multi-keyboard layouts (layouts are still available);
  this is separate from input-method support.
- **Removed multilingual input:** Fcitx5 (`fcitx5`, `fcitx5-gtk`, `fcitx5-qt`),
  its systemd service, environment config, fcitx client configs, hidden
  `.desktop` entries, and first-run setup were removed. XCompose support was
  removed earlier. Do not reintroduce Fcitx/XCompose unless explicitly scoped
  and tested as a future feature.
- **Removed CJK fonts:** `noto-fonts-cjk` (~299 MB) was removed from base
  packages; `noto-fonts` and `noto-fonts-emoji` remain.
- **Removed uwsm:** native Niri session via SDDM `Session=niri`; direct
  autostart spawns; `config/uwsm/` deleted.
- **Removed obsolete commands/features** such as `restart-xcompose` and the
  `waybar-taskbar` helper; registry count is 243 Go commands + 6 Qt commands.

---

# Part III — Development

## 8. Build System

- **External build directory:** `~/.local/share/hoopoo-build/` (outside the repo).
- `make generate` — regenerate Go (`tools/gengoregistry` →
  `internal/dispatch/registry_gen.go`) and Qt (`tools/genqtregistry` →
  `qt/dispatch/registry_gen.cpp`) registries.
- `make go` — generate + build the single `hoopoo` binary
  (`go build -ldflags="-s -w" -o .../bin/hoopoo .`).
- `make qt` — generate + shadow-build `hoopoo-qt` with `qmake6` (no in-source
  artifacts).
- `make all` — `generate`, Go, and Qt.
- `make install` — build and install `hoopoo`, `hoopoo-qt`, and compatibility
  symlinks into `~/.local/share/hoopoo/bin/`; removes stale/old standalone
  binaries.
- `make test` — build and run `test/hoopoo-cli-test.sh` (fixtures + registry
  `-check` validation); `make fixtures` updates golden fixtures.
- `make clean` — remove the entire build directory.
- Build artifacts never touch the source tree (`.gitignore`).
- **Waybar taskbar module:** `lib/waybar/taskbar/` → `hoopoo-build/lib/waybar/`,
  installs to `/usr/lib/hoopoo/` (system-wide).
- **Stripping:** `-ldflags="-s -w"` for smaller binaries.
- Generated registries are committed; tests run `gengoregistry -check` and
  `genqtregistry -check` and fail if they are stale.

**Module/paths:** module path is `hoopoo` (was `hoopoo.net`); commands call each
other via `exec.Command("hoopoo", group, command, ...)` and the single binary
resolves the route in-process; `hoopoo qt ...` delegates to `hoopoo-qt`.

## 9. Go Command Workflow

The bash → Go migration is complete. To add or change a Go command:

1. Create `cmd/<route>/main.go` with `// hoopoo:` metadata in the first 80
   lines and `package cmd_<name_with_underscores>`. Expose `func Run(argv []string)`
   where `argv` contains arguments after the matched route.
2. Put reusable logic in `pkg/` (use sub-packages for organization); keep the
   `cmd/` entry point small. Commands call each other via the dispatcher.
3. Use goroutines only where beneficial (§10). Prefer direct system calls
   (sysfs > upower, PipeWire > pulseaudio); cache expensive lookups.
4. Run `make generate` (or `make go`, which runs `generate`) so
   `internal/dispatch/registry_gen.go` includes the command. Never edit the
   generated file by hand.
5. Verify with `make test`, `hoopoo commands --check`, and a direct smoke test:
   `hoopoo <group> <command>` plus `hoopoo <group> <command> --help`.
6. `make install` updates the installed binary and symlinks. Commit to `go`
   with a descriptive message.
7. For historical behavior, consult `hoopoo-bash/` and `omarchy-repos/omarchy/`;
   match legacy output unless intentionally fixing a known bug.

### 9.1 Testing & fixtures
1. `make test` builds `hoopoo` and compares CLI output/exit status against
   `test/fixtures/legacy/`.
2. `make fixtures` regenerates golden fixtures after intentional CLI changes.
3. Test edge cases: no hardware, multiple devices, missing sysfs files, invalid
   input.
4. For Qt commands, run `make generate && make qt`, then check
   `hoopoo-qt <name> --help` and `hoopoo-qt commands --check`.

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
- Command entry points expose `Run(argv []string)`; never add `package main`
  under `cmd/`.

**Qt/C++/QML style:**
- Qt6/C++17 only; no `Qt5Compat.GraphicalEffects`.
- One command per `qt/commands/<name>/main.cpp`; metadata `// hoopoo:` comments
  at the top; implement `namespace cmd_<name> { int run(int argc, char *argv[]) }`.
- Keep commands single-level (no command groups); reuse
  `qt/shared/common/` (theme, themes, swatches) and `qt/shared/components/`
  (overlay, switcher) instead of duplicating UI/style logic.
- QML files live next to their command or under `shared/components/` and must be
  added to `resources.qrc`; update the generated registry with `make generate`
  instead of editing `registry_gen.cpp` by hand.

> Full bash conventions (command naming, metadata, install scripts, migrations)
> also live in `AGENTS.md` and remain authoritative for those workflows.

## 12. Success Criteria

A command or change is complete when:
- ✅ It compiles and `make test` passes (fixtures + registry `-check`).
- ✅ `hoopoo commands --check` / `hoopoo-qt commands --check` pass.
- ✅ Metadata (`summary`, `args`, `examples`, aliases/groups) is valid and
  help output is useful.
- ✅ Edge cases are tested and handled; no stale dashed command/config
  references were introduced.
- ✅ Relevant scripts/configs and live smoke tests work through the dispatcher.
- ✅ Generated registries are updated and committed.

---

# Part IV — Status

> **This is the living section.** Update it every time work completes. Keep the
> counts and checkmarks current; move detail into Parts II/III when it becomes
> stable knowledge.

## 13. Command Status

**Bash → Go migration: COMPLETE. Single-binary cutover: COMPLETE.** All 243 Go
commands live in `cmd/<name>/main.go` with `Run(argv []string)` and compile into
one `hoopoo` binary. Six Qt commands live in `qt/commands/<name>/main.cpp` and
compile into `hoopoo-qt`. Zero bash command scripts remain.

Compatibility symlinks (`hoopoo-*` → `hoopoo`, `hoopoo-qt-*` → `hoopoo-qt`) are
still installed by `make install` for legacy configs; removing them is part of
the future ISO cleanup (§15/§16).

**Command groups (243 Go commands in `cmd/*`):**

| Group | Commands |
| --- | --- |
| `audio` | 3: input-mute, output-mute, output-switch |
| `battery` | 3: present, remaining, monitor (low-battery hook) |
| `brightness` | 2: display, keyboard |
| `capture` | 4: screenshot (satty), screenrecording (webcam), text-extraction (OCR), color |
| `chromium` | 1: ytdlp-host |
| `cmd` | 3: present, missing, terminal-cwd |
| `config` | 1: direct-boot |
| `debug` | debug info collector (uploads to logs.hoopoo.net) |
| `default` | 3: browser, terminal, editor |
| `dev` | 1: add-migration |
| `drive` | 3: info, password, select |
| `file` | 1: select (native XDG portal picker) |
| `first-run` | 1: first-run setup |
| `font` | 3: current, list, set |
| `hibernation` | 3: available, setup, remove |
| `hook` | 2: hook, hook-install (5 active hooks) |
| `hw` | 16 (asus ROG/expertbook/zenbook, dell-xps-oled, framework16, intel/ptl, hybrid-gpu, nvidia gsp/without-gsp, surface, touchpad, touchscreen, vulkan, external-monitors, match) |
| `install` | 8: browser, terminal, dev-env, docker-dbs, helix, vscode, zed, chromium-ytdlp |
| `kbd` | 4: backlight-detect, backlight-regenerate-config, track-inotify, track-polling |
| `launch` | 14 (about, audio, bluetooth, browser, docker-tui, editor, floating-terminal-with-presentation, or-focus, or-focus-tui, or-focus-webapp, tui, walker, webapp, wifi) |
| `menu` | 4: menu, input, keybindings, tmux-keybindings (see §14) |
| `migrate` | migration runner (flat timestamped migrations) |
| `niri` | 15 (monitors, resolution/scale/transform, window toggles, event-stream, floating/gaps/roundcorners/transparency) |
| `notification` | 2: send, dismiss (`send -p` drives progress system) |
| `npx` | 2: install, remove (interactive gum multi-select) |
| `pkg` | 11: present, missing, add, remove, aur-add, aur-install, aur-accessible, flatpak-install, flatpak-remove, install, drop |
| `plymouth` | 4: preview, reset, set, set-by-theme |
| `powerprofiles` | 1: set |
| `refresh` | 15: applications, chromium, config, fastfetch, hyprlock, limine, niri, pacman, plymouth, sddm, swayidle, swayosd, tmux, walker, waybar |
| `reinstall` | 1: all, git, pkgs, configs subcommands (consolidated) |
| `reminder` | reminders |
| `remove` | 4: browser, dev-env, security-fido2, security-fingerprint |
| `restart` | 16: app, bluetooth, btop, helix, mako, niri, opencode, pipewire, swayidle, swayosd, terminal, tmux, trackpad, walker, waybar, wifi |
| `setup` | 3: dns, security-fingerprint, security-fido2 |
| `share` | clipboard/file/folder sharing (LocalSend + portal) |
| `show` | 2: done, logo |
| `snapshot` | snapshot creation |
| `state` | state helpers |
| `sudo` | 4: reset, keepalive, docker, passwordless |
| `swayosd` | 3: brightness, client, kbd-brightness |
| `system` | 7: hibernate, sleep, lock, wake, logout, reboot, shutdown |
| `terminal` | 1: confirm (unified confirmation UX) |
| `theme` | 21 (bg-install, bg-next, bg-set, colors-from-alacritty, current, install, list, manage, refresh, remove, set, set-browser, set-foot, set-gnome, set-keyboard, set-keyboard-asus-rog, set-keyboard-f16, set-obsidian, set-templates, set-vscode, update) |
| `toggle` | 13: generic + clear/disabled/enabled, hybrid-gpu, idle, notification-silencing, suspend, touchpad, touchscreen, waybar, waybar-position, waybar-transparency |
| `transcode` | picture/video transcoding + portal picker |
| `tui` | 2: install, remove |
| `tz` | 1: select |
| `update` | 17: base update + analyze-logs, aur-pkgs, available, available-reset, branch, confirm, firmware, flatpak-pkgs, git, keyring, mirrors, orphan-pkgs, perform, restart, system-pkgs, time |
| `upload` | 1: log (install/this-boot/last-boot/installed/system-info) |
| `version` | 4: version, branch, channel, pkgs |
| `voxtype` | 3: install, remove, status |
| `webapp` | 2: install, remove |
| `wifi` | 1: powersave |

**Total:** 243 Go commands + 6 Qt commands. `hoopoo commands --check` and
`hoopoo-qt commands --check` pass. `logout` no longer depends on uwsm; XCompose
restart and `waybar-taskbar` helper were removed.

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
- ✅ Web App — `hoopoo webapp install` (gum prompts, icon download, desktop file).
- ✅ TUI — `hoopoo tui install` (gum prompts, float/tile selection, desktop file).
- ✅ Development — `hoopoo install dev-env` (19 languages), `hoopoo install docker-dbs` (6 DBs).
- ✅ Editor — 7 editors (VSCode, Cursor, Zed, Sublime, Helix, Vim, Emacs).
- ✅ Terminal — 4 terminals (Alacritty, Foot, Ghostty, Kitty).
- ✅ Browser — 6 browsers (Chrome, Edge, Brave, Brave Origin, Firefox, Zen).
- ✅ AI — 4 items (Dictation via `hoopoo voxtype install`, LM Studio, Ollama with GPU detect, Crush).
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
Defaults (Browser/Terminal/Editor), DNS (`hoopoo setup dns` in floating
terminal), Security (fingerprint, fido2 in floating terminal), Advanced
(edit configs + restart services).

**Advanced menu:** Niri (submenu: autostart, input, keybindings, looknfeel,
monitors, window-rules), plus Swayidle, Hyprlock, Swayosd, Walker, Waybar.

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

**Confirmation System:** All install/remove/reset operations use `hoopoo terminal confirm` for unified UX:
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
- ✅ `hoopoo install docker-dbs` - Install MySQL, PostgreSQL, Redis, MongoDB, MariaDB, MSSQL in containers
- ✅ `hoopoo launch docker-tui` - Lazydocker TUI with security-aware elevation
- ✅ `hoopoo sudo docker` - Helper to detect if Docker needs sudo (checks socket writability + group membership)
- Pattern: User not in docker group → pkexec elevation → polkit password prompt
- Security-first: docker group = root-equivalent, so gate access behind polkit by default

## 15. TODO Summary

1. **Installer / ISO rewrite** — upcoming work; update production install
   layout to put `hoopoo`/`hoopoo-qt` in `/usr/bin` and set
   `HOOPOO_PATH=/usr/share/hoopoo`.

2. **Drop compatibility symlinks (future ISO build)** — migrate any remaining
   live user configs to space format, then stop installing `hoopoo-*` and
   `hoopoo-qt-*` symlinks. After that, remove the `hoopoo-` prefix from registry
   keys in `tools/gengoregistry/main.go` (`key := name` instead of
   `"hoopoo-" + name`).

3. **Scope cleanup** — keep English-first scope; do not reintroduce Fcitx5,
   XCompose, or CJK font packages without explicit scoping and testing.

4. Keep §13/§14 counts and checkmarks current as work lands.

**Recently completed:**
- ✅ Bash → Go migration complete; single-binary cutover complete (243 Go + 6 Qt commands)
- ✅ Generated registries (`tools/gengoregistry`, `tools/genqtregistry`) with `-check` validation
- ✅ Renamed all command directories `cmd/hoopoo-*` → `cmd/*`
- ✅ Swept dashed command references in configs, hooks, and install scripts to space format
- ✅ Native Niri session: removed uwsm, direct autostart, SDDM `Session=niri`
- ✅ Removed Fcitx5 multilingual input and XCompose support
- ✅ Removed `noto-fonts-cjk`; kept `noto-fonts` and `noto-fonts-emoji`
- ✅ Qt/QML dispatcher consistency cleanup and `hoopoo-qt` command metadata
- ✅ All system power/session commands, brightness control, theme commands, hooks, migrations, Qt switchers, and menu
- ✅ Waybar taskbar module and `hoopoo-qt` remain separate binaries/components by design

---

# Part V — Plans & Reference

## 16. Single Binary Architecture

**Status: COMPLETE.** One `hoopoo` binary replaces the former standalone
`cmd/hoopoo-*` binaries and the bash dispatcher. A typical build is ~10–20 MB
instead of hundreds of separate binaries.

**How it works:**
- Root `main.go` is the user-facing entry point; it resolves `argv` through
  `internal/dispatch` and invokes the selected command's `Run(argv []string)`.
- Each command is a library package under `cmd/<route>/main.go` with metadata in
  `// hoopoo:` comments (first 80 lines). Directory names keep dashes; package
  names use underscores.
- `tools/gengoregistry` scans metadata and writes the committed
  `internal/dispatch/registry_gen.go` (imports, routes, aliases, metadata,
  `Run` funcs). `make generate` updates it; tests fail on stale output.
- `internal/dispatch` implements route resolution, aliases/fallback routes,
  help rendering, `commands [--json|--check|--all]`, prefix suggestions,
  `requires-sudo`/`hidden`, route-collision checks, and `--help`/`-h`/`--json`.
- `argv[0]` basename routing remains for compatibility symlinks and special
  cases such as the `chromium-ytdlp-host` native-messaging host.
- Commands calling each other via `exec.Command("hoopoo", ...)` spawn the same
  single binary; the dispatcher invokes the target command in-process.
- `hoopoo-qt` stays a separate C++/Qt binary with its own metadata-driven
  dispatch (`qt/dispatch/`, `tools/genqtregistry`); `hoopoo qt ...` delegates to
  it. The Waybar taskbar CFFI module remains a separate shared library.
- Compatibility symlinks (`hoopoo-*` → `hoopoo`, `hoopoo-qt-*` → `hoopoo-qt`)
  are installed by `make install` until the future ISO cleanup (§15). Registry
  keys currently retain the `hoopoo-` prefix for compatibility.
- Special cases preserved: `hoopoo update` re-execs itself under `script` for
  logging; native-messaging manifests rely on `argv[0]` routing.

**Remaining follow-up:** remove legacy symlinks and the `hoopoo-` key prefix
during the installer/ISO rewrite once all live configs use space format.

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
make install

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
- Call Hoopoo commands via the dispatcher from `cmd/`.
- Put reusable logic in `pkg/`; keep `cmd/` entry points tiny.
- Commands are modular and call each other through the single `hoopoo` binary.
