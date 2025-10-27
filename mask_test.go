package logger

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMaskString_Default(t *testing.T) {
	cfg := &MaskConfig{MaskType: Default}
	assert.Equal(t, "*****", maskString("anything", cfg))
}

func TestMaskString_FullMask(t *testing.T) {
	cfg := &MaskConfig{MaskType: FullMask}
	assert.Equal(t, "******", maskString("secret", cfg))
}

func TestMaskString_PartialMask_Basic(t *testing.T) {
	cfg := &MaskConfig{MaskType: PartialMask, ShowFirst: 2, ShowLast: 2}
	assert.Equal(t, "12**90", maskString("123490", cfg))
}

func TestMaskString_PartialMask_OverShowFallbackToFull(t *testing.T) {
	cfg := &MaskConfig{MaskType: PartialMask, ShowFirst: 3, ShowLast: 3}
	// length 5, showFirst+showLast >= length -> full mask
	assert.Equal(t, "*****", maskString("abcde", cfg))
}

func TestMaskString_ShortInputs(t *testing.T) {
	cfg := &MaskConfig{MaskType: FullMask}
	assert.Equal(t, "*", maskString("", cfg))
	assert.Equal(t, "*", maskString("a", cfg))
}

func TestMaskString_VeryLongInput(t *testing.T) {
	cfg := &MaskConfig{MaskType: FullMask}
	long := make([]byte, 260)
	for i := range long {
		long[i] = 'x'
	}
	// Per implementation: length >= 255 -> "*"
	assert.Equal(t, "*", maskString(string(long), cfg))
}

func TestShouldMask_CaseInsensitive(t *testing.T) {
	cfgs := []*MaskConfig{{Field: "Password"}}
	ok, cfg := shouldMask("password", cfgs)
	assert.True(t, ok)
	assert.Equal(t, cfgs[0], cfg)
}

func TestMaskValue_String_Int_Float(t *testing.T) {
	cfg := &MaskConfig{MaskType: FullMask}
	assert.Equal(t, "******", maskValue("secret", cfg))
	assert.Equal(t, numberFormat, maskValue(123, cfg))
	assert.Equal(t, numberFormat, maskValue(int64(123), cfg))
	assert.Equal(t, numberFormat, maskValue(12.3, cfg))
}

func TestMaskValue_ArrayInterfaces(t *testing.T) {
	cfg := &MaskConfig{MaskType: PartialMask, ShowFirst: 1, ShowLast: 1}
	in := []interface{}{"abcd", 10, 3.14}
	out := maskValue(in, cfg).([]interface{})
	assert.Equal(t, []interface{}{"a**d", numberFormat, numberFormat}, out)
}

func TestMaskValue_MapStringSliceString(t *testing.T) {
	cfg := &MaskConfig{MaskType: PartialMask, ShowFirst: 1, ShowLast: 1}
	in := map[string][]string{"k": {"abcd", "xy"}}
	out := maskValue(in, cfg).(map[string][]string)
	assert.NotEmpty(t, out)
}

func TestMaskValue_MapStringSliceInterface(t *testing.T) {
	cfg := &MaskConfig{MaskType: PartialMask, ShowFirst: 1, ShowLast: 1}
	in := map[string][]interface{}{"k": {"abcd", 5}}
	out := maskValue(in, cfg).(map[string][]interface{})
	assert.Equal(t, map[string][]interface{}{"k": {"a**d", numberFormat}}, out)
}

func TestMaskValue_MapInterfaceSliceString(t *testing.T) {
	cfg := &MaskConfig{MaskType: PartialMask, ShowFirst: 1, ShowLast: 1}
	in := map[interface{}][]string{"k": {"abcd"}}
	out := maskValue(in, cfg).(map[interface{}][]string)
	expected := map[interface{}][]string{"k": {"a**d"}}
	assert.True(t, reflect.DeepEqual(expected, out))
}

func TestMaskValue_MapInterfaceSliceInterface(t *testing.T) {
	cfg := &MaskConfig{MaskType: PartialMask, ShowFirst: 1, ShowLast: 1}
	in := map[interface{}][]interface{}{"k": {"abcd", 1}}
	out := maskValue(in, cfg).(map[interface{}][]interface{})
	expected := map[interface{}][]interface{}{"k": {"a**d", numberFormat}}
	assert.True(t, reflect.DeepEqual(expected, out))
}

func TestMaskValue_MapStringInterface_Recursive(t *testing.T) {
	cfg := &MaskConfig{MaskType: PartialMask, ShowFirst: 1, ShowLast: 1}
	in := map[string]interface{}{
		"a": "abcd",
		"b": 10,
		"c": []interface{}{"wxyz", 2.5},
	}
	out := maskValue(in, cfg).(map[string]interface{})
	assert.Equal(t, "a**d", out["a"])                              // string masked
	assert.Equal(t, numberFormat, out["b"])                        // number masked
	assert.Equal(t, []interface{}{"w**z", numberFormat}, out["c"]) // slice masked
}

func TestMaskValue_MapInterfaceInterface_Recursive(t *testing.T) {
	cfg := &MaskConfig{MaskType: PartialMask, ShowFirst: 1, ShowLast: 1}
	in := map[interface{}]interface{}{
		"a": "abcd",
		1:   2.0,
	}
	out := maskValue(in, cfg).(map[interface{}]interface{})
	expected := map[interface{}]interface{}{
		"a": "a**d",
		1:   numberFormat,
	}
	assert.True(t, reflect.DeepEqual(expected, out))
}

func TestMaskNestedJSON(t *testing.T) {
	cfgs := []*MaskConfig{
		{Field: "password", MaskType: FullMask},
		{Field: "token", MaskType: PartialMask, ShowFirst: 2, ShowLast: 2},
		{Field: "age", MaskType: Default},
	}
	data := map[string]interface{}{
		"password": "secret",
		"profile": map[string]interface{}{
			"token": "ABCDEFGH",
			"age":   25,
		},
	}

	maskNestedJSON(data, cfgs)

	assert.Equal(t, "******", data["password"]) // full mask length
	nested := data["profile"].(map[string]interface{})
	assert.Equal(t, "AB****GH", nested["token"]) // partial mask
	assert.Equal(t, numberFormat, nested["age"]) // default masking of number -> *****
}

func TestMaskJSON_Success(t *testing.T) {
	cfgs := []*MaskConfig{
		{Field: "secret", MaskType: FullMask},
	}
	payload := map[string]interface{}{"secret": "topsecret", "other": 1}
	raw, _ := json.Marshal(payload)

	out := maskJSON(string(raw), cfgs)
	m := out.(map[string]interface{})
	assert.Equal(t, "*********", m["secret"]) // 9 stars for len("topsecret")
	assert.Equal(t, float64(1), m["other"])   // untouched since not configured
}

func TestMaskJSON_InvalidJSON(t *testing.T) {
	cfgs := []*MaskConfig{{Field: "secret", MaskType: FullMask}}
	out := maskJSON("{invalid json}", cfgs)
	assert.Equal(t, "", out)
}
