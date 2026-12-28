mkdir -p ~/.config/systemd/user
cat > ~/.config/systemd/user/elephant.service <<'EOF'
[Unit]
Description=Elephant
After=niri.service
PartOf=niri.service

[Service]
Type=simple
ExecStart=elephant
Restart=on-failure

[Install]
WantedBy=niri.service
EOF
systemctl --user daemon-reload
elephant service enable
systemctl --user start elephant.service
