package npmpropagation

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// NPM asks the registry through the npm CLI, then fetches tarballs over HTTP.
type NPM struct {
	// Dir is where npm runs; Args are added to every call (--registry <url>).
	Dir  string
	Args []string
	// Output runs a command and returns its stdout.
	Output func(dir string, argv []string) (string, error)
	// Head is the HTTP client for tarballs; a 15 s client when nil.
	Head *http.Client
}

// Lookup reads version and dist.tarball with `npm view --prefer-online`, so
// the cache of the machine cannot answer for the registry.
func (n NPM) Lookup(name, version string) (bool, string) {
	argv := append([]string{"npm", "view", name + "@" + version, "version", "dist.tarball", "--json", "--prefer-online"}, n.Args...)
	out, err := n.Output(n.Dir, argv)
	if err != nil || strings.TrimSpace(out) == "" {
		return false, ""
	}
	type view struct {
		Version string `json:"version"`
		Tarball string `json:"dist.tarball"`
	}
	// npm prints one object, or an array of them when the registry answers
	// with more than one document (an Azure Artifacts feed with upstreams).
	var many []view
	if json.Unmarshal([]byte(out), &many) != nil {
		var one view
		if json.Unmarshal([]byte(out), &one) != nil {
			return false, ""
		}
		many = []view{one}
	}
	for _, got := range many {
		if got.Version == version {
			return true, got.Tarball
		}
	}
	return false, ""
}

// Fetchable asks for the tarball and accepts a 2xx answer. It sends a HEAD
// request; a registry that refuses HEAD (Azure Artifacts answers 405) is
// asked again with a GET of the first byte only, which answers 206.
func (n NPM) Fetchable(url string) bool {
	c := n.Head
	if c == nil {
		c = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := c.Head(url)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotImplemented {
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return false
		}
		req.Header.Set("Range", "bytes=0-0")
		if resp, err = c.Do(req); err != nil {
			return false
		}
		_ = resp.Body.Close()
	}
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

// RealClock is the wall clock.
type RealClock struct{}

// Now returns the current time.
func (RealClock) Now() time.Time { return time.Now() }

// Sleep pauses for d.
func (RealClock) Sleep(d time.Duration) { time.Sleep(d) }
