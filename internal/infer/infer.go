package infer

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"

	"github.com/justinwilliams-io/stencil/internal/schema"
	"github.com/justinwilliams-io/stencil/internal/util"
)

// NullableMode controls how JSON null and missing keys are represented.
type NullableMode string

const (
	// NullableUnion: null → include null in union; missing → optional only.
	NullableUnion NullableMode = "union"
	// NullableOptional: null and missing both → optional; strip pure null where possible.
	NullableOptional NullableMode = "optional"
	// NullableStrict: null is always T | null; missing → optional.
	NullableStrict NullableMode = "strict"
)

// ParseNullableMode validates a mode string.
func ParseNullableMode(s string) (NullableMode, error) {
	switch NullableMode(s) {
	case NullableUnion, NullableOptional, NullableStrict:
		return NullableMode(s), nil
	case "":
		return NullableUnion, nil
	default:
		return "", fmt.Errorf("invalid nullable mode %q (want union|optional|strict)", s)
	}
}

// Options configure inference.
type Options struct {
	Name     string
	Nullable NullableMode
}

// FromBytes infers a schema from a single JSON document (object, array, or primitive).
func FromBytes(data []byte, opts Options) (*schema.Schema, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil, fmt.Errorf("empty JSON input")
	}
	var v any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("parse JSON: trailing data")
	}
	return FromValue(v, opts)
}

// FromValue infers a schema from a decoded JSON value.
func FromValue(v any, opts Options) (*schema.Schema, error) {
	if opts.Name == "" {
		opts.Name = "Root"
	}
	if opts.Nullable == "" {
		opts.Nullable = NullableUnion
	}
	opts.Name = util.PascalCase(opts.Name)

	b := &builder{
		opts:        opts,
		definitions: map[string]schema.Type{},
		usedNames:   map[string]bool{opts.Name: true},
	}
	root := b.infer(v, opts.Name, true)
	root = applyNullable(root, opts.Nullable)
	for name, t := range b.definitions {
		b.definitions[name] = applyNullable(t, opts.Nullable)
	}

	s := schema.NormalizeSchema(&schema.Schema{
		Name:        opts.Name,
		Root:        root,
		Definitions: b.definitions,
	})
	if err := schema.Validate(s); err != nil {
		return nil, err
	}
	return s, nil
}

// FromValues merges multiple decoded JSON values into one schema.
func FromValues(values []any, opts Options) (*schema.Schema, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("no JSON values to infer")
	}
	if opts.Nullable == "" {
		opts.Nullable = NullableUnion
	}
	var merged *schema.Schema
	for i, v := range values {
		// Defer nullable application until after merge for consistent optional/null handling.
		s, err := FromValue(v, Options{Name: opts.Name, Nullable: NullableUnion})
		if err != nil {
			return nil, fmt.Errorf("sample %d: %w", i+1, err)
		}
		if merged == nil {
			merged = s
			continue
		}
		merged, err = MergeSchemas(merged, s)
		if err != nil {
			return nil, fmt.Errorf("merge sample %d: %w", i+1, err)
		}
	}
	merged.Root = applyNullable(merged.Root, opts.Nullable)
	for k, t := range merged.Definitions {
		merged.Definitions[k] = applyNullable(t, opts.Nullable)
	}
	merged = schema.NormalizeSchema(merged)
	if err := schema.Validate(merged); err != nil {
		return nil, err
	}
	return merged, nil
}

// FromDocuments infers from multiple raw JSON documents.
func FromDocuments(docs [][]byte, opts Options) (*schema.Schema, error) {
	var values []any
	for i, doc := range docs {
		doc = bytes.TrimSpace(doc)
		if len(doc) == 0 {
			return nil, fmt.Errorf("document %d: empty JSON input", i+1)
		}
		var v any
		dec := json.NewDecoder(bytes.NewReader(doc))
		dec.UseNumber()
		if err := dec.Decode(&v); err != nil {
			return nil, fmt.Errorf("document %d: %w", i+1, err)
		}
		if dec.More() {
			return nil, fmt.Errorf("document %d: trailing data", i+1)
		}
		if arr, ok := v.([]any); ok && len(arr) > 0 && allObjects(arr) {
			values = append(values, arr...)
			continue
		}
		values = append(values, v)
	}
	return FromValues(values, opts)
}

func allObjects(arr []any) bool {
	for _, x := range arr {
		if _, ok := x.(map[string]any); !ok {
			return false
		}
	}
	return true
}

type builder struct {
	opts        Options
	definitions map[string]schema.Type
	usedNames   map[string]bool
}

func (b *builder) infer(v any, hint string, isRoot bool) schema.Type {
	if v == nil {
		return schema.Null()
	}
	switch x := v.(type) {
	case bool:
		return schema.Bool()
	case string:
		return schema.String()
	case json.Number:
		return inferNumber(x)
	case float64:
		if x == math.Trunc(x) && !math.IsInf(x, 0) && math.Abs(x) <= float64(math.MaxInt64) {
			return schema.Integer()
		}
		return schema.Number()
	case []any:
		return b.inferArray(x, hint)
	case map[string]any:
		return b.inferObject(x, hint, isRoot)
	default:
		return schema.Any()
	}
}

func inferNumber(n json.Number) schema.Type {
	if _, err := n.Int64(); err == nil {
		return schema.Integer()
	}
	if _, err := n.Float64(); err == nil {
		return schema.Number()
	}
	return schema.Number()
}

func (b *builder) inferArray(arr []any, hint string) schema.Type {
	if len(arr) == 0 {
		return schema.Array(schema.Any())
	}
	elemHint := util.PascalCase(hint) + "Item"
	var elem schema.Type
	for i, item := range arr {
		t := b.infer(item, elemHint, false)
		if i == 0 {
			elem = t
			continue
		}
		elem = MergeTypes(elem, t)
	}
	return schema.Array(elem)
}

func (b *builder) inferObject(obj map[string]any, hint string, isRoot bool) schema.Type {
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	fields := make([]schema.Field, 0, len(keys))
	for _, k := range keys {
		fieldHint := util.PascalCase(k)
		ft := b.infer(obj[k], fieldHint, false)
		fields = append(fields, schema.Field{
			Name:     k,
			Type:     ft,
			Optional: false,
		})
	}
	objType := schema.ObjectType{Fields: fields}

	if isRoot {
		return objType
	}
	name := util.UniqueName(util.PascalCase(hint), b.usedNames)
	b.definitions[name] = objType
	return schema.Named(name)
}
