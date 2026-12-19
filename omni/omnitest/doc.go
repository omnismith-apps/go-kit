// Package omnitest is an in-memory fake of the part of the Omnismith API that
// package omni uses.
//
// [New] starts an httptest server. Tests then exercise the real SDK against it. The
// fake speaks the JSON shapes of the OpenAPI contract (v1.0.x) closely enough for
// the generated models of the SDK. It enforces the auth and project headers.
// Seed it with [Server.AddTemplate], [Server.AddAttribute], and [Server.AddEntity].
//
// The fake offers fault injection for race and failure tests: [Server.Before],
// [Server.SearchLag], [Server.SchemaLag], [Server.UpsertRace], and others.
// The default is read-your-writes. The real platform is asynchronous: set the lag
// fields to test a path that reads back its own write.
//
// The fake is not a full emulator. It implements only the operations that package
// omni needs. It is for unit tests, not a replacement for a test against a real
// project.
package omnitest
