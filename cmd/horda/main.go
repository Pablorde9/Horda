// Command horda runs the queue simulator and its attackers.
package main

import (
	"fmt"
	"io"
	"os"
)

const usage = `usage: horda <command>

commands (none implemented yet, see PLAN.md):
  run      run the simulator with an attacker
  replay   show the timeline of a saved run
  shrink   remove unnecessary faults from a saved run
  bench    compare attackers
  serve    run the queue over HTTP
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is separate from main so tests can call it without starting a process.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "run", "replay", "shrink", "bench", "serve":
		fmt.Fprintf(stderr, "horda %s: not implemented yet\n", args[0])
		return 1
	default:
		fmt.Fprintf(stderr, "horda: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}
