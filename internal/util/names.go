package util

import (
	"strings"
	"unicode"
)

// PascalCase converts a JSON-ish identifier to PascalCase.
func PascalCase(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "Root"
	}
	parts := splitIdent(s)
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		runes := []rune(strings.ToLower(p))
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	out := b.String()
	if out == "" {
		return "Root"
	}
	// TypeScript/Go identifiers cannot start with a digit.
	if unicode.IsDigit(rune(out[0])) {
		return "N" + out
	}
	return out
}

// CamelCase converts a JSON-ish identifier to camelCase.
func CamelCase(s string) string {
	p := PascalCase(s)
	if p == "" {
		return p
	}
	runes := []rune(p)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

// SnakeCase converts a JSON-ish identifier to snake_case.
func SnakeCase(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "root"
	}
	parts := splitIdent(s)
	var out []string
	for _, p := range parts {
		if p == "" {
			continue
		}
		out = append(out, strings.ToLower(p))
	}
	if len(out) == 0 {
		return "root"
	}
	joined := strings.Join(out, "_")
	if unicode.IsDigit(rune(joined[0])) {
		return "n_" + joined
	}
	return joined
}

// IsValidIdent reports whether s is a safe identifier for TS/Go-like languages.
func IsValidIdent(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if i == 0 {
			if !unicode.IsLetter(r) && r != '_' && r != '$' {
				return false
			}
			continue
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '$' {
			return false
		}
	}
	return true
}

// SafeIdent returns s if valid, otherwise a quoted-safe fallback name.
func SafeIdent(s string) string {
	if IsValidIdent(s) {
		return s
	}
	// Fall back to a sanitized Pascal/camel form.
	return CamelCase(s)
}

func splitIdent(s string) []string {
	s = strings.ReplaceAll(s, "-", "_")
	s = strings.ReplaceAll(s, ".", "_")
	s = strings.ReplaceAll(s, " ", "_")
	// Split on underscores and camelCase boundaries.
	var parts []string
	for _, chunk := range strings.Split(s, "_") {
		parts = append(parts, splitCamel(chunk)...)
	}
	return parts
}

func splitCamel(s string) []string {
	if s == "" {
		return nil
	}
	var parts []string
	var cur strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || (unicode.IsUpper(prev) && nextLower) {
				parts = append(parts, cur.String())
				cur.Reset()
			}
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		parts = append(parts, cur.String())
	}
	return parts
}

// UniqueName returns name if unused, otherwise name2, name3, ...
func UniqueName(base string, used map[string]bool) string {
	if base == "" {
		base = "Type"
	}
	if !used[base] {
		used[base] = true
		return base
	}
	for i := 2; ; i++ {
		candidate := base + itoa(i)
		if !used[candidate] {
			used[candidate] = true
			return candidate
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append(digits, byte('0'+n%10))
		n /= 10
	}
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}
	return string(digits)
}
