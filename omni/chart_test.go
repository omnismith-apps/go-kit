package omni_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/omnismith-apps/go-kit/omni"
	"github.com/omnismith-apps/go-kit/omni/omnitest"
)

// EntityChart sends the window as epoch seconds and the ids as one
// comma-separated value, and decodes the series by attribute id.
func TestEntityChart(t *testing.T) {
	var gotPath string
	var gotQuery map[string][]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"series": []map[string]any{
			{"attribute_id": "a1", "data": []map[string]any{
				{"time": "2026-01-02T03:04:05Z", "value": 1.5},
				{"time": "2026-01-02T03:04:06Z", "value": 2.5},
			}},
			{"attribute_id": "a2", "data": []map[string]any{{"time": "2026-01-02T03:04:05Z", "value": 7}}},
		}})
	}))
	defer srv.Close()
	c, err := omni.New(omni.Settings{BaseURL: srv.URL, Token: omnitest.Token, ProjectID: omnitest.ProjectID})
	if err != nil {
		t.Fatal(err)
	}

	start := time.Date(2026, 1, 2, 3, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	got, err := c.EntityChart(context.Background(), "e1", []string{"a1", "a2"}, start, end, "1 second", "last")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasSuffix(gotPath, "/entities/e1/chart") {
		t.Errorf("path = %q", gotPath)
	}
	want := map[string]string{
		"attribute_ids":  "a1,a2",
		"start":          "1767322800", // epoch seconds, never milliseconds
		"end":            "1767326400",
		"bucket_width":   "1 second",
		"aggregate_func": "last",
	}
	for k, v := range want {
		if len(gotQuery[k]) != 1 || gotQuery[k][0] != v {
			t.Errorf("query %s = %v, want %q", k, gotQuery[k], v)
		}
	}

	if len(got) != 2 || len(got["a1"]) != 2 || len(got["a2"]) != 1 {
		t.Fatalf("series: %+v", got)
	}
	p := got["a1"][1]
	if p.Value != 2.5 || !p.At.Equal(time.Date(2026, 1, 2, 3, 4, 6, 0, time.UTC)) {
		t.Errorf("point: %+v", p)
	}
}

// An empty bucket width and aggregate function leave the defaults of the SDK
// in place: one hour and the average.
func TestEntityChart_DefaultsWhenEmpty(t *testing.T) {
	var gotQuery map[string][]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"series":[]}`))
	}))
	defer srv.Close()
	c, err := omni.New(omni.Settings{BaseURL: srv.URL, Token: omnitest.Token, ProjectID: omnitest.ProjectID})
	if err != nil {
		t.Fatal(err)
	}
	got, err := c.EntityChart(context.Background(), "e1", []string{"a1"}, time.Unix(100, 0), time.Unix(200, 0), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("series: %+v", got)
	}
	for k, v := range map[string]string{"bucket_width": "1 hour", "aggregate_func": "avg"} {
		if len(gotQuery[k]) != 1 || gotQuery[k][0] != v {
			t.Errorf("query %s = %v, want the default %q", k, gotQuery[k], v)
		}
	}
}

func TestEntityChart_MapsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"title":"Not Found","status":404}`))
	}))
	defer srv.Close()
	c, err := omni.New(omni.Settings{BaseURL: srv.URL, Token: omnitest.Token, ProjectID: omnitest.ProjectID})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.EntityChart(context.Background(), "nope", []string{"a1"}, time.Unix(0, 0), time.Unix(1, 0), "", "")
	if !errors.Is(err, omni.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
