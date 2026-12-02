# Enable Google account sync in Chromium by adding OAuth credentials
echo "Enabling Chromium Google account sync..."

CONF=~/.config/chromium-flags.conf

if [[ -f $CONF ]]; then
  grep -qxF -- "--oauth2-client-id=77185425430.apps.googleusercontent.com" "$CONF" ||
    echo "--oauth2-client-id=77185425430.apps.googleusercontent.com" >>"$CONF"

  grep -qxF -- "--oauth2-client-secret=OTJgUOQcT7lO7GsGZq2G4IlT" "$CONF" ||
    echo "--oauth2-client-secret=OTJgUOQcT7lO7GsGZq2G4IlT" >>"$CONF"
fi
