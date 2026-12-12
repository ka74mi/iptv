package handler

import (
	"github.com/ka74mi/iptv/internal/edcb"
	"net/http"
	"testing"
)

func TestLogoHandler(t *testing.T) {
	h := LogoHandler(staticCat(testCatalog()))
	for _, target := range []string{"/logo/4/101.png", "/logo/4/101"} {
		w := do(h, LogoPattern, target)
		if w.Code != 200 || w.Body.String() != "PNG-DATA" || w.Header().Get("Content-Type") != "image/png" ||
			w.Header().Get("Cache-Control") == "" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s = %d %v", target, w.Code, w.Header())
		}
	}
	for _, target := range []string{"/logo/4/999.png", "/logo/x/101.png", "/logo/4/70000.png", "/logo/4/101.png/x"} {
		if w := do(h, LogoPattern, target); w.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", target, w.Code)
		}
	}
	// ロゴが一つも取得できていないカタログでも404（panicしない）
	empty := edcb.NewCatalog(testCatalog().Services, nil)
	if w := do(LogoHandler(staticCat(empty)), LogoPattern, "/logo/4/101.png"); w.Code != http.StatusNotFound {
		t.Errorf("no logos = %d", w.Code)
	}
	if w := do(LogoHandler(func() *edcb.Catalog { return nil }), LogoPattern, "/logo/4/101.png"); w.Code != http.StatusServiceUnavailable {
		t.Errorf("not ready = %d", w.Code)
	}
}
