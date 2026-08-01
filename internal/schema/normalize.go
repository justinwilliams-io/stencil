package schema

import (
	"sort"
)

// Normalize flattens nested unions, deduplicates variants, and sorts object fields.
func Normalize(t Type) Type {
	if t == nil {
		return Any()
	}
	switch v := t.(type) {
	case ArrayType:
		return ArrayType{Elem: Normalize(v.Elem)}
	case ObjectType:
		fields := make([]Field, len(v.Fields))
		copy(fields, v.Fields)
		for i := range fields {
			fields[i].Type = Normalize(fields[i].Type)
		}
		sort.Slice(fields, func(i, j int) bool {
			return fields[i].Name < fields[j].Name
		})
		return ObjectType{Fields: fields}
	case UnionType:
		return normalizeUnion(v.Variants)
	default:
		return t
	}
}

func normalizeUnion(variants []Type) Type {
	var flat []Type
	for _, v := range variants {
		n := Normalize(v)
		if u, ok := n.(UnionType); ok {
			flat = append(flat, u.Variants...)
		} else {
			flat = append(flat, n)
		}
	}

	// Deduplicate by structural key; prefer Number over Integer when both present.
	seen := make(map[string]Type)
	hasNumber := false
	hasInteger := false
	for _, v := range flat {
		switch v.Kind() {
		case KindNumber:
			hasNumber = true
		case KindInteger:
			hasInteger = true
		}
		key := typeKey(v)
		if _, ok := seen[key]; !ok {
			seen[key] = v
		}
	}
	if hasNumber && hasInteger {
		delete(seen, typeKey(Integer()))
	}

	out := make([]Type, 0, len(seen))
	for _, v := range seen {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		return typeKey(out[i]) < typeKey(out[j])
	})

	switch len(out) {
	case 0:
		return Any()
	case 1:
		return out[0]
	default:
		return UnionType{Variants: out}
	}
}

// typeKey produces a stable structural fingerprint for deduplication.
func typeKey(t Type) string {
	if t == nil {
		return "any"
	}
	switch v := t.(type) {
	case AnyType:
		return "any"
	case NullType:
		return "null"
	case BoolType:
		return "bool"
	case StringType:
		return "string"
	case IntegerType:
		return "integer"
	case NumberType:
		return "number"
	case NamedType:
		return "named:" + v.Name
	case ArrayType:
		return "array[" + typeKey(v.Elem) + "]"
	case ObjectType:
		s := "object{"
		for i, f := range v.Fields {
			if i > 0 {
				s += ","
			}
			opt := ""
			if f.Optional {
				opt = "?"
			}
			s += f.Name + opt + ":" + typeKey(f.Type)
		}
		return s + "}"
	case UnionType:
		s := "union("
		keys := make([]string, len(v.Variants))
		for i, x := range v.Variants {
			keys[i] = typeKey(x)
		}
		sort.Strings(keys)
		for i, k := range keys {
			if i > 0 {
				s += "|"
			}
			s += k
		}
		return s + ")"
	default:
		return t.Kind().String()
	}
}

// Equal reports whether two types are structurally equal after normalization.
func Equal(a, b Type) bool {
	return typeKey(Normalize(a)) == typeKey(Normalize(b))
}

// NormalizeSchema normalizes root and all definitions.
func NormalizeSchema(s *Schema) *Schema {
	if s == nil {
		return &Schema{Name: "Root", Root: Any(), Definitions: map[string]Type{}}
	}
	out := &Schema{
		Name:        s.Name,
		Root:        Normalize(s.Root),
		Definitions: make(map[string]Type, len(s.Definitions)),
	}
	if out.Name == "" {
		out.Name = "Root"
	}
	for k, v := range s.Definitions {
		out.Definitions[k] = Normalize(v)
	}
	return out
}
