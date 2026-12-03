package normalizer

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
)

func GetText(phtml string) (string, error) {
	doc, err := html.Parse(strings.NewReader(phtml))

	if err != nil {
		return "", err
	}

	b := &strings.Builder{}

	for d := range doc.Descendants() {

		if d.Type == html.TextNode {

			var skipPattern = []string{
				"iframe",
				"script",
				"style",
				"body",
				"head",
			}

			if slices.Index(skipPattern, d.Parent.Data) != -1 {
				continue
			}

			td := strings.TrimSpace(d.Data)

			if td == "" {
				continue
			}

			b.WriteString(td)
			b.WriteByte('\n')
		}
	}

	return b.String(), nil
}

type NormalizedURL struct {
	URL     string
	Content string
}
