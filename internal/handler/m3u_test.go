package handler

import (
	"strings"
	"testing"
)

func TestGenerateM3U(t *testing.T) {
	c := testCatalog()
	out := GenerateM3U(c.Services, "http://h:8080", c.Logos)

	if !strings.HasPrefix(out, "#EXTM3U\n") {
		t.Fatalf("missing header: %q", out)
	}
	// 行を壊す制御文字は除去され、属性内のクォートは置き換えられる
	for line := range strings.SplitSeq(out, "\n") {
		if strings.ContainsAny(line, "\r") {
			t.Fatalf("control char left in %q", line)
		}
	}
	want := []string{
		`#EXTINF:-1 tvg-id="4.16625.101" tvg-name="ＮＨＫ  総合'1'" tvg-logo="http://h:8080/logo/4/101.png" group-title="BS",ＮＨＫ  総合"1"`,
		"http://h:8080/stream/4/16625/101\n",
		`tvg-id="32736.32736.1024" tvg-name="地上局" tvg-logo="" group-title="GR",地上局`,
	}
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("missing %q in:\n%s", w, out)
		}
	}
	if strings.Contains(out, "データ") {
		t.Error("non-TV service must be excluded")
	}
	if n := strings.Count(out, "#EXTINF"); n != 2 {
		t.Errorf("EXTINF count = %d, want 2", n)
	}
}
