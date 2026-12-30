// typescript-only keeps web scripts in TypeScript.
//
// The compiler finds a misspelled property or a missing null check before a
// person does, and it only reads types that are there. A browser still gets
// JavaScript, which the build writes to a folder that git ignores.
package main

import "github.com/may-journal/xcode-tooling/fitness/internal/kit"

var rule = kit.Check{Name: "typescript-only", Files: `(?i)\.(?:[cm]?js|jsx)$`, Run: func(repo *kit.Repo) ([]kit.Finding, error) {
	files, err := repo.Files(".js", ".mjs", ".cjs", ".jsx")
	var found []kit.Finding
	for _, file := range files {
		found = append(found, kit.Finding{File: file.Path, Message: "this is a JavaScript file", Fix: "write it in TypeScript, and keep what the build makes of it out of git"})
	}
	return found, err
}}

func main() { kit.Main(rule) }
