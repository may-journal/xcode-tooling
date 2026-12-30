package config

import (
	"encoding/json"
	"fmt"
	"io"
)

// object is a JSON object that keeps its keys in the order the file has them.
type object struct {
	keys   []string
	values map[string]any
}

// parse reads one JSON value: an *object, a []any, a string, a json.Number, a bool or nil.
func parse(source io.Reader) (any, error) {
	decoder := json.NewDecoder(source)
	decoder.UseNumber()
	value, err := parseValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("there is more after the end")
	}
	return value, nil
}

func parseValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch token {
	case json.Delim('{'):
		return parseObject(decoder)
	case json.Delim('['):
		return parseList(decoder)
	}
	return token, nil
}

func parseObject(decoder *json.Decoder) (*object, error) {
	read := &object{values: map[string]any{}}
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		value, err := parseValue(decoder)
		if err != nil {
			return nil, err
		}
		read.put(key.(string), value)
	}
	_, err := decoder.Token()
	return read, err
}

func parseList(decoder *json.Decoder) ([]any, error) {
	list := []any{}
	for decoder.More() {
		value, err := parseValue(decoder)
		if err != nil {
			return nil, err
		}
		list = append(list, value)
	}
	_, err := decoder.Token()
	return list, err
}

// put adds a key, or replaces its value where the file names it twice.
func (o *object) put(key string, value any) {
	if _, held := o.values[key]; !held {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
}
