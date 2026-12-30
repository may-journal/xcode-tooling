// Command journey writes an app's screens as pages and as a map, and opens that map in a browser to check it.
//
// An app runs it from its root, at the release it pins, with nothing to install but Go and Node:
//
//	go run github.com/may-journal/xcode-tooling/cmd/journey@v1 build
//
// It runs on a developer's Mac or in CI, and never on Xcode Cloud, which has neither Go nor Node.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/may-journal/xcode-tooling/internal/config"
	"github.com/may-journal/xcode-tooling/internal/journey"
	"github.com/may-journal/xcode-tooling/internal/site"
)

// errFaults is a config with faults in it.
var errFaults = errors.New("needs these fixes")

// codes are what a run exits with, by the numbers the BSD tools give each kind of fault. Any other one exits 1.
var codes = []struct {
	err  error
	code int
}{
	{flag.ErrHelp, 0},
	{errUsage, 64},
	{config.ErrNoFile, 66},
	{site.ErrNoNode, 69},
	{errFaults, 78},
	{config.ErrNotJSON, 78},
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	err := run(ctx, os.Args[1:])
	if ctx.Err() != nil {
		err = fmt.Errorf("stopped by the %w", context.Cause(ctx))
	}
	if !said(err) {
		fmt.Fprintln(os.Stderr, "journey:", err)
	}
	os.Exit(codeOf(err))
}

// said is whether the reader knows of the error already. The browser check and the flags speak for themselves.
func said(err error) bool {
	var check *site.CheckError
	return err == nil || errors.As(err, &check) || errors.Is(err, errUsage) || errors.Is(err, flag.ErrHelp)
}

func codeOf(err error) int {
	if err == nil {
		return 0
	}
	var check *site.CheckError
	if errors.As(err, &check) {
		return check.Code
	}
	for _, known := range codes {
		if errors.Is(err, known.err) {
			return known.code
		}
	}
	return 1
}

// run does what the first word asks for.
func run(ctx context.Context, args []string) error {
	word, rest := "", args
	if len(args) > 0 {
		word, rest = args[0], args[1:]
	}
	switch word {
	case "build", "check":
		return start(ctx, word, rest)
	case "help", "-h", "-help", "--help":
		help(os.Stdout)
		return nil
	case "":
		help(os.Stderr)
	default:
		fmt.Fprintf(os.Stderr, "journey: %s is no command; run journey help\n", word)
	}
	return errUsage
}

// start reads the command's flags, then the config, once it knows that Node is there.
func start(ctx context.Context, word string, args []string) error {
	var ask asked
	if err := ask.read(word, args); err != nil {
		return err
	}
	if err := site.FindNode(ctx); err != nil {
		return err
	}
	c, err := load(ask.config)
	if err != nil {
		return err
	}
	if word == "check" {
		return check(ctx, c, ask)
	}
	return build(ctx, c, ask)
}

// load reads the config, and stops on its faults once it has named them all.
func load(path string) (*config.Config, error) {
	c, faults, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	faults = append(faults, journey.Faults(c)...)
	if len(faults) > 0 {
		return nil, fmt.Errorf("%s %w\n  %s", path, errFaults, strings.Join(faults, "\n  "))
	}
	return c, nil
}
