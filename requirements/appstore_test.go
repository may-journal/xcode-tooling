package requirements

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

// record is one thing in the stand-in for App Store Connect. Links holds the IDs that its relationships name.
type record struct {
	Type       string         `json:"type"`
	ID         string         `json:"id"`
	Attributes map[string]any `json:"attributes"`
	Links      map[string]any `json:"relationships"`
}

func (r *record) says(attribute string) string {
	if r.Attributes[attribute] == nil {
		return ""
	}
	return fmt.Sprint(r.Attributes[attribute])
}

// linked is the ID that a relationship of one names.
func (r *record) linked(name string) string {
	link, _ := r.Links[name].(map[string]any)
	data, _ := link["data"].(map[string]any)
	id, _ := data["id"].(string)
	return id
}

func (r *record) link(name, kind, id string) *record {
	r.Links[name] = map[string]any{"data": map[string]any{"type": kind, "id": id}}
	return r
}

// appStore plays the App Store Connect API over the records a test gives it, and logs every write.
type appStore struct {
	mu      sync.Mutex
	records []*record
	// refuses holds Apple's words for a write, such as "POST /v1/reviewSubmissionItems".
	refuses map[string]string
	// away is how many reads of a list fail as in an outage, by the list's name.
	away map[string]int
	// late is the ID of a new record that the next list of its type leaves out.
	late string
	// after runs once a write is kept, as Apple changes other records by itself.
	after  func(write string, kept *record)
	writes []string
	made   int
	proxy  string
}

// kinds are the relationships whose name is not the type of what they lead to.
var kinds = map[string]string{
	"build": "builds", "buildRuns": "ciBuildRuns", "actions": "ciBuildActions", "ciProduct": "ciProducts", "workflows": "ciWorkflows",
	"items": "reviewSubmissionItems", "ageRatingDeclaration": "ageRatingDeclarations", "appStoreVersion": "appStoreVersions",
	"appStoreReviewDetail": "appStoreReviewDetails", "preReleaseVersion": "preReleaseVersions",
	"primaryCategory": "appCategories", "secondaryCategory": "appCategories", "primarySubcategoryOne": "appCategories",
}

// openAppStore starts a stand-in behind a proxy that lets nothing else through, so no test can reach Apple.
func openAppStore(t *testing.T) *appStore {
	t.Helper()
	store := &appStore{refuses: map[string]string{}, away: map[string]int{}}
	api := httptest.NewTLSServer(store)
	t.Cleanup(api.Close)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect || r.Host != "api.appstoreconnect.apple.com:443" {
			t.Errorf("a lane asked for %s %s", r.Method, r.Host)
			http.Error(w, "only the App Store stand-in is here", http.StatusForbidden)
			return
		}
		tunnel(w, api.Listener.Addr().String())
	}))
	t.Cleanup(proxy.Close)
	store.proxy = proxy.URL
	return store
}

func tunnel(w http.ResponseWriter, to string) {
	there, err := net.Dial("tcp", to)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer there.Close()
	here, _, err := w.(http.Hijacker).Hijack()
	if err != nil {
		return
	}
	defer here.Close()
	fmt.Fprint(here, "HTTP/1.1 200 Connection established\r\n\r\n")
	go io.Copy(there, here)
	io.Copy(here, there)
}

// add keeps a new record.
func (s *appStore) add(kind, id string, attributes map[string]any) *record {
	one := &record{kind, id, attributes, map[string]any{}}
	s.records = append(s.records, one)
	return one
}

func (s *appStore) find(kind, id string) *record {
	for _, one := range s.records {
		if one.Type == kind && one.ID == id {
			return one
		}
	}
	return nil
}

// sent is every write so far, and forgets them.
func (s *appStore) sent() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	sent := s.writes
	s.writes = nil
	return sent
}

func (s *appStore) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	path := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if r.Method == http.MethodGet {
		if s.isAway(path[len(path)-1]) {
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprint(w, "<html><head><title>503 Service Temporarily Unavailable</title></head></html>")
			return
		}
		s.read(w, r, path[1:])
		return
	}
	s.write(w, r, path[1:])
}

func (s *appStore) write(w http.ResponseWriter, r *http.Request, path []string) {
	write := r.Method + " " + r.URL.Path
	if words, ok := s.refuses[write]; ok {
		refuse(w, words)
		return
	}
	s.writes = append(s.writes, write)
	kept := s.keep(r, path)
	if kept == nil {
		w.Header().Del("Content-Type")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if s.after != nil {
		s.after(write, kept)
	}
	answer(w, map[string]any{"data": kept})
}

// keep does what a write asks, and gives the record it leaves, if any.
func (s *appStore) keep(r *http.Request, path []string) *record {
	var asked struct{ Data json.RawMessage }
	json.NewDecoder(r.Body).Decode(&asked)
	switch {
	case path[0] == "upload":
		return nil
	case r.Method == http.MethodDelete:
		s.records = slices.DeleteFunc(s.records, func(one *record) bool { return one.ID == path[1] || one.names(path[1]) })
		return nil
	case len(path) == 4:
		return s.relink(path, asked.Data)
	case r.Method == http.MethodPost:
		return s.create(asked.Data)
	}
	return s.change(s.find(path[0], path[1]), asked.Data)
}

func (s *appStore) change(one *record, data json.RawMessage) *record {
	change := &record{}
	json.Unmarshal(data, change)
	maps.Copy(one.Attributes, change.Attributes)
	maps.Copy(one.Links, change.Links)
	return one
}

// relink sets a relationship to one record, or puts a list in a new order.
func (s *appStore) relink(path []string, data json.RawMessage) *record {
	to, list := &record{}, []*record{}
	if json.Unmarshal(data, to) == nil {
		s.find(path[0], path[1]).link(path[3], to.Type, to.ID)
	}
	json.Unmarshal(data, &list)
	// A read gives the newest first.
	for _, one := range slices.Backward(list) {
		moved := s.find(one.Type, one.ID)
		s.records = append(slices.DeleteFunc(s.records, func(other *record) bool { return other == moved }), moved)
	}
	return nil
}

func (s *appStore) create(data json.RawMessage) *record {
	made := &record{Links: map[string]any{}}
	json.Unmarshal(data, made)
	if made.Attributes == nil {
		made.Attributes = map[string]any{}
	}
	s.made++
	made.ID = fmt.Sprintf("%s-%d", made.Type, s.made)
	if made.Type == "appScreenshots" {
		made.Attributes["uploadOperations"] = []any{map[string]any{"method": "PUT", "offset": 0, "requestHeaders": []any{},
			"length": made.Attributes["fileSize"], "url": "https://api.appstoreconnect.apple.com/v1/upload/" + made.ID}}
		made.Attributes["assetDeliveryState"] = map[string]any{"state": "COMPLETE"}
	}
	s.records = append(s.records, made)
	return made
}
