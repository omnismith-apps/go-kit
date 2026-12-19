package omni_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/omnismith-apps/go-kit/omni"
	"github.com/omnismith-apps/go-kit/omni/omnitest"
)

// userAgentOf sends one request through a client built from s and returns the
// User-Agent header that the server received.
func userAgentOf(t *testing.T, s omni.Settings) string {
	t.Helper()
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer srv.Close()
	s.BaseURL, s.Token, s.ProjectID = srv.URL, omnitest.Token, omnitest.ProjectID
	c, err := omni.New(s)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.MyPermissions(context.Background()); err != nil {
		t.Fatal(err)
	}
	return got
}

func TestSettings_AppNameInUserAgent(t *testing.T) {
	cases := []struct {
		name string
		s    omni.Settings
		want string
	}{
		{"app name and version", omni.Settings{AppName: "my-app", Version: "1.2.3"}, "my-app/1.2.3"},
		{"default app name", omni.Settings{Version: "1.2.3"}, "go-kit/1.2.3"},
		{"default version", omni.Settings{AppName: "my-app"}, "my-app/dev"},
		{"all defaults", omni.Settings{}, "go-kit/dev"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := userAgentOf(t, tc.s); got != tc.want {
				t.Errorf("User-Agent = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSettingsFromEnv(t *testing.T) {
	if omni.EnvToken != "OMNISMITH_ACCESS_TOKEN" || omni.EnvProjectID != "OMNISMITH_PROJECT_ID" || omni.EnvBaseURL != "OMNISMITH_BASE_URL" {
		t.Fatalf("env names: %q %q %q", omni.EnvToken, omni.EnvProjectID, omni.EnvBaseURL)
	}
	env := map[string]string{
		omni.EnvToken:     "omni_secret",
		omni.EnvProjectID: "proj-1",
		omni.EnvBaseURL:   "https://example.test/v1",
		"OTHER":           "ignored",
	}
	s := omni.SettingsFromEnv(func(k string) string { return env[k] })
	if s.Token != "omni_secret" || s.ProjectID != "proj-1" || s.BaseURL != "https://example.test/v1" {
		t.Fatalf("settings: %+v", s)
	}
	// Only the three connection fields are filled.
	s.Token, s.ProjectID, s.BaseURL = "", "", ""
	if (s != omni.Settings{}) {
		t.Fatalf("SettingsFromEnv must fill only Token, ProjectID and BaseURL: %+v", s)
	}
}

func TestSettingsFromEnv_Unset(t *testing.T) {
	s := omni.SettingsFromEnv(func(string) string { return "" })
	if s.Token != "" || s.ProjectID != "" || s.BaseURL != "" {
		t.Fatalf("unset env must give empty fields: %+v", s)
	}
	// An empty BaseURL means the production default in New.
	if _, err := omni.New(omni.Settings{Token: "t", ProjectID: "p"}); err != nil {
		t.Fatal(err)
	}
}
