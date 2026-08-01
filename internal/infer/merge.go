package infer

import (
	"fmt"
	"sort"

	"github.com/justinwilliams-io/stencil/internal/schema"
)

// MergeTypes combines two types into the least upper bound.
func MergeTypes(a, b schema.Type) schema.Type {
	if a == nil {
		return schema.Normalize(b)
	}
	if b == nil {
		return schema.Normalize(a)
	}
	a = schema.Normalize(a)
	b = schema.Normalize(b)

	if schema.Equal(a, b) {
		return a
	}

	// Any absorbs nothing useful — prefer the other side.
	if a.Kind() == schema.KindAny {
		return b
	}
	if b.Kind() == schema.KindAny {
		return a
	}

	// Integer + Number → Number
	if isNumeric(a) && isNumeric(b) {
		if a.Kind() == schema.KindNumber || b.Kind() == schema.KindNumber {
			return schema.Number()
		}
		return schema.Integer()
	}

	// Named types with same name: merge underlying if both named same; else union.
	if an, ok := a.(schema.NamedType); ok {
		if bn, ok := b.(schema.NamedType); ok && an.Name == bn.Name {
			return a
		}
	}

	// Arrays: merge element types.
	if aa, ok := a.(schema.ArrayType); ok {
		if ba, ok := b.(schema.ArrayType); ok {
			return schema.Array(MergeTypes(aa.Elem, ba.Elem))
		}
	}

	// Objects: field-wise merge.
	if ao, ok := a.(schema.ObjectType); ok {
		if bo, ok := b.(schema.ObjectType); ok {
			return mergeObjects(ao, bo)
		}
	}

	// Unions: flatten via normalize.
	var variants []schema.Type
	variants = appendVariants(variants, a)
	variants = appendVariants(variants, b)
	return schema.Normalize(schema.Union(variants...))
}

func isNumeric(t schema.Type) bool {
	k := t.Kind()
	return k == schema.KindInteger || k == schema.KindNumber
}

func appendVariants(out []schema.Type, t schema.Type) []schema.Type {
	if u, ok := t.(schema.UnionType); ok {
		return append(out, u.Variants...)
	}
	return append(out, t)
}

func mergeObjects(a, b schema.ObjectType) schema.Type {
	names := map[string]struct{}{}
	for _, f := range a.Fields {
		names[f.Name] = struct{}{}
	}
	for _, f := range b.Fields {
		names[f.Name] = struct{}{}
	}
	keys := make([]string, 0, len(names))
	for k := range names {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	fields := make([]schema.Field, 0, len(keys))
	for _, name := range keys {
		fa, oka := a.FieldByName(name)
		fb, okb := b.FieldByName(name)
		switch {
		case oka && okb:
			fields = append(fields, schema.Field{
				Name:     name,
				Type:     MergeTypes(fa.Type, fb.Type),
				Optional: fa.Optional || fb.Optional,
			})
		case oka:
			fields = append(fields, schema.Field{
				Name:     name,
				Type:     fa.Type,
				Optional: true,
			})
		default:
			fields = append(fields, schema.Field{
				Name:     name,
				Type:     fb.Type,
				Optional: true,
			})
		}
	}
	return schema.ObjectType{Fields: fields}
}

// MergeSchemas merges two schemas with the same root name.
func MergeSchemas(a, b *schema.Schema) (*schema.Schema, error) {
	if a == nil {
		return b, nil
	}
	if b == nil {
		return a, nil
	}
	name := a.Name
	if name == "" {
		name = b.Name
	}
	if a.Name != "" && b.Name != "" && a.Name != b.Name {
		// Prefer first name; still merge structures.
		name = a.Name
	}

	defs := map[string]schema.Type{}
	for k, v := range a.Definitions {
		defs[k] = v
	}
	for k, v := range b.Definitions {
		if existing, ok := defs[k]; ok {
			// Same definition name: merge object bodies if both objects; else union.
			defs[k] = mergeDef(existing, v)
		} else {
			defs[k] = v
		}
	}

	// When merging named refs that point at merged defs, root merge is enough.
	root := MergeTypes(derefForMerge(a.Root, a.Definitions), derefForMerge(b.Root, b.Definitions))

	// If root became a plain object, keep it inline; re-link named children from defs.
	// Named types inside fields already reference defs by name.
	// After deref merge, nested objects may be inlined — re-extract is complex.
	// Simpler approach: merge roots without full deref; merge named pairwise.

	root = MergeTypes(a.Root, b.Root)

	// Align definitions referenced by both sides.
	s := schema.NormalizeSchema(&schema.Schema{
		Name:        name,
		Root:        root,
		Definitions: defs,
	})
	if err := schema.Validate(s); err != nil {
		// Validation can fail if a named ref was dropped; try repairing by keeping union roots.
		return nil, fmt.Errorf("merged schema invalid: %w", err)
	}
	return s, nil
}

func mergeDef(a, b schema.Type) schema.Type {
	a = schema.Normalize(a)
	b = schema.Normalize(b)
	if ao, ok := a.(schema.ObjectType); ok {
		if bo, ok := b.(schema.ObjectType); ok {
			return mergeObjects(ao, bo)
		}
	}
	return MergeTypes(a, b)
}

// derefForMerge expands a single named layer for object merging when both sides
// use different definition names for equivalent structures. Kept for future use.
func derefForMerge(t schema.Type, defs map[string]schema.Type) schema.Type {
	if n, ok := t.(schema.NamedType); ok {
		if d, ok := defs[n.Name]; ok {
			return d
		}
	}
	return t
}
