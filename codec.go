package lexwareoffice

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"iter"
	"reflect"
	"regexp"
	"strings"
)

// Decimal is an exact JSON number lexeme. Use ParseDecimal to validate user
// input, or use a literal such as Decimal("61.90") in a typed record.
type Decimal string

var jsonNumber = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

func ParseDecimal(value string) (Decimal, error) {
	if !jsonNumber.MatchString(value) {
		return "", fmt.Errorf("invalid decimal %q", value)
	}
	return Decimal(value), nil
}

func (d Decimal) String() string { return string(d) }

func (d Decimal) MarshalJSON() ([]byte, error) {
	if _, err := ParseDecimal(string(d)); err != nil {
		return nil, err
	}
	return []byte(d), nil
}

func (d *Decimal) UnmarshalJSON(data []byte) error {
	value, err := ParseDecimal(string(data))
	if err != nil {
		return err
	}
	*d = value
	return nil
}

// FromJSON reads a Lexware DTO. Unknown fields are ignored. Required fields
// must be present and non-null, including fields in nested records.
func FromJSON[T any](data []byte) (T, error) {
	var result, zero T
	if err := checkRecord(data, reflect.TypeFor[T]()); err != nil {
		return zero, err
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return zero, err
	}
	if input, ok := any(result).(interface{ validate() error }); ok {
		if err := input.validate(); err != nil {
			return zero, err
		}
	}
	return result, nil
}

func checkRecord(data []byte, typ reflect.Type) error {
	typ = indirectType(typ)
	if typ.Kind() != reflect.Struct {
		return fmt.Errorf("expected a Lexware DTO struct, got %v", typ)
	}
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if fields == nil {
		return fmt.Errorf("expected a JSON object for %v", typ)
	}
	for field := range recordFields(typ) {
		raw := fields[field.name]
		if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
			if field.required {
				return fmt.Errorf("missing required field %s", field.name)
			}
			continue
		}
		if err := checkField(raw, indirectType(field.Type)); err != nil {
			return fmt.Errorf("%s: %w", field.name, err)
		}
	}
	return nil
}

func checkField(data jsontext.Value, typ reflect.Type) error {
	switch typ.Kind() {
	case reflect.Struct:
		return checkRecord(data, typ)
	case reflect.Slice:
		var list []jsontext.Value
		if err := json.Unmarshal(data, &list); err != nil {
			return err
		}
		for index, item := range list {
			if bytes.Equal(item, []byte("null")) {
				return fmt.Errorf("null item at index %d", index)
			}
			if err := checkField(item, typ.Elem()); err != nil {
				return fmt.Errorf("item %d: %w", index, err)
			}
		}
	default:
		if typ.Implements(reflect.TypeFor[wireEnum]()) {
			enum := reflect.New(typ)
			if err := json.Unmarshal(data, enum.Interface()); err != nil {
				return err
			}
			return checkEnum(enum.Elem().Interface().(wireEnum))
		}
	}
	return nil
}

type recordField struct {
	reflect.StructField
	name     string
	required bool
	readOnly bool
}

func recordFields(typ reflect.Type) iter.Seq[recordField] {
	return func(yield func(recordField) bool) {
		for _, field := range reflect.VisibleFields(typ) {
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if name == "" || name == "-" {
				continue
			}
			mode := field.Tag.Get("lexware")
			required := mode == "required" || (mode != "readonly" && field.Type.Kind() != reflect.Pointer && field.Type.Kind() != reflect.Slice)
			if !yield(recordField{field, name, required, mode == "readonly"}) {
				return
			}
		}
	}
}

func indirectType(typ reflect.Type) reflect.Type {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	return typ
}

// writeJSON projects the same DTOs onto their writable fields, before the
// JSON codec sees them. A read-only field can never leak into a request.
func writeJSON(value any) ([]byte, error) {
	object, err := writeObject(reflect.ValueOf(value))
	if err != nil {
		return nil, err
	}
	return json.Marshal(object, json.Deterministic(true))
}

func writeObject(value reflect.Value) (map[string]any, error) {
	object := make(map[string]any)
	for field := range recordFields(value.Type()) {
		if field.readOnly {
			continue
		}
		member := value.FieldByIndex(field.Index)
		if (member.Kind() == reflect.Pointer || member.Kind() == reflect.Slice) && member.IsNil() {
			if field.required {
				return nil, fmt.Errorf("missing required field %s", field.name)
			}
			continue
		}
		encoded, err := writeField(member)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", field.name, err)
		}
		object[field.name] = encoded
	}
	return object, nil
}

func writeField(value reflect.Value) (any, error) {
	value = reflect.Indirect(value)
	switch value.Kind() {
	case reflect.Struct:
		return writeObject(value)
	case reflect.Slice:
		list := make([]any, value.Len())
		for index := range list {
			item, err := writeField(value.Index(index))
			if err != nil {
				return nil, fmt.Errorf("item %d: %w", index, err)
			}
			list[index] = item
		}
		return list, nil
	default:
		scalar := value.Interface()
		if enum, ok := scalar.(wireEnum); ok {
			return scalar, checkEnum(enum)
		}
		return scalar, nil
	}
}
