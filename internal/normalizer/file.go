package normalizer

import "strings"

func FormatFileName(s string) string {

	s = strings.ReplaceAll(s, "https://", "")
	s = strings.ReplaceAll(s, "http://", "")
	s = strings.ReplaceAll(s, "/", ".")

	s = strings.ReplaceAll(s, ".html", "")

	return s + ".txt"
}
