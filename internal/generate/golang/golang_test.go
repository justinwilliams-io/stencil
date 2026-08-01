package golang

import (
	"strings"
	"testing"

	"github.com/justinwilliams-io/stencil/internal/infer"
)

func TestGenerateSimple(t *testing.T) {
	s, err := infer.FromBytes([]byte(`{"id":1,"name":"a"}`), infer.Options{Name: "User"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Generator{}.Generate(s, Options{Package: "models"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "package models") {
		t.Fatalf("missing package:\n%s", out)
	}
	if !strings.Contains(out, "type User struct") {
		t.Fatalf("missing User:\n%s", out)
	}
	if !strings.Contains(out, "ID ") || !strings.Contains(out, `json:"id"`) {
		t.Fatalf("missing ID field:\n%s", out)
	}
	if !strings.Contains(out, "Name string") {
		t.Fatalf("missing Name:\n%s", out)
	}
}

func TestGenerateOptionalAndNested(t *testing.T) {
	s, err := infer.FromDocuments([][]byte{
		[]byte(`{"id":1,"profile":{"bio":"x"},"tags":["a"]}`),
		[]byte(`{"id":2,"email":"e@x.com"}`),
	}, infer.Options{Name: "User"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Generator{}.Generate(s, Options{Package: "types"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Email *string") && !strings.Contains(out, "omitempty") {
		t.Fatalf("want optional email:\n%s", out)
	}
	if !strings.Contains(out, "type Profile struct") {
		t.Fatalf("want Profile type:\n%s", out)
	}
	if !strings.Contains(out, "Tags") || !strings.Contains(out, "[]string") {
		t.Fatalf("want Tags slice:\n%s", out)
	}
}

func TestGenerateNullUnion(t *testing.T) {
	s, err := infer.FromDocuments([][]byte{
		[]byte(`{"a":1}`),
		[]byte(`{"a":null}`),
	}, infer.Options{Name: "R", Nullable: infer.NullableUnion})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Generator{}.Generate(s, Options{})
	if err != nil {
		t.Fatal(err)
	}
	// int | null → *int64
	if !strings.Contains(out, "*int64") {
		t.Fatalf("want *int64 for nullable int:\n%s", out)
	}
}

func TestGenerateUnionFallback(t *testing.T) {
	s, err := infer.FromDocuments([][]byte{
		[]byte(`{"v":1}`),
		[]byte(`{"v":"x"}`),
	}, infer.Options{Name: "R"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Generator{}.Generate(s, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "any") {
		t.Fatalf("want any for mixed union:\n%s", out)
	}
}

func TestDefaultPackage(t *testing.T) {
	s, err := infer.FromBytes([]byte(`{"x":1}`), infer.Options{Name: "T"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Generator{}.Generate(s, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "package types") {
		t.Fatalf("default package types:\n%s", out)
	}
}
