package logger

import (
	"encoding/json"
	"io"
	"reflect"
)

func decodeBodyToInterface(input interface{}) interface{} {
	if input == nil {
		return nil
	}

	var data []byte
	var err error

	switch v := input.(type) {
	case io.ReadCloser:
		defer v.Close()
		data, err = io.ReadAll(v)
	case io.Reader:
		data, err = io.ReadAll(v)
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		val := reflect.ValueOf(v)
		kind := val.Kind()
		if (kind == reflect.Struct) || (kind == reflect.Interface && !val.IsNil()) {
			data, err = json.Marshal(v)
			if err != nil {
				return nil
			}
			var result interface{}
			if json.Unmarshal(data, &result) == nil {
				return result
			}
			return nil
		}

		return nil
	}

	if err != nil {
		return nil
	}

	var result interface{}
	if err := json.Unmarshal(data, &result); err == nil {
		return result
	}

	return nil
}
