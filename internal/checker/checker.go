package checker

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"uptime-checker/internal/pmeter"
)

func check(url string) (string, int, int64, error) {
	var (
		r   *http.Response
		err error
	)

	rt := pmeter.Measure(func() {
		r, err = http.Get(url)
	}, "ms")

	if err != nil {
		return "", 0, 0, err
	}

	r.Body.Close()

	return strings.Split(r.Status, " ")[1], r.StatusCode, int64(rt), nil
}

func CheckSync(urls []string, times int) {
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

func CheckAsync(urls []string, times int) {
	var wg sync.WaitGroup

	for i, v := range urls {
		for range times {
			wg.Go(func() {
				status, code, rt, err := check(v)
				if err != nil {
					fmt.Println(err)
					return
				}
				fmt.Printf("%d. %s: [%s] %d - %dms\n", i+1, v, status, code, rt)
			})
		}
	}
	wg.Wait()
}
