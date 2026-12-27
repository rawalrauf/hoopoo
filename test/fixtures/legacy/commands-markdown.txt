| Command | Binary | Summary |
| --- | --- | --- |
| `hoopoo audio input mute` | `hoopoo-audio-input-mute` | Toggle microphone mute with hardware LED indicator. |
| `hoopoo audio output mute` | `hoopoo-audio-output-mute` | Toggle speaker mute with hardware LED indicator. |
| `hoopoo audio output switch` | `hoopoo-audio-output-switch` | Switch between audio outputs while preserving the mute status. By default mapped to Super + Mute. |
| `hoopoo battery present` | `hoopoo-battery-present` | Returns true if a battery is present on the system. |
| `hoopoo battery remaining` | `hoopoo-battery-remaining` | Returns the battery percentage remaining as an integer. |
| `hoopoo brightness display <+N%\|N%-\|N%\|off\|on>` | `hoopoo-brightness-display` | Adjust brightness on the most likely display device. |
| `hoopoo brightness keyboard <up\|down\|cycle\|off\|restore>` | `hoopoo-brightness-keyboard` | Adjust keyboard backlight brightness using available steps. |
| `hoopoo capture color` | `hoopoo-capture-color` | Run the capture color command |
| `hoopoo capture screenrecording` | `hoopoo-capture-screenrecording` | Run the capture screenrecording command |
| `hoopoo capture screenshot [smart\|region\|window\|fullscreen] [--editor=<name>]` | `hoopoo-capture-screenshot` | Take a screenshot |
| `hoopoo capture text extraction` | `hoopoo-capture-text-extraction` | Run the capture text extraction command |
| `hoopoo cmd missing <command>...` | `hoopoo-cmd-missing` | Check whether any required commands are missing. |
| `hoopoo cmd present <command>...` | `hoopoo-cmd-present` | Check whether all required commands are available. |
| `hoopoo config direct boot` | `hoopoo-config-direct-boot` | Run the config direct boot command |
| `hoopoo debug [--no-sudo] [--print]` | `hoopoo-debug` | Print debugging information. |
| `hoopoo default browser [chromium\|chrome\|brave\|brave-origin\|edge\|firefox\|zen\|vivaldi]` | `hoopoo-default-browser` | Set the default browser for Hoopoo and XDG handlers |
| `hoopoo default editor [code\|cursor\|zed\|sublime_text\|helix\|vim\|emacs\|nvim]` | `hoopoo-default-editor` | Set the default editor for $EDITOR |
| `hoopoo default terminal [alacritty\|foot\|ghostty\|kitty]` | `hoopoo-default-terminal` | Set the default terminal used by xdg-terminal-exec |
| `hoopoo dev add migration [--no-edit] [description]` | `hoopoo-dev-add-migration` | Creates a new Hoopoo migration named after the unix timestamp of the last commit. |
| `hoopoo drive info` | `hoopoo-drive-info` | Run the drive info command |
| `hoopoo drive password` | `hoopoo-drive-password` | Run the drive password command |
| `hoopoo drive select` | `hoopoo-drive-select` | Run the drive select command |
| `hoopoo file select` | `hoopoo-file-select` | Run the file select command |
| `hoopoo first run` | `hoopoo-first-run` | Finish the installation of Hoopoo with items that can only be done after logging in. |
| `hoopoo font current` | `hoopoo-font-current` | Show current monospace font |
| `hoopoo font list` | `hoopoo-font-list` | List available monospace fonts |
| `hoopoo font set <font-name>` | `hoopoo-font-set` | Set the system monospace font |
| `hoopoo hibernation available` | `hoopoo-hibernation-available` | Check if hibernation is supported |
| `hoopoo hibernation remove` | `hoopoo-hibernation-remove` | Remove hibernation setup including swap and boot resume settings |
| `hoopoo hibernation setup [--force] [--no-rebuild]` | `hoopoo-hibernation-setup` | Set up hibernation with swap and boot resume configuration |
| `hoopoo hook [name] [args...]` | `hoopoo-hook` | Run a named hook from ~/.config/hoopoo/hooks/<name> and ~/.config/hoopoo/hooks/<name>.d/. |
| `hoopoo hook install <type> <file>` | `hoopoo-hook-install` | Install a hook into ~/.config/hoopoo/hooks/<type>.d/ |
| `hoopoo hw asus expertbook b9406` | `hoopoo-hw-asus-expertbook-b9406` | Detect ASUS ExpertBook B9406 series laptops on Intel Panther Lake. |
| `hoopoo hw asus rog` | `hoopoo-hw-asus-rog` | Detect whether the computer is an Asus ROG machine. |
| `hoopoo hw asus zenbook ux5406aa` | `hoopoo-hw-asus-zenbook-ux5406aa` | Detect ASUS Zenbook UX5406AA series laptops on Intel Panther Lake. |
| `hoopoo hw dell xps oled` | `hoopoo-hw-dell-xps-oled` | Match Dell XPS systems with LG OLED panel on Intel Panther Lake (Xe3) GPU. |
| `hoopoo hw external monitors` | `hoopoo-hw-external-monitors` | Returns true when an external monitor is physically connected. |
| `hoopoo hw framework16` | `hoopoo-hw-framework16` | Detect whether the computer is a Framework Laptop 16. |
| `hoopoo hw hybrid gpu` | `hoopoo-hw-hybrid-gpu` | Detect whether the system has an active hybrid GPU configuration |
| `hoopoo hw intel` | `hoopoo-hw-intel` | Detect whether the computer has an Intel CPU. |
| `hoopoo hw intel ptl` | `hoopoo-hw-intel-ptl` | Detect whether the computer has an Intel Panther Lake GPU. |
| `hoopoo hw match <pattern>` | `hoopoo-hw-match` | Match against the computer's DMI product name or product family (case-insensitive). |
| `hoopoo hw nvidia gsp` | `hoopoo-hw-nvidia-gsp` | Detect whether the computer has an NVIDIA GPU with GSP firmware (Turing or newer). |
| `hoopoo hw nvidia without gsp` | `hoopoo-hw-nvidia-without-gsp` | Detect whether the computer has an NVIDIA GPU without GSP firmware (Maxwell/Pascal/Volta). |
| `hoopoo hw surface` | `hoopoo-hw-surface` | Detect whether the computer is a Microsoft Surface device. |
| `hoopoo hw touchpad` | `hoopoo-hw-touchpad` | Check if a touchpad or trackpad device is present |
| `hoopoo hw touchscreen` | `hoopoo-hw-touchscreen` | Check if a touchscreen or touch device is present |
| `hoopoo hw vulkan` | `hoopoo-hw-vulkan` | Detect whether Vulkan is available. |
| `hoopoo install browser` | `hoopoo-install-browser` | Run the install browser command |
| `hoopoo install chromium ytdlp` | `hoopoo-install-chromium-ytdlp` | Install the native messaging host for the yt-dlp Chromium extension |
| `hoopoo install dev env` | `hoopoo-install-dev-env` | Run the install dev env command |
| `hoopoo install docker dbs` | `hoopoo-install-docker-dbs` | Run the install docker dbs command |
| `hoopoo install helix` | `hoopoo-install-helix` | Run the install helix command |
| `hoopoo install terminal` | `hoopoo-install-terminal` | Run the install terminal command |
| `hoopoo install vscode` | `hoopoo-install-vscode` | Run the install vscode command |
| `hoopoo install zed` | `hoopoo-install-zed` | Run the install zed command |
| `hoopoo kbd backlight regenerate config` | `hoopoo-kbd-backlight-regenerate-config` | Regenerate keyboard backlight hardware configuration. |
| `hoopoo launch about` | `hoopoo-launch-about` | Launch the fastfetch TUI that gives information about the current system. |
| `hoopoo launch audio` | `hoopoo-launch-audio` | Launch the Hoopoo audio controls TUI (provided by wiremix). |
| `hoopoo launch bluetooth` | `hoopoo-launch-bluetooth` | Launch the Hoopoo bluetooth controls TUI (provided by bluetui). |
| `hoopoo launch browser [url]` | `hoopoo-launch-browser` | Launch the default browser as determined by xdg-settings. |
| `hoopoo launch docker tui` | `hoopoo-launch-docker-tui` | Run the launch docker tui command |
| `hoopoo launch editor <path>` | `hoopoo-launch-editor` | Launch the default editor as determined by Hoopoo defaults. |
| `hoopoo launch floating terminal with presentation <command>` | `hoopoo-launch-floating-terminal-with-presentation` | Launch a floating terminal with the Hoopoo presentation wrapper |
| `hoopoo launch or focus <app-id> [launch-command]` | `hoopoo-launch-or-focus` | Launch an app or focus an existing window matching a pattern |
| `hoopoo launch or focus tui [--app-id=ID] [--title=TITLE] <command> [args...]` | `hoopoo-launch-or-focus-tui` | Launch or focus a TUI window matching base, float, or tile mode |
| `hoopoo launch or focus webapp <url> [flags...]` | `hoopoo-launch-or-focus-webapp` | Construct app-id and launch or focus a web app in Niri |
| `hoopoo launch tui [--app-id=ID] [--title=TITLE] <command> [args...]` | `hoopoo-launch-tui` | Launch a TUI command in default terminal |
| `hoopoo launch walker` | `hoopoo-launch-walker` | Launch Walker and ensure its Elephant data provider is running |
| `hoopoo launch webapp <url>` | `hoopoo-launch-webapp` | Launch a URL as a web app in the default supported browser |
| `hoopoo launch wifi` | `hoopoo-launch-wifi` | Launch the Hoopoo wifi controls (provided by the Impala TUI). |
| `hoopoo menu [submenu]` | `hoopoo-menu` | Launch the Hoopoo Menu or jump straight to a submenu |
| `hoopoo menu input prompt [walker args...]` | `hoopoo-menu-input` | Prompt for text input with Walker. |
| `hoopoo menu keybindings [--print\|-p]` | `hoopoo-menu-keybindings` | Display niri keybindings defined in your configuration using walker for an interactive search menu |
| `hoopoo menu tmux-keybindings [--print\|-p] [--config <path>]` | `hoopoo-menu-tmux-keybindings` | Display annotated Tmux keybindings using an interactive search menu |
| `hoopoo migrate` | `hoopoo-migrate` | Run all pending migrations to bring the system in line with the installed version. |
| `hoopoo niri event stream` | `hoopoo-niri-event-stream` | Central niri event stream dispatcher with fan-out to multiple handlers |
| `hoopoo niri monitor internal <on\|off\|toggle\|recover>` | `hoopoo-niri-monitor-internal` | Enable, disable, or toggle the internal laptop display |
| `hoopoo niri monitor internal mirror <on\|off\|toggle>` | `hoopoo-niri-monitor-internal-mirror` | Control mirroring the internal laptop display to an external monitor via wl-mirror |
| `hoopoo niri monitor resolution apply-with-confirm --output <name> --new <resolution> --current <resolution>` | `hoopoo-niri-monitor-resolution-apply-with-confirm` | Apply resolution with confirmation (10sec timeout, revert if not confirmed) |
| `hoopoo niri monitor resolution set --output <name> <resolution>` | `hoopoo-niri-monitor-resolution-set` | Set niri output resolution (mode) |
| `hoopoo niri monitor scaling cycle [--output <name>] [--set <scale>\|--reverse\|--current]` | `hoopoo-niri-monitor-scaling-cycle` | Set or cycle niri output scaling through 1x, 1.25x, 1.5x, 2x |
| `hoopoo niri monitor transform set --output <name> <transform>` | `hoopoo-niri-monitor-transform-set` | Set niri output transform (rotation) |
| `hoopoo niri toggle clear <flag-name>` | `hoopoo-niri-toggle-clear` | Clear a niri toggle flag (remove state file) |
| `hoopoo niri toggle disabled <flag-name>` | `hoopoo-niri-toggle-disabled` | Check if a niri toggle flag is currently disabled. |
| `hoopoo niri toggle enabled <flag-name>` | `hoopoo-niri-toggle-enabled` | Check if a niri toggle flag is currently enabled. |
| `hoopoo niri window close all` | `hoopoo-niri-window-close-all` | Close all open windows |
| `hoopoo niri window floating toggle` | `hoopoo-niri-window-floating-toggle` | Run the niri window floating toggle command |
| `hoopoo niri window gaps toggle` | `hoopoo-niri-window-gaps-toggle` | Toggle window gaps on/off in niri |
| `hoopoo niri window roundcorners toggle` | `hoopoo-niri-window-roundcorners-toggle` | Toggle window round corners on/off in niri |
| `hoopoo niri window transparency toggle` | `hoopoo-niri-window-transparency-toggle` | Toggle window transparency on/off in niri |
| `hoopoo notification dismiss <summary>` | `hoopoo-notification-dismiss` | Dismiss a mako notification on the basis of its summary. Used by the first-run notifications to dismiss them after clicking for action. |
| `hoopoo notification send <headline> [description] [options]` | `hoopoo-notification-send` | Send a desktop notification |
| `hoopoo npx install <package> [command-name]` | `hoopoo-npx-install` | Install an npx wrapper for a given npm package. |
| `hoopoo npx remove` | `hoopoo-npx-remove` | Remove selected npx wrappers. |
| `hoopoo pkg add <packages...>` | `hoopoo-pkg-add` | Install Arch packages if they are missing |
| `hoopoo pkg aur accessible` | `hoopoo-pkg-aur-accessible` | Returns true if the AUR is up and available. |
| `hoopoo pkg aur add <packages...>` | `hoopoo-pkg-aur-add` | Add the named packages to the system from the AUR if they're missing. Returns false if it couldn't be done. |
| `hoopoo pkg aur install` | `hoopoo-pkg-aur-install` | Run the pkg aur install command |
| `hoopoo pkg drop <packages...>` | `hoopoo-pkg-drop` | Remove all the named packages from the system if they're installed (otherwise ignore). |
| `hoopoo pkg flatpak install` | `hoopoo-pkg-flatpak-install` | Install Flatpak applications from Flathub. |
| `hoopoo pkg flatpak remove` | `hoopoo-pkg-flatpak-remove` | Remove installed Flatpak applications. |
| `hoopoo pkg install` | `hoopoo-pkg-install` | Run the pkg install command |
| `hoopoo pkg missing <packages...>` | `hoopoo-pkg-missing` | Returns true if any of the named packages are missing from the system (or false if they're all there). |
| `hoopoo pkg present <packages...>` | `hoopoo-pkg-present` | Returns true if all of the named packages are installed on the system (or false if any of them are missing). |
| `hoopoo pkg remove` | `hoopoo-pkg-remove` | Run the pkg remove command |
| `hoopoo plymouth preview <background-hex> <text-hex> <path-to-logo.png> <output-path>` | `hoopoo-plymouth-preview` | Preview a Plymouth boot screen with custom colors and logo |
| `hoopoo plymouth reset` | `hoopoo-plymouth-reset` | Restore the default Hoopoo Plymouth boot theme and SDDM login screen |
| `hoopoo plymouth set <background-hex> <text-hex> <path-to-logo.png> [surface-hex]` | `hoopoo-plymouth-set` | Set the Plymouth boot theme colors and logo |
| `hoopoo plymouth set by theme <theme-name>` | `hoopoo-plymouth-set-by-theme` | Set the Plymouth boot theme from an Hoopoo theme |
| `hoopoo powerprofiles set [autodetect\|ac\|battery]` | `hoopoo-powerprofiles-set` | Set power profile based on AC/battery state |
| `hoopoo refresh applications` | `hoopoo-refresh-applications` | Ensure all default .desktop, web apps, TUIs, and npx wrappers are installed. |
| `hoopoo refresh chromium` | `hoopoo-refresh-chromium` | Refresh the ~/.config/chromium-flags.conf file from the Hoopoo defaults. |
| `hoopoo refresh config <config-path>` | `hoopoo-refresh-config` | Copies the named config from ~/.local/share/hoopoo/config/X/Y/Z -> ~/.config/X/Y/Z. |
| `hoopoo refresh fastfetch` | `hoopoo-refresh-fastfetch` | Overwrite the user config for fastfetch with the Hoopoo default. |
| `hoopoo refresh hyprlock` | `hoopoo-refresh-hyprlock` | Overwrite the user config for hyprlock with the Hoopoo default. |
| `hoopoo refresh limine` | `hoopoo-refresh-limine` | Overwrite the user config for the Limine bootloader and rebuild it. |
| `hoopoo refresh niri` | `hoopoo-refresh-niri` | Reset niri user configs to Hoopoo defaults |
| `hoopoo refresh pacman` | `hoopoo-refresh-pacman` | Overwrite the package configuration for /etc/pacman with the Hoopoo default of using its dedicated mirrors and repositories, then update all packages. |
| `hoopoo refresh plymouth` | `hoopoo-refresh-plymouth` | Overwrite the user config for the Plymouth drive decryption and boot sequence with the Hoopoo default and rebuild it. |
| `hoopoo refresh sddm` | `hoopoo-refresh-sddm` | Refresh the SDDM theme from default |
| `hoopoo refresh swayidle` | `hoopoo-refresh-swayidle` | Overwrite the user config for swayidle with the Hoopoo default and restart the service. |
| `hoopoo refresh swayosd` | `hoopoo-refresh-swayosd` | Overwrite the user configs for swayosd (controls on-screen feedback for changing volume/songs etc) with the Hoopoo defaults and restart the service. |
| `hoopoo refresh tmux` | `hoopoo-refresh-tmux` | Overwrite the user tmux config with the Hoopoo default and reload tmux. |
| `hoopoo refresh walker` | `hoopoo-refresh-walker` | Overwrite the user configs for the Walker application launcher (which also powers the Hoopoo Menu) and restart the services. |
| `hoopoo refresh waybar` | `hoopoo-refresh-waybar` | Reset Waybar config to Hoopoo defaults |
| `hoopoo reinstall [all\|git\|pkgs\|configs]` | `hoopoo-reinstall` | Reinstall Hoopoo packages, configs, or git source |
| `hoopoo reminder <minutes> [message] \| show \| clear` | `hoopoo-reminder` | Set and show lightweight desktop notification reminders |
| `hoopoo remove browser <chrome\|brave\|brave-origin\|edge\|firefox\|zen>` | `hoopoo-remove-browser` | Remove a supported browser and clean up Hoopoo browser defaults. |
| `hoopoo remove dev env <ruby\|node\|bun\|deno\|typescript\|go\|php\|laravel\|symfony\|python\|elixir\|phoenix\|zig\|rust\|java\|kotlin\|dotnet\|ocaml\|clojure\|scala\|dart\|clang>` | `hoopoo-remove-dev-env` | Remove a development environment that was previously installed via hoopoo install dev env. |
| `hoopoo remove security fido2` | `hoopoo-remove-security-fido2` | Run the remove security fido2 command |
| `hoopoo remove security fingerprint` | `hoopoo-remove-security-fingerprint` | Run the remove security fingerprint command |
| `hoopoo restart app <application-name> [application-args...]` | `hoopoo-restart-app` | Restart an application by killing it and relaunching. |
| `hoopoo restart bluetooth` | `hoopoo-restart-bluetooth` | Unblock and restart the bluetooth service. |
| `hoopoo restart btop` | `hoopoo-restart-btop` | Reload btop configuration (used by the Hoopoo theme switching). |
| `hoopoo restart helix` | `hoopoo-restart-helix` | Reload Helix configuration |
| `hoopoo restart mako` | `hoopoo-restart-mako` | Reload mako configuration (used by the Hoopoo theme switching). |
| `hoopoo restart niri` | `hoopoo-restart-niri` | Reload the niri compositor configuration |
| `hoopoo restart opencode` | `hoopoo-restart-opencode` | Reload opencode configuration (used by the Hoopoo theme switching). |
| `hoopoo restart pipewire` | `hoopoo-restart-pipewire` | Restart the PipeWire audio service to fix audio issues or apply new configuration. |
| `hoopoo restart swayidle` | `hoopoo-restart-swayidle` | Restart the swayidle service (used for idle detection and auto-lock). |
| `hoopoo restart swayosd` | `hoopoo-restart-swayosd` | Restart the SwayOSD server |
| `hoopoo restart terminal` | `hoopoo-restart-terminal` | Reload supported terminal emulators after config changes |
| `hoopoo restart tmux` | `hoopoo-restart-tmux` | Restart tmux if running with the latest configuration |
| `hoopoo restart trackpad` | `hoopoo-restart-trackpad` | Reset the trackpad by unbinding and rebinding its driver. |
| `hoopoo restart walker` | `hoopoo-restart-walker` | Restart Walker and related user services |
| `hoopoo restart waybar` | `hoopoo-restart-waybar` | Restart Waybar |
| `hoopoo restart wifi` | `hoopoo-restart-wifi` | Unblock and restart the Wi-Fi service. |
| `hoopoo setup dns` | `hoopoo-setup-dns` | Run the setup dns command |
| `hoopoo setup security fido2` | `hoopoo-setup-security-fido2` | Run the setup security fido2 command |
| `hoopoo setup security fingerprint` | `hoopoo-setup-security-fingerprint` | Run the setup security fingerprint command |
| `hoopoo share` | `hoopoo-share` | Run the share command |
| `hoopoo show done [exit-code]` | `hoopoo-show-done` | Display a "Done!" or "Failed!" message and wait for user to press any key. |
| `hoopoo show logo` | `hoopoo-show-logo` | Display the Hoopoo logo in the terminal using green color. |
| `hoopoo snapshot <create\|restore>` | `hoopoo-snapshot` | Create or restore system snapshots with snapper. |
| `hoopoo state` | `hoopoo-state` | Run the state command |
| `hoopoo sudo docker` | `hoopoo-sudo-docker` | Run the sudo docker command |
| `hoopoo sudo keepalive` | `hoopoo-sudo-keepalive` | Run the sudo keepalive command |
| `hoopoo sudo passwordless` | `hoopoo-sudo-passwordless` | Run the sudo passwordless command |
| `hoopoo sudo reset` | `hoopoo-sudo-reset` | Reset the sudo lockout/faillock for the current user. |
| `hoopoo swayosd brightness <0-100>` | `hoopoo-swayosd-brightness` | Display brightness level using SwayOSD on the current monitor. |
| `hoopoo swayosd client <swayosd-client-args...>` | `hoopoo-swayosd-client` | Wrapper for swayosd-client that targets the currently focused monitor. |
| `hoopoo swayosd kbd brightness <0-100>` | `hoopoo-swayosd-kbd-brightness` | Display keyboard brightness level using SwayOSD on the current monitor. |
| `hoopoo system hibernate` | `hoopoo-system-hibernate` | Hibernate the system without triggering hyprlock |
| `hoopoo system lock` | `hoopoo-system-lock` | Lock the computer and turn off the display |
| `hoopoo system logout` | `hoopoo-system-logout` | Log out of the current session |
| `hoopoo system reboot` | `hoopoo-system-reboot` | Run the system reboot command |
| `hoopoo system shutdown` | `hoopoo-system-shutdown` | Run the system shutdown command |
| `hoopoo system sleep` | `hoopoo-system-sleep` | Turn off keyboard backlight and lock the screen before system sleep |
| `hoopoo system wake` | `hoopoo-system-wake` | Wake displays and restore brightness after idle |
| `hoopoo theme bg install [image-paths-or-urls...]` | `hoopoo-theme-bg-install` | Install background images to the current theme |
| `hoopoo theme bg next` | `hoopoo-theme-bg-next` | Cycle to the next background for the current theme. |
| `hoopoo theme bg set <path-to-image>` | `hoopoo-theme-bg-set` | Set the current background image. |
| `hoopoo theme current` | `hoopoo-theme-current` | Show current theme. |
| `hoopoo theme install` | `hoopoo-theme-install` | Install a new theme interactively. |
| `hoopoo theme list` | `hoopoo-theme-list` | List available themes. |
| `hoopoo theme manage` | `hoopoo-theme-manage` | Manage installed themes (install, remove, update). |
| `hoopoo theme refresh` | `hoopoo-theme-refresh` | Refresh the current theme from its templates. |
| `hoopoo theme remove [theme-name]` | `hoopoo-theme-remove` | Remove a user-installed theme. |
| `hoopoo theme set <theme-name>` | `hoopoo-theme-set` | Apply an Hoopoo theme. |
| `hoopoo theme update` | `hoopoo-theme-update` | Update user-installed git themes. |
| `hoopoo toggle [--enabled-notification <text>] [--disabled-notification <text>] <flag-name>` | `hoopoo-toggle` | Toggle Hoopoo features between enabled and disabled |
| `hoopoo toggle clear <flag-name>` | `hoopoo-toggle-clear` | Clear a hoopoo toggle flag (remove state file) |
| `hoopoo toggle disabled <flag-name>` | `hoopoo-toggle-disabled` | Check if a hoopoo toggle flag is currently disabled |
| `hoopoo toggle enabled <flag-name>` | `hoopoo-toggle-enabled` | Check if a toggle is enabled (flag file exists) |
| `hoopoo toggle hybrid gpu` | `hoopoo-toggle-hybrid-gpu` | Run the toggle hybrid gpu command |
| `hoopoo toggle idle` | `hoopoo-toggle-idle` | Run the toggle idle command |
| `hoopoo toggle notification silencing` | `hoopoo-toggle-notification-silencing` | Run the toggle notification silencing command |
| `hoopoo toggle suspend` | `hoopoo-toggle-suspend` | Toggle suspend availability in the system menu |
| `hoopoo toggle touchpad` | `hoopoo-toggle-touchpad` | Toggle the touchpad on/off |
| `hoopoo toggle touchscreen` | `hoopoo-toggle-touchscreen` | Toggle the touch functionality of the screen on/off |
| `hoopoo toggle waybar` | `hoopoo-toggle-waybar` | Toggle Waybar visibility |
| `hoopoo toggle waybar position` | `hoopoo-toggle-waybar-position` | Toggle Waybar position between top and bottom |
| `hoopoo toggle waybar transparency` | `hoopoo-toggle-waybar-transparency` | Toggle Waybar background transparency |
| `hoopoo transcode` | `hoopoo-transcode` | Run the transcode command |
| `hoopoo tui install` | `hoopoo-tui-install` | Run the tui install command |
| `hoopoo tui remove` | `hoopoo-tui-remove` | Remove selected TUI desktop shortcuts. |
| `hoopoo tz select` | `hoopoo-tz-select` | Run the tz select command |
| `hoopoo update` | `hoopoo-update` | Run the update command |
| `hoopoo update analyze logs` | `hoopoo-update-analyze-logs` | Run the update analyze logs command |
| `hoopoo update aur pkgs` | `hoopoo-update-aur-pkgs` | Run the update aur pkgs command |
| `hoopoo update available` | `hoopoo-update-available` | Check if a Hoopoo update is available. |
| `hoopoo update available reset` | `hoopoo-update-available-reset` | Run the update available reset command |
| `hoopoo update branch <branch>` | `hoopoo-update-branch` | Switch Hoopoo branches and update from the selected branch. |
| `hoopoo update confirm` | `hoopoo-update-confirm` | Run the update confirm command |
| `hoopoo update firmware` | `hoopoo-update-firmware` | Run the update firmware command |
| `hoopoo update flatpak pkgs` | `hoopoo-update-flatpak-pkgs` | Run the update flatpak pkgs command |
| `hoopoo update git` | `hoopoo-update-git` | Run the update git command |
| `hoopoo update keyring` | `hoopoo-update-keyring` | Run the update keyring command |
| `hoopoo update mirrors` | `hoopoo-update-mirrors` | Run the update mirrors command |
| `hoopoo update orphan pkgs` | `hoopoo-update-orphan-pkgs` | Run the update orphan pkgs command |
| `hoopoo update perform` | `hoopoo-update-perform` | Run the update perform command |
| `hoopoo update restart` | `hoopoo-update-restart` | Run the update restart command |
| `hoopoo update system pkgs` | `hoopoo-update-system-pkgs` | Run the update system pkgs command |
| `hoopoo update time` | `hoopoo-update-time` | Run the update time command |
| `hoopoo version` | `hoopoo-version` | Print the installed Hoopoo version |
| `hoopoo version branch` | `hoopoo-version-branch` | Print the current Hoopoo git branch |
| `hoopoo version channel` | `hoopoo-version-channel` | Print the active Hoopoo channel based on current git branch. |
| `hoopoo version pkgs` | `hoopoo-version-pkgs` | Print when system packages were last upgraded |
| `hoopoo voxtype install` | `hoopoo-voxtype-install` | Run the voxtype install command |
| `hoopoo voxtype remove` | `hoopoo-voxtype-remove` | Run the voxtype remove command |
| `hoopoo voxtype status` | `hoopoo-voxtype-status` | Clean up the voxtype --follow child when Waybar reloads. |
| `hoopoo waybar taskbar` | `hoopoo-waybar-taskbar` | Run the waybar taskbar command |
| `hoopoo webapp install` | `hoopoo-webapp-install` | Run the webapp install command |
| `hoopoo webapp remove` | `hoopoo-webapp-remove` | Remove web app desktop launchers. |
| `hoopoo wifi powersave <on\|off>` | `hoopoo-wifi-powersave` | Set Wi-Fi power save mode on wireless interfaces. |
