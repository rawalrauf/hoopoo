// hoopoo:summary=Print the active Hoopoo channel based on current git branch.
// hoopoo:group=version
// hoopoo:name=channel

package cmd_version_channel

import (
	"fmt"

	"hoopoo/pkg/system/channels"
)

func Run(argv []string) {
	fmt.Println(channels.GetCurrentChannel())
}
