package interface_type

import (
	"encoding/json"
	"strconv"
)

// ItemStringInterface 下拉框选项
type ItemStringInterface interface {
	Value() string
	Text() string
}

type ItemString struct {
	Value string `json:"value"`
	Text  string `json:"text"`
}

func MarshalJSONString(item ItemStringInterface) ([]byte, error) {
	return json.Marshal(ItemString{
		Value: item.Value(),
		Text:  item.Text(),
	})
}

func UnmarshalJSONString(data []byte) (value string, err error) {
	item := &ItemString{}
	var value64 string
	if err = json.Unmarshal(data, item); err != nil {
		if value64, err = strconv.Unquote(string(data)); err == nil {
			return value64, nil
		}
		return "", err
	}
	return item.Value, nil
}
