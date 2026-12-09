package main

import (
  "fmt"
  "os"
  "os/exec"
  "path/filepath"
  "strconv"
  "strings"

  "hoopoo/pkg/flatpak"
  "hoopoo/pkg/hardware"
  "hoopoo/pkg/menu"
  "hoopoo/pkg/system/paths"
)

// Menu action helpers

// editConfigFile shows a notification and launches editor for a config file
func editConfigFile(configPath string) error {
  exec.Command("hoopoo", "notification", "send", "-u", "low", "-g", "󰈙", "Editing config file", configPath).Run()
  return exec.Command("hoopoo", "launch", "editor", configPath).Run()
}

// Menu definitions

// MainMenu returns the main Hoopoo menu items (10 items - matching bash)
func MainMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "󰀻", Label: "Apps", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "walker"}}},
    {Icon: "󰧑", Label: "Learn", Action: &menu.SubmenuAction{MenuFunc: LearnMenu}},
    {Icon: "󱓞", Label: "Trigger", Action: &menu.SubmenuAction{MenuFunc: TriggerMenu}},
    {Icon: "", Label: "Appearance", Action: &menu.SubmenuAction{MenuFunc: AppearanceMenu}},
    {Icon: "", Label: "Setup", Action: &menu.SubmenuAction{MenuFunc: SetupMenu}},
    {Icon: "󰉉", Label: "Install", Action: &menu.SubmenuAction{MenuFunc: InstallMenu}},
    {Icon: "󰭌", Label: "Remove", Action: &menu.SubmenuAction{MenuFunc: RemoveMenu}},
    {Icon: "", Label: "Update", Action: &menu.SubmenuAction{MenuFunc: UpdateMenu}},
    {Icon: "", Label: "About", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "about"}}},
    {Icon: "", Label: "System", Action: &menu.SubmenuAction{MenuFunc: SystemMenu}},
  }
}

// LearnMenu - documentation and resources
func LearnMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "", Label: "Keybindings", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"menu", "keybindings"}}},
    {Icon: "", Label: "Hoopoo", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "webapp", "https://github.com/rawalrauf/hoopoo"}}},
    {Icon: "", Label: "Niri", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "webapp", "https://niri-wm.github.io/niri/index.html"}}},
    {Icon: "󰣇", Label: "Arch", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "webapp", "https://wiki.archlinux.org/title/Main_page"}}},
    {Icon: "", Label: "Neovim", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "webapp", "https://www.lazyvim.org/keymaps"}}},
    {Icon: "󱆃", Label: "Bash", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "webapp", "https://devhints.io/bash"}}},
  }
}

// TriggerMenu - actions and utilities
func TriggerMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "󰔛", Label: "Reminder", Action: &menu.SubmenuAction{MenuFunc: ReminderMenu}},
    {Icon: "", Label: "Capture", Action: &menu.SubmenuAction{MenuFunc: CaptureMenu}},
    {Icon: "󰧸", Label: "Transcode", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"transcode"}}},
    {Icon: "", Label: "Share", Action: &menu.SubmenuAction{MenuFunc: ShareMenu}},
    {Icon: "", Label: "Toggle", Action: &menu.SubmenuAction{MenuFunc: TogglesMenu}},
    {Icon: "", Label: "Hardware", Action: &menu.SubmenuAction{MenuFunc: HardwareMenu}},
  }
}

// ReminderMenu - set reminders
func ReminderMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "󰔛", Label: "Set one", Action: &menu.FuncAction{Fn: setReminder}},
    {Icon: "󰔛", Label: "Show all", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"reminder", "show"}}},
    {Icon: "󰔛", Label: "Clear all", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"reminder", "clear"}}},
  }
}

// setReminder handles the multi-step reminder input process
func setReminder() error {
  // Step 1: Get minutes
  minutesCmd := exec.Command("hoopoo", "menu", "input", "Remind in minutes")
  minutesOutput, err := minutesCmd.Output()
  if err != nil {
    return nil // User cancelled
  }

  minutes := strings.TrimSpace(string(minutesOutput))
  if minutes == "" {
    return nil // User cancelled
  }

  // Validate minutes is a number
  if _, err := strconv.Atoi(minutes); err != nil {
    exec.Command("hoopoo", "notification", "send",
      "-g", "󰔛",
      "Invalid reminder",
      "Enter the number of minutes",
      "-u", "critical",
      "-t", "5000",
    ).Run()
    return setReminder() // Retry
  }

  // Step 2: Get message
  messageCmd := exec.Command("hoopoo", "menu", "input", "Reminder message")
  messageOutput, err := messageCmd.Output()
  if err != nil {
    return nil // User cancelled
  }

  message := strings.TrimSpace(string(messageOutput))

  // Step 3: Set reminder
  if message != "" {
    return exec.Command("hoopoo", "reminder", minutes, message).Run()
  } else {
    return exec.Command("hoopoo", "reminder", minutes).Run()
  }
}

// CaptureMenu - screenshots and recordings
func CaptureMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "", Label: "Screenshot", Action: &menu.SubmenuAction{MenuFunc: ScreenshotMenu}},
    {Icon: "", Label: "Screenrecord", Action: &menu.SubmenuAction{MenuFunc: ScreenrecordMenu}},
    {Icon: "󰴑", Label: "Text Extraction", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"capture", "text", "extraction"}}},
    {Icon: "󰃉", Label: "Color", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"capture", "color"}}},
  }
}

// ScreenshotMenu - screenshot options
func ScreenshotMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "󰩭", Label: "Select Region", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"capture", "screenshot"}}},
    {Icon: "", Label: "Full Screen", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"capture", "screenshot", "fullscreen"}}},
    {Icon: "", Label: "Active Window", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"capture", "screenshot", "window"}}},
  }
}

