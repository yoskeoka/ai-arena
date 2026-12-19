package service

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func fixtureCheck(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func fixtureGET(t *testing.T, q QueueStore, s PublicStateStore, id string) func(string) []byte {
	queries, err := NewPublicQueryService(q, s, NewDefaultArtifactReader(nil))
	fixtureCheck(t, err)
	api, err := NewPublicAPI(queries)
	fixtureCheck(t, err)
	return func(path string) []byte {
		w := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1-alpha/public/matches/"+id+path, nil)
		req.Header.Set("Origin", "https://viewer.example")
		api.Handler().ServeHTTP(w, req)
		if w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") != "*" {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body)
		}
		return w.Body.Bytes()
	}
}
func fixtureDecode[T any](t *testing.T, b []byte) T {
	var v T
	fixtureCheck(t, json.Unmarshal(b, &v))
	return v
}
