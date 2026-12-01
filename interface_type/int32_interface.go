package interface_type

import (
	"encoding/json"
	"strconv"
)

// ItemInt32Interface 下拉框选项
type ItemInt32Interface interface {
	Value() int32
	Text() string
}

type ItemInt32 struct {
	Value int32  `json:"value"`
	Text  string `json:"text"`
}

func MarshalJSONInt32(item ItemInt32Interface) ([]byte, error) {
	return json.Marshal(ItemInt32{
		Value: item.Value(),
		Text:  item.Text(),
	})
}

func UnmarshalJSONInt32(data []byte) (value int32, err error) {
	item := &ItemInt32{}
	var value64 int64
	if err = json.Unmarshal(data, item); err != nil {
		if value64, err = strconv.ParseInt(string(data), 10, 64); err == nil {
			value = int32(value64)
			return value, nil
		}
		return 0, err
	}
	return item.Value, nil
}