// ScreenrecordMenu - screenrecording options
func ScreenrecordMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "", Label: "With no audio", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"capture", "screenrecording"}}},
    {Icon: "", Label: "With desktop audio", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"capture", "screenrecording", "--with-desktop-audio"}}},
    {Icon: "", Label: "With desktop + microphone audio", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"capture", "screenrecording", "--with-desktop-audio", "--with-microphone-audio"}}},
    {Icon: "", Label: "With desktop + microphone + webcam", Action: &menu.SubmenuAction{MenuFunc: WebcamMenu}},
  }
}

// WebcamMenu - webcam device selection (or auto-start if only one webcam)
func WebcamMenu() []menu.MenuItem {
  devices, err := hardware.ListWebcams()

  // If no webcams or error, use default
  if err != nil || len(devices) == 0 {
    return []menu.MenuItem{
      {Icon: "󰖠", Label: "Default webcam", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"capture", "screenrecording", "--with-desktop-audio", "--with-microphone-audio", "--with-webcam"}}},
    }
  }

  // If exactly one webcam, auto-start recording with it (no menu)
  if len(devices) == 1 {
    exec.Command("hoopoo", "capture", "screenrecording",
      "--with-desktop-audio",
      "--with-microphone-audio",
      "--with-webcam",
      "--webcam-device="+devices[0].Path).Start()
    os.Exit(0)
  }

  // Multiple webcams - build menu for selection
  var items []menu.MenuItem
  for _, device := range devices {
    devicePath := device.Path
    deviceName := device.Name

    // Clean up device name for display
    if deviceName == "" {
      deviceName = devicePath
    }

    items = append(items, menu.MenuItem{
      Icon:   "󰖠",
      Label:  deviceName,
      Action: &menu.CommandAction{
        Command: "hoopoo",
        Args:    []string{"capture", "screenrecording", "--with-desktop-audio", "--with-microphone-audio", "--with-webcam", "--webcam-device=" + devicePath},
      },
    })
  }

  return items
}

// ShareMenu - file sharing
func ShareMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "", Label: "Clipboard", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"share", "clipboard"}}},
    {Icon: "", Label: "File", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"share", "file"}}},
    {Icon: "", Label: "Folder", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"share", "folder"}}},
  }
}

// TogglesMenu - system toggles (cleaned - visual toggles moved to Appearance)
func TogglesMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "󱫖", Label: menu.Checkmark("Idle Lock", menu.IsIdleLockEnabled()), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"toggle", "idle"}}},
    {Icon: "󰂛", Label: menu.Checkmark("Notifications", menu.IsNotificationSilencingEnabled()), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"toggle", "notification", "silencing"}}},
    {Icon: "", Label: menu.Checkmark("Direct Boot", menu.IsDirectBootEnabled()), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo config direct boot"}}},
    {Icon: "󰟵", Label: menu.Checkmark("Passwordless Sudo", menu.IsPasswordlessSudoEnabled()), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo sudo passwordless"}}},
  }
}

// HardwareMenu - hardware toggles (conditional based on detected hardware)
func HardwareMenu() []menu.MenuItem {
  items := []menu.MenuItem{
    {Icon: "󰛧", Label: "Laptop Display", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"niri", "monitor", "internal", "toggle"}}},
    {Icon: "󰍹", Label: "Mirror Display", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"niri", "monitor", "internal", "mirror", "toggle"}}},
  }

  // Hybrid GPU (Asus ROG, some gaming laptops)
  if exec.Command("hoopoo", "hw", "hybrid", "gpu").Run() == nil {
    items = append(items, menu.MenuItem{
      Icon: "",
      Label: "Hybrid GPU",
      Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo toggle hybrid gpu"}},
    })
  }

  // Touchpad
  if exec.Command("hoopoo", "hw", "touchpad").Run() == nil {
    items = append(items, menu.MenuItem{
      Icon: "󰟸",
      Label: "Touchpad",
      Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"toggle", "touchpad"}},
    })
  }

  // Touchscreen
  if exec.Command("hoopoo", "hw", "touchscreen").Run() == nil {
    items = append(items, menu.MenuItem{
      Icon: "󰆽",
      Label: "Touchscreen",
      Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"toggle", "touchscreen"}},
    })
  }

  return items
}

// AppearanceMenu - visual customization (organized by visual impact)
func AppearanceMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "󰸌", Label: "Theme", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "walker", "-m", "menus:hoopoothemes", "--width", "800", "--minheight", "400"}}},
    {Icon: "󰟵", Label: "Unlock Screen", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "walker", "-m", "menus:hoopoounlocks", "--width", "800", "--minheight", "400"}}},
    {Icon: "", Label: "Background", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "walker", "-m", "menus:hoopooBackgroundSelector", "--width", "800", "--minheight", "400"}}},
    {Icon: "", Label: "Font", Action: &menu.SubmenuAction{MenuFunc: FontMenu}},
    {Icon: "", Label: "Windows", Action: &menu.SubmenuAction{MenuFunc: WindowsMenu}},
    {Icon: "󰍜", Label: "Top Bar", Action: &menu.SubmenuAction{MenuFunc: TopBarMenu}},
  }
}

// WindowsMenu - window appearance settings
func WindowsMenu() []menu.MenuItem {
  items := []menu.MenuItem{}

  if menu.IsFloatingEnabled() {
    items = append(items, menu.MenuItem{Icon: "󱂬", Label: menu.Checkmark("Floating Layout", true), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"niri", "window", "floating", "toggle"}}})
  } else {
    items = append(items, menu.MenuItem{Icon: "", Label: menu.Checkmark("Scrolling Layout", true), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"niri", "window", "floating", "toggle"}}})
  }

  items = append(items,
    menu.MenuItem{Icon: "󰘇", Label: menu.Checkmark("Round Corners", menu.IsRoundCornersEnabled()), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"niri", "window", "roundcorners", "toggle"}}},
    menu.MenuItem{Icon: "", Label: menu.Checkmark("Gaps", menu.IsGapsEnabled()), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"niri", "window", "gaps", "toggle"}}},
    menu.MenuItem{Icon: "󰂵", Label: menu.Checkmark("Transparency", menu.IsTransparencyEnabled()), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"niri", "window", "transparency", "toggle"}}},
  )

  return items
}

