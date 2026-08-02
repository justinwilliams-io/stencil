package python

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
	out, err := Generator{}.Generate(s, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "@dataclass") || !strings.Contains(out, "class User") {
		t.Fatalf("missing User dataclass:\n%s", out)
	}
	if !strings.Contains(out, "id: int") {
		t.Fatalf("missing id:\n%s", out)
	}
	if !strings.Contains(out, "name: str") {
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
	out, err := Generator{}.Generate(s, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "email: Optional[str]") {
		t.Fatalf("want optional email:\n%s", out)
	}
	if !strings.Contains(out, "class Profile") {
		t.Fatalf("want Profile type:\n%s", out)
	}
	if !strings.Contains(out, "tags: Optional[list[str]]") && !strings.Contains(out, "tags: list[str]") {
		t.Fatalf("want tags field:\n%s", out)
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
	if !strings.Contains(out, "Optional[int]") {
		t.Fatalf("want Optional[int]:\n%s", out)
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
	out, err := Generator{}.Generate(s, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Union[") {
		t.Fatalf("want Union for mixed types:\n%s", out)
	}
}
