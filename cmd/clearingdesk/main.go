// Command clearingdesk prints the last event names given on the command line,
// two by default. Use -n to choose how many trailing events to print.
package main

import (
	"flag"
	"fmt"
	"os"

	"example.com/seq01/window"
)

func main() {
	fs := flag.NewFlagSet("clearingdesk", flag.ExitOnError)
	n := fs.Int("n", 2, "number of trailing events to print")
	_ = fs.Parse(os.Args[1:])
	for _, event := range window.Last(fs.Args(), *n) {
		fmt.Println(event)
	}
}
