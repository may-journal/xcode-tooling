package kit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"strings"
)

// configFile holds every check's settings.
const configFile = ".fitnessrc.json"

// description is what Fitness asks of a check before it runs one.
type description struct {
	Name   string    `json:"name"`
	Stage  string    `json:"stage"`
	Files  string    `json:"files,omitempty"`
	Config []setting `json:"config,omitempty"`
}

// setting is one key a check reads, as `fitness explain` shows it.
type setting struct {
	Key         string    `json:"key"`
	Type        string    `json:"type"`
	Items       string    `json:"items,omitempty"`
	Description string    `json:"description"`
	Default     any       `json:"default,omitempty"`
	Keys        []setting `json:"keys,omitempty"`
}

// kinds names each Go kind as JSON does.
var kinds = map[reflect.Kind]string{
	reflect.Bool: "boolean", reflect.Int: "integer", reflect.Float64: "number",
	reflect.String: "string", reflect.Slice: "array",
}

// section is the key a check's settings sit under, as noTodo for no-todo.
func section(name string) string {
	words := strings.Split(name, "-")
	for i, word := range words[1:] {
		words[i+1] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, "")
}

// describe is what the check says about itself.
func describe(c Check) description {
	d := description{Name: c.Name, Stage: "fast", Files: c.Files}
	if c.Settings != nil {
		top := section(c.Name)
		d.Config = []setting{{Key: top, Type: "object", Description: "Holds this check's settings.", Keys: keys(top, c.Settings)}}
	}
	return d
}

// keys lists each field of the settings struct.
func keys(top string, settings any) []setting {
	held := reflect.ValueOf(settings).Elem()
	var listed []setting
	for i := range held.NumField() {
		field := held.Type().Field(i)
		one := setting{Key: top + "." + field.Tag.Get("json"), Type: kinds[field.Type.Kind()], Description: field.Tag.Get("says"), Default: held.Field(i).Interface()}
		if field.Type.Kind() == reflect.Slice {
			one.Items = kinds[field.Type.Elem().Kind()]
		}
		listed = append(listed, one)
	}
	return listed
}

// configure reads the check's settings over their defaults.
func configure(c Check, repo *Repo) error {
	if c.Settings == nil {
		return nil
	}
	text, err := repo.text(configFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return decode(text, section(c.Name), c.Settings)
}

// decode reads the key top of the config into settings, and refuses a name that
// is no setting.
func decode(text, top string, settings any) error {
	var all map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &all); err != nil {
		return fmt.Errorf("%s: %w", configFile, err)
	}
	given, found := all[top]
	if !found {
		return nil
	}
	reader := json.NewDecoder(bytes.NewReader(given))
	reader.DisallowUnknownFields()
	if err := reader.Decode(settings); err != nil {
		return fmt.Errorf("%s: %s: %w", configFile, top, err)
	}
	return nil
}
