// Command clearingdesk prints event names given on the command line: the last
// two by default. Use -n to choose how many events to print and -first to
// print leading events instead of trailing ones.
package main

import (
	"flag"
	"fmt"
	"os"

	"example.com/seq01/window"
)

func main() {
	fs := flag.NewFlagSet("clearingdesk", flag.ExitOnError)
	n := fs.Int("n", 2, "number of events to print")
	first := fs.Bool("first", false, "print leading events instead of trailing ones")
	_ = fs.Parse(os.Args[1:])
	events := window.Last(fs.Args(), *n)
	if *first {
		events = window.First(fs.Args(), *n)
	}
	for _, event := range events {
		fmt.Println(event)
	}
}
