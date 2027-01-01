package requirements

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// pageSize is small, so a list of a few records proves that a lane follows the link to the next page.
const pageSize = 2

func (s *appStore) read(w http.ResponseWriter, r *http.Request, path []string) {
	name, query := path[len(path)-1], r.URL.Query()
	late := s.lags(name)
	all := slices.DeleteFunc(s.at(path), func(one *record) bool { return one.ID == late || !s.passes(one, query) })
	if isOne := kinds[name] != "" && !strings.HasSuffix(name, "s"); isOne || len(path) == 2 {
		s.one(w, all, name, query)
		return
	}
	s.list(w, all, r.URL)
}

// isAway is whether a read fails as in an outage.
func (s *appStore) isAway(name string) bool {
	s.away[name]--
	return s.away[name] >= 0
}

// lags is the new record that this list leaves out. The next one has it.
func (s *appStore) lags(name string) string {
	if s.find(name, s.late) == nil {
		return ""
	}
	late := s.late
	s.late = ""
	return late
}

// at is what a path leads to: every record of a type, one of them, or what one is related to.
func (s *appStore) at(path []string) []*record {
	if len(path) == 3 {
		return s.leads(s.find(path[0], path[1]), path[2])
	}
	return s.kept(func(one *record) bool { return one.Type == path[0] && (len(path) == 1 || one.ID == path[1]) })
}

// kept is every record that fits, with the newest first.
func (s *appStore) kept(fits func(*record) bool) []*record {
	var all []*record
	for _, one := range slices.Backward(s.records) {
		if fits(one) {
			all = append(all, one)
		}
	}
	return all
}

// leads is what a relationship of a record names, else everything of that type that names the record.
func (s *appStore) leads(of *record, name string) []*record {
	if of == nil {
		return nil
	}
	kind := cmp.Or(kinds[name], name)
	if to := s.find(kind, of.linked(name)); to != nil {
		return []*record{to}
	}
	return s.kept(func(one *record) bool { return one.Type == kind && one.names(of.ID) })
}

// names is whether any relationship of a record leads to this ID.
func (r *record) names(id string) bool {
	return slices.ContainsFunc(slices.Collect(maps.Keys(r.Links)), func(name string) bool { return r.linked(name) == id })
}

// one answers as Apple does. What a version or an App Info lacks is null, and any other missing record is an error.
func (s *appStore) one(w http.ResponseWriter, found []*record, name string, query url.Values) {
	if len(found) > 0 {
		shown, included := s.including(found[:1], query)
		answer(w, map[string]any{"data": shown[0], "included": included})
		return
	}
	if name == "build" || name == "appStoreReviewDetail" || strings.HasSuffix(name, "Category") {
		fmt.Fprint(w, `{"data":null}`)
		return
	}
	refuse(w, "The specified resource does not exist")
}

// list answers with one page, and a link to the next one.
func (s *appStore) list(w http.ResponseWriter, all []*record, at *url.URL) {
	query := at.Query()
	from, _ := strconv.Atoi(query.Get("cursor"))
	to, links := min(len(all), from+pageSize), map[string]any{}
	if to < len(all) {
		query.Set("cursor", strconv.Itoa(to))
		links["next"] = "https://api.appstoreconnect.apple.com" + at.Path + "?" + query.Encode()
	}
	shown, included := s.including(all[from:to], query)
	answer(w, map[string]any{"data": shown, "included": included, "links": links})
}

// passes is whether a record has one of the values that each filter lists.
func (s *appStore) passes(one *record, query url.Values) bool {
	for key, values := range query {
		name, isFilter := strings.CutPrefix(strings.TrimSuffix(key, "]"), "filter[")
		if isFilter && !slices.Contains(strings.Split(values[0], ","), s.value(one, name)) {
			return false
		}
	}
	return true
}

func (s *appStore) value(one *record, name string) string {
	if to, attribute, ok := strings.Cut(name, "."); ok {
		return s.find(kinds[to], one.linked(to)).says(attribute)
	}
	return cmp.Or(one.linked(name), one.says(name))
}

// including shows records with the links that a query asks for, and gives what they lead to.
func (s *appStore) including(all []*record, query url.Values) (shown []*record, included []*record) {
	shown, included = []*record{}, []*record{}
	for _, one := range all {
		view := &record{one.Type, one.ID, one.Attributes, map[string]any{}}
		for name := range strings.SplitSeq(query.Get("include"), ",") {
			found := s.leads(one, name)
			view.Links[name] = map[string]any{"data": linksTo(found, one.linked(name) != "")}
			included = append(included, found...)
		}
		shown = append(shown, view)
	}
	return shown, included
}

// linksTo names records as a relationship does, which holds one or a list.
func linksTo(found []*record, single bool) any {
	links := []any{}
	for _, one := range found {
		links = append(links, map[string]any{"type": one.Type, "id": one.ID})
	}
	if single && len(links) > 0 {
		return links[0]
	}
	return links
}

func answer(w http.ResponseWriter, body any) { json.NewEncoder(w).Encode(body) }

func refuse(w http.ResponseWriter, words string) {
	w.WriteHeader(http.StatusConflict)
	answer(w, map[string]any{"errors": []any{map[string]any{"status": "409", "code": "STATE_ERROR", "title": words}}})
}
