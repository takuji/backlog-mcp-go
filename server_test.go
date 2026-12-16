package backlogmcp

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestServer(t *testing.T) {
	var defs map[string]any
	if json.Unmarshal(schemas, &defs) != nil || len(defs) != 34 {
		t.Fatal(len(defs))
	}
	h := Handler(New(nil), 39150)
	r := httptest.NewRequest("POST", "/mcp", nil)
	r.Host = "127.0.0.1:39150"
	r.Header.Set("Origin", "https://example.org")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
