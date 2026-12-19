package schema_test

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/omnismith-apps/go-kit/omni"
	"github.com/omnismith-apps/go-kit/omni/omnitest"
	"github.com/omnismith-apps/go-kit/schema"
)

// Apply creates the schema that an application needs. A second run changes
// nothing, so the application can call Apply at every start.
func ExampleApply() {
	// A fake server stands in for the platform. Use omni.SettingsFromEnv in a real program.
	srv := omnitest.New()
	defer srv.Close()
	api, err := omni.New(omni.Settings{BaseURL: srv.URL, Token: omnitest.Token, ProjectID: omnitest.ProjectID})
	if err != nil {
		panic(err)
	}

	desired := schema.Desired{
		Templates: []schema.DesiredTemplate{{Slug: "server", Name: "Server"}},
		Attributes: []schema.DesiredAttribute{
			{Slug: "hostname", Name: "Hostname", Kind: schema.KindText, Templates: []string{"server"}, Component: "inventory"},
			{Slug: "cpu_usage", Name: "CPU usage", Kind: schema.KindMetric, Templates: []string{"server"}, Component: "inventory"},
			{Slug: "role", Name: "Role", Kind: schema.KindList, Options: []string{"web", "db"}, Templates: []string{"server"}},
		},
	}

	ctx := context.Background()
	cur, err := api.ReadSchema(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Print(schema.Diff(desired, cur).Text())

	res, err := schema.Apply(ctx, api, desired, cur, slog.New(slog.DiscardHandler))
	if err != nil {
		panic(err)
	}
	fmt.Println("applied:", len(res.Done), "actions")

	cur, err = api.ReadSchema(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Print(schema.Diff(desired, cur).Text())
	// Output:
	// + template server ("Server")
	// + attribute cpu_usage (metric) → server  [inventory]
	// + attribute hostname (text) → server  [inventory]
	// + attribute role (list) → server
	// + option role: web
	// + option role: db
	//
	// 6 actions, 0 conflicts
	// applied: 6 actions
	// no changes
}
