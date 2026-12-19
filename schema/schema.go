package schema

import (
	"fmt"
)

// Current is the project schema as read from discovery, keyed by slug.
// The reconciler cannot see templates and attributes without a slug.
type Current struct {
	// Templates are the existing templates, keyed by slug.
	Templates map[string]CurrentTemplate
	// Attributes are the existing attributes, keyed by slug.
	Attributes map[string]CurrentAttribute
}

// CurrentTemplate is an existing template.
type CurrentTemplate struct {
	ID   string
	Slug string
	Name string
	// AttributeIDs are the ids of the attributes that are bound to the template.
	AttributeIDs []string
}

// CurrentAttribute is an existing attribute. Type is the semantic type string
// reported by discovery (string, number, boolean, datetime, date, list,
// metric, reference, file, image, markdown).
type CurrentAttribute struct {
	ID   string
	Slug string
	Name string
	// Type is the semantic type string of the discovery endpoint.
	Type string
	// Options are the values of the options of a list attribute.
	Options []string
	// OptionIDs maps a list option's value to its item id.
	OptionIDs map[string]string
	// RefTemplateID is the template a reference points to.
	RefTemplateID string
}

// TypeOf maps a kind to the semantic type string of the discovery endpoint.
func TypeOf(k Kind) string {
	switch k {
	case KindText:
		return "string"
	default:
		return string(k)
	}
}

// ActionType is one of the four additive actions a plan may contain.
type ActionType int

const (
	// CreateTemplate creates a template.
	CreateTemplate ActionType = iota + 1
	// CreateAttribute creates an attribute and binds it to templates.
	CreateAttribute
	// AddListOption adds one option to a list attribute.
	AddListOption
	// BindAttribute binds an existing attribute to one more template.
	BindAttribute
)

// String returns the snake_case name used in output and JSON.
func (t ActionType) String() string {
	switch t {
	case CreateTemplate:
		return "create_template"
	case CreateAttribute:
		return "create_attribute"
	case AddListOption:
		return "add_list_option"
	case BindAttribute:
		return "bind_attribute"
	}
	return fmt.Sprintf("action(%d)", int(t))
}

// MarshalText makes ActionType render as its name in JSON.
func (t ActionType) MarshalText() ([]byte, error) { return []byte(t.String()), nil }

// Action is one step of a plan. Which fields are set depends on Type:
//
//   - CreateTemplate: Template, Name, Description
//   - CreateAttribute: Attribute, Name, Description, Kind, Templates (slugs to bind at creation), Component;
//     for a reference also Target and Display
//   - AddListOption: Attribute, AttributeID (empty until the attribute is created), Option, Component
//   - BindAttribute: Attribute, AttributeID, Template, TemplateIDs (existing ∪ target), Component
type Action struct {
	Type        ActionType `json:"type"`
	Template    string     `json:"template,omitempty"`
	Attribute   string     `json:"attribute,omitempty"`
	Name        string     `json:"name,omitempty"`
	Description string     `json:"description,omitempty"`
	Kind        Kind       `json:"kind,omitempty"`
	Templates   []string   `json:"templates,omitempty"`
	Option      string     `json:"option,omitempty"`
	Target      string     `json:"target,omitempty"`
	Display     string     `json:"display,omitempty"`
	Component   string     `json:"component,omitempty"`
	AttributeID string     `json:"-"`
	TemplateIDs []string   `json:"-"`
}

// Slug is the primary slug the action is about (template for CreateTemplate,
// attribute otherwise).
func (a Action) Slug() string {
	if a.Type == CreateTemplate {
		return a.Template
	}
	return a.Attribute
}

// Conflict is an existing attribute whose kind contradicts the desired schema.
type Conflict struct {
	// Slug is the slug of the attribute.
	Slug string `json:"attribute"`
	// Component is the label of the part of the application that declares the attribute.
	Component string `json:"component,omitempty"`
	// Expected is the kind that the desired schema declares.
	Expected string `json:"expected"`
	// Actual is the type of the existing attribute.
	Actual string `json:"actual"`
}

// Error renders the conflict for humans.
func (c Conflict) Error() string {
	if c.Component != "" {
		return fmt.Sprintf("attribute %q (component %s) exists as %s but the manifest declares %s", c.Slug, c.Component, c.Actual, c.Expected)
	}
	return fmt.Sprintf("attribute %q exists as %s but the manifest declares %s", c.Slug, c.Actual, c.Expected)
}

// Plan is the ordered result of a diff.
type Plan struct {
	// Actions are the additive steps, in the order that Apply runs them.
	Actions []Action `json:"actions"`
	// Conflicts are the existing attributes that contradict the desired schema.
	Conflicts []Conflict `json:"conflicts"`
}

// Empty reports whether the plan has neither actions nor conflicts.
func (p Plan) Empty() bool { return len(p.Actions) == 0 && len(p.Conflicts) == 0 }

// PendingOptions lists the list options the plan would add, as attribute slug →
// option value. A dry run can treat values of these options as valid instead
// of dropping them.
func (p Plan) PendingOptions() map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, a := range p.Actions {
		if a.Type != AddListOption {
			continue
		}
		if out[a.Attribute] == nil {
			out[a.Attribute] = map[string]bool{}
		}
		out[a.Attribute][a.Option] = true
	}
	return out
}

// Resolved maps desired slugs to platform ids after reconciliation.
// ListItems maps attribute slug → option value → list item id, which a caller
// needs to write list values.
type Resolved struct {
	// Templates maps a template slug to its id.
	Templates map[string]string
	// Attributes maps an attribute slug to its id.
	Attributes map[string]string
	// ListItems maps an attribute slug and an option value to the id of the list item.
	ListItems map[string]map[string]string
}

// ResolvedFrom builds the id maps from a current schema, for callers that
// verified the schema without applying.
func ResolvedFrom(cur Current) Resolved { return resolvedFrom(cur) }