// TopBarMenu - waybar appearance and position settings
func TopBarMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "󰍜", Label: menu.Checkmark("Visibility", menu.IsWaybarEnabled()), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"toggle", "waybar"}}},
    {Icon: "󰂵", Label: menu.Checkmark("Transparency", menu.IsWaybarTransparent()), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"toggle", "waybar", "transparency"}}},
    {Icon: "󰡏", Label: "Position", Action: &menu.SubmenuAction{MenuFunc: WaybarPositionMenu}},
  }
}

// WaybarPositionMenu - waybar position selection (top or bottom)
func WaybarPositionMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "󰘣", Label: menu.Checkmark("Top", menu.IsWaybarPositionTop()), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"toggle", "waybar", "position"}}},
    {Icon: "󰘡", Label: menu.Checkmark("Bottom", menu.IsWaybarPositionBottom()), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"toggle", "waybar", "position"}}},
  }
}

// FontMenu - font selection
func FontMenu() []menu.MenuItem {
  currentFont := menu.GetCurrentFont()

  // Get available fonts
  cmd := exec.Command("hoopoo", "font", "list")
  output, err := cmd.Output()
  if err != nil {
    return []menu.MenuItem{
      {Icon: "", Label: "Error loading fonts", Action: &menu.CommandAction{Command: "echo", Args: []string{"Failed to load fonts"}}},
    }
  }

  fonts := strings.Split(strings.TrimSpace(string(output)), "\n")
  var items []menu.MenuItem

  for _, font := range fonts {
    font = strings.TrimSpace(font)
    if font == "" {
      continue
    }

    label := menu.Checkmark(font, font == currentFont)
    items = append(items, menu.MenuItem{
      Icon:   "",
      Label:  label,
      Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"font", "set", font}},
    })
  }

  return items
}

// SetupMenu - system configuration
func SetupMenu() []menu.MenuItem {
  items := []menu.MenuItem{
    {Icon: "", Label: "Audio", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "audio"}}},
    {Icon: "", Label: "Wifi", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "wifi"}}},
    {Icon: "󰂯", Label: "Bluetooth", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "bluetooth"}}},
    {Icon: "󰍹", Label: "Monitors", Action: &menu.SubmenuAction{MenuFunc: MonitorsMenu}},
    {Icon: "󱐋", Label: "Power Profile", Action: &menu.SubmenuAction{MenuFunc: PowerProfileMenu}},
    {Icon: "", Label: "System Sleep", Action: &menu.SubmenuAction{MenuFunc: SystemSleepMenu}},
    {Icon: "", Label: "Defaults", Action: &menu.SubmenuAction{MenuFunc: DefaultsMenu}},
    {Icon: "󰱔", Label: "DNS", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo setup dns"}}},
    {Icon: "", Label: "Security", Action: &menu.SubmenuAction{MenuFunc: SecurityMenu}},
    {Icon: "", Label: "Advanced", Action: &menu.SubmenuAction{MenuFunc: AdvancedMenu}},
  }
  return items
}

// MonitorsMenu - display configuration (resolution, scale, transform)
func MonitorsMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "󰹑", Label: "Resolution", Action: &menu.SubmenuAction{MenuFunc: MonitorResolutionMenu}},
    {Icon: "󰍹", Label: "Scale", Action: &menu.SubmenuAction{MenuFunc: MonitorScaleMenu}},
    {Icon: "󰑨", Label: "Transform", Action: &menu.SubmenuAction{MenuFunc: MonitorTransformMenu}},
  }
}

// MonitorScaleMenu - smart routing: show monitor selection if multiple monitors, else show scale values directly
func MonitorScaleMenu() []menu.MenuItem {
  // Check if external monitors are connected
  if !menu.HasExternalMonitors() {
    // Single monitor: go directly to scale values
    return MonitorScaleValuesMenu("")
  }

  // Multiple monitors: show monitor selection first
  return MonitorSelectionMenu("scale")
}

// MonitorSelectionMenu - select which monitor to configure (for scale/resolution/transform)
func MonitorSelectionMenu(action string) []menu.MenuItem {
  outputs, err := menu.GetAllOutputNames()
  if err != nil || len(outputs) == 0 {
    // Fallback to direct action if can't get outputs
    switch action {
    case "scale":
      return MonitorScaleValuesMenu("")
    case "resolution":
      return MonitorResolutionValuesMenu("")
    case "transform":
      return MonitorTransformValuesMenu("")
    default:
      return []menu.MenuItem{}
    }
  }

  var items []menu.MenuItem
  for _, output := range outputs {
    // Create a closure to capture the output name
    outputName := output
    var submenuFunc func() []menu.MenuItem

    switch action {
    case "scale":
      submenuFunc = func() []menu.MenuItem {
        return MonitorScaleValuesMenu(outputName)
      }
    case "resolution":
      submenuFunc = func() []menu.MenuItem {
        return MonitorResolutionValuesMenu(outputName)
      }
    case "transform":
      submenuFunc = func() []menu.MenuItem {
        return MonitorTransformValuesMenu(outputName)
      }
    }

    items = append(items, menu.MenuItem{
      Icon:   "󰍹",
      Label:  outputName,
      Action: &menu.SubmenuAction{MenuFunc: submenuFunc},
    })
  }

  return items
}

