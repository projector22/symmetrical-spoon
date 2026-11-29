// SPDX-License-Identifier: GPL-3.0-or-later

package web

import (
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var site = fstest.MapFS{
	"index.html":                  {Data: []byte("<html>app</html>")},
	"robots.txt":                  {Data: []byte("User-agent: *")},
	"_app/immutable/entry.abc.js": {Data: []byte("console.log(1)")},
	"_app/version.json":           {Data: []byte(`{"version":"1"}`)},
	"manifest.webmanifest":        {Data: []byte(`{"name":"Mastermind"}`)},
	"service-worker.js":           {Data: []byte("self.addEventListener('fetch', () => {})")},
}

func get(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestServesFiles(t *testing.T) {
	h := Handler(site)

	rec := get(t, h, http.MethodGet, "/robots.txt")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "User-agent: *", rec.Body.String())
	assert.Equal(t, "no-cache", rec.Header().Get("Cache-Control"))

	rec = get(t, h, http.MethodGet, "/_app/immutable/entry.abc.js")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Header().Get("Cache-Control"), "immutable")
}

func TestServesPWAFiles(t *testing.T) {
	h := Handler(site)

	rec := get(t, h, http.MethodGet, "/manifest.webmanifest")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/manifest+json", rec.Header().Get("Content-Type"))

	// The worker must be revalidated so new deploys reach installed apps.
	rec = get(t, h, http.MethodGet, "/service-worker.js")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "no-cache", rec.Header().Get("Cache-Control"))
	assert.Contains(t, rec.Header().Get("Content-Type"), "javascript")
}

func TestRootServesIndex(t *testing.T) {
	rec := get(t, Handler(site), http.MethodGet, "/")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "app")
}

func TestSPAFallback(t *testing.T) {
	h := Handler(site)
	for _, p := range []string{"/history", "/leaderboard/hard", "/_app", "/../../etc/passwd"} {
		rec := get(t, h, http.MethodGet, p)
		assert.Equal(t, http.StatusOK, rec.Code, p)
		assert.Equal(t, "<html>app</html>", rec.Body.String(), p)
		assert.Equal(t, "no-cache", rec.Header().Get("Cache-Control"), p)
		assert.Contains(t, rec.Header().Get("Content-Type"), "text/html", p)
	}
}

func TestHeadFallbackHasNoBody(t *testing.T) {
	rec := get(t, Handler(site), http.MethodHead, "/play")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Empty(t, rec.Body.String())
}

func TestNotBuiltPage(t *testing.T) {
	rec := get(t, Handler(fstest.MapFS{}), http.MethodGet, "/")
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "has not been built")
}

type brokenFS struct{}

func (brokenFS) Open(string) (fs.File, error) { return nil, errors.New("disk on fire") }

func TestIndexReadError(t *testing.T) {
	rec := get(t, Handler(brokenFS{}), http.MethodGet, "/")
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestEmbedded(t *testing.T) {
	fsys := Embedded()
	_, err := fs.Stat(fsys, ".gitkeep")
	require.NoError(t, err)
}
