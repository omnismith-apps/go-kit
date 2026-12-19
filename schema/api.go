package schema

import (
	"context"
	"errors"
)

// ErrAlreadyExists is returned (wrapped) by an API when a create is refused
// because an object with the same slug or value already exists. It is the
// signal that another process created the object first.
var ErrAlreadyExists = errors.New("already exists")

// API is the narrow, additive-only view of Omnismith that reconciliation
// needs. It has no delete, replace, or rename method on purpose: the compiler
// stops a caller from changing or removing existing schema.
type API interface {
	// ReadSchema returns the project's current schema in one call.
	ReadSchema(ctx context.Context) (Current, error)
	// CreateTemplate creates a template and returns its id.
	CreateTemplate(ctx context.Context, p CreateTemplateParams) (id string, err error)
	// CreateAttribute creates an attribute, bound to TemplateIDs, and returns its id.
	CreateAttribute(ctx context.Context, p CreateAttributeParams) (id string, err error)
	// AddListOption appends one option to a list attribute and returns the new
	// list item's id. Callers keep that id rather than re-reading discovery for
	// it: the platform processes writes asynchronously, so discovery may not
	// show the option yet.
	AddListOption(ctx context.Context, attributeID, value string) (id string, err error)
	// BindAttribute sets the full list of templates an attribute belongs to
	// (the platform call has replace semantics; callers pass existing ∪ new).
	BindAttribute(ctx context.Context, attributeID string, templateIDs []string) error
}

// CreateTemplateParams describes a template to create.
type CreateTemplateParams struct {
	Slug        string
	Name        string
	Description string
}

// CreateAttributeParams describes an attribute to create.
type CreateAttributeParams struct {
	Slug        string
	Name        string
	Description string
	Kind        Kind
	// TemplateIDs are the ids of the templates that the attribute binds to at creation.
	TemplateIDs []string
	// RefTemplateID and RefDisplayID are a reference's target template and
	// display attribute; empty for other kinds.
	RefTemplateID string
	RefDisplayID  string
}
