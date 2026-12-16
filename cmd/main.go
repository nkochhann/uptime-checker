package main

import (
	"fmt"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func main() {

	var args []string = slices.Clone(os.Args[1:])
	var urls []string
	var flags = make(map[string]string)

	// Flags -> --parallel --times
	var times int = 1
	//var parallel bool = false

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

			times = i;
		}
	}

	// if v, ok := flags["times"]; ok {
	// 	if v.(bool) != false {
	// 		parallel = true
	// 	}
	// }

	for i, v := range urls {

		fmt.Printf("%d. %s:\n", i+1, v)

		for j := 0; j < times; j++ {
			s := time.Now()

			r, err := http.Get(v)
			if err != nil {
				fmt.Println(err)
			}

			t := time.Since(s)

			var msf float32 = 1000 * 1000
			rt := float32(t) / msf

			fmt.Printf("        [%s] %d - %dms\n", strings.Split(r.Status, " ")[1], r.StatusCode, int(rt))
		}

	}

}
