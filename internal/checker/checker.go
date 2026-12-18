package checker

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"uptime-checker/internal/pmeter"
)

func check(mt *monitorTask) *monitorResponse {
	var (
		r   *http.Response
		err error
	)

	rt := pmeter.Measure(func() {
		r, err = http.Get(mt.url)
	}, "ms")

	if err != nil {
		return newMonitorResponse(mt.id, mt.url, "", 0, 0, err)
	}

	r.Body.Close()

	status := strings.Split(r.Status, " ")[1]
	code := r.StatusCode

	return newMonitorResponse(mt.id, mt.url, status, code, int64(rt), nil)
}

func CheckSync(urls []string, times int) {
	for i, v := range urls {
		for range times {
			mt := newMonitorTask(i+1, v)
			mr := check(mt)
			if mr.err != nil {
				fmt.Println(mr.err)
				continue
			}
			fmt.Printf("%d. %s: [%s] %d - %dms\n", mr.id, mr.url, mr.status, mr.code, mr.rt)
		}
	}
}

func CheckAsync(ctx context.Context, urls []string, times int) {
	numJobs := len(urls) * times
	jobs := make(chan *monitorTask, numJobs)
	results := make(chan *monitorResponse, numJobs)

	wp := newWorkerPool(8, jobs, results, check)
	wp.start(ctx)

	for i, v := range urls {
		for range times {
			mt := newMonitorTask(i+1, v)
			jobs <- mt
		}
	}

	close(jobs)
	wp.wait()
	close(results)

	for mr := range results {
		fmt.Printf("%d. %s: [%s] %d - %dms\n", mr.id, mr.url, mr.status, mr.code, mr.rt)
	}
}
