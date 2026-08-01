package infer

import (
	"testing"

	"github.com/justinwilliams-io/stencil/internal/schema"
)

func TestFromBytesPrimitives(t *testing.T) {
	s, err := FromBytes([]byte(`{"ok":true,"n":1,"f":1.5,"s":"hi","z":null}`), Options{Name: "Sample"})
	if err != nil {
		t.Fatal(err)
	}
	obj, ok := s.Root.(schema.ObjectType)
	if !ok {
		t.Fatalf("root want object, got %T", s.Root)
	}
	assertField(t, obj, "ok", schema.KindBool, false)
	assertField(t, obj, "n", schema.KindInteger, false)
	assertField(t, obj, "f", schema.KindNumber, false)
	assertField(t, obj, "s", schema.KindString, false)
	assertField(t, obj, "z", schema.KindNull, false)
}

func TestFromBytesNestedAndArray(t *testing.T) {
	raw := `{
		"id": 1,
		"tags": ["a", "b"],
		"profile": {"bio": "x"}
	}`
	s, err := FromBytes([]byte(raw), Options{Name: "User"})
	if err != nil {
		t.Fatal(err)
	}
	obj := s.Root.(schema.ObjectType)
	tags, ok := obj.FieldByName("tags")
	if !ok {
		t.Fatal("missing tags")
	}
	arr, ok := tags.Type.(schema.ArrayType)
	if !ok || arr.Elem.Kind() != schema.KindString {
		t.Fatalf("tags want string[], got %#v", tags.Type)
	}
	prof, ok := obj.FieldByName("profile")
	if !ok {
		t.Fatal("missing profile")
	}
	named, ok := prof.Type.(schema.NamedType)
	if !ok {
		t.Fatalf("profile want named, got %T", prof.Type)
	}
	if _, ok := s.Definitions[named.Name]; !ok {
		t.Fatalf("missing definition %s", named.Name)
	}
}

func TestEmptyArray(t *testing.T) {
	s, err := FromBytes([]byte(`{"items":[]}`), Options{Name: "R"})
	if err != nil {
		t.Fatal(err)
	}
	obj := s.Root.(schema.ObjectType)
	f, _ := obj.FieldByName("items")
	arr := f.Type.(schema.ArrayType)
	if arr.Elem.Kind() != schema.KindAny {
		t.Fatalf("empty array elem want any, got %v", arr.Elem.Kind())
	}
}

func TestMergeOptionalFields(t *testing.T) {
	s, err := FromDocuments([][]byte{
		[]byte(`{"id":1,"name":"a"}`),
		[]byte(`{"id":2}`),
	}, Options{Name: "User"})
	if err != nil {
		t.Fatal(err)
	}
	obj := s.Root.(schema.ObjectType)
	id, _ := obj.FieldByName("id")
	if id.Optional {
		t.Fatal("id should be required")
	}
	name, ok := obj.FieldByName("name")
	if !ok || !name.Optional {
		t.Fatalf("name should be optional, got ok=%v optional=%v", ok, name.Optional)
	}
}

func TestMergeTypeConflictUnion(t *testing.T) {
	s, err := FromDocuments([][]byte{
		[]byte(`{"value":1}`),
		[]byte(`{"value":"x"}`),
	}, Options{Name: "R"})
	if err != nil {
		t.Fatal(err)
	}
	obj := s.Root.(schema.ObjectType)
	f, _ := obj.FieldByName("value")
	if f.Type.Kind() != schema.KindUnion {
		t.Fatalf("want union, got %v (%T)", f.Type.Kind(), f.Type)
	}
}

func TestArrayOfObjectsAsSamples(t *testing.T) {
	s, err := FromDocuments([][]byte{
		[]byte(`[{"id":1},{"id":2,"email":"a@b.c"}]`),
	}, Options{Name: "User"})
	if err != nil {
		t.Fatal(err)
	}
	obj := s.Root.(schema.ObjectType)
	email, ok := obj.FieldByName("email")
	if !ok || !email.Optional {
		t.Fatalf("email should be optional field")
	}
}

func TestNullableOptional(t *testing.T) {
	s, err := FromBytes([]byte(`{"a":null,"b":1}`), Options{
		Name:     "R",
		Nullable: NullableOptional,
	})
	if err != nil {
		t.Fatal(err)
	}
	obj := s.Root.(schema.ObjectType)
	a, _ := obj.FieldByName("a")
	if !a.Optional {
		t.Fatal("a should be optional under optional mode")
	}
	if a.Type.Kind() == schema.KindNull {
		t.Fatal("a should not remain pure null under optional mode")
	}
}

func TestNullableUnionKeepsNull(t *testing.T) {
	s, err := FromDocuments([][]byte{
		[]byte(`{"a":1}`),
		[]byte(`{"a":null}`),
	}, Options{Name: "R", Nullable: NullableUnion})
	if err != nil {
		t.Fatal(err)
	}
	obj := s.Root.(schema.ObjectType)
	a, _ := obj.FieldByName("a")
	if a.Type.Kind() != schema.KindUnion {
		t.Fatalf("want union with null, got %v", a.Type.Kind())
	}
	u := a.Type.(schema.UnionType)
	hasNull := false
	for _, v := range u.Variants {
		if v.Kind() == schema.KindNull {
			hasNull = true
		}
	}
	if !hasNull {
		t.Fatal("union should include null")
	}
}

func assertField(t *testing.T, obj schema.ObjectType, name string, kind schema.Kind, optional bool) {
	t.Helper()
	f, ok := obj.FieldByName(name)
	if !ok {
		t.Fatalf("missing field %q", name)
	}
	if f.Type.Kind() != kind {
		t.Fatalf("field %q kind=%v want %v", name, f.Type.Kind(), kind)
	}
	if f.Optional != optional {
		t.Fatalf("field %q optional=%v want %v", name, f.Optional, optional)
	}
}
