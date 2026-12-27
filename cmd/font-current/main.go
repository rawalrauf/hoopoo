// hoopoo:summary=Show current monospace font
// hoopoo:group=font
// hoopoo:name=current
// hoopoo:examples=hoopoo font current

package cmd_font_current

import (
  "fmt"

  "hoopoo/pkg/font"
)

func Run(argv []string) {
  current := font.Current()
  if current == "" {
    fmt.Println("No font configured")
    return
  }
  fmt.Println(current)
}
