package schema

// Kind is the semantic kind of an attribute.
type Kind string

// The kinds that the reconciler can create.
const (
	KindText      Kind = "text"
	KindNumber    Kind = "number"
	KindBoolean   Kind = "boolean"
	KindDate      Kind = "date"
	KindDatetime  Kind = "datetime"
	KindList      Kind = "list"
	KindMetric    Kind = "metric"
	KindReference Kind = "reference"
)

// Valid reports whether k is a kind that the reconciler can create.
func (k Kind) Valid() bool {
	for _, v := range kinds {
		if k == v {
			return true
		}
	}
	return false
}

// Kinds lists the valid kinds in a stable order, for messages and docs.
// Each call returns a new slice.
func Kinds() []Kind { return append([]Kind(nil), kinds...) }

var kinds = []Kind{KindText, KindNumber, KindBoolean, KindDate, KindDatetime, KindList, KindMetric, KindReference}

// Desired is the schema that the application wants to exist.
type Desired struct {
	// Templates are the templates that must exist.
	Templates []DesiredTemplate
	// Attributes are the attributes that must exist.
	Attributes []DesiredAttribute
}

// DesiredTemplate is a template that must exist.
type DesiredTemplate struct {
	Slug        string
	Name        string
	Description string
}

// DesiredAttribute is an attribute that must exist and be bound to Templates.
type DesiredAttribute struct {
	// Slug identifies the attribute. The reconciler matches by slug only.
	Slug        string
	Name        string
	Description string
	Kind        Kind
	// Options are the ordered choices of a list attribute.
	Options []string
	// Templates are the slugs of the templates that the attribute must be bound to.
	Templates []string
	// Target and Display are set for a reference: the template that it
	// points to and the attribute that shows the referenced record.
	Target  string
	Display string
	// Component is an optional, free-form label of the application part that
	// declares the attribute. It appears in plan output and in logs.
	Component string
}
