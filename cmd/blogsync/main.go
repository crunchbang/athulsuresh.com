package main

import (
	"fmt"
	"os"
	"time"

	"github.com/crunchbang/athulsuresh.com/internal/blogsync"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "blogsync: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	command := "sync"
	if len(args) > 0 {
		command = args[0]
	}

	switch command {
	case "sync":
		return blogsync.Sync(".")
	case "watch":
		return blogsync.Watch(".", 500*time.Millisecond)
	case "check-urls":
		return blogsync.CheckURLs(".")
	case "record-urls":
		return blogsync.RecordURLs(".")
	case "fetch-book-covers":
		return blogsync.FetchBookCovers(".")
	case "import-goodreads":
		return blogsync.ImportGoodreads(".", "")
	default:
		return fmt.Errorf("unknown command %q", command)
	}
}
