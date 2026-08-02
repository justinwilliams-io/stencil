package util

import "testing"

func TestPascalCase(t *testing.T) {
	cases := map[string]string{
		"user_id":   "UserId",
		"user-name": "UserName",
		"alreadyOK": "AlreadyOk",
		"XMLParser": "XmlParser",
		"":          "Root",
		"123abc":    "N123abc",
	}
	for in, want := range cases {
		if got := PascalCase(in); got != want {
			t.Errorf("PascalCase(%q)=%q want %q", in, got, want)
		}
	}
}

func TestUniqueName(t *testing.T) {
	used := map[string]bool{}
	a := UniqueName("User", used)
	b := UniqueName("User", used)
	if a != "User" || b != "User2" {
		t.Fatalf("got %q %q", a, b)
	}
}

func TestSnakeCase(t *testing.T) {
	cases := map[string]string{
		"userId":    "user_id",
		"UserName":  "user_name",
		"already_ok": "already_ok",
		"":          "root",
		"123abc":    "n_123abc",
	}
	for in, want := range cases {
		if got := SnakeCase(in); got != want {
			t.Errorf("SnakeCase(%q)=%q want %q", in, got, want)
		}
	}
}
