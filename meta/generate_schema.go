package meta

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcplog"
)

// getTypeForAnyField returns appropriate JSON Schema type for "any" fields
// to avoid schema ambiguity with Claude Opus and other strict models
func getTypeForAnyField(fieldType reflect.Type) string {
	switch fmt.Sprintf("%v", fieldType) {
	case "interface {}":
		// interface{} fields become objects to allow any structure
		return jsonTypeObject
	case "[]uint8", "[]byte":
		// []byte should be base64 encoded strings
		return "string"
	case "json.RawMessage":
		// json.RawMessage can be any valid JSON, so object is safest
		return jsonTypeObject
	default:
		// Fallback to object for any unknown "any" types
		return jsonTypeObject
	}
}

func (meta *FunctionMeta) Raw() (json.RawMessage, error) {
	var b strings.Builder
	b.WriteString("{")

	props, err := meta.genProps()
	if err != nil {
		return nil, fmt.Errorf("error generating properties: %v", err)
	}

	if props == nil {
		b.WriteString("}")
		return json.RawMessage(b.String()), nil
	}

	first := true
	for key, value := range props {
		if !first {
			b.WriteString(",")
		}
		first = false
		fmt.Fprintf(&b, "%s:%s", strconv.Quote(key), value)
	}

	b.WriteString("}")
	return json.RawMessage(b.String()), nil
}

func (meta *FunctionMeta) genProps() (map[string]string, error) {
	schema := meta.Schema
	if schema == nil || reflect.ValueOf(schema).IsNil() {
		return nil, nil //nolint:nilnil //
	}

	schemaType := reflect.TypeOf(schema).Elem()

	result := make(map[string]string)

	b := &strings.Builder{}

	for i := range schemaType.NumField() {

		field := schemaType.Field(i)
		jsonTag := field.Tag.Get("json")
		// trim off any extra tags like `json:"field_name,omitempty"`
		jsonTag = trimExtraJsonTags(jsonTag)

		// If the json tag is still invalid, panic
		if strings.Contains(jsonTag, ",") {
			mcplog.Printf("Invalid json tag for field %s: %s", field.Name, jsonTag)
			return nil, fmt.Errorf("field %s missing required tags", field.Name)
		}

		optionalTag := field.Tag.Get("optional")
		if optionalTag != "true" {

			meta.required = append(meta.required, jsonTag)
		}

		desc := field.Tag.Get("description")
		if jsonTag == "" || desc == "" {
			return nil, fmt.Errorf("field %s missing required tags", field.Name)
		}

		fieldType := field.Type

		fieldKind := field.Type.Kind()

		jsonType, err := jsonTypeMap.Get(fieldType, fieldKind)

		if err != nil {
			return nil, fmt.Errorf("unsupported type for field %s: %v", field.Name, err)
		}

		b.Reset()

		// Handle EmptySchemaType (interface{}, []byte, json.RawMessage)
		if jsonType == EmptySchemaType {
			// Provide appropriate types for "any" fields to avoid schema ambiguity
			typeForAny := getTypeForAnyField(fieldType)
			fmt.Fprintf(b, "{\"description\":%s,\"type\":%s}",
				strconv.Quote(desc),
				strconv.Quote(typeForAny))
		} else {
			fmt.Fprintf(b, "{\"description\":%s,\"type\":%s",
				strconv.Quote(desc),
				strconv.Quote(jsonType))

			switch {
			case jsonType == jsonTypeObject && fieldKind == reflect.Map:
				b.WriteString(",\"additionalProperties\":{")
				mapstr, err := processMap(fieldType)
				if err != nil {
					return nil, fmt.Errorf("in map %s: %v", field.Name, err)
				}
				b.WriteString(mapstr)
				b.WriteString("}")

			case jsonType == jsonTypeObject:
				b.WriteString(",\"properties\":{")
				objstr, err := processObject(fieldType)
				if err != nil {
					return nil, fmt.Errorf("in nested object %s: %v", field.Name, err)
				}
				b.WriteString(objstr)
				b.WriteString("}")

			case jsonType == jsonTypeArray:
				b.WriteString(",\"items\":{")
				err := processArray(fieldType, fieldKind, b)
				if err != nil {
					mcplog.Printf("Error processing array %s: %v", field.Name, err)
				}
				b.WriteString("}")
			}

			b.WriteString("}")
		}

		result[jsonTag] = b.String()
	}

	return result, nil
}

func processArray(elemType reflect.Type, _ reflect.Kind, b *strings.Builder) error {

	itemKind := elemType.Elem().Kind()
	itemType := elemType.Elem()

	jsonType, err := jsonTypeMap.Get(itemType, itemKind)
	if err != nil {
		return fmt.Errorf("unsupported element type: %v", itemKind)
	}

	// Handle EmptySchemaType (interface{}, []byte, json.RawMessage)
	if jsonType == EmptySchemaType {
		// Provide appropriate type for "any" fields to avoid schema ambiguity
		typeForAny := getTypeForAnyField(itemType)
		fmt.Fprintf(b, `"type":%s`, strconv.Quote(typeForAny))
		return nil
	}

	// Handle complex element types
	switch itemKind {
	case reflect.Struct:
		fmt.Fprintf(b, `"type":"object","properties":{`)
		objStr, err := processObject(itemType)
		if err != nil {
			return fmt.Errorf("in array element struct: %v", err)
		}
		b.WriteString(objStr)
		b.WriteString("}")

	case reflect.Map:
		fmt.Fprintf(b, `"type":"object","additionalProperties":{`)
		mapStr, err := processMap(itemType)
		if err != nil {
			return fmt.Errorf("in array element map: %v", err)
		}
		b.WriteString(mapStr)
		b.WriteString("}")

	case reflect.Slice, reflect.Array:
		fmt.Fprintf(b, `"type":"array","items":{`)
		if err := processArray(itemType, itemKind, b); err != nil {
			return fmt.Errorf("in nested array: %v", err)
		}
		b.WriteString("}")

	case reflect.Interface:
		// Interface types should be handled as EmptySchemaType above
		// This is a fallback that shouldn't normally be reached
		return nil

	default:
		// Simple types
		fmt.Fprintf(b, `"type":%s`, strconv.Quote(jsonType))
	}

	return nil
}

