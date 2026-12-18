package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"uptime-checker/internal/argsparser"
	"uptime-checker/internal/checker"
	"uptime-checker/internal/pmeter"
)

func main() {

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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
			checker.CheckAsync(ctx, urls, times)
		} else {
			checker.CheckSync(urls, times)
		}
	}, "s")

	fmt.Printf("Urls checked in %.2fs\n", ptime)
}