// Package omni is a client for the Omnismith API.
//
// It wraps the official Go SDK (github.com/omnismith-sdk/go). It does not replace
// the SDK. Create a [Client] with [New] and a [Settings] value. [SettingsFromEnv]
// reads the token, the project id, and the base URL from the environment.
//
// The client adds a deadline for each attempt, bounded retries with jitter for
// transient failures (429 and 5xx), and a User-Agent header. Every non-2xx answer
// becomes an [*APIError]. Use errors.Is with the sentinel errors, for example
// [ErrNotFound], [ErrValidation], and [ErrKeyTaken], to branch on it.
//
// The client has these groups of operations:
//   - schema: [Client.ReadSchema], [Client.CreateTemplate], [Client.CreateAttribute],
//     [Client.AddListOption], and [Client.BindAttribute]. They implement
//     schema.API, so a Client works with schema.Apply.
//   - entities by key: [Client.EntityByKey], [Client.UpsertByKey],
//     [Client.SetEntityKey], and [Client.BatchUpsert].
//   - search and read: [Client.FindEntities], [Client.RecordsWhereTrue],
//     [Client.EntityValues], and [Client.EntityChart].
//   - writes: [Client.CreateEntity], [Client.UpdateEntity], and [Client.IngestMetrics].
//
// The package does not delete or replace records or schema objects. It does not
// cache. The platform processes writes asynchronously, so a read can lag behind a
// write. Take ids from write responses, and use package settle when you must read
// your own write back.
//
// Package omni/omnitest has a fake server for tests.
package omni