// MonitorScaleValuesMenu - show scale values for a specific monitor (or default if empty)
func MonitorScaleValuesMenu(output string) []menu.MenuItem {
  current := menu.GetCurrentMonitorScale(output)

  // Build base command args - add --output flag if monitor specified
  var baseArgs []string
  if output != "" {
    baseArgs = []string{"niri", "monitor", "scaling", "cycle", "--output", output, "--set"}
  } else {
    baseArgs = []string{"niri", "monitor", "scaling", "cycle", "--set"}
  }

  return []menu.MenuItem{
    {Icon: "", Label: menu.Checkmark("1.0", current == "1"), Action: &menu.CommandAction{Command: "hoopoo", Args: append(baseArgs, "1")}},
    {Icon: "", Label: menu.Checkmark("1.25", current == "1.25"), Action: &menu.CommandAction{Command: "hoopoo", Args: append(baseArgs, "1.25")}},
    {Icon: "", Label: menu.Checkmark("1.5", current == "1.5"), Action: &menu.CommandAction{Command: "hoopoo", Args: append(baseArgs, "1.5")}},
    {Icon: "", Label: menu.Checkmark("2.0", current == "2"), Action: &menu.CommandAction{Command: "hoopoo", Args: append(baseArgs, "2")}},
  }
}

// MonitorResolutionMenu - smart routing: show monitor selection if multiple monitors, else show resolution values directly
func MonitorResolutionMenu() []menu.MenuItem {
  if !menu.HasExternalMonitors() {
    return MonitorResolutionValuesMenu("")
  }
  return MonitorSelectionMenu("resolution")
}

// MonitorResolutionValuesMenu - show available resolutions for a specific monitor
func MonitorResolutionValuesMenu(output string) []menu.MenuItem {
  // Get the target output
  targetOutput := output
  if targetOutput == "" {
    var err error
    targetOutput, err = menu.GetDefaultOutput()
    if err != nil {
      return []menu.MenuItem{
        {Icon: "", Label: "Error: No output found", Action: &menu.CommandAction{Command: "true"}},
      }
    }
  }

  // Get available modes and current resolution
  modes, err := menu.GetAvailableResolutions(targetOutput)
  if err != nil || len(modes) == 0 {
    return []menu.MenuItem{
      {Icon: "", Label: "No resolutions available", Action: &menu.CommandAction{Command: "true"}},
    }
  }

  current := menu.GetCurrentMonitorResolution(targetOutput)

  // Get the original (precise) current resolution for reverting
  currentOriginal, err := menu.GetOriginalResolution(targetOutput, current)
  if err != nil {
    currentOriginal = current // Fallback if lookup fails
  }

  var items []menu.MenuItem
  for _, displayMode := range modes {
    // Get the original mode string for this display mode
    originalMode, err := menu.GetOriginalResolution(targetOutput, displayMode)
    if err != nil {
      originalMode = displayMode // Fallback to display mode if lookup fails
    }

    items = append(items, menu.MenuItem{
      Icon:   "",
      Label:  menu.Checkmark(displayMode, displayMode == current),
      Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"niri", "monitor", "resolution", "apply-with-confirm", "--output", targetOutput, "--new", originalMode, "--current", currentOriginal}},
    })
  }

  return items
}

// MonitorTransformMenu - smart routing: show monitor selection if multiple monitors, else show transform values directly
func MonitorTransformMenu() []menu.MenuItem {
  if !menu.HasExternalMonitors() {
    return MonitorTransformValuesMenu("")
  }
  return MonitorSelectionMenu("transform")
}

// MonitorTransformValuesMenu - show transform options for a specific monitor
func MonitorTransformValuesMenu(output string) []menu.MenuItem {
  // Get the target output
  targetOutput := output
  if targetOutput == "" {
    var err error
    targetOutput, err = menu.GetDefaultOutput()
    if err != nil {
      return []menu.MenuItem{
        {Icon: "", Label: "Error: No output found", Action: &menu.CommandAction{Command: "true"}},
      }
    }
  }

  current := menu.GetCurrentMonitorTransform(targetOutput)

  return []menu.MenuItem{
    {Icon: "", Label: menu.Checkmark("Normal", current == "normal"), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"niri", "monitor", "transform", "set", "--output", targetOutput, "normal"}}},
    {Icon: "", Label: menu.Checkmark("90°", current == "90"), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"niri", "monitor", "transform", "set", "--output", targetOutput, "90"}}},
    {Icon: "", Label: menu.Checkmark("180°", current == "180"), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"niri", "monitor", "transform", "set", "--output", targetOutput, "180"}}},
    {Icon: "", Label: menu.Checkmark("270°", current == "270"), Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"niri", "monitor", "transform", "set", "--output", targetOutput, "270"}}},
  }
}

// PowerProfileMenu - power profile selection
func PowerProfileMenu() []menu.MenuItem {
  currentProfile := menu.GetCurrentPowerProfile()

  return []menu.MenuItem{
    {Icon: "󰓅", Label: menu.Checkmark("Performance", currentProfile == "performance"), Action: &menu.CommandAction{Command: "powerprofilesctl", Args: []string{"set", "performance"}}},
    {Icon: "󰾅", Label: menu.Checkmark("Balanced", currentProfile == "balanced"), Action: &menu.CommandAction{Command: "powerprofilesctl", Args: []string{"set", "balanced"}}},
    {Icon: "󰾆", Label: menu.Checkmark("Power Saver", currentProfile == "power-saver"), Action: &menu.CommandAction{Command: "powerprofilesctl", Args: []string{"set", "power-saver"}}},
  }
}

