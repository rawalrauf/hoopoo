# Setup default work directory (and tries)
mkdir -p "$HOME/Work"
mkdir -p "$HOME/Work/tries"

# Add ./bin to path for all items in ~/Work
cat >"$HOME/Work/.mise.toml" <<'EOF'
[env]
_.path = "{{ cwd }}/bin"
EOF

mise trust ~/Work/.mise.toml

if [[ -n ${HOOPOO_CHROOT_INSTALL:-} ]]; then
  NODE_TARBALL=$(find /opt/packages -name "node-v*-linux-x64.tar.gz" -type f 2>/dev/null | head -n1)

  NODE_VERSION=$(basename "$NODE_TARBALL" | sed 's/node-v\(.*\)-linux-x64.tar.gz/\1/')
  NODE_INSTALL_DIR="$HOME/.local/share/mise/installs/node/$NODE_VERSION"

  mkdir -p "$NODE_INSTALL_DIR"
  tar -xzf "$NODE_TARBALL" \
      --strip-components=1 \
      -C "$NODE_INSTALL_DIR"

  mise use -g node@"$NODE_VERSION"

  # Install Go from offline tarball
  GO_TARBALL=$(find /opt/packages -name "go*.linux-amd64.tar.gz" -type f 2>/dev/null | head -n1)
  GO_VERSION=$(basename "$GO_TARBALL" | sed 's/go\(.*\).linux-amd64.tar.gz/\1/')
  GO_INSTALL_DIR="$HOME/.local/share/mise/installs/go/$GO_VERSION"

  mkdir -p "$GO_INSTALL_DIR"
  tar -xzf "$GO_TARBALL" \
      --strip-components=1 \
      -C "$GO_INSTALL_DIR"

  mise use -g go@"$GO_VERSION"
else
  mise use -g node@latest
  mise use -g go@latest
fi
