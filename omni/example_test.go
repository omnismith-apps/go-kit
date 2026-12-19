package omni_test

import (
	"context"
	"fmt"
	"time"

	"github.com/omnismith-apps/go-kit/omni"
	"github.com/omnismith-apps/go-kit/omni/omnitest"
)

// exampleClient starts a fake server with one template and returns a client for it.
func exampleClient(srv *omnitest.Server) *omni.Client {
	srv.AddAttribute("hostname", "string")
	srv.AddAttribute("cpu_usage", "metric")
	srv.AddTemplate("server", "Server", "hostname", "cpu_usage")
	// Use omni.SettingsFromEnv in a real program.
	c, err := omni.New(omni.Settings{BaseURL: srv.URL, Token: omnitest.Token, ProjectID: omnitest.ProjectID, AppName: "example"})
	if err != nil {
		panic(err)
	}
	return c
}

// UpsertByKey creates the record that holds the key, or updates it. The key is
// the id that your application uses for the record, so the call is safe to repeat.
func ExampleClient_UpsertByKey() {
	srv := omnitest.New()
	defer srv.Close()
	c := exampleClient(srv)
	ctx := context.Background()

	id, created, err := c.UpsertByKey(ctx, "server", "host-1", map[string]any{"hostname": "host-1"})
	if err != nil {
		panic(err)
	}
	fmt.Println("created:", created)

	again, created, err := c.UpsertByKey(ctx, "server", "host-1", map[string]any{"hostname": "renamed"})
	if err != nil {
		panic(err)
	}
	fmt.Println("created:", created, "same record:", again == id)

	values, err := c.EntityValues(ctx, id, "hostname")
	if err != nil {
		panic(err)
	}
	fmt.Println("hostname:", values["hostname"])
	// Output:
	// created: true
	// created: false same record: true
	// hostname: renamed
}

// IngestMetrics sends metric observations of one record. A metric value is a
// decimal string. The platform accepts the batch and processes it later.
func ExampleClient_IngestMetrics() {
	srv := omnitest.New()
	defer srv.Close()
	c := exampleClient(srv)
	ctx := context.Background()

	id, _, err := c.UpsertByKey(ctx, "server", "host-1", map[string]any{"hostname": "host-1"})
	if err != nil {
		panic(err)
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	err = c.IngestMetrics(ctx, id, []omni.Metric{
		{Slug: "cpu_usage", Value: "42.5", At: at},
		{Slug: "cpu_usage", Value: "43.5", At: at.Add(time.Second)},
	})
	if err != nil {
		panic(err)
	}

	for _, o := range srv.EntityMetrics(id)["cpu_usage"] {
		fmt.Println(o.UpdatedAt, o.Value)
	}
	// Output:
	// 2026-01-02T03:04:05Z 42.5
	// 2026-01-02T03:04:06Z 43.5
}