// SystemSleepMenu - suspend and hibernation configuration
func SystemSleepMenu() []menu.MenuItem {
  items := []menu.MenuItem{}

  // Suspend toggle
  if menu.IsSuspendDisabled() {
    items = append(items, menu.MenuItem{
      Icon:   "󰒲",
      Label:  "Enable Suspend",
      Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"toggle", "suspend"}},
    })
  } else {
    items = append(items, menu.MenuItem{
      Icon:   "󰒲",
      Label:  "Disable Suspend",
      Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"toggle", "suspend"}},
    })
  }

  // Hibernation setup/remove
  if menu.IsHibernationAvailable() {
    items = append(items, menu.MenuItem{
      Icon:   "󰤁",
      Label:  "Disable Hibernate",
      Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo hibernation remove"}},
    })
  } else {
    items = append(items, menu.MenuItem{
      Icon:   "󰤁",
      Label:  "Enable Hibernate",
      Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo hibernation setup"}},
    })
  }

  return items
}

// DefaultsMenu - default applications
func DefaultsMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "", Label: "Browser", Action: &menu.SubmenuAction{MenuFunc: DefaultBrowserMenu}},
    {Icon: "", Label: "Terminal", Action: &menu.SubmenuAction{MenuFunc: DefaultTerminalMenu}},
    {Icon: "", Label: "Editor", Action: &menu.SubmenuAction{MenuFunc: DefaultEditorMenu}},
  }
}

// DefaultBrowserMenu - browser selection
func DefaultBrowserMenu() []menu.MenuItem {
  current := menu.GetCurrentBrowser()

  browsers := []struct {
    Name      string
    DesktopID string
    Icon      string
  }{
    {"Chromium", "chromium.desktop", ""},
    {"Chrome", "google-chrome.desktop", "󰊯"},
    {"Brave", "brave-browser.desktop", "󰖟"},
    {"Brave Origin", "brave-origin-beta.desktop", "󰖟"},
    {"Edge", "microsoft-edge.desktop", "󰇩"},
    {"Firefox", "firefox.desktop", "󰈹"},
    {"Zen", "zen.desktop", "󰖟"},
    {"Vivaldi", "vivaldi-stable.desktop", "󰖟"},
  }

  var items []menu.MenuItem
  for _, browser := range browsers {
    // Check if browser desktop file exists
    if !desktopFileExists(browser.DesktopID) {
      continue
    }

    // Extract browser key from desktop ID
    browserKey := strings.TrimSuffix(browser.DesktopID, ".desktop")
    browserKey = strings.ReplaceAll(browserKey, "google-chrome", "chrome")
    browserKey = strings.ReplaceAll(browserKey, "brave-browser", "brave")
    browserKey = strings.ReplaceAll(browserKey, "brave-origin-beta", "brave-origin")
    browserKey = strings.ReplaceAll(browserKey, "microsoft-edge", "edge")
    browserKey = strings.ReplaceAll(browserKey, "vivaldi-stable", "vivaldi")

    items = append(items, menu.MenuItem{
      Icon:   browser.Icon,
      Label:  menu.Checkmark(browser.Name, current == browserKey),
      Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"default", "browser", browserKey}},
    })
  }

  return items
}

// DefaultTerminalMenu - terminal selection
func DefaultTerminalMenu() []menu.MenuItem {
  current := menu.GetCurrentTerminal()

  terminals := []struct {
    Name    string
    Command string
    Icon    string
  }{
    {"Alacritty", "alacritty", ""},
    {"Foot", "foot", ""},
    {"Ghostty", "ghostty", ""},
    {"Kitty", "kitty", ""},
  }

  var items []menu.MenuItem
  for _, term := range terminals {
    // Check if terminal command exists
    if _, err := exec.LookPath(term.Command); err != nil {
      continue
    }

    items = append(items, menu.MenuItem{
      Icon:   term.Icon,
      Label:  menu.Checkmark(term.Name, current == term.Command),
      Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"default", "terminal", term.Command}},
    })
  }

  return items
}

// DefaultEditorMenu - editor selection
func DefaultEditorMenu() []menu.MenuItem {
  current := menu.GetCurrentEditor()

  editors := []struct {
    Name    string
    Command string
    Icon    string
  }{
    {"Neovim", "nvim", ""},
    {"VSCode", "code", ""},
    {"Cursor", "cursor", ""},
    {"Zed", "zed", ""},
    {"Sublime Text", "sublime_text", ""},
    {"Helix", "helix", ""},
    {"Vim", "vim", ""},
    {"Emacs", "emacs", ""},
  }

  var items []menu.MenuItem
  for _, editor := range editors {
    // Check if editor command exists
    checkCmd := editor.Command
    if editor.Command == "zed" {
      checkCmd = "zeditor"
    }
    if _, err := exec.LookPath(checkCmd); err != nil {
      continue
    }

    items = append(items, menu.MenuItem{
      Icon:   editor.Icon,
      Label:  menu.Checkmark(editor.Name, current == editor.Command),
      Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"default", "editor", editor.Command}},
    })
  }

  return items
}

// desktopFileExists checks if a desktop file exists in common locations
func desktopFileExists(desktopID string) bool {
  locations := []string{
    filepath.Join(os.Getenv("HOME"), ".local/share/applications", desktopID),
    filepath.Join(os.Getenv("HOME"), ".nix-profile/share/applications", desktopID),
    filepath.Join("/usr/share/applications", desktopID),
  }

  for _, path := range locations {
    if _, err := os.Stat(path); err == nil {
      return true
    }
  }

  return false
}

// SecurityMenu - security settings
func SecurityMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "󰈷", Label: "Fingerprint", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo setup security fingerprint"}}},
    {Icon: "", Label: "Fido2", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo setup security fido2"}}},
  }
}

