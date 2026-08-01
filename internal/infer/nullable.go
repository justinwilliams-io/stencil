package infer

import "github.com/justinwilliams-io/stencil/internal/schema"

// applyNullable rewrites types according to the selected null-handling mode.
func applyNullable(t schema.Type, mode NullableMode) schema.Type {
	if t == nil {
		return schema.Any()
	}
	switch mode {
	case NullableOptional:
		return applyOptionalMode(t)
	case NullableStrict:
		return applyStrictMode(t)
	default:
		return applyUnionMode(t)
	}
}

// applyUnionMode keeps null in unions; only walks structure.
func applyUnionMode(t schema.Type) schema.Type {
	return mapType(t, func(t schema.Type) schema.Type {
		return t
	})
}

// applyOptionalMode: null on a field → optional field without null;
// bare null → still null; unions drop null and mark handled at field level.
func applyOptionalMode(t schema.Type) schema.Type {
	switch v := t.(type) {
	case schema.ObjectType:
		fields := make([]schema.Field, len(v.Fields))
		for i, f := range v.Fields {
			ft, hadNull := stripNull(f.Type)
			fields[i] = schema.Field{
				Name:     f.Name,
				Type:     applyOptionalMode(ft),
				Optional: f.Optional || hadNull,
			}
			if fields[i].Type == nil || (fields[i].Type.Kind() == schema.KindNull) {
				// Field was only null.
				fields[i].Type = schema.Any()
				fields[i].Optional = true
			}
		}
		return schema.ObjectType{Fields: fields}
	case schema.ArrayType:
		return schema.ArrayType{Elem: applyOptionalMode(v.Elem)}
	case schema.UnionType:
		stripped, _ := stripNull(v)
		return applyOptionalMode(stripped)
	default:
		return t
	}
}

// applyStrictMode ensures null stays visible in unions; missing stays optional.
func applyStrictMode(t schema.Type) schema.Type {
	switch v := t.(type) {
	case schema.ObjectType:
		fields := make([]schema.Field, len(v.Fields))
		for i, f := range v.Fields {
			fields[i] = schema.Field{
				Name:     f.Name,
				Type:     applyStrictMode(f.Type),
				Optional: f.Optional,
			}
		}
		return schema.ObjectType{Fields: fields}
	case schema.ArrayType:
		return schema.ArrayType{Elem: applyStrictMode(v.Elem)}
	case schema.UnionType:
		variants := make([]schema.Type, len(v.Variants))
		for i, x := range v.Variants {
			variants[i] = applyStrictMode(x)
		}
		return schema.Normalize(schema.UnionType{Variants: variants})
	default:
		return t
	}
}

func stripNull(t schema.Type) (schema.Type, bool) {
	t = schema.Normalize(t)
	switch v := t.(type) {
	case schema.NullType:
		return schema.Any(), true
	case schema.UnionType:
		var rest []schema.Type
		had := false
		for _, x := range v.Variants {
			if x.Kind() == schema.KindNull {
				had = true
				continue
			}
			rest = append(rest, x)
		}
		if !had {
			return t, false
		}
		switch len(rest) {
		case 0:
			return schema.Any(), true
		case 1:
			return rest[0], true
		default:
			return schema.UnionType{Variants: rest}, true
		}
	default:
		return t, false
	}
}

func mapType(t schema.Type, fn func(schema.Type) schema.Type) schema.Type {
	switch v := t.(type) {
	case schema.ObjectType:
		fields := make([]schema.Field, len(v.Fields))
		for i, f := range v.Fields {
			fields[i] = schema.Field{
				Name:     f.Name,
				Type:     mapType(f.Type, fn),
				Optional: f.Optional,
			}
		}
		return fn(schema.ObjectType{Fields: fields})
	case schema.ArrayType:
		return fn(schema.ArrayType{Elem: mapType(v.Elem, fn)})
	case schema.UnionType:
		variants := make([]schema.Type, len(v.Variants))
		for i, x := range v.Variants {
			variants[i] = mapType(x, fn)
		}
		return fn(schema.Normalize(schema.UnionType{Variants: variants}))
	default:
		return fn(t)
	}
}
