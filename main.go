// Command sitecheck checks a list of websites and reports which are up.
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	timeout := flag.Duration("timeout", 2*time.Second, "time limit per site")
	seq := flag.Bool("seq", false, "check one site at a time")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: sitecheck [-seq] [-timeout 2s] urls.txt")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	urls, err := readURLs(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "sitecheck:", err)
		os.Exit(2)
	}
	if len(urls) == 0 {
		fmt.Fprintln(os.Stderr, "sitecheck: no URLs in", flag.Arg(0))
		os.Exit(2)
	}

	client := &http.Client{Timeout: *timeout}
	start := time.Now()
	results := checkAll(client, urls, *seq)
	elapsed := time.Since(start)

	up, down := 0, 0
	for _, r := range results {
		fmt.Println(r)
		if r.Up() {
			up++
		} else {
			down++
		}
	}
	fmt.Printf("%d up, %d down in %.2fs\n", up, down, elapsed.Seconds())
	if down > 0 {
		os.Exit(1)
	}
}
