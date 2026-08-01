package typescript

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
	out, err := Generator{}.Generate(s)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "export interface User") {
		t.Fatalf("missing User interface:\n%s", out)
	}
	if !strings.Contains(out, "id: number") {
		t.Fatalf("missing id:\n%s", out)
	}
	if !strings.Contains(out, "name: string") {
		t.Fatalf("missing name:\n%s", out)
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
	out, err := Generator{}.Generate(s)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "email?: string") {
		t.Fatalf("want optional email:\n%s", out)
	}
	if !strings.Contains(out, "export interface Profile") && !strings.Contains(out, "profile") {
		t.Fatalf("want profile related output:\n%s", out)
	}
	if !strings.Contains(out, "tags?: string[]") && !strings.Contains(out, "tags: string[]") {
		// tags only in first sample → optional
		t.Fatalf("want tags field:\n%s", out)
	}
}

func TestGenerateUnion(t *testing.T) {
	s, err := infer.FromDocuments([][]byte{
		[]byte(`{"v":1}`),
		[]byte(`{"v":"x"}`),
	}, infer.Options{Name: "R"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Generator{}.Generate(s)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "number") || !strings.Contains(out, "string") {
		t.Fatalf("want number|string union:\n%s", out)
	}
	if !strings.Contains(out, "|") {
		t.Fatalf("want union pipe:\n%s", out)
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
	out, err := Generator{}.Generate(s)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "null") {
		t.Fatalf("want null in output:\n%s", out)
	}
}
