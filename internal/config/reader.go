package config

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// reader gathers every fault in the config, so one run names them all.
type reader struct{ faults []string }

func (r *reader) fault(format string, values ...any) {
	r.faults = append(r.faults, fmt.Sprintf(format, values...))
}

// thing is one object in the config, by the name its faults use. It holds nothing when it was no object.
type thing struct {
	*reader
	name string
	held *object
	// asked are the keys read so far.
	asked map[string]bool
}

func (r *reader) thing(name string, value any) thing {
	held, ok := value.(*object)
	if !ok {
		r.fault("%s is not an object", name)
	}
	return thing{r, name, held, map[string]bool{}}
}

// kind is one kind of value: what a fault calls it, and how to read it.
type kind[T any] struct {
	called string
	read   func(any) (T, bool)
}

var (
	text    = kind[string]{"text", readText}
	number  = kind[int]{"a whole number over 0", readNumber}
	names   = kind[[]string]{"a list of text", readNames}
	ways    = kind[Ways]{"an object of text", readWays}
	anyList = kind[[]any]{"a list", func(value any) ([]any, bool) { list, ok := value.([]any); return list, ok }}
	inside  = kind[*object]{"an object", func(value any) (*object, bool) { held, ok := value.(*object); return held, ok }}
)

// must reads a key the thing needs. A key that is not there, or not of its kind, is a fault, and reads as blank.
func must[T any](t thing, key string, of kind[T]) T {
	if t.held != nil && !t.has(key) {
		t.fault("%s lacks %s", t.name, key)
	}
	return may(t, key, of)
}

// may reads a key the thing can go without.
func may[T any](t thing, key string, of kind[T]) T {
	var blank T
	if !t.has(key) {
		return blank
	}
	value, ok := of.read(t.held.values[key])
	if !ok {
		t.fault("%s has a %s that is not %s", t.name, key, of.called)
		return blank
	}
	return value
}

func (t thing) has(key string) bool {
	t.asked[key] = true
	if t.held == nil {
		return false
	}
	_, held := t.held.values[key]
	return held
}

// rest names each key that nothing read, such as a misspelled one.
func (t thing) rest() {
	if t.held == nil {
		return
	}
	for _, key := range t.held.keys {
		if !t.asked[key] {
			t.fault("%s has %s, which nothing reads", t.name, key)
		}
	}
}

// each reads every value of an object in the thing, in order, with read, and names the keys it left.
func each[T any](t thing, held *object, named func(string) string, read func(string, thing) T) []T {
	if held == nil {
		return nil
	}
	all := make([]T, 0, len(held.keys))
	for _, key := range held.keys {
		one := t.thing(named(key), held.values[key])
		all = append(all, read(key, one))
		one.rest()
	}
	return all
}

func readText(value any) (string, bool) {
	words, ok := value.(string)
	return words, ok && strings.TrimSpace(words) != ""
}

func readNumber(value any) (int, bool) {
	digits, ok := value.(json.Number)
	if !ok {
		return 0, false
	}
	whole, err := strconv.Atoi(digits.String())
	return whole, err == nil && whole > 0
}

func readNames(value any) ([]string, bool) {
	list, ok := value.([]any)
	if !ok {
		return nil, false
	}
	read := make([]string, len(list))
	for place, one := range list {
		if read[place], ok = readText(one); !ok {
			return nil, false
		}
	}
	return read, true
}

func readWays(value any) (Ways, bool) {
	held, ok := value.(*object)
	if !ok {
		return nil, false
	}
	read := make(Ways, len(held.keys))
	for place, key := range held.keys {
		says, ok := readText(held.values[key])
		if !ok {
			return nil, false
		}
		read[place] = Way{To: key, Says: says}
	}
	return read, true
}