// ConfigMenu - edit configuration files
func AdvancedMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "", Label: "Niri", Action: &menu.SubmenuAction{MenuFunc: ConfigNiriMenu}},
    {Icon: "", Label: "Swayidle", Action: &menu.FuncAction{Fn: func() error {
      if err := editConfigFile(filepath.Join(paths.UserConfig(), "swayidle", "swayidle.conf")); err != nil {
        return err
      }
      return exec.Command("hoopoo", "restart", "swayidle").Run()
    }}},
    {Icon: "", Label: "Hyprlock", Action: &menu.FuncAction{Fn: func() error {
      if err := editConfigFile(filepath.Join(paths.UserConfig(), "hypr", "hyprlock.conf")); err != nil {
        return err
      }
      exec.Command("pkill", "-x", "hyprlock").Run() // Kill if running, ignore errors
      return nil
    }}},
    {Icon: "", Label: "Swayosd", Action: &menu.FuncAction{Fn: func() error {
      if err := editConfigFile(filepath.Join(paths.UserConfig(), "swayosd", "config.toml")); err != nil {
        return err
      }
      return exec.Command("hoopoo", "restart", "swayosd").Run()
    }}},
    {Icon: "󰌧", Label: "Walker", Action: &menu.FuncAction{Fn: func() error {
      if err := editConfigFile(filepath.Join(paths.UserConfig(), "walker", "config.toml")); err != nil {
        return err
      }
      return exec.Command("hoopoo", "restart", "walker").Run()
    }}},
    {Icon: "󰍜", Label: "Waybar", Action: &menu.FuncAction{Fn: func() error {
      if err := editConfigFile(filepath.Join(paths.UserConfig(), "waybar", "config.jsonc")); err != nil {
        return err
      }
      return exec.Command("hoopoo", "restart", "waybar").Run()
    }}},
    {Icon: "󰞅", Label: "Compose Shortcuts", Action: &menu.FuncAction{Fn: func() error {
      if err := editConfigFile(filepath.Join(os.Getenv("HOME"), ".XCompose")); err != nil {
        return err
      }
      return exec.Command("hoopoo", "restart", "xcompose").Run()
    }}},
  }
}

// ConfigNiriMenu - edit Niri configuration files
func ConfigNiriMenu() []menu.MenuItem {
  items := []menu.MenuItem{}

  // Helper function to add conditional config items
  addNiriConfig := func(filename, icon, label string) {
    if _, err := os.Stat(filepath.Join(paths.UserConfig(), "niri", filename)); err == nil {
      items = append(items, menu.MenuItem{
        Icon:   icon,
        Label:  label,
        Action: &menu.FuncAction{Fn: func() error {
          if err := editConfigFile(filepath.Join(paths.UserConfig(), "niri", filename)); err != nil {
            return err
          }
          return exec.Command("hoopoo", "restart", "niri").Run()
        }},
      })
    }
  }

  // Add all Niri config files (only if they exist)
  addNiriConfig("autostart.kdl", "", "Autostart")
  addNiriConfig("input.kdl", "", "Input")
  addNiriConfig("bindings.kdl", "", "Keybindings")
  addNiriConfig("looknfeel.kdl", "", "Look and Feel")
  addNiriConfig("monitors.kdl", "󰍹", "Monitors")
  addNiriConfig("window-rules.kdl", "󰕬", "Window Rules")

  return items
}

