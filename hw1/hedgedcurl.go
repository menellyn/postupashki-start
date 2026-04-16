package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type result struct {
	resp *http.Response
	err  error
}

func ParseFlagsAndArgs() (bool, int, []string, error) {
	var help bool
	var timeout int
	var err error = nil

	flag.BoolVar(&help, "h", false, "Help")
	flag.BoolVar(&help, "help", false, "Help")
	flag.IntVar(&timeout, "t", 15, "Set a timeout")
	flag.IntVar(&timeout, "timeout", 15, "Set a timeout")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: hedgedcurl [options] <url1> <url2> ...\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		fmt.Fprintf(os.Stderr, "  -t, --timeout SECONDS   request timeout in seconds (default: %d)\n", timeout)
		fmt.Fprintf(os.Stderr, "  -h, --help              show this help\n")
	}

	flag.Parse()
	urls := flag.Args()

	if flag.NArg() == 0 && !help {
		err = errors.New("There is no url")
	}

	return help, timeout, urls, err
}

func GetResponse(client *http.Client, url string, ch chan<- result) {
	response, err := client.Get(url)
	ch <- result{resp: response, err: err}
}

func PrintResponse(resp *http.Response) error {
	defer resp.Body.Close()

	fmt.Printf("HTTP/%d.%d %s\n",
		resp.ProtoMajor,
		resp.ProtoMinor,
		resp.Status,
	)

	for k, v := range resp.Header {
		for _, val := range v {
			fmt.Printf("%s: %s\n", k, val)
		}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	fmt.Print(string(body))
	return nil
}

func main() {
	help, timeout, urls, err := ParseFlagsAndArgs()

	if err != nil {
		log.Fatal(err)
	}

	if help {
		flag.Usage()
		os.Exit(0)
	}

	ch := make(chan result, len(urls))
	client := &http.Client{
		Timeout: time.Duration(timeout) * time.Second,
	}

	for _, url := range urls {
		go GetResponse(client, url, ch)
	}

	timeoutCh := time.After(time.Duration(timeout) * time.Second)

	errorsCount := 0

	for i := 0; i < len(urls); i++ {
		select {
		case res := <-ch:
			if res.err != nil {
				errorsCount++
				continue
			}

			if err := PrintResponse(res.resp); err != nil {
				log.Fatal(err)
			}
			return

		case <-timeoutCh:
			fmt.Println("Request timeout")
			os.Exit(228)
		}
	}

	if errorsCount == len(urls) {
		fmt.Println("All requests failed")
		os.Exit(1)
	}

}
