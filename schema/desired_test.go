package schema_test

import (
	"testing"

	"github.com/omnismith-apps/go-kit/schema"
)

func TestKind_Valid(t *testing.T) {
	for _, k := range []schema.Kind{
		schema.KindText, schema.KindNumber, schema.KindBoolean, schema.KindDate,
		schema.KindDatetime, schema.KindList, schema.KindMetric, schema.KindReference,
	} {
		if !k.Valid() {
			t.Errorf("kind %q must be valid", k)
		}
	}
	for _, k := range []schema.Kind{"", "string", "file", "image", "markdown", "Text"} {
		if k.Valid() {
			t.Errorf("kind %q must not be valid", k)
		}
	}
}

func TestKinds(t *testing.T) {
	got := schema.Kinds()
	want := []schema.Kind{
		schema.KindText, schema.KindNumber, schema.KindBoolean, schema.KindDate,
		schema.KindDatetime, schema.KindList, schema.KindMetric, schema.KindReference,
	}
	if len(got) != len(want) {
		t.Fatalf("Kinds() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Kinds()[%d] = %q, want %q (stable order)", i, got[i], want[i])
		}
		if !got[i].Valid() {
			t.Errorf("Kinds()[%d] = %q is not valid", i, got[i])
		}
	}
	got[0] = "changed"
	if schema.Kinds()[0] != schema.KindText {
		t.Fatal("Kinds() must return a fresh slice on each call")
	}
}
