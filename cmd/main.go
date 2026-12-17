package main

import (
	"fmt"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

func check(url string) (string, int, int64, error) {
	rs := time.Now()

	r, err := http.Get(url)
	if err != nil {
		return "", 0, 0, err
	}

	rt := time.Since(rs).Milliseconds()
	r.Body.Close()

	return strings.Split(r.Status, " ")[1], r.StatusCode, rt, err
}

func checkSync(urls []string, times int) {
	for i, v := range urls {
		for range times {
			status, code, rt, err := check(v)
			if err != nil {
				fmt.Println(err)
				continue
			}
			fmt.Printf("%d. %s: [%s] %d - %dms\n", i+1, v, status, code, rt)
		}
	}
}

func checkAsync(urls []string, times int, wg *sync.WaitGroup) {
	for i, v := range urls {
		for range times {
			wg.Add(1)
			go func() {
				defer wg.Done()
				status, code, rt, err := check(v)
				if err != nil {
					fmt.Println(err)
					return
				}
				fmt.Printf("%d. %s: [%s] %d - %dms\n", i+1, v, status, code, rt)
			}()
		}
	}
}

func main() {

	var args []string = slices.Clone(os.Args[1:])
	var urls []string
	var flags = make(map[string]string)

	// Flags -> --parallel --times
	var times int = 1
	var parallel bool = false

	for _, v := range args {

		if string(v[0]) == "-" {
			rCmd := strings.Replace(v, "-", "", -1)
			cmd, val, ok := strings.Cut(rCmd, "=")

			if !ok {
				cmd = rCmd
				val = ""
			}

			flags[cmd] = val
			continue
		}

		urls = append(urls, v)

	}

	if v, ok := flags["times"]; ok {
		if v != "" {
			i, err := strconv.Atoi(v)
			if err != nil {
				fmt.Println(err)
			}

			times = i
		}
	}

	if v, ok := flags["parallel"]; ok {
		if v != "false" {
			parallel = true
		}
	}

	start := time.Now()

	if parallel {
		var wg sync.WaitGroup
		checkAsync(urls, times, &wg)
		wg.Wait()
	} else {
		checkSync(urls, times)
	}

	finish := time.Since(start).Seconds()
	fmt.Printf("Urls checked in %.2fms\n", finish)
}