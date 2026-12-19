package schema_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/omnismith-apps/go-kit/schema"
	"github.com/omnismith-apps/go-kit/settle"
)

// desiredWithComponent is desired() with every attribute labeled "cpu".
func desiredWithComponent() schema.Desired {
	d := desired()
	for i := range d.Attributes {
		d.Attributes[i].Component = "cpu"
	}
	return d
}

func TestDiff_CopiesComponent(t *testing.T) {
	p := schema.Diff(desiredWithComponent(), schema.Current{})
	for _, a := range p.Actions {
		want := "cpu"
		if a.Type == schema.CreateTemplate {
			want = "" // a template has no component
		}
		if a.Component != want {
			t.Errorf("action %s %s: Component = %q, want %q", a.Type, a.Slug(), a.Component, want)
		}
	}

	// Existing attribute: the option and bind paths copy the component too.
	cur := schema.Current{
		Templates: map[string]schema.CurrentTemplate{"host": {ID: "t1", Slug: "host"}},
		Attributes: map[string]schema.CurrentAttribute{
			"cpu_arch": {ID: "a1", Slug: "cpu_arch", Type: "list", Options: []string{"amd64"}},
		},
	}
	p = schema.Diff(desiredWithComponent(), cur)
	var sawOption, sawBind bool
	for _, a := range p.Actions {
		if a.Type == schema.AddListOption && a.AttributeID == "a1" {
			sawOption = true
		}
		if a.Type == schema.BindAttribute {
			sawBind = true
		}
		if a.Type != schema.CreateTemplate && a.Component != "cpu" {
			t.Errorf("action %s %s: Component = %q, want cpu", a.Type, a.Slug(), a.Component)
		}
	}
	if !sawOption || !sawBind {
		t.Fatalf("fixture must exercise the option and bind paths: %+v", p.Actions)
	}
}

func TestDiff_ConflictCopiesComponent(t *testing.T) {
	cur := schema.Current{
		Templates:  map[string]schema.CurrentTemplate{"host": {ID: "t1", Slug: "host"}},
		Attributes: map[string]schema.CurrentAttribute{"cpu_model": {ID: "a2", Slug: "cpu_model", Type: "number"}},
	}
	p := schema.Diff(desiredWithComponent(), cur)
	if len(p.Conflicts) != 1 || p.Conflicts[0].Component != "cpu" {
		t.Fatalf("kind conflict must carry the component: %+v", p.Conflicts)
	}

	d := schema.Desired{
		Templates: []schema.DesiredTemplate{{Slug: "gadget", Name: "Gadget"}},
		Attributes: []schema.DesiredAttribute{
			{Slug: "a_ref", Name: "Ref", Kind: schema.KindReference, Templates: []string{"gadget"}, Target: "host", Display: "cpu_model", Component: "gadget"},
		},
	}
	cur = schema.Current{
		Templates: map[string]schema.CurrentTemplate{
			"host":   {ID: "t1", Slug: "host"},
			"gadget": {ID: "t2", Slug: "gadget"},
			"other":  {ID: "t3", Slug: "other"},
		},
		Attributes: map[string]schema.CurrentAttribute{"a_ref": {ID: "a9", Slug: "a_ref", Type: "reference", RefTemplateID: "t3"}},
	}
	p = schema.Diff(d, cur)
	if len(p.Conflicts) != 1 || p.Conflicts[0].Component != "gadget" {
		t.Fatalf("reference conflict must carry the component: %+v", p.Conflicts)
	}
}

func TestRender_ComponentForms(t *testing.T) {
	// Empty component: the plain text, no brackets.
	plain := schema.Diff(desired(), schema.Current{})
	plain.Conflicts = []schema.Conflict{{Slug: "x", Expected: "text", Actual: "number"}}
	text := plain.Text()
	if strings.Contains(text, "[") {
		t.Errorf("plan without components must not print brackets:\n%s", text)
	}
	if !strings.Contains(text, "! conflict x: exists as number, the manifest declares text\n") {
		t.Errorf("conflict text without component:\n%s", text)
	}

	// With a component: a suffix on action lines and the component in the conflict.
	p := schema.Diff(desiredWithComponent(), schema.Current{})
	p.Conflicts = []schema.Conflict{{Slug: "x", Component: "m", Expected: "text", Actual: "number"}}
	text = p.Text()
	for _, want := range []string{
		"+ template host (\"Host\")\n", // a template line has no suffix
		"+ attribute cpu_model (text) → host  [cpu]\n",
		"+ option cpu_arch: amd64  [cpu]\n",
		"! conflict x: exists as number, component m declares text\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("text rendering lacks %q:\n%s", want, text)
		}
	}

	bind := schema.Plan{Actions: []schema.Action{{Type: schema.BindAttribute, Attribute: "cpu_model", Template: "host", Component: "cpu"}}}
	if !strings.Contains(bind.Text(), "~ bind cpu_model → host  [cpu]\n") {
		t.Errorf("bind line:\n%s", bind.Text())
	}
}

func TestConflictError_ComponentForms(t *testing.T) {
	c := schema.Conflict{Slug: "cpu_model", Expected: "text", Actual: "number"}
	if got, want := c.Error(), `attribute "cpu_model" exists as number but the manifest declares text`; got != want {
		t.Errorf("without component: %q, want %q", got, want)
	}
	c.Component = "cpu"
	if got, want := c.Error(), `attribute "cpu_model" (component cpu) exists as number but the manifest declares text`; got != want {
		t.Errorf("with component: %q, want %q", got, want)
	}
}

func TestPlanJSON_Component(t *testing.T) {
	p := schema.Plan{
		Actions:   []schema.Action{{Type: schema.CreateAttribute, Attribute: "a", Component: "cpu"}, {Type: schema.CreateAttribute, Attribute: "b"}},
		Conflicts: []schema.Conflict{{Slug: "c", Component: "cpu"}, {Slug: "d"}},
	}
	raw, err := p.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Actions   []map[string]any `json:"actions"`
		Conflicts []map[string]any `json:"conflicts"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Actions[0]["component"] != "cpu" || doc.Conflicts[0]["component"] != "cpu" {
		t.Errorf("component missing from json:\n%s", raw)
	}
	if _, ok := doc.Actions[1]["component"]; ok {
		t.Errorf("empty component must be omitted from an action:\n%s", raw)
	}
	if _, ok := doc.Conflicts[1]["component"]; ok {
		t.Errorf("empty component must be omitted from a conflict:\n%s", raw)
	}
}

// fakeAPI is a minimal schema.API. createErr, when set, is returned by the
// first CreateAttribute call only; after it, ReadSchema shows the attribute.
type fakeAPI struct {
	createErr  error
	failAlways bool
	created    bool
}

func (f *fakeAPI) ReadSchema(context.Context) (schema.Current, error) {
	cur := schema.Current{
		Templates:  map[string]schema.CurrentTemplate{"host": {ID: "t1", Slug: "host"}},
		Attributes: map[string]schema.CurrentAttribute{},
	}
	if f.created {
		cur.Attributes["cpu_model"] = schema.CurrentAttribute{ID: "a1", Slug: "cpu_model", Type: "string"}
	}
	return cur, nil
}

func (f *fakeAPI) CreateTemplate(context.Context, schema.CreateTemplateParams) (string, error) {
	return "t1", nil
}

func (f *fakeAPI) CreateAttribute(context.Context, schema.CreateAttributeParams) (string, error) {
	if f.failAlways {
		return "", f.createErr
	}
	if f.createErr != nil && !f.created {
		f.created = true
		return "", f.createErr
	}
	f.created = true
	return "a1", nil
}

func (f *fakeAPI) AddListOption(context.Context, string, string) (string, error) { return "i1", nil }

func (f *fakeAPI) BindAttribute(context.Context, string, []string) error { return nil }

func oneAttribute(component string) schema.Desired {
	return schema.Desired{
		Templates:  []schema.DesiredTemplate{{Slug: "host", Name: "Host"}},
		Attributes: []schema.DesiredAttribute{{Slug: "cpu_model", Name: "CPU model", Kind: schema.KindText, Templates: []string{"host"}, Component: component}},
	}
}

// logRecords runs Apply and returns the JSON log records that it wrote.
func logRecords(t *testing.T, api schema.API, d schema.Desired) []map[string]any {
	t.Helper()
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	_, _ = schema.ApplyWith(context.Background(), api, d, schema.Current{}, log, settle.None())
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if line == "" {
			continue
		}
		var rec map[string]any
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("log line %q: %v", line, err)
		}
		out = append(out, rec)
	}
	return out
}

func TestApply_LogsComponentWhenSet(t *testing.T) {
	cases := []struct {
		name string
		api  func() *fakeAPI
		msg  string
	}{
		{"applied", func() *fakeAPI { return &fakeAPI{} }, "schema action applied"},
		{"exists", func() *fakeAPI { return &fakeAPI{createErr: schema.ErrAlreadyExists} }, "schema object already exists, re-planning"},
		{"failed", func() *fakeAPI {
			return &fakeAPI{createErr: context.DeadlineExceeded, failAlways: true}
		}, "schema action failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, component := range []string{"cpu", ""} {
				var found bool
				for _, rec := range logRecords(t, tc.api(), oneAttribute(component)) {
					if rec["msg"] != tc.msg || rec["attribute"] != "cpu_model" {
						continue
					}
					found = true
					got, has := rec["component"]
					if component == "" && has {
						t.Errorf("empty component must not be logged: %v", rec)
					}
					if component != "" && got != component {
						t.Errorf("component = %v, want %q: %v", got, component, rec)
					}
				}
				if !found {
					t.Errorf("no %q record for component %q", tc.msg, component)
				}
			}
		})
	}
}

// A reference line shows the target and then the component.
func TestRender_ReferenceWithComponent(t *testing.T) {
	d := withLink()
	for i := range d.Attributes {
		if d.Attributes[i].Slug == "a_gadget_host" {
			d.Attributes[i].Component = "gadget"
		}
	}
	text := schema.Diff(d, schema.Current{}).Text()
	if !strings.Contains(text, "+ attribute a_gadget_host (reference → host) → gadget  [gadget]\n") {
		t.Fatalf("plan text:\n%s", text)
	}
}
