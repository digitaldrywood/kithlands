package main

import (
	"compress/gzip"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFieldWireGzip(t *testing.T) {
	h, err := testGame(t).fieldHandler(fieldShared, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, enc := range []string{"", "br, gzip;q=0", "gzip", "GZip; q=0.4"} {
		r := httptest.NewRequest("POST", "/step", strings.NewReader("{}"))
		r.Header.Set("Accept-Encoding", enc)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		encoded := w.Header().Get("Content-Encoding") == "gzip"
		if encoded != (enc == "gzip" || enc == "GZip; q=0.4") {
			t.Fatal("wrong encoding", enc)
		}
		if encoded {
			z, err := gzip.NewReader(w.Body)
			if err != nil {
				t.Fatal(err)
			}
			var v fieldFrame
			if err = json.NewDecoder(z).Decode(&v); err != nil || len(v.Party) == 0 || len(v.Skills) != 9 {
				t.Fatal("invalid compressed frame", err)
			}
			if err = z.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}
