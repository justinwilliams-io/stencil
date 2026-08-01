package schema

// Kind identifies the concrete Type variant.
type Kind int

const (
	KindAny Kind = iota
	KindNull
	KindBool
	KindString
	KindInteger
	KindNumber
	KindArray
	KindObject
	KindUnion
	KindNamed
)

func (k Kind) String() string {
	switch k {
	case KindAny:
		return "any"
	case KindNull:
		return "null"
	case KindBool:
		return "bool"
	case KindString:
		return "string"
	case KindInteger:
		return "integer"
	case KindNumber:
		return "number"
	case KindArray:
		return "array"
	case KindObject:
		return "object"
	case KindUnion:
		return "union"
	case KindNamed:
		return "named"
	default:
		return "unknown"
	}
}

// Schema is the language-agnostic intermediate representation.
type Schema struct {
	Name        string
	Root        Type
	Definitions map[string]Type
}

// Type is a node in the intermediate schema.
type Type interface {
	Kind() Kind
}

// AnyType is used when no evidence is available (e.g. empty arrays).
type AnyType struct{}

func (AnyType) Kind() Kind { return KindAny }

// NullType represents JSON null.
type NullType struct{}

func (NullType) Kind() Kind { return KindNull }

// BoolType represents a JSON boolean.
type BoolType struct{}

func (BoolType) Kind() Kind { return KindBool }

// StringType represents a JSON string.
type StringType struct{}

func (StringType) Kind() Kind { return KindString }

// IntegerType represents a JSON number with no fractional part.
type IntegerType struct{}

func (IntegerType) Kind() Kind { return KindInteger }

// NumberType represents a JSON number (float or unknown precision).
type NumberType struct{}

func (NumberType) Kind() Kind { return KindNumber }

// ArrayType represents a JSON array.
type ArrayType struct {
	Elem Type
}

func (ArrayType) Kind() Kind { return KindArray }

// Field is a property of an object type.
type Field struct {
	Name     string
	Type     Type
	Optional bool
}

// ObjectType represents a JSON object.
type ObjectType struct {
	Fields []Field
}

func (ObjectType) Kind() Kind { return KindObject }

// FieldByName returns the field with the given name, if present.
func (o ObjectType) FieldByName(name string) (Field, bool) {
	for _, f := range o.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

// UnionType represents a sum of alternative types.
type UnionType struct {
	Variants []Type
}

func (UnionType) Kind() Kind { return KindUnion }

// NamedType is a reference to an entry in Schema.Definitions.
type NamedType struct {
	Name string
}

func (NamedType) Kind() Kind { return KindNamed }

// Helpers for constructing singleton-like values without allocations everywhere.

func Any() Type     { return AnyType{} }
func Null() Type    { return NullType{} }
func Bool() Type    { return BoolType{} }
func String() Type  { return StringType{} }
func Integer() Type { return IntegerType{} }
func Number() Type  { return NumberType{} }

func Array(elem Type) Type {
	if elem == nil {
		elem = Any()
	}
	return ArrayType{Elem: elem}
}

func Object(fields ...Field) Type {
	return ObjectType{Fields: fields}
}

func Union(variants ...Type) Type {
	return UnionType{Variants: variants}
}

func Named(name string) Type {
	return NamedType{Name: name}
}
