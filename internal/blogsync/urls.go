package blogsync

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// PublishedURLsFile lists every URL the site has ever published, one per
// line. URLs must never change, so `make check` fails if any of them is
// missing from the build, and `make ship` records new ones.
const PublishedURLsFile = "published-urls.txt"

const publishedURLsHeader = `# Every URL this site has published. Published URLs must never change.
# make check fails if one of these is missing from the build; make ship adds new ones.
# If a removal really is intentional, delete its line here.
`

// CheckURLs reports an error if any recorded URL is missing from public/.
func CheckURLs(root string) error {
	recorded, err := readPublishedURLs(root)
	if err != nil {
		return err
	}
	built, err := builtURLs(root)
	if err != nil {
		return err
	}
	var missing []string
	for _, url := range recorded {
		if !built[url] {
			missing = append(missing, url)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("these published URLs are missing from the build:\n  %s\n"+
			"Published URLs must never change. Restore them (check the url in the article's front matter), "+
			"or, if removing them is intentional, delete their lines from %s",
			strings.Join(missing, "\n  "), PublishedURLsFile)
	}
	return nil
}

// RecordURLs adds any URL in public/ that isn't recorded yet to the list.
func RecordURLs(root string) error {
	recorded, err := readPublishedURLs(root)
	if err != nil {
		return err
	}
	built, err := builtURLs(root)
	if err != nil {
		return err
	}
	all := map[string]bool{}
	for _, url := range recorded {
		all[url] = true
	}
	added := 0
	for url := range built {
		if !all[url] {
			all[url] = true
			added++
		}
	}
	if added == 0 && len(recorded) > 0 {
		return nil
	}
	urls := make([]string, 0, len(all))
	for url := range all {
		urls = append(urls, url)
	}
	sort.Strings(urls)
	content := publishedURLsHeader + strings.Join(urls, "\n") + "\n"
	return os.WriteFile(filepath.Join(root, PublishedURLsFile), []byte(content), 0o644)
}

func readPublishedURLs(root string) ([]string, error) {
	file, err := os.Open(filepath.Join(root, PublishedURLsFile))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var urls []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			urls = append(urls, line)
		}
	}
	return urls, scanner.Err()
}

// builtURLs returns the URLs of the pages and feeds in public/. Pagination
// pages (/page/N/) are skipped: they shift as content grows and nobody links
// to them.
func builtURLs(root string) (map[string]bool, error) {
	public := filepath.Join(root, "public")
	if _, err := os.Stat(public); err != nil {
		return nil, fmt.Errorf("no build found in public/; run make build first: %w", err)
	}
	urls := map[string]bool{}
	err := filepath.WalkDir(public, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		ext := filepath.Ext(path)
		if ext != ".html" && ext != ".xml" {
			return nil
		}
		rel, err := filepath.Rel(public, path)
		if err != nil {
			return err
		}
		url := "/" + filepath.ToSlash(rel)
		url = strings.TrimSuffix(url, "index.html") // /notes/x/index.html -> /notes/x/
		if strings.Contains(url, "/page/") {
			return nil
		}
		urls[url] = true
		return nil
	})
	return urls, err
}
