package csharp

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
	out, err := Generator{}.Generate(s, Options{Package: "MyApp.Models"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "namespace MyApp.Models;") {
		t.Fatalf("missing namespace:\n%s", out)
	}
	if !strings.Contains(out, "public sealed class User") {
		t.Fatalf("missing User:\n%s", out)
	}
	if !strings.Contains(out, `[JsonPropertyName("id")]`) || !strings.Contains(out, "long Id") {
		t.Fatalf("missing Id:\n%s", out)
	}
	if !strings.Contains(out, "string Name") {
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
	out, err := Generator{}.Generate(s, Options{Package: "Types"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "public sealed class Profile") {
		t.Fatalf("want Profile type:\n%s", out)
	}
	if !strings.Contains(out, "List<string>?") && !strings.Contains(out, "List<string>") {
		t.Fatalf("want tags list:\n%s", out)
	}
	if !strings.Contains(out, "string? Email") {
		t.Fatalf("want optional Email:\n%s", out)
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
	if !strings.Contains(out, "long? A") {
		t.Fatalf("want long? A:\n%s", out)
	}
}

func TestDefaultNamespace(t *testing.T) {
	s, err := infer.FromBytes([]byte(`{"x":1}`), infer.Options{Name: "T"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := Generator{}.Generate(s, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "namespace Types;") {
		t.Fatalf("default namespace Types:\n%s", out)
	}
}
