// hoopoo:summary=Set the default editor for $EDITOR
// hoopoo:args=[code|cursor|zed|sublime_text|helix|vim|emacs|nvim]
// hoopoo:examples=hoopoo default editor | hoopoo default editor code | hoopoo default editor helix

package cmd_default_editor

import (
	"fmt"
	"os"

	"hoopoo/pkg/editor"
)

func Run(argv []string) {
	// Get current editor
	if (len(argv)+1) == 1 {
		fmt.Println(editor.GetDefaultName())
		return
	}

	// Set editor
	editorName := argv[0]
	if _, ok := editor.SupportedEditors[editorName]; !ok {
		fmt.Fprintf(os.Stderr, "Usage: hoopoo default editor <code|cursor|zed|sublime_text|helix|vim|emacs|nvim>\n")
		os.Exit(1)
	}

	editor.SetDefault(editorName)
}
