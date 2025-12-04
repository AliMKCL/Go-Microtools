package main

/*
This is a web crowler detecting dead and active links, working on a specific test web page designed for this task.
There is no rate limiting, or other structural rules implemented to work on actual websites.
That part is done by existing frameworks, this is just a test / learning project.
*/

/*
Learnings:
1) Plan on paper your channels, goroutine workflow etc.
2) The most difficult part is deciding when to close the channel, if multiple goroutines are present.
*/

import (
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"golang.org/x/net/html"
)

var seedURL = "https://scrape-me.dreamsofcode.io/" // Root URL (Demo website specifically for this project), but code is 100% mine.
var baseHost = getHost(seedURL)

var (
	unvisitedQueue    = make(chan string, 50) // Links sit on the buffer until a receiver is ready. Otherwise causes problems with low workers.
	visitedURLs       = map[string]bool{seedURL: true}
	deadLinks         []string
	activeLinks       []string
	deadLinkMutex     sync.Mutex
	activeLinksMutex  sync.Mutex
	visitedMutex      sync.Mutex
	maxWorkers        = 5
	inWaiting         int // To mark how many url's are currently waiting to be processed.
	inWaitingMutex    sync.Mutex
	sendingInProgress int // To mark if currently a goroutine is sending to the channel.
)

// Contains the main parsing logic. Parsing itself handled in other functions.
func main() {
	var wg sync.WaitGroup
	addWork()
	go func() {
		unvisitedQueue <- seedURL
	}()

	// Have a total of "maxWorkers" workers
	for i := range maxWorkers {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			// Each worker cycles work until no urls left
			for urlToWork := range unvisitedQueue {
				worker(urlToWork, unvisitedQueue, &wg, baseHost)
				completeWork()
			}
			fmt.Println("Shutting down worker id: ", workerID)
		}(i)
	}

	go func() {
		for {
			// Didn't use addWork as sendingInProgress needs access directly at the same time as inWaiting.
			inWaitingMutex.Lock()
			count := inWaiting
			sending := sendingInProgress
			inWaitingMutex.Unlock()

			if count == 0 && sending == 0 {
				close(unvisitedQueue)
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()

	wg.Wait()

	fmt.Println("\n\n Dead links:")
	for _, link := range deadLinks {
		fmt.Println(link)
	}

	fmt.Println("\n\n Active links:")
	for _, link := range activeLinks {
		fmt.Println(link)
	}

}

// Contains the workflow of worker working on each URL individually.
func worker(workURL string, ch chan string, wg *sync.WaitGroup, allowedBase string) {
	foundLinks := crawlAndParse(workURL, allowedBase)

	for _, link := range foundLinks {
		visitedMutex.Lock()
		if !visitedURLs[link] {
			visitedURLs[link] = true
			visitedMutex.Unlock()

			inWaitingMutex.Lock()
			inWaiting++
			sendingInProgress++ // Again, these 2 need access directly at the same time.
			inWaitingMutex.Unlock()

			ch <- link

			inWaitingMutex.Lock()
			sendingInProgress--
			inWaitingMutex.Unlock()
		} else {
			visitedMutex.Unlock()
		}
	}

}

// Helper function to reduce code when increasing number of waiting URLs
func addWork() {
	inWaitingMutex.Lock()
	inWaiting++
	inWaitingMutex.Unlock()
}

// Helper function to reduce code when decreasing number of waiting URLs
func completeWork() {
	inWaitingMutex.Lock()
	inWaiting--
	inWaitingMutex.Unlock()
}

// Fetching and getting web pages from URL
func crawlAndParse(urlToCrawl string, allowedHost string) []string {
	// Returns httpResponse, error
	res, err := http.Get(urlToCrawl) // https://pkg.go.dev/net/http#Response ("type Response" section for response format)
	if err != nil {
		fmt.Println("Error opening root website")
		return []string{}
	}
	defer res.Body.Close() // Always close the response body to prevent resource leaks

	if res.StatusCode >= 400 && res.StatusCode <= 599 {
		fmt.Printf("Dead link found: %v\n", urlToCrawl)

		deadLinkMutex.Lock()
		deadLinks = append(deadLinks, urlToCrawl)
		deadLinkMutex.Unlock()

		return []string{}
	}

	activeLinksMutex.Lock()
	activeLinks = append(activeLinks, urlToCrawl)
	activeLinksMutex.Unlock()

	root, err := html.Parse(res.Body) // root is of type "html.Node"
	if err != nil {
		fmt.Println("Error parsing HTML body")
		return []string{}
	}

	fmt.Printf("%T", root)

	var foundLinks []string
	FindLinks(root, &foundLinks, urlToCrawl, allowedHost) // Input a pointer to the slice
	return foundLinks
}

// Parses a webpage for its links
func FindLinks(n *html.Node, links *[]string, baseURL string, allowedHost string) { // Input is the value pointed to by link
	if n.Type == html.ElementNode && n.Data == "a" {
		for _, attr := range n.Attr {
			if attr.Key == "href" {
				absoluteURL := ToAbsoluteURL(attr.Val, baseURL)
				linkHost := getHost(absoluteURL)
				if linkHost == allowedHost {
					*links = append(*links, absoluteURL)
				}
				break
			}

		}
	}

	// Uses DFS to search all nodes recursively.
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		FindLinks(c, links, baseURL, allowedHost)
	}
}

// Converts a URL to its absolute URL, from a relative and base URL.
func ToAbsoluteURL(relativeLink string, baseURL string) string {
	base, err := url.Parse(baseURL)
	if err != nil {
		fmt.Println("Error parsing baseURL")
	}

	rel, err := url.Parse(relativeLink)
	if err != nil {
		fmt.Println("Error parsing relative link")
	}
	fmt.Printf("Base: %v\n", base)
	fmt.Printf("Relative: %v\n", rel)
	fmt.Println("")

	// https://pkg.go.dev/net/url#URL.ResolveReference	Uses a base and relative url to create an absolute url.
	absoluteURL := base.ResolveReference(rel)
	return absoluteURL.String()
}

// Gets the host section of a url
func getHost(inputURL string) string {
	res, err := url.Parse(inputURL)
	if err != nil {
		return ""
	}

	return res.Host
}
