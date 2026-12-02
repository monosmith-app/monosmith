package remotecache

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// ErrOutsideActions is returned by Open for a gha:// remote outside a GitHub
// Actions job: the cache service is reached only with the job's runtime token.
// A run then uses the local cache and says nothing, as on a developer's machine.
var ErrOutsideActions = errors.New("the GitHub Actions cache (gha://) is reached only inside a GitHub Actions job that exposes ACTIONS_RESULTS_URL and ACTIONS_RUNTIME_TOKEN")

// ghaVersion is the version every entry is stored under. The service keys an
// entry by its key and version, so smith's entries never meet actions/cache's.
const ghaVersion = "smith-cache-1" // words:literal

// ghaService is the path of the cache service's methods under ACTIONS_RESULTS_URL.
const ghaService = "twirp/github.actions.results.api.v1.CacheService/"

// ErrGHADelete is returned by Delete: GitHub removes Actions cache entries itself
// (after 7 days unused, or over 10 GB), and a person removes them on GitHub.
var ErrGHADelete = errors.New("smith does not delete GitHub Actions cache entries: GitHub removes them after 7 days unused or over the repository's limit; remove them sooner under Actions > Caches, or with gh cache delete")

// ghaStore is the cache of GitHub Actions (version 2 of its service): an entry
// is created, uploaded to a signed URL and finalised; it is read through a
// signed download URL. Entries cannot be replaced, which suits smith's objects:
// the same name always holds the same bytes.
type ghaStore struct {
	base, token, prefix string
	client              *http.Client
}

// InActions reports whether this process can reach the GitHub Actions cache.
//
// Parameters: getenv reads a variable.
// Returns: true when ACTIONS_RESULTS_URL and ACTIONS_RUNTIME_TOKEN are set.
func InActions(getenv func(string) string) bool {
	return getenv("ACTIONS_RESULTS_URL") != "" && getenv("ACTIONS_RUNTIME_TOKEN") != ""
}

// openGHA opens gha://[prefix] in a GitHub Actions job.
func openGHA(u *url.URL, client *http.Client) (ObjectStore, error) {
	if !InActions(os.Getenv) {
		return nil, ErrOutsideActions
	}
	base := os.Getenv("ACTIONS_RESULTS_URL")
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	return ghaStore{base: base, token: os.Getenv("ACTIONS_RUNTIME_TOKEN"), prefix: strings.Trim(u.Host+u.Path, "/"), client: client}, nil
}

func (s ghaStore) Describe() string { return "gha://" + s.prefix }

// key is the entry key of an object: smith's, under the remote's prefix.
func (s ghaStore) key(name string) string {
	if s.prefix != "" {
		return "smith/" + s.prefix + "/" + name
	}
	return "smith/" + name
}

// call runs one method of the cache service and decodes its JSON answer.
// conflict is true when the service says the entry exists already.
func (s ghaStore) call(method string, body map[string]any) (answer map[string]any, conflict bool, err error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, false, err
	}
	req, err := http.NewRequest(http.MethodPost, s.base+ghaService+method, bytes.NewReader(raw))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.token)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, false, withoutQuery(err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(data, &answer)
	switch {
	case resp.StatusCode == http.StatusConflict || field(answer, "code") == "already_exists":
		return answer, true, nil
	case resp.StatusCode == http.StatusNotFound || field(answer, "code") == "not_found":
		return nil, false, nil
	case resp.StatusCode != http.StatusOK:
		return nil, false, fmt.Errorf("GitHub Actions cache %s: %s %s", method, resp.Status, strings.TrimSpace(field(answer, "msg")))
	}
	return answer, false, nil
}

// field reads a string or boolean field, in the snake_case or camelCase the
// service may answer with; a boolean reads "true" or "".
func field(answer map[string]any, name string) string {
	camel := name
	for i := strings.IndexByte(camel, '_'); i >= 0 && i+1 < len(camel); i = strings.IndexByte(camel, '_') {
		camel = camel[:i] + strings.ToUpper(camel[i+1:i+2]) + camel[i+2:]
	}
	for _, k := range []string{name, camel} {
		switch v := answer[k].(type) {
		case string:
			return v
		case bool:
			if v {
				return "true"
			}
		}
	}
	return ""
}

// downloadURL is the signed URL of an object, "" when the cache lacks it.
func (s ghaStore) downloadURL(name string) (string, error) {
	key := s.key(name)
	answer, _, err := s.call("GetCacheEntryDownloadURL", map[string]any{"key": key, "restore_keys": []string{}, "version": ghaVersion})
	if err != nil || answer == nil || field(answer, "ok") != "true" {
		return "", err
	}
	if matched := field(answer, "matched_key"); matched != "" && matched != key {
		return "", nil
	}
	return field(answer, "signed_download_url"), nil
}

func (s ghaStore) Get(name string) ([]byte, bool, error) {
	target, err := s.downloadURL(name)
	if err != nil || target == "" {
		return nil, false, err
	}
	resp, err := s.client.Get(target)
	if err != nil {
		return nil, false, withoutQuery(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return nil, false, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, statusError(http.MethodGet, name, resp)
	}
	data, err := io.ReadAll(resp.Body)
	return data, err == nil, err
}

func (s ghaStore) Has(name string) (bool, error) {
	target, err := s.downloadURL(name)
	return target != "", err
}

// Put creates the entry, uploads it and finalises it. An entry that exists
// already is a success: it holds the same bytes.
func (s ghaStore) Put(name string, data []byte) error {
	key := s.key(name)
	answer, exists, err := s.call("CreateCacheEntry", map[string]any{"key": key, "version": ghaVersion})
	if err != nil || exists {
		return err
	}
	target := field(answer, "signed_upload_url")
	if field(answer, "ok") != "true" || target == "" {
		// Another job is writing the same entry, or the service refused it for
		// now: the object stays local, as when a write fails.
		return nil
	}
	req, err := http.NewRequest(http.MethodPut, target, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.ContentLength = int64(len(data))
	req.Header.Set("x-ms-blob-type", "BlockBlob")
	resp, err := s.client.Do(req)
	if err != nil {
		return withoutQuery(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return statusError(http.MethodPut, name, resp)
	}
	_, _, err = s.call("FinalizeCacheEntryUpload", map[string]any{"key": key, "version": ghaVersion, "size_bytes": len(data)})
	return err
}

func (s ghaStore) List(string, func(string) error) error { return ErrCannotList }

func (s ghaStore) Delete(string) error { return ErrGHADelete }
