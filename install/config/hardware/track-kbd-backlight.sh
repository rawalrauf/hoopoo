# Firmware on some laptops (ThinkPads, Dell Latitudes) owns the keyboard
# backlight and zeroes it when the lid closes, before any userspace process
# runs. This tracker monitors backlight changes (firmware Fn keys, keybinds,
# sleep) into a persistent state file so "hoopoo brightness keyboard restore"
# can recover after wake. On other hardware the Hoopoo keybinds already
# save state, so the tracker is not needed and is not installed.

# Detect keyboard backlight hardware and generate config
if ! hoopoo-kbd-backlight-detect 2>/dev/null; then
  exit 0
fi

# Read tracker type from generated config
config_file=~/.local/state/hoopoo/kbd-backlight-config
if [[ ! -f $config_file ]]; then
  echo "Warning: config file not found after detection"
  exit 0
fi

tracker_type=$(grep '^tracker_type=' "$config_file" | cut -d= -f2)

if [[ $tracker_type == "inotify" ]]; then
  service="kbd-track-inotify.service"
  echo "Installing event-driven keyboard backlight tracker (inotify)"
else
  service="kbd-track-polling.service"
  echo "Installing polling keyboard backlight tracker"
fi

# Install selected service
mkdir -p ~/.config/systemd/user
cp "$HOOPOO_PATH/default/systemd/backlight/$service" ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now "$service"

