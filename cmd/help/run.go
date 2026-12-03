package help

import (
	"fmt"
	"os"
	"text/tabwriter"
)

func Run() {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

	_, _ = fmt.Fprintln(w, "Deadrush usage:")
	_, _ = fmt.Fprintln(w, "  --help\tShow help information")
	_, _ = fmt.Fprintln(w, "  --links <urls>\tSpace-separated list of URLs to parse (required)")
	_, _ = fmt.Fprintln(w, "  --output-dir <path>\tOutput directory path for parsed files (required)")
	_, _ = fmt.Fprintln(w, "  --max-workers <int>\tMaximum number of concurrent workers (default: 10)")
	_, _ = fmt.Fprintln(w, "  --timeout <int>\tHTTP request timeout in seconds (default: 10)")
	_, _ = fmt.Fprintln(w, "  --one-file\tBundle all parsed pages into a single output.txt file")
	_, _ = fmt.Fprintln(w, "\nExample:")
	_, _ = fmt.Fprintln(w, "  deadrush --links https://example.com --output-dir ./parsed --one-file")

	_ = w.Flush()
}
