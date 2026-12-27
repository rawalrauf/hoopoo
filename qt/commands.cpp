#include "commands.h"
#include "daemon/daemon.h"
#include "dialogs/confirm/confirm.h"
#include "overlays/webcam/webcam.h"
#include "overlays/hibernation/hibernation.h"
#include "overlays/switchbg/switchbg.h"
#include "overlays/switchtheme/switchtheme.h"
#include "overlays/switchunlock/switchunlock.h"

// Command table - add new commands here
// Each entry: {command-name, handler-function, description}
const Command COMMANDS[] = {
  {"daemon", runDaemon, "Qt/QML preload daemon for fast overlay launches"},
  {"confirm", runConfirmDialog, "Show confirmation dialog with optional progress bar"},
  {"webcam", runWebcam, "Webcam overlay for screen recording"},
  {"hibernation", runHibernation, "Show hibernation overlay"},
  {"switchbg", runSwitchBg, "Switch background"},
  {"switchtheme", runSwitchTheme, "Switch theme"},
  {"switchunlock", runSwitchUnlock, "Switch unlock screen"},
  
  // Add future commands here:
  // {"input", runInputDialog, "Show text input dialog"},
  // {"progress", runProgressDialog, "Show progress bar"},
  // {"panel-audio", runAudioPanel, "Show audio settings panel"},
  
  {nullptr, nullptr, nullptr}  // Sentinel - marks end of array
};
