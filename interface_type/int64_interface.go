package interface_type

import (
	"encoding/json"
	"strconv"
)

// ItemInt64Interface 下拉框选项
type ItemInt64Interface interface {
	Value() int64
	Text() string
}

type ItemInt64 struct {
	Value int64  `json:"value"`
	Text  string `json:"text"`
}

func MarshalJSONInt64(item ItemInt64Interface) ([]byte, error) {
	return json.Marshal(ItemInt64{
		Value: item.Value(),
		Text:  item.Text(),
	})
}

func UnmarshalJSONInt64(data []byte) (value int64, err error) {
	item := &ItemInt64{}
	if err = json.Unmarshal(data, item); err != nil {
		if value, err = strconv.ParseInt(string(data), 10, 64); err == nil {
			return value, nil
		}
		return 0, err
	}
	return item.Value, nil
}
