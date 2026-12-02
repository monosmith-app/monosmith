package remotecache

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeActionsCache is the cache service of GitHub Actions: entries are created,
// uploaded to a signed URL, finalised, and read through a signed URL. A key
// can be created once.
type fakeActionsCache struct {
	mu        sync.Mutex
	pending   map[string][]byte
	final     map[string][]byte
	calls     []string
	tokenSeen string
}

func newFakeActionsCache(t *testing.T) (*fakeActionsCache, *httptest.Server) {
	f := &fakeActionsCache{pending: map[string][]byte{}, final: map[string][]byte{}}
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if blob, ok := strings.CutPrefix(r.URL.Path, "/blob/"); ok {
			switch r.Method {
			case http.MethodPut:
				if r.Header.Get("x-ms-blob-type") != "BlockBlob" {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				f.pending[blob], _ = io.ReadAll(r.Body)
				w.WriteHeader(http.StatusCreated)
			case http.MethodGet:
				data, ok := f.final[blob]
				if !ok {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				_, _ = w.Write(data)
			}
			return
		}
		method := strings.TrimPrefix(r.URL.Path, "/"+ghaService)
		f.calls = append(f.calls, method)
		f.tokenSeen = r.Header.Get("Authorization")
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		key, _ := body["key"].(string)
		if body["version"] != ghaVersion {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		blob := strings.ReplaceAll(key, "/", "_")
		reply := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		switch method {
		case "CreateCacheEntry":
			if _, ok := f.final[blob]; ok {
				w.WriteHeader(http.StatusConflict)
				reply(map[string]any{"code": "already_exists", "msg": "cache entry exists"})
				return
			}
			reply(map[string]any{"ok": true, "signed_upload_url": srv.URL + "/blob/" + blob + "?sig=secret"})
		case "FinalizeCacheEntryUpload":
			f.final[blob] = f.pending[blob]
			reply(map[string]any{"ok": true, "entry_id": "1"})
		case "GetCacheEntryDownloadURL":
			if _, ok := f.final[blob]; !ok {
				reply(map[string]any{"ok": false})
				return
			}
			// The service may answer in camelCase: smith reads both.
			reply(map[string]any{"ok": true, "signedDownloadUrl": srv.URL + "/blob/" + blob + "?sig=secret", "matchedKey": key})
		}
	}))
	t.Cleanup(srv.Close)
	return f, srv
}

func TestTheGitHubActionsCacheStoresAndReadsObjectsInsideAJob(t *testing.T) {
	f, srv := newFakeActionsCache(t)
	t.Setenv("ACTIONS_RESULTS_URL", srv.URL)
	t.Setenv("ACTIONS_RUNTIME_TOKEN", "runtime-token")
	store, err := Open("gha://main")
	if err != nil {
		t.Fatal(err)
	}
	if store.Describe() != "gha://main" {
		t.Fatalf("describe %q", store.Describe())
	}
	if has, err := store.Has("cas/ab"); err != nil || has {
		t.Fatalf("an empty cache has nothing: %v %v", has, err)
	}
	if err := store.Put("cas/ab", []byte("bytes")); err != nil {
		t.Fatal(err)
	}
	data, found, err := store.Get("cas/ab")
	if err != nil || !found || string(data) != "bytes" {
		t.Fatalf("get: %q %v %v", data, found, err)
	}
	if err := store.Put("cas/ab", []byte("bytes")); err != nil {
		t.Fatalf("a second write of the same object is a success: %v", err)
	}
	if f.tokenSeen != "Bearer runtime-token" {
		t.Fatalf("the runtime token is the credential: %q", f.tokenSeen)
	}
	if _, ok := f.final["smith_main_cas_ab"]; !ok {
		t.Fatalf("the entry key is smith/<prefix>/<name>: %v", f.final)
	}
	if err := store.List("cas/", func(string) error { return nil }); !errors.Is(err, ErrCannotList) {
		t.Fatalf("list: %v", err)
	}
	if err := store.Delete("cas/ab"); !errors.Is(err, ErrGHADelete) {
		t.Fatalf("delete: %v", err)
	}
}

func TestTheGitHubActionsCacheIsOutOfReachOutsideAJob(t *testing.T) {
	t.Setenv("ACTIONS_RESULTS_URL", "")
	t.Setenv("ACTIONS_RUNTIME_TOKEN", "")
	if _, err := Open("gha://"); !errors.Is(err, ErrOutsideActions) {
		t.Fatalf("outside a job: %v", err)
	}
}
