// Command clearingdesk prints the last two event names given on the command
// line.
package main

import (
	"fmt"
	"os"

	"example.com/seq01/window"
)

func main() {
	events := os.Args[1:]
	for _, event := range window.Last(events, 2) {
		fmt.Println(event)
	}
}
