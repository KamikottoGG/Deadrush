# URL Text Scraper & Bundler (`deadrush`)

A lightweight Go CLI utility for concurrently fetching web pages, extracting clean text from HTML, and saving the output either as individual `.txt` files or as a single bundled file (`output.txt`).

## Features

* **Concurrent scraping** with a configurable worker limit (`--max-workers`).
* **Clean text extraction** via `golang.org/x/net/html` (strips `script`, `style`, `iframe`, `head`, `body`, and empty text nodes).
* **Two output modes:**
    * Separate `.txt` file per URL;
    * Single `output.txt` bundle with file separators and metadata headers (`--one-file`).
* **Concurrent file writes** powered by `golang.org/x/sync/errgroup`.

## Installation & Usage

Requires **Go 1.27+**.

```bash
git clone <repository-url>
cd <repository-dir>
go mod tidy
```

### Examples

Save each URL into a separate `.txt` file:

```bash
go run ./cmd/main \
  --links [https://example.com/page1](https://example.com/page1) [https://example.com/page2](https://example.com/page2) \
  --output-dir ./parsed \
  --max-workers 10 \
  --timeout 10
```

Bundle all extracted pages into `./parsed/output.txt`:

```bash
go run ./cmd/main \
  --links [https://example.com/page1](https://example.com/page1) [https://example.com/page2](https://example.com/page2) \
  --output-dir ./parsed \
  --one-file
```

Print CLI usage help:

```bash
go run ./cmd/main --help
```

## CLI Flags

* `--help` — display help information and exit.
* `--links <url1> <url2> ...` — space-separated list of URLs to parse (stops reading links when the next `--` flag is encountered).
* `--output-dir <path>` — target directory for output files (required unless `--help` is passed).
* `--max-workers <int>` — maximum number of concurrent workers (default: `10`).
* `--timeout <int>` — HTTP request timeout in seconds (default: `10`).
* `--one-file` — merge all parsed content into a single `output.txt` file instead of separate files.

## Project Structure

* `cmd/main/main.go` — entry point, CLI argument parsing, execution orchestration, and output saving.
* `cmd/help/run.go` — CLI help message formatter.
* `internal/args/` — flag parsing and URL validation (`parser.go`, `types.go`).
* `internal/parser/` — HTTP client requests, semaphore-bounded concurrent fetching (`web.go`), and file/bundle persistence (`file.go`, `types.go`).
* `internal/normalizer/` — HTML-to-text extraction and output filename sanitization (`html.go`, `file.go`).
* `internal/util/help.go` — placeholder utility package.

## Known Limitations

* In `ConcurrentParse`, if `ParseURLContent` fails, the error is logged to stdout without an early `return`, causing an empty string to be passed into `normalizer.GetText`.
* Output ordering in the resulting slice and `output.txt` depends on network response times and goroutine scheduling.
* `cmd/help/run.go` is slightly out of sync with `internal/args/parser.go` (missing `--timeout` and `--one-file` descriptions).