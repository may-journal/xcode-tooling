// Package scripts holds the shell scripts that this module's commands run, so an app needs no clone of them.
package scripts

import "embed"

// Files are the capture script with the ones it calls.
//
//go:embed ci_post_clone.sh screenshots.sh screenshots-compose.sh screenshots-compose
var Files embed.FS
