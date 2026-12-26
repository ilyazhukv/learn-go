package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"sync"
	"time"
)

func main() {
	fUrl := flag.String("url", "http://127.0.0.1:8080", "url for load")
	fNumber := flag.Int("number", 5, "number of requests")
	fCuncurrency := flag.Int("concurrency", 1, "number of concurrency")
	fTimeout := flag.Duration("timeout", 5000*time.Millisecond, "timeout miliseconds")
	flag.Parse()

	if *fNumber <= 0 || *fCuncurrency <= 0 {
		log.Fatalln("number and concurrency must be greater 0")
	}

	tasks := make(chan int, *fNumber)
	results := make(chan time.Duration, *fNumber)
	client := &http.Client{Timeout: *fTimeout}
	begin := time.Now()
	var wg sync.WaitGroup

	for worker := range *fCuncurrency {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for range tasks {
				start := time.Now()
				resp, err := client.Get(*fUrl)
				if err != nil {
					log.Println(err)
					continue
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				results <- time.Since(start)
			}
		}(worker)
	}

	for i := range *fNumber {
		tasks <- i
	}

	close(tasks)
	wg.Wait()
	close(results)

	elapsed := time.Since(begin)

	var times []time.Duration
	for result := range results {
		times = append(times, result)
	}

	slices.Sort(times)

	times_len := len(times)
	rps := float64(*fNumber) / elapsed.Seconds()
	goodput := float64(times_len) / elapsed.Seconds()
	p50 := times_len * 50 / 100
	p95 := times_len * 95 / 100
	p99 := times_len * 99 / 100
	failed := *fNumber - times_len

	fmt.Printf("Requests: %d OK: %d Failed: %d\n", *fNumber, times_len, failed)
	fmt.Printf("Elapsed: %v\n", elapsed.Round(time.Millisecond))
	if times_len != 0 {
		fmt.Printf("RPS: %.1f Goodput: %.1f\nP50: %v\nP95: %v\nP99: %v\n", rps, goodput, times[p50], times[p95], times[p99])
	}
}
