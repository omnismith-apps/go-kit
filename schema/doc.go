// Package schema reconciles the desired schema of an application with the
// current schema of an Omnismith project.
//
// An application describes the templates and attributes that it needs as a
// [Desired] value. [Diff] compares it with the [Current] schema of the project and
// returns a [Plan]. [Apply] executes the plan through the [API] interface, which
// package omni implements. Diff is pure. Only Apply does I/O.
//
// The reconciler is additive. It creates missing templates, attributes, and list
// options, and it binds existing attributes to more templates. It never deletes,
// renames, retypes, or changes the name or description of an existing object.
// It matches by slug only. An existing attribute of another kind is a [Conflict]
// that the reconciler reports and does not fix. When a plan has a conflict,
// Apply writes nothing.
//
// Apply is safe to run again and safe to run from many processes at the same time.
// It takes ids from the answers of its own writes. It does not create an object
// again because a read did not show it yet (see package settle). When a create
// fails because the object exists, it reads the schema again and plans again.
//
// A [DesiredAttribute] can carry a free-form Component label. The label appears
// in the plan text, the plan JSON, conflict messages, and logs.
package schema
