package handler

import (
	"github.com/ka74mi/iptv/internal/edcb"
	"net/http"
	"strings"
	"testing"
)

func TestPlaylistHandler(t *testing.T) {
	w := do(PlaylistHandler(func() *edcb.Catalog { return nil }, "http://h"), PlaylistPattern, "/playlist")
	if w.Code != http.StatusServiceUnavailable || w.Header().Get("Retry-After") == "" {
		t.Fatalf("not ready = %d", w.Code)
	}
	w = do(PlaylistHandler(staticCat(testCatalog()), "http://h"), PlaylistPattern, "/playlist")
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/x-mpegurl") ||
		!strings.HasPrefix(w.Body.String(), "#EXTM3U") {
		t.Fatalf("playlist = %d %q", w.Code, w.Header().Get("Content-Type"))
	}
}
