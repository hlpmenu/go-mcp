package meta

import (
	"errors"
	"reflect"
	"strings"

	"gopkg.hlmpn.dev/pkg/xprint"
)

type JSONTypeMap map[string]string

// Map Go type names (in lowercase) to JSON Schema types.
// For []byte, we map it to "string". It's expected that any []byte value will be base64 encoded.
// Note: JSON Schema uses "integer" and "number" for numeric types.
var jsonTypeMap = JSONTypeMap{
	"bool":    "boolean",
	"int":     "integer",
	"int8":    "integer",
	"int16":   "integer",
	"int32":   "integer",
	"int64":   "integer",
	"uint":    "integer",
	"uint8":   "integer",
	"uint16":  "integer",
	"uint32":  "integer",
	"uint64":  "integer",
	"uintptr": "integer",
	"float32": "number",
	"float64": "number",
	"string":  "string",
	"[]byte":  "string",
	"array":   "array",
	"map":     "object",
	"slice":   "array",
	"struct":  "object",
}

// Special return value to indicate that an empty schema should be used
const EmptySchemaType = "__empty_schema__"

var (
	ErrTypeNotAllowed = errors.New("type not allowed")
	ErrEmptyType      = errors.New("empty type provided")
)

const (
	jsonTypeArray  = "array"
	jsonTypeObject = "object"
)

func (j JSONTypeMap) Get(goType reflect.Type, kind reflect.Kind) (string, error) {

	kindStr := kind.String()

	switch xprint.Sprintf("%v", goType) {
	case "":
		return "", ErrEmptyType
	case "interface {}":
		return EmptySchemaType, nil
	case "[]uint8": // []byte appears as []uint8 in reflection
		return EmptySchemaType, nil
	case "json.RawMessage": // json.RawMessage (which is []byte alias)
		return EmptySchemaType, nil
	}

	// Handle pointer types by getting the underlying type
	if kindStr == "ptr" {
		underlyingType := goType.Elem()
		kindStr = underlyingType.Kind().String()
	}

	lowerType := strings.ToLower(kindStr)
	val, exists := j[lowerType]
	if exists {
		return val, nil
	}

	return "", ErrTypeNotAllowed
}
