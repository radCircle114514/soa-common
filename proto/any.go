package proto

import (
	"encoding/json"

	"github.com/golang/protobuf/ptypes/any"
	"github.com/mumushuiding/util"
	"github.com/pkg/errors"
)

// ParseAnyToData converts a protobuf Any to interface{}
func ParseAnyToData(data *any.Any) interface{} {
	var result interface{}
	err := json.Unmarshal(data.Value, &result)
	if err != nil {
		panic(errors.Wrap(err, "解析Any失败"))
	}
	return result
}

// ParseAnyToDataList converts a list of protobuf Any to []interface{}
func ParseAnyToDataList(anyDataList []*any.Any) []interface{} {
	var dataList []interface{}
	for _, anyData := range anyDataList {
		data := ParseAnyToData(anyData)
		dataList = append(dataList, data)
	}
	return dataList
}

// ParseAnyToMap converts a protobuf Any to map[string]interface{}
func ParseAnyToMap(data *any.Any) map[string]interface{} {
	var result map[string]interface{}
	err := json.Unmarshal(data.Value, &result)
	if err != nil {
		panic(errors.Wrap(err, "解析Any失败"))
	}
	return result
}

// ParseAnyToMapList converts a list of protobuf Any to []map[string]interface{}
func ParseAnyToMapList(anyDataList []*any.Any) []map[string]interface{} {
	var mapList []map[string]interface{}
	for _, anyData := range anyDataList {
		map1 := ParseAnyToMap(anyData)
		mapList = append(mapList, map1)
	}
	return mapList
}

// ParseMapToAny converts a map to protobuf Any
func ParseMapToAny(data map[string]interface{}) (*any.Any, error) {
	jsonStr, err := util.ToJSONStr(data)
	if err != nil {
		return nil, err
	}
	return &any.Any{Value: []byte(jsonStr)}, nil
}

// ParseMapListToAnyList converts a list of maps to protobuf Any list
func ParseMapListToAnyList(dataList []map[string]interface{}) ([]*any.Any, error) {
	var anyList []*any.Any
	for _, data := range dataList {
		anyData, err := ParseMapToAny(data)
		if err != nil {
			return nil, err
		}
		anyList = append(anyList, anyData)
	}
	return anyList, nil
}

// ParseDataToAny converts interface{} to protobuf Any
func ParseDataToAny(data interface{}) (*any.Any, error) {
	jsonStr, err := util.ToJSONStr(data)
	if err != nil {
		return nil, err
	}
	return &any.Any{Value: []byte(jsonStr)}, nil
}

// ParseDataListToAnyList converts a list of interface{} to protobuf Any list
func ParseDataListToAnyList(dataList []interface{}) ([]*any.Any, error) {
	var anyList []*any.Any
	for _, data := range dataList {
		anyData, err := ParseDataToAny(data)
		if err != nil {
			return nil, err
		}
		anyList = append(anyList, anyData)
	}
	return anyList, nil
}

// ParseJsonStrToAnyList converts a JSON string to protobuf Any list
func ParseJsonStrToAnyList(jsonStr string) ([]*any.Any, error) {
	var anyList []*any.Any
	var dataList []interface{}
	err := json.Unmarshal([]byte(jsonStr), &dataList)
	if err != nil {
		return nil, err
	}
	for _, data := range dataList {
		anyData, err := ParseDataToAny(data)
		if err != nil {
			return nil, err
		}
		anyList = append(anyList, anyData)
	}
	return anyList, nil
}
