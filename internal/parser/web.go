package parser

import (
	"deadrush/internal/normalizer"
	"fmt"
	"io"
	"net/http"
	"sync"
)

func ParseURLContent(url string, c *http.Client) (ParsedLink, error) {
	var p ParsedLink
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return p, err
	}

	resp, err := c.Do(req)
	if err != nil {
		return p, err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Println("error closing body")
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return p, fmt.Errorf("invalid status code: %d", resp.StatusCode)
	}

	bytes, err := io.ReadAll(resp.Body)

	if err != nil {
		return p, err
	}

	return ParsedLink{
		Url:     url,
		Content: string(bytes),
	}, nil
}

func ConcurrentParse(links []string, workers int, c *http.Client) []normalizer.NormalizedURL {

	out := make(chan normalizer.NormalizedURL)
	if workers < 1 {
		workers = 1
	}
	semaphore := make(chan struct{}, workers)

	var wg sync.WaitGroup
	for _, link := range links {
		wg.Go(func() {
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			respHTML, err := ParseURLContent(link, c)

			if err != nil {
				fmt.Printf("Error parsing %s: %s\n", link, err)
				return
			}

			text, err := normalizer.GetText(respHTML.Content)

			if err != nil {
				fmt.Printf("Error parsing %s: %s\n", link, err)
				return
			}

			out <- normalizer.NormalizedURL{
				Content: text,
				URL:     link,
			}
		})

	}

	go func() {
		wg.Wait()
		close(out)
	}()

	var res []normalizer.NormalizedURL

	for u := range out {

		res = append(res, u)
	}

	return res
}
