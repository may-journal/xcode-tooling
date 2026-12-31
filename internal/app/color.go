package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/may-journal/xcode-tooling/internal/config"
)

// tint is a color of the capture config: three numbers from 0 to 1, #RRGGBB, a color set or a token.
type tint struct {
	parts           []float64
	hex             string
	Token, Colorset string
}

func (t *tint) UnmarshalJSON(body []byte) error {
	if json.Unmarshal(body, &t.parts) == nil || json.Unmarshal(body, &t.hex) == nil {
		return nil
	}
	type named tint
	return json.Unmarshal(body, (*named)(t))
}

// cssColor is a color that is safe to write in a style.
var cssColor = regexp.MustCompile(`^(?:#[0-9A-Fa-f]{3,8}|[a-z]+\([a-z0-9 .,%/-]+\))$`)

// ink is the brand's own color, the one its keywords have, on a light page and on a dark one. An app without one
// leaves it to the page's style.
func (s *store) ink(ctx context.Context) (config.Ink, error) {
	if s.Brand.Keyword == nil {
		return config.Ink{}, nil
	}
	of, err := s.Brand.Keyword.reader(ctx, s.Tokens)
	if err != nil {
		return config.Ink{}, err
	}
	ink := config.Ink{Light: of("light"), Dark: of("dark")}
	for _, one := range []string{ink.Light, ink.Dark} {
		if !cssColor.MatchString(one) {
			return config.Ink{}, fmt.Errorf("the brand's keyword in %s is %q, which is no color", storeFile, one)
		}
	}
	return ink, nil
}

// reader is what tells the color for an appearance, light or dark.
func (t *tint) reader(ctx context.Context, tokens string) (func(string) string, error) {
	switch {
	case t.Token != "":
		sheet, err := readSheet(ctx, tokens)
		if err != nil {
			return nil, err
		}
		return func(look string) string { return tokenOf(sheet, t.Token, look) }, nil
	case t.Colorset != "":
		return readColorset(t.Colorset)
	case len(t.parts) == 3:
		return func(string) string { return fmt.Sprintf("color(srgb %g %g %g)", t.parts[0], t.parts[1], t.parts[2]) }, nil
	}
	return func(string) string { return t.hex }, nil
}

// readSheet is the tokens stylesheet, at a path or an https address.
func readSheet(ctx context.Context, place string) (string, error) {
	if strings.HasPrefix(place, "https://") {
		return fetch(ctx, place)
	}
	body, err := os.ReadFile(place)
	if err != nil {
		return "", fmt.Errorf("no tokens stylesheet at %q, which %s names", place, storeFile)
	}
	return string(body), nil
}

func fetch(ctx context.Context, address string) (string, error) {
	ctx, stop := context.WithTimeout(ctx, 30*time.Second)
	defer stop()
	ask, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", err
	}
	answer, err := http.DefaultClient.Do(ask)
	if err != nil {
		return "", fmt.Errorf("reading the tokens stylesheet: %w", err)
	}
	defer answer.Body.Close()
	if answer.StatusCode != http.StatusOK {
		return "", fmt.Errorf("no tokens stylesheet at %s: %s", address, answer.Status)
	}
	body, err := io.ReadAll(answer.Body)
	return string(body), err
}

var (
	// skipped is a comment, or a media query with the rules in it.
	skipped = regexp.MustCompile(`(?s)/\*.*?\*/|@media[^{]*\{(?:[^{}]*\{[^{}]*\})*[^{}]*\}`)
	rule    = regexp.MustCompile(`([^{};]+)\{([^{}]*)\}`)
)

// tokenOf is a token's value for an appearance, or the one it has for both.
func tokenOf(sheet, name, look string) string {
	found := map[string]string{}
	for _, one := range rule.FindAllStringSubmatch(skipped.ReplaceAllString(sheet, ""), -1) {
		value := regexp.MustCompile(`(?:^|[;\s])--` + regexp.QuoteMeta(name) + `\s*:\s*([^;]+)`).FindStringSubmatch(one[2])
		if value == nil {
			continue
		}
		for _, selector := range strings.Split(one[1], ",") {
			found[strings.ReplaceAll(strings.TrimSpace(selector), `"`, "'")] = strings.TrimSpace(value[1])
		}
	}
	if own := found["[data-theme='"+look+"']"]; own != "" {
		return own
	}
	return found[":root"]
}

// colorset is a color set of an asset catalog, as Xcode writes it.
type colorset struct {
	Colors []struct {
		Appearances []struct{ Value string }
		Color       struct {
			Space      string `json:"color-space"`
			Components struct{ Red, Green, Blue string }
		}
	}
}

func readColorset(path string) (func(string) string, error) {
	body, err := os.ReadFile(filepath.Join(path, "Contents.json"))
	if err != nil {
		return nil, fmt.Errorf("no color set at %s, which %s names", path, storeFile)
	}
	var set colorset
	if err := json.Unmarshal(body, &set); err != nil {
		return nil, fmt.Errorf("reading the color set %s: %w", path, err)
	}
	return set.of, nil
}

// of is the color for an appearance, or the one for any.
func (s colorset) of(look string) string {
	usual := ""
	for _, one := range s.Colors {
		space := "srgb"
		if one.Color.Space == "display-p3" {
			space = one.Color.Space
		}
		parts := one.Color.Components
		value := fmt.Sprintf("color(%s %g %g %g)", space, channel(parts.Red), channel(parts.Green), channel(parts.Blue))
		if len(one.Appearances) == 0 {
			usual = value
		} else if one.Appearances[0].Value == look {
			return value
		}
	}
	return usual
}

// channel is a share of a color, which Xcode writes as 0xC4, as 196 or as 0.769.
func channel(text string) float64 {
	if whole, err := strconv.ParseInt(text, 0, 32); err == nil {
		return float64(whole) / 255
	}
	share, _ := strconv.ParseFloat(text, 64)
	return share
}
