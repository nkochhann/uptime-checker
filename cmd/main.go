package main

import (
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

func main() {

	var args []string = slices.Clone(os.Args[1:])
	var urls []string
	var flags []string

	for _, v := range args {

		if string(v[0]) == "-" {
			flags = append(flags, v)
			continue
		}

		urls = append(urls, v)

	}

	for i, v := range urls {

		var s = time.Now()

		var r, err = http.Get(v)
		if err != nil {
			fmt.Println(err)
		}

		var msf float32 = 1000 * 1000;
		var rt  = float32(time.Since(s)) / msf

		fmt.Printf("%d. %s: [%s] %d - %dms\n", i+1, v, strings.Split(r.Status, " ")[1], r.StatusCode, int(rt))
	}

}
