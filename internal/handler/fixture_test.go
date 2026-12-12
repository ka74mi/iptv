package handler

import (
	"github.com/ka74mi/iptv/internal/edcb"
	"net/http"
	"net/http/httptest"
)

//declscope:shared
func testCatalog() *edcb.Catalog {
	logos := edcb.NewLogoCacheWith(map[[2]uint16][]byte{{4, 101}: []byte("PNG-DATA")})
	return edcb.NewCatalog([]edcb.ServiceInfo{
		{Onid: 4, Tsid: 16625, Sid: 101, ServiceType: 0x01, ServiceName: "ＮＨＫ\r\n総合\"1\""},
		{Onid: 4, Tsid: 16625, Sid: 102, ServiceType: 0xC0, ServiceName: "データ"},
		{Onid: 32736, Tsid: 32736, Sid: 1024, ServiceType: 0x01, ServiceName: "地上局"},
	}, logos)
}

//declscope:shared
func staticCat(c *edcb.Catalog) CatalogFunc { return func() *edcb.Catalog { return c } }

//declscope:shared
func do(h http.HandlerFunc, pattern, target string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	mux.HandleFunc(pattern, h)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", target, nil))
	return w
}
