package main

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"sync"
)

type config struct {
	pages    map[string]PageData
	baseURL  *url.URL
	maxPages int
	mu       *sync.Mutex
	sem      chan struct{}
	wg       *sync.WaitGroup
}

func main() {
	args := os.Args[1:]
	if len(args) < 1 {
		fmt.Println("no website provided")
		os.Exit(1)
	}

	if len(args) > 3 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	rawBaseURL := args[0]
	args = args[1:]
	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("parse base url: %v\n", err)
		os.Exit(1)
	}

	maxConcurrency := 1
	maxPages := 0

	if len(args) != 0 {
		n, err := strconv.Atoi(args[0])
		args = args[1:]
		if err != nil {
			fmt.Printf("parse base url: %v\n", err)
			os.Exit(1)
		}

		maxConcurrency = n
	}

	if len(args) != 0 {
		n, err := strconv.Atoi(args[0])
		args = args[1:]
		if err != nil {
			fmt.Printf("parse base url: %v\n", err)
			os.Exit(1)
		}

		maxPages = n
	}

	c := config{
		baseURL:  baseURL,
		pages:    make(map[string]PageData),
		maxPages: maxPages,
		mu:       new(sync.Mutex),
		sem:      make(chan struct{}, maxConcurrency),
		wg:       new(sync.WaitGroup),
	}

	c.wg.Go(func() {
		c.crawlPage(rawBaseURL)
	})

	c.wg.Wait()

	err = writeJSONReport(c.pages, "report.json")
	if err != nil {
		fmt.Printf("write json report: %v\n", err)
		os.Exit(1)
	}
}

func (c *config) crawlPage(rawCurrentURL string) {
	c.sem <- struct{}{}
	defer func() {
		<-c.sem
	}()

	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("parse current url: %v\n", err)
		os.Exit(1)
	}

	if currentURL.Host != c.baseURL.Host {
		return
	}

	normalizedURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("normalize url: %v\n", err)
		os.Exit(1)
	}

	if !c.reservePageVisit(normalizedURL) {
		return
	}

	fmt.Printf("fetching %s...\n", rawCurrentURL)
	h, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Printf("get html: %v\n", err)
		os.Exit(1)
	}

	pageData := extractPageData(h, rawCurrentURL)
	c.savePageData(normalizedURL, pageData)

	for _, u := range pageData.OutgoingLinks {
		c.wg.Go(func() {
			c.crawlPage(u)
		})
	}
}

func (c *config) reservePageVisit(normalizedURL string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.maxPages != 0 && len(c.pages) >= c.maxPages {
		return false
	}

	if _, ok := c.pages[normalizedURL]; ok {
		return false
	}

	c.pages[normalizedURL] = PageData{}
	return true
}

func (c *config) savePageData(normalizedURL string, pageData PageData) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.pages[normalizedURL] = pageData
}

func getHTML(rawURL string) (string, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("create a request: %w", err)
	}

	req.Header.Set("User-Agent", "BootCrawler/1.0")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	if res.StatusCode >= 400 {
		return "", fmt.Errorf("fetch url: %d %s", res.StatusCode, res.Status)
	}

	contentType := res.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	if mediaType != "text/html" {
		return "", fmt.Errorf("want content type text/html, got %s", mediaType)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return "", fmt.Errorf("read response body: %w", err)
	}

	err = res.Body.Close()
	if err != nil {
		return "", fmt.Errorf("close response body: %w", err)
	}

	return string(body), nil
}
