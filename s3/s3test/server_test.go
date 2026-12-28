package s3test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLastModified(t *testing.T) {
	mtime := time.Date(2017, time.May, 1, 4, 4, 39, 0, time.FixedZone("UTC+2", 2*60*60))
	resource := objectResource{object: &object{mtime: mtime}}
	for _, method := range []string{"GET", "HEAD"} {
		req, err := http.NewRequest(method, "/bucket/key", nil)
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		resource.get(&action{req: req, w: rec})
		const want = "Mon, 01 May 2017 02:04:39 GMT"
		if got := rec.Header().Get("Last-Modified"); got != want {
			t.Errorf("%s Last-Modified = %q, want %q", method, got, want)
		}
	}
}
