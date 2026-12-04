package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/fatih/color"
)

func parseFlags() StatusLineOptions {
	opts := DefaultOptions()
	flag.BoolVar(&opts.Show5h, "show-5h", opts.Show5h, "show 5-hour quota usage percentage")
	flag.BoolVar(&opts.Show7d, "show-7d", opts.Show7d, "show 7-day quota usage percentage")
	flag.BoolVar(&opts.ShowPace, "show-pace", opts.ShowPace, "show pace delta indicator")
	flag.BoolVar(&opts.Show5hReset, "show-5h-reset", opts.Show5hReset, "show 5-hour reset countdown")
	flag.BoolVar(&opts.Show7dReset, "show-7d-reset", opts.Show7dReset, "show 7-day reset countdown")
	flag.StringVar(&opts.PaceWindow, "pace-window", opts.PaceWindow, "window for pace delta: 5h or 7d")
	flag.Parse()

	if opts.PaceWindow != "5h" && opts.PaceWindow != "7d" {
		fmt.Fprintf(os.Stderr, "invalid --pace-window %q: must be \"5h\" or \"7d\"\n", opts.PaceWindow)
		os.Exit(2)
	}

	return opts
}

func main() {
	color.NoColor = false

	opts := parseFlags()

	var event StatusHookEvent
	if err := json.NewDecoder(os.Stdin).Decode(&event); err != nil {
		fmt.Fprintf(os.Stderr, "Error decoding event JSON: %v\n", err)
		os.Exit(1)
	}

	statusLine, err := NewStatusLineFromEvent(&event, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating status line: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(statusLine.String())
}
