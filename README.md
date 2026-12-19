# go-kit

Go packages for applications that work with [Omnismith](https://omnismith.io). They hold the
code that the applications [omnistat](https://github.com/omnismith-apps/omnistat) and
[gpu-price-aggregator](https://github.com/omnismith-apps/gpu-price-aggregator) share.

> **v0: the API can change.** The packages can change in a minor version until v1.0.0.
> Pin a version in your `go.mod`.

| Package | What it does |
|---|---|
| `omni` | A client for the Omnismith API on top of the [official Go SDK](https://github.com/omnismith-sdk/go). It adds retries, typed errors, records by key, batch upsert, search, and metrics. |
| `schema` | Creates the templates and attributes that your application needs, and nothing else. It never deletes or retypes. |
| `settle` | Waits until a write is visible to reads. The platform processes writes asynchronously. |
| `omni/omnitest` | A fake Omnismith server for tests. |

## Install

```sh
go get github.com/omnismith-apps/go-kit@v0.1.1
```

The module needs Go 1.26 or later.

## Quick start

Create an access token in Omnismith. Set `OMNISMITH_ACCESS_TOKEN` and `OMNISMITH_PROJECT_ID`.
`OMNISMITH_BASE_URL` is optional.

### Client

```go
settings := omni.SettingsFromEnv(os.Getenv)
settings.AppName = "my-app" // the User-Agent is "my-app/<Version>"
settings.Version = "1.0.0"
client, err := omni.New(settings)
if err != nil {
	log.Fatal(err)
}
```

### Schema

Describe the schema that you need. `schema.Apply` creates what is missing. It is safe to run
at every start, and from many processes at the same time.

```go
desired := schema.Desired{
	Templates: []schema.DesiredTemplate{{Slug: "server", Name: "Server"}},
	Attributes: []schema.DesiredAttribute{
		{Slug: "hostname", Name: "Hostname", Kind: schema.KindText, Templates: []string{"server"}},
		{Slug: "cpu_usage", Name: "CPU usage", Kind: schema.KindMetric, Templates: []string{"server"}},
	},
}
cur, err := client.ReadSchema(ctx)
if err != nil {
	log.Fatal(err)
}
fmt.Print(schema.Diff(desired, cur).Text()) // show the plan first, if you want
if _, err := schema.Apply(ctx, client, desired, cur, slog.Default()); err != nil {
	log.Fatal(err)
}
```

An existing attribute of another kind is a conflict. `Apply` reports it and writes nothing.

### Records

Identify each record by an external key that your application owns. `UpsertByKey` creates the
record or updates it, so you can repeat the call.

```go
id, created, err := client.UpsertByKey(ctx, "server", "host-1", map[string]any{"hostname": "host-1"})
```

### Metrics

```go
err := client.IngestMetrics(ctx, id, []omni.Metric{
	{Slug: "cpu_usage", Value: "42.5", At: time.Now()},
})
```

The platform answers with HTTP 202 and processes the metrics later.

## Testing

Package `omni/omnitest` is a fake server. Your tests then use the real SDK against it.

```go
srv := omnitest.New()
defer srv.Close()
srv.AddAttribute("hostname", "string")
srv.AddTemplate("server", "Server", "hostname")

client, err := omni.New(omni.Settings{BaseURL: srv.URL, Token: omnitest.Token, ProjectID: omnitest.ProjectID})
```

The fake gives read-your-writes by default. The real platform is asynchronous. Set `srv.SearchLag`
and `srv.SchemaLag` to test a path that reads back its own write.

## Notes about the API

`docs/omnismith-api-notes.md` records facts about the Omnismith API and the SDK that are not
obvious from the contract. Read *Writes are processed asynchronously* first.

## License

MIT. See `LICENSE`.