func processObject(elemType reflect.Type) (string, error) {
	var result strings.Builder

	for i := range elemType.NumField() {
		field := elemType.Field(i)
		jsonTag := field.Tag.Get("json")
		// trim off any extra tags like `json:"field_name,omitempty"`
		jsonTag = trimExtraJsonTags(jsonTag)

		// If the json tag is still invalid, panic
		if strings.Contains(jsonTag, ",") {
			mcplog.Printf("Invalid json tag for field %s: %s", field.Name, jsonTag)
			return "", fmt.Errorf("field %s missing required tags", field.Name)
		}

		fieldType := field.Type
		fieldKind := fieldType.Kind()

		desc := field.Tag.Get("description")
		if jsonTag == "" || desc == "" {
			return "", fmt.Errorf("field %s missing required tags", field.Name)
		}

		jsonType, err := jsonTypeMap.Get(fieldType, fieldKind)
		if err != nil {
			return "", fmt.Errorf("unsupported type for field %s: %v", field.Name, err)
		}

		if i > 0 {
			result.WriteString(",")
		}

		// Handle EmptySchemaType (interface{}, []byte, json.RawMessage)
		if jsonType == EmptySchemaType {
			// Provide appropriate type for "any" fields to avoid schema ambiguity
			typeForAny := getTypeForAnyField(fieldType)
			fmt.Fprintf(&result, "%s:{\"description\":%s,\"type\":%s}",
				strconv.Quote(jsonTag),
				strconv.Quote(desc),
				strconv.Quote(typeForAny))
		} else {
			// Write field name and common type structure
			fmt.Fprintf(&result, "%s:{\"description\":%s,\"type\":%s",
				strconv.Quote(jsonTag),
				strconv.Quote(desc),
				strconv.Quote(jsonType))

			// Add extra properties based on type
			switch {
			case jsonType == jsonTypeObject && fieldKind == reflect.Map:
				result.WriteString(",\"additionalProperties\":{")
				mapStr, err := processMap(fieldType)
				if err != nil {
					return "", fmt.Errorf("in map field %s: %v", field.Name, err)
				}
				result.WriteString(mapStr)
				result.WriteString("}")

			case jsonType == jsonTypeObject:
				result.WriteString(",\"properties\":{")
				nestedObj, err := processObject(fieldType)
				if err != nil {
					return "", fmt.Errorf("in nested object %s: %v", field.Name, err)
				}
				result.WriteString(nestedObj)
				result.WriteString("}")

			case jsonType == jsonTypeArray:
				result.WriteString(",\"items\":{")
				if err := processArray(fieldType, fieldKind, &result); err != nil {
					return "", fmt.Errorf("in array field %s: %v", field.Name, err)
				}
				result.WriteString("}")
			}

			result.WriteString("}")
		}
	}

	return result.String(), nil
}

func processMap(mapType reflect.Type) (string, error) {
	// Validate that the key type is string
	keyType := mapType.Key()
	if keyType.Kind() != reflect.String {
		return "", fmt.Errorf("map key must be string, got %s", keyType.Kind())
	}

	// Get the value type
	valueType := mapType.Elem()
	valueKind := valueType.Kind()

	jsonType, err := jsonTypeMap.Get(valueType, valueKind)
	if err != nil {
		return "", fmt.Errorf("unsupported map value type: %v", valueKind)
	}

	var result strings.Builder

	// Handle EmptySchemaType (interface{}, []byte, json.RawMessage)
	if jsonType == EmptySchemaType {
		// Provide appropriate type for "any" fields to avoid schema ambiguity
		typeForAny := getTypeForAnyField(valueType)
		return "\"type\":" + strconv.Quote(typeForAny), nil
	}

	// Handle complex value types
	switch {
	case jsonType == jsonTypeObject && valueKind == reflect.Map:
		fmt.Fprintf(&result, `"type":"object","additionalProperties":{`)
		nestedMapStr, err := processMap(valueType)
		if err != nil {
			return "", fmt.Errorf("in nested map: %v", err)
		}
		result.WriteString(nestedMapStr)
		result.WriteString("}")
	case jsonType == jsonTypeObject:
		fmt.Fprintf(&result, `"type":"object","properties":{`)
		objStr, err := processObject(valueType)
		if err != nil {
			return "", fmt.Errorf("in map value struct: %v", err)
		}
		result.WriteString(objStr)
		result.WriteString("}")
	case jsonType == jsonTypeArray:
		fmt.Fprintf(&result, `"type":"array","items":{`)
		if err := processArray(valueType, valueKind, &result); err != nil {
			return "", fmt.Errorf("in map value array: %v", err)
		}
		result.WriteString("}")
	default:
		// Simple types
		fmt.Fprintf(&result, "\"type\":%s", strconv.Quote(jsonType))
	}

	return result.String(), nil
}

func trimExtraJsonTags(tag string) string {
	// Split on comma and return only the first part (the actual field name)
	if idx := strings.Index(tag, ","); idx != -1 {
		return tag[:idx]
	}

	return tag
}
