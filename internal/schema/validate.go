package schema

import "fmt"

// Validate performs lightweight checks on a schema.
func Validate(s *Schema) error {
	if s == nil {
		return fmt.Errorf("schema is nil")
	}
	if s.Name == "" {
		return fmt.Errorf("schema name is empty")
	}
	if s.Root == nil {
		return fmt.Errorf("schema root is nil")
	}
	if err := validateType(s.Root, s.Definitions, map[string]bool{}); err != nil {
		return fmt.Errorf("root: %w", err)
	}
	for name, t := range s.Definitions {
		if name == "" {
			return fmt.Errorf("definition with empty name")
		}
		if t == nil {
			return fmt.Errorf("definition %q is nil", name)
		}
		if err := validateType(t, s.Definitions, map[string]bool{name: true}); err != nil {
			return fmt.Errorf("definition %q: %w", name, err)
		}
	}
	return nil
}

func validateType(t Type, defs map[string]Type, visiting map[string]bool) error {
	if t == nil {
		return fmt.Errorf("nil type")
	}
	switch v := t.(type) {
	case ArrayType:
		return validateType(v.Elem, defs, visiting)
	case ObjectType:
		seen := map[string]bool{}
		for _, f := range v.Fields {
			if f.Name == "" {
				return fmt.Errorf("object field with empty name")
			}
			if seen[f.Name] {
				return fmt.Errorf("duplicate field %q", f.Name)
			}
			seen[f.Name] = true
			if err := validateType(f.Type, defs, visiting); err != nil {
				return fmt.Errorf("field %q: %w", f.Name, err)
			}
		}
		return nil
	case UnionType:
		if len(v.Variants) < 2 {
			return fmt.Errorf("union must have at least 2 variants")
		}
		for i, x := range v.Variants {
			if err := validateType(x, defs, visiting); err != nil {
				return fmt.Errorf("variant %d: %w", i, err)
			}
		}
		return nil
	case NamedType:
		if v.Name == "" {
			return fmt.Errorf("named type with empty name")
		}
		if _, ok := defs[v.Name]; !ok {
			return fmt.Errorf("unknown named type %q", v.Name)
		}
		if visiting[v.Name] {
			// Allow recursive types; cycle is fine for generators that support it.
			return nil
		}
		visiting[v.Name] = true
		err := validateType(defs[v.Name], defs, visiting)
		delete(visiting, v.Name)
		return err
	default:
		return nil
	}
}
