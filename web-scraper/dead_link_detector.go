package main

// This is a dead link detector, working on a specific test web page designed for this task.
// Aim: Scrapes a web page. Returns proper status code if page times out or is unavailable.

/* Algorithm pseudocode
initialize Queue
enqueue SeedURL

while Queue is not empty:
    URL = Pop element from Queue
    Page = Visit(URL)
    Links = ExtractLinks(Page)
    Enqueue Links on Queue


Basic explanation:
- Link finding on a page: DFS
- Choosing link and parsing it: BFS
*/

import (
	"fmt"
	"net/http"
	"net/url"

	"golang.org/x/net/html"
)

var deadLinks []string

// Contains the main parsing logic. Parsing itself handled in other functions.
func main() {
	seedURL := "https://scrape-me.dreamsofcode.io/" // Root URL
	baseHost := getHost(seedURL)

	// Queue setup
	unvisitedQueue := []string{seedURL}           // Initialize an unvisitedQueue with starting point seedURL
	visitedURLs := map[string]bool{seedURL: true} // Initialize a map of visitedURLs with starting point seedURL

	for len(unvisitedQueue) > 0 {
		// Modify the queue
		urlToCrawl := unvisitedQueue[0]
		unvisitedQueue = unvisitedQueue[1:]

		newLinks := crawlAndParse(urlToCrawl, baseHost)

		// Add all new links to the visited links map
		for _, link := range newLinks {
			if !visitedURLs[link] {
				visitedURLs[link] = true
				unvisitedQueue = append(unvisitedQueue, link)
				fmt.Println(link)
			}
		}
		visitedURLs[urlToCrawl] = true
	}
	//fmt.Println(visitedURLs)
	fmt.Println("\n\n Dead links:")
	//fmt.Println(deadLinks)
	for _, link := range deadLinks {
		fmt.Println(link)
	}
}

// Fetching and getting web pages from link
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
		deadLinks = append(deadLinks, urlToCrawl)
		return []string{}
	}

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

// FindLinks appends to the foundLinks slice accross recursive calls.
// Therefore a pointer is needed to modify the same underlying slice.
// Without pointers, each recursive call would work on a copy of the slice, which wouldn't work.

// Parsing a webpage for its links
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

func getHost(inputURL string) string {
	res, err := url.Parse(inputURL)
	if err != nil {
		return ""
	}

	return res.Host
}
