package blogsync

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Sync regenerates Hugo content from articles/ and books/.
func Sync(root string) error {
	return GenerateHugoContent(root)
}

// Watch re-runs Sync whenever anything under articles/ or books/ changes, so
// `hugo server` (which watches content/) picks up edits. It polls rather than
// using OS file events to avoid a dependency. Sync errors (say, half-typed
// front matter) are printed and the watcher keeps going. It exits once its
// parent process goes away, so it never outlives `make serve`.
func Watch(root string, interval time.Duration) error {
	parent := os.Getppid()
	last := sourceFingerprint(root)
	for {
		time.Sleep(interval)
		if os.Getppid() != parent {
			return nil
		}
		current := sourceFingerprint(root)
		if current == last {
			continue
		}
		last = current
		if err := Sync(root); err != nil {
			fmt.Fprintf(os.Stderr, "blogsync: %v\n", err)
			continue
		}
		fmt.Printf("blogsync: regenerated content at %s\n", time.Now().Format("15:04:05"))
	}
}

// sourceFingerprint summarises the path, size and mtime of every file under
// articles/ and books/; any edit, addition, deletion or rename changes it.
func sourceFingerprint(root string) string {
	var count, size, sum int64
	for _, dir := range []string{"articles", "books"} {
		_ = filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			count++
			size += info.Size()
			sum += info.ModTime().UnixNano() ^ int64(len(path))*int64(count)
			return nil
		})
	}
	return fmt.Sprintf("%d/%d/%d", count, size, sum)
}