// InstallMenu - software installation
func InstallMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "󰣇", Label: "Package", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo pkg install"}}},
    {Icon: "󰣇", Label: "AUR", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo pkg aur install"}}},
    {Icon: "󰏖", Label: "Flatpak", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo pkg flatpak install"}}},
    {Icon: "", Label: "Web App", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo webapp install"}}},
    {Icon: "", Label: "TUI", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo tui install"}}},
    {Icon: "󰵮", Label: "Development", Action: &menu.SubmenuAction{MenuFunc: InstallDevelopmentMenu}},
    {Icon: "", Label: "Editor", Action: &menu.SubmenuAction{MenuFunc: InstallEditorMenu}},
    {Icon: "", Label: "Terminal", Action: &menu.SubmenuAction{MenuFunc: InstallTerminalMenu}},
    {Icon: "", Label: "Browser", Action: &menu.SubmenuAction{MenuFunc: InstallBrowserMenu}},
    {Icon: "󱚤", Label: "AI", Action: &menu.SubmenuAction{MenuFunc: InstallAIMenu}},
  }
}

// InstallDevelopmentMenu - development environments
func InstallDevelopmentMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "", Label: "JavaScript", Action: &menu.SubmenuAction{MenuFunc: InstallJavaScriptMenu}},
    {Icon: "󰛦", Label: "TypeScript", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env typescript"}}},
    {Icon: "", Label: "Python", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env python"}}},
    {Icon: "󰬷", Label: "Java", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env java"}}},
    {Icon: "", Label: "Go", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env go"}}},
    {Icon: "", Label: "Rust", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env rust"}}},
    {Icon: "", Label: "PHP", Action: &menu.SubmenuAction{MenuFunc: InstallPHPMenu}},
    {Icon: "󱈙", Label: "Kotlin", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env kotlin"}}},
    {Icon: "", Label: ".NET/C#", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env dotnet"}}},
    {Icon: "", Label: "Docker Databases", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install docker dbs"}}},
    {Icon: "󰗀", Label: "More Languages", Action: &menu.SubmenuAction{MenuFunc: InstallMoreLanguagesMenu}},
  }
}

// InstallJavaScriptMenu - JavaScript runtimes
func InstallJavaScriptMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "", Label: "Node.js", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env node"}}},
    {Icon: "", Label: "Bun", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env bun"}}},
    {Icon: "", Label: "Deno", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env deno"}}},
  }
}

// InstallPHPMenu - PHP and frameworks
func InstallPHPMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "", Label: "PHP", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env php"}}},
    {Icon: "", Label: "Laravel", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env laravel"}}},
    {Icon: "", Label: "Symfony", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env symfony"}}},
  }
}

// InstallMoreLanguagesMenu - niche/legacy languages
func InstallMoreLanguagesMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "", Label: "Dart", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env dart"}}},
    {Icon: "", Label: "Ruby", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env ruby"}}},
    {Icon: "", Label: "Elixir", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env elixir"}}},
    {Icon: "", Label: "Zig", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env zig"}}},
    {Icon: "", Label: "Scala", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env scala"}}},
    {Icon: "", Label: "Clojure", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env clojure"}}},
    {Icon: "", Label: "OCaml", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install dev-env ocaml"}}},
  }
}

// InstallEditorMenu - code editors
func InstallEditorMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "", Label: "VSCode", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install vscode"}}},
    {Icon: "", Label: "Cursor", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo pkg add cursor-bin && setsid cursor"}}},
    {Icon: "", Label: "Zed", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install zed"}}},
    {Icon: "", Label: "Sublime Text", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo pkg add sublime-text-4 && setsid sublime_text"}}},
    {Icon: "", Label: "Helix", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install helix"}}},
    {Icon: "", Label: "Vim", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo pkg add vim"}}},
    {Icon: "", Label: "Emacs", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo pkg add emacs-wayland && systemctl --user enable --now emacs.service"}}},
  }
}

// InstallTerminalMenu - terminal emulators
func InstallTerminalMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "", Label: "Alacritty", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install terminal alacritty"}}},
    {Icon: "", Label: "Foot", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install terminal foot"}}},
    {Icon: "", Label: "Ghostty", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install terminal ghostty"}}},
    {Icon: "", Label: "Kitty", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install terminal kitty"}}},
  }
}

// InstallBrowserMenu - web browsers
func InstallBrowserMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "󰊯", Label: "Chrome", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install browser chrome"}}},
    {Icon: "󰇩", Label: "Edge", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install browser edge"}}},
    {Icon: "󰖟", Label: "Brave", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install browser brave"}}},
    {Icon: "󰖟", Label: "Brave Origin", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install browser brave-origin"}}},
    {Icon: "󰈹", Label: "Firefox", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install browser firefox"}}},
    {Icon: "󰖟", Label: "Zen", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo install browser zen"}}},
  }
}

// InstallAIMenu - AI tools and models
func InstallAIMenu() []menu.MenuItem {
  // Determine ollama package based on GPU
  ollamaPkg := "ollama"
  if exec.Command("hoopoo", "cmd", "present", "nvidia-smi").Run() == nil {
    ollamaPkg = "ollama-cuda"
  } else if exec.Command("hoopoo", "cmd", "present", "rocminfo").Run() == nil {
    ollamaPkg = "ollama-rocm"
  }

  return []menu.MenuItem{
    {Icon: "", Label: "Dictation", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo voxtype install"}}},
    {Icon: "󱚤", Label: "LM Studio", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "echo 'Installing LM Studio...' && hoopoo pkg add lmstudio-bin"}}},
    {Icon: "󱚤", Label: "Ollama", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", fmt.Sprintf("echo 'Installing Ollama...' && hoopoo pkg add %s", ollamaPkg)}}},
    {Icon: "󱚤", Label: "Crush", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "echo 'Installing Crush...' && hoopoo pkg add crush-bin"}}},
  }
}

// RemoveMenu - software removal
func RemoveMenu() []menu.MenuItem {
  items := []menu.MenuItem{
    {Icon: "󰣇", Label: "Package", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo pkg remove"}}},
  }

  // Add Flatpak only if flatpak apps are installed
  if flatpak.HasInstalledApps() {
    items = append(items, menu.MenuItem{
      Icon:   "󰏖",
      Label:  "Flatpak",
      Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo pkg flatpak remove"}},
    })
  }

  items = append(items,
    menu.MenuItem{Icon: "", Label: "Web App", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo webapp remove"}}},
    menu.MenuItem{Icon: "", Label: "TUI", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo tui remove"}}},
    menu.MenuItem{Icon: "󰵮", Label: "Development", Action: &menu.SubmenuAction{MenuFunc: RemoveDevelopmentMenu}},
    menu.MenuItem{Icon: "", Label: "Browser", Action: &menu.CommandAction{Command: "echo", Args: []string{"TODO: Browser removal"}}},
    menu.MenuItem{Icon: "󰏓", Label: "Preinstalls", Action: &menu.CommandAction{Command: "echo", Args: []string{"TODO: Preinstalls removal"}}},
    menu.MenuItem{Icon: "", Label: "Dictation", Action: &menu.CommandAction{Command: "echo", Args: []string{"TODO: Dictation removal (conditional)"}}},
    menu.MenuItem{Icon: "", Label: "Security", Action: &menu.CommandAction{Command: "echo", Args: []string{"TODO: Security removal (conditional)"}}},
  )

  return items
}

// RemoveDevelopmentMenu - removal submenu matching install structure
func RemoveDevelopmentMenu() []menu.MenuItem {
  var items []menu.MenuItem

  // JavaScript submenu (if any JS runtime installed)
  if hasJavaScriptRuntimes() {
    items = append(items, menu.MenuItem{Icon: "", Label: "JavaScript", Action: &menu.SubmenuAction{MenuFunc: RemoveJavaScriptMenu}})
  }

  // TypeScript (if installed)
  if isDevEnvInstalled("typescript") {
    items = append(items, menu.MenuItem{Icon: "󰛦", Label: "TypeScript", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env typescript"}}})
  }

  // Python
  if isDevEnvInstalled("python") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Python", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env python"}}})
  }

  // Java
  if isDevEnvInstalled("java") {
    items = append(items, menu.MenuItem{Icon: "󰬷", Label: "Java", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env java"}}})
  }

  // Go
  if isDevEnvInstalled("go") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Go", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env go"}}})
  }

  // Rust
  if isDevEnvInstalled("rust") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Rust", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env rust"}}})
  }

  // PHP submenu (if any PHP component installed)
  if hasPHPComponents() {
    items = append(items, menu.MenuItem{Icon: "", Label: "PHP", Action: &menu.SubmenuAction{MenuFunc: RemovePHPMenu}})
  }

  // Kotlin
  if isDevEnvInstalled("kotlin") {
    items = append(items, menu.MenuItem{Icon: "󱈙", Label: "Kotlin", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env kotlin"}}})
  }

  // .NET/C#
  if isDevEnvInstalled("dotnet") {
    items = append(items, menu.MenuItem{Icon: "", Label: ".NET/C#", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env dotnet"}}})
  }

  // More Languages submenu (if any more languages installed)
  if hasMoreLanguages() {
    items = append(items, menu.MenuItem{Icon: "󰗀", Label: "More Languages", Action: &menu.SubmenuAction{MenuFunc: RemoveMoreLanguagesMenu}})
  }

  return items
}

func RemoveJavaScriptMenu() []menu.MenuItem {
  var items []menu.MenuItem

  if isDevEnvInstalled("node") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Node.js", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env node"}}})
  }
  if isDevEnvInstalled("bun") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Bun", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env bun"}}})
  }
  if isDevEnvInstalled("deno") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Deno", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env deno"}}})
  }

  return items
}

