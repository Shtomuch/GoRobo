package documentstore

import (
	"encoding/json"
	"fmt"
	"reflect"
)

func MarshalDocument(input any) (*Document, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: input is nil", ErrMarshalFailed)
	}

	jsonBytes, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMarshalFailed, err)
	}

	var dataMap map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &dataMap); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMarshalFailed, err)
	}

	doc := NewDocument()
	for key, value := range dataMap {
		fieldType, err := inferDocumentFieldType(value)
		if err != nil {
			return nil, fmt.Errorf("%w: field %s: %v", ErrMarshalFailed, key, err)
		}

		doc.Fields[key] = DocumentField{
			Type:  fieldType,
			Value: value,
		}
	}

	return doc, nil
}

func UnmarshalDocument(doc *Document, output any) error {
	if doc == nil {
		return fmt.Errorf("%w", ErrNilDocument)
	}

	if output == nil {
		return fmt.Errorf("%w", ErrNilOutput)
	}

	outputValue := reflect.ValueOf(output)
	if outputValue.Kind() != reflect.Ptr {
		return fmt.Errorf("%w", ErrOutputNotPointer)
	}

	if doc.Fields == nil {
		return fmt.Errorf("%w: document has nil fields", ErrUnmarshalFailed)
	}

	dataMap := make(map[string]interface{})
	for key, field := range doc.Fields {
		dataMap[key] = field.Value
	}

	jsonBytes, err := json.Marshal(dataMap)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnmarshalFailed, err)
	}

	if err := json.Unmarshal(jsonBytes, output); err != nil {
		return fmt.Errorf("%w: %v", ErrUnmarshalFailed, err)
	}

	return nil
}

func inferDocumentFieldType(value interface{}) (DocumentFieldType, error) {
	if value == nil {
		return "", fmt.Errorf("%w: nil value", ErrUnsupportedDocumentField)
	}

	switch v := value.(type) {
	case string:
		return DocumentFieldTypeString, nil
	case float64, float32, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return DocumentFieldTypeNumber, nil
	case bool:
		return DocumentFieldTypeBool, nil
	case []interface{}:
		return DocumentFieldTypeArray, nil
	case map[string]interface{}:
		return DocumentFieldTypeObject, nil
	default:
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Slice, reflect.Array:
			return DocumentFieldTypeArray, nil
		case reflect.Map, reflect.Struct:
			return DocumentFieldTypeObject, nil
		default:
			return "", fmt.Errorf("%w: type %T", ErrUnsupportedDocumentField, v)
		}
	}
}
