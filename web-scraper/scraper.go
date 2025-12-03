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
*/

import (
	"fmt"
	"net/http"

	"golang.org/x/net/html"
)

// Contains the main parsing logic. Parsing itself handled in other functions.
func main() {
	seedURL := "https://scrape-me.dreamsofcode.io/" // Root URL

	// Queue setup
	unvisitedQueue := []string{seedURL}           // Initialize an unvisitedQueue with starting point seedURL
	visitedURLs := map[string]bool{seedURL: true} // Initialize a map of visitedURLs with starting point seedURL

	for len(unvisitedQueue) > 0 {
		// Modify the queue
		urlToCrawl := unvisitedQueue[0]
		unvisitedQueue = unvisitedQueue[:1]

		newLinks := crawlAndParse(urlToCrawl)

		// Add all new links to the visited links map
		for _, link := range newLinks {
			if !visitedURLs[link] {
				visitedURLs[link] = true
				unvisitedQueue = append(unvisitedQueue, link)
			}
		}
		visitedURLs[urlToCrawl] = true
	}
}

// Fetching and getting web pages from link
func crawlAndParse(urlToCrawl string) []string {
	// Returns httpResponse, error
	res, err := http.Get(urlToCrawl) // https://pkg.go.dev/net/http#Response ("type Response" section for response format)
	if err != nil {
		fmt.Println("Error opening root website")
	}

	root, err := html.Parse(res.Body) // root is of type "html.Node"
	if err != nil {
		fmt.Println("Error parsing HTML body")
	}

	fmt.Printf("%T", root)

	var foundLinks []string
	FindLinks(root, &foundLinks, urlToCrawl)
	return foundLinks
}

// Parsing a webpage for its links
func FindLinks(n *html.Node, links *[]string, baseURL string) {

}
