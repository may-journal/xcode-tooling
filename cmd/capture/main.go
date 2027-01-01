// Command capture takes the pictures that an app's requirement tests name, on every device its config names.
//
// An app runs it from its root, on a Mac, at the release it pins:
//
//	go run github.com/may-journal/xcode-tooling/cmd/capture@v1 all
//	go run github.com/may-journal/xcode-tooling/cmd/capture@v1 release marketing/releases/1.3.json
//	go run github.com/may-journal/xcode-tooling/cmd/capture@v1 tag 1.3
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

	"github.com/may-journal/xcode-tooling/internal/capture"
)

// errUsage is a command or a flag that this doesn't have, once the run has said so.
var errUsage = errors.New("run capture help")

// codes are what a run exits with, by the numbers the BSD tools give each kind of fault. Any other one exits 1.
var codes = []struct {
	err  error
	code int
}{
	{flag.ErrHelp, 0},
	{errUsage, 64},
	{capture.ErrNoFile, 66},
	{capture.ErrNoTag, 66},
	{capture.ErrBusy, 75},
	{capture.ErrFaults, 78},
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	err := run(ctx, os.Args[1:])
	if err != nil && !errors.Is(err, errUsage) && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "capture:", err)
	}
	os.Exit(codeOf(err))
}

func codeOf(err error) int {
	if err == nil {
		return 0
	}
	var script *capture.ScriptError
	if errors.As(err, &script) && script.Refused() {
		return script.Code
	}
	return knownCode(err)
}

func knownCode(err error) int {
	for _, known := range codes {
		if errors.Is(err, known.err) {
			return known.code
		}
	}
	return 1
}

// takes are what each command does, once its flags are read.
var takes = map[string]func(context.Context, asked) error{"all": takeAll, "release": takeRelease, "tag": takeTag}

// alone takes the pictures while no other run is in the app.
func alone(ctx context.Context, take func(context.Context, asked) error, ask asked) error {
	letGo, err := capture.Alone()
	if err != nil {
		return err
	}
	defer letGo()
	return take(ctx, ask)
}

// run does what the first word asks for.
func run(ctx context.Context, args []string) error {
	word := strings.Join(args[:min(1, len(args))], "")
	if take, ok := takes[word]; ok {
		var ask asked
		if err := ask.read(word, args[1:]); err != nil {
			return err
		}
		return alone(ctx, take, ask)
	}
	switch word {
	case "help", "-h", "-help", "--help":
		help(os.Stdout)
		return nil
	case "":
		help(os.Stderr)
	default:
		fmt.Fprintf(os.Stderr, "capture: %s is no command; run capture help\n", word)
	}
	return errUsage
}
