// hoopoo:summary=Print the active Hoopoo channel based on current git branch.
// hoopoo:group=version
// hoopoo:name=channel

package main

import (
	"fmt"

	"hoopoo/pkg/system/channels"
)

func main() {
	fmt.Println(channels.GetCurrentChannel())
}
