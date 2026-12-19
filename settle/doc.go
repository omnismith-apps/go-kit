// Package settle waits for a write to become visible to reads.
//
// Omnismith processes writes asynchronously. The API accepts a create or an
// update and answers before search, entity reads, and discovery show it. The lag
// is about 100 to 300 ms on a local API. A caller that reads back what it has
// just written must not treat "not there yet" as "not there". The caller reads
// again with this package until its condition holds or a fixed budget is spent.
// After that, the caller continues with what it knows from its own write
// responses.
//
// Use [Until] with a [Policy]. [Default] waits about 3 seconds in total and
// backs off from 100 ms. [None] reads once and never waits.
//
// The package does not write anything. It does not retry a read that fails: lag
// shows as a stale answer, never as an error, so an error is not something to
// wait out. The policy is injectable, so tests never sleep.
package settle
