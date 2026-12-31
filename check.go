package main

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Result is what we learned about one URL.
type Result struct {
	URL  string
	Code int
	Took time.Duration
	Err  error
}

// Up reports whether the site answered with a code below 400.
func (r Result) Up() bool {
	return r.Err == nil && r.Code < 400
}

// String formats the result as one aligned line of the report.
func (r Result) String() string {
	status := "DOWN"
	if r.Up() {
		status = "UP"
	}
	detail := fmt.Sprint(r.Code)
	if r.Err != nil {
		detail = reason(r.Err)
	}
	ms := r.Took.Milliseconds()
	return fmt.Sprintf("%-4s  %-18s  %5dms  %s", status, detail, ms, r.URL)
}

// reason turns an error into a few words for the report.
func reason(err error) string {
	var netErr net.Error
	switch {
	case errors.As(err, &netErr) && netErr.Timeout():
		return "timeout"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "connection refused"
	}
	return err.Error()
}

// parseURLs returns one URL per line, skipping blank lines and # comments.
func parseURLs(text string) []string {
	var urls []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	return urls
}

// readURLs reads the URL list from a file.
func readURLs(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read url list: %w", err)
	}
	return parseURLs(string(data)), nil
}

// check sends one GET request and times it.
func check(client *http.Client, url string) Result {
	start := time.Now()
	resp, err := client.Get(url)
	took := time.Since(start)
	if err != nil {
		return Result{URL: url, Took: took, Err: err}
	}
	resp.Body.Close()
	return Result{URL: url, Code: resp.StatusCode, Took: took}
}

// checkAll checks every URL and returns the results in input order.
// Each goroutine writes only its own slot of the slice, so no lock is needed.
func checkAll(client *http.Client, urls []string, seq bool) []Result {
	results := make([]Result, len(urls))
	if seq {
		for i, url := range urls {
			results[i] = check(client, url)
		}
		return results
	}
	var wg sync.WaitGroup
	for i, url := range urls {
		wg.Go(func() {
			results[i] = check(client, url)
		})
	}
	wg.Wait()
	return results
}
