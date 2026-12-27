// hoopoo:summary=Launch Walker and ensure its Elephant data provider is running

package cmd_launch_walker

import (
  "hoopoo/pkg/walker"
)

func Run(argv []string) {
  walker.Launch(argv)
}