func RemovePHPMenu() []menu.MenuItem {
  var items []menu.MenuItem

  if isDevEnvInstalled("php") {
    items = append(items, menu.MenuItem{Icon: "", Label: "PHP", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env php"}}})
  }
  if isDevEnvInstalled("laravel") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Laravel", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env laravel"}}})
  }
  if isDevEnvInstalled("symfony") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Symfony", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env symfony"}}})
  }

  return items
}

func RemoveMoreLanguagesMenu() []menu.MenuItem {
  var items []menu.MenuItem

  if isDevEnvInstalled("dart") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Dart", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env dart"}}})
  }
  if isDevEnvInstalled("ruby") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Ruby", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env ruby"}}})
  }
  if isDevEnvInstalled("elixir") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Elixir", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env elixir"}}})
  }
  if isDevEnvInstalled("zig") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Zig", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env zig"}}})
  }
  if isDevEnvInstalled("scala") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Scala", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env scala"}}})
  }
  if isDevEnvInstalled("clojure") {
    items = append(items, menu.MenuItem{Icon: "", Label: "Clojure", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env clojure"}}})
  }
  if isDevEnvInstalled("ocaml") {
    items = append(items, menu.MenuItem{Icon: "", Label: "OCaml", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"launch", "floating", "terminal", "with", "presentation", "hoopoo remove dev-env ocaml"}}})
  }

  return items
}

// UpdateMenu - placeholder
func UpdateMenu() []menu.MenuItem {
  return []menu.MenuItem{
    {Icon: "", Label: "TODO: Update menu", Action: &menu.CommandAction{Command: "echo", Args: []string{"Not implemented yet"}}},
  }
}

// AboutMenu - placeholder
// AboutMenu - about Hoopoo
// SystemMenu - placeholder
func SystemMenu() []menu.MenuItem {
  items := []menu.MenuItem{
    {Icon: "", Label: "Lock", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"system", "lock"}}},
  }

  // Add Suspend only if not disabled
  if !menu.IsSuspendDisabled() {
    items = append(items, menu.MenuItem{Icon: "󰒲", Label: "Suspend", Action: &menu.CommandAction{Command: "systemctl", Args: []string{"suspend"}}})
  }

  // Add Hibernate if available
  if menu.IsHibernationAvailable() {
    items = append(items, menu.MenuItem{Icon: "󰤁", Label: "Hibernate", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"system", "hibernate"}}})
  }

  items = append(items,
    menu.MenuItem{Icon: "󰍃", Label: "Logout", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"system", "logout"}}},
    menu.MenuItem{Icon: "󰜉", Label: "Restart", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"system", "reboot"}}},
    menu.MenuItem{Icon: "󰐥", Label: "Shutdown", Action: &menu.CommandAction{Command: "hoopoo", Args: []string{"system", "shutdown"}}},
  )

  return items
}


// Development environment detection helpers
func isDevEnvInstalled(lang string) bool {
  switch lang {
  case "node", "bun", "deno", "python", "java", "kotlin", "dart", "ruby", "elixir", "zig", "scala", "clojure", "dotnet", "go":
    // Check mise - must have non-empty output
    cmd := exec.Command("mise", "list", lang)
    output, err := cmd.Output()
    if err != nil {
      return false
    }
    return len(strings.TrimSpace(string(output))) > 0

  case "rust":
    _, err := exec.LookPath("rustc")
    return err == nil

  case "php":
    _, err := exec.LookPath("php")
    return err == nil

  case "laravel":
    cmd := exec.Command("composer", "global", "show", "laravel/installer")
    return cmd.Run() == nil

  case "symfony":
    _, err := exec.LookPath("symfony")
    return err == nil

  case "ocaml":
    home := os.Getenv("HOME")
    _, err := os.Stat(filepath.Join(home, ".opam"))
    return err == nil

  case "typescript":
    _, err := exec.LookPath("tsc")
    return err == nil

  default:
    return false
  }
}

func hasJavaScriptRuntimes() bool {
  return isDevEnvInstalled("node") || isDevEnvInstalled("bun") || isDevEnvInstalled("deno")
}

func hasPHPComponents() bool {
  return isDevEnvInstalled("php") || isDevEnvInstalled("laravel") || isDevEnvInstalled("symfony")
}

func hasMoreLanguages() bool {
  return isDevEnvInstalled("dart") || isDevEnvInstalled("ruby") || isDevEnvInstalled("elixir") ||
    isDevEnvInstalled("zig") || isDevEnvInstalled("scala") || isDevEnvInstalled("clojure") ||
    isDevEnvInstalled("ocaml")
}
