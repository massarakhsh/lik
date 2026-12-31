package lik

import (
	"encoding/json"
	"fmt"
	"runtime"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSerialize(t *testing.T) {
	set := SetFromString(`{"b":[3,"x",{"d":true,"c":1.5}],"a":{},"e":[]}`)
	want := `{"b":[3,"x",{"d":true,"c":1.5}],"a":{},"e":[]}`
	assert.Equal(t, want, set.Serialize())
	assert.Equal(t, want, set.SerializeJson())
	assert.Equal(t, `{b:[3,"x",{d:true,c:1.5}],a:{},e:[]}`, set.SerializeJavascript())
	assert.Equal(t, `{"a":{},"b":[3,"x",{"c":1.5,"d":true}],"e":[]}`, set.SortSerialize())
	assert.Equal(t, "{\n  \"b\":[\n    3,\n    \"x\",\n    {\n      \"d\":true,\n      \"c\":1.5\n    }\n  ],\n  \"a\":{},\n  \"e\":[]\n}", set.Format(""))
}

// Строка с любыми символами даёт корректный JSON и читается обратно без изменений
func TestSerializeEscape(t *testing.T) {
	text := "Хост \"a\"\\b/\u007f\u2028😀"
	for ch := rune(0); ch < 0x20; ch++ {
		text += string(ch) + "x"
	}
	set := BuildSet()
	set.SetValue("name", text)
	set.SetValue("tab\tkey", 1)
	for _, code := range []string{set.SerializeJson(), set.SortSerialize(), set.Format("")} {
		var data map[string]any
		if assert.NoError(t, json.Unmarshal([]byte(code), &data)) {
			assert.Equal(t, text, data["name"])
			assert.Contains(t, data, "tab\tkey")
		}
		if back := SetFromString(code); assert.NotNil(t, back) {
			assert.Equal(t, text, back.GetString("name"))
			assert.Equal(t, 1, int(back.GetInt("tab\tkey")))
		}
	}
}

func TestParseUnicode(t *testing.T) {
	for code, want := range map[string]string{
		`\u0041\u0444`:        "Aф",
		`a\u0026b=1`:          "a&b=1",
		`\ud83d\ude00!`:       "😀!",
		`\ud83d!`:             "\uFFFD!",
		`\ud83d\u0041`:        "\uFFFDA",
		`\u00`:                "u00",
		`\uzzzz`:              "uzzzz",
		`\f\t\b\n\r\/\\\"end`: "\f\t\b\n\r/\\\"end",
	} {
		if set := SetFromString(`{"a":"` + code + `","b":2}`); assert.NotNil(t, set, code) {
			assert.Equal(t, want, set.GetString("a"), code)
			assert.Equal(t, 2, int(set.GetInt("b")), code)
		}
	}
}

// Память должна расти пропорционально размеру: при склейке строк
// на 8-кратном списке она растёт примерно в 60 раз
func TestSerializeLinear(t *testing.T) {
	build := func(count int) Seter {
		list := BuildList()
		for n := 0; n < count; n++ {
			list.AddItems(BuildSet("id", fmt.Sprintf("object_%d", n), "active", true))
		}
		return BuildSet("list", list)
	}
	small, large := build(500), build(4000)
	for name, fun := range map[string]func(Seter) string{
		"SerializeJson": Seter.SerializeJson,
		"SortSerialize": Seter.SortSerialize,
		"ToJson":        Seter.ToJson,
	} {
		memory := func(set Seter) uint64 {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			fun(set)
			runtime.ReadMemStats(&after)
			return after.TotalAlloc - before.TotalAlloc
		}
		if ratio := float64(memory(large)) / float64(memory(small)); ratio > 16 {
			t.Errorf("%s: память выросла в %.0f раз", name, ratio)
		}
	}
}

func TestParseNull(t *testing.T) {
	set := SetFromString(`{"a":null,"b":{"c":null,"d":1},"e":null}`)
	if assert.NotNil(t, set) {
		assert.Equal(t, `{"b":{"d":1}}`, set.Serialize())
	}
	assert.Nil(t, SetFromString(`{"a":null,"b":}`))
	assert.Nil(t, SetFromString(`{"a":{"b":wrong}}`))
}

// Одну структуру можно сериализовать из нескольких потоков (проверять с -race)
func TestSerializeParallel(t *testing.T) {
	set := SetFromString(`{"b":[3,"x",{"d":true,"c":1.5}],"a":"\t"}`)
	json, sorted, format := set.SerializeJson(), set.SortSerialize(), set.ToJson()
	var wait sync.WaitGroup
	for n := 0; n < 8; n++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for k := 0; k < 200; k++ {
				if set.SerializeJson() != json || set.SortSerialize() != sorted || set.ToJson() != format {
					t.Error("результат изменился")
					return
				}
			}
		}()
	}
	wait.Wait()
}
