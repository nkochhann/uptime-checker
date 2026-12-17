package main

import (
	"fmt"
	"os"
	"slices"
	"uptime-checker/internal/argsparser"
	"uptime-checker/internal/checker"
	"uptime-checker/internal/pmeter"
)

func main() {

	var args []string = slices.Clone(os.Args[1:])
	var urls []string
	var flags = make(map[string]string)

	// --times
	var times int = 1
	// --parallel
	var parallel bool = false

	argsparser.Parse(args, &urls, flags)
	argsparser.VerifyFlags(flags, &times, &parallel)

	ptime := pmeter.Measure(func() {
		if parallel {
			checker.CheckAsync(urls, times)
		} else {
			checker.CheckSync(urls, times)
		}
	}, "s")

	fmt.Printf("Urls checked in %.2fs\n", ptime)
}