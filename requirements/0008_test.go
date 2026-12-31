package requirements

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func Test0008_1(t *testing.T) {
	t.Parallel()
	// A bound no other test uses, so a timer still asleep on it belongs to this capture.
	out, code, _ := shotsCapture(t, shotApp(t), "SHOTS_BOOTED=", "SHOTS_TEST_EXIT=0", "SCREENSHOTS_CLONE_SECONDS=7919")
	sees(t, out, code, 0)
	if left, _ := exec.Command("pgrep", "-f", "sleep 7919").Output(); len(left) != 0 {
		t.Errorf("the clone's timer outlived the capture, as process %s", left)
	}
}

// deafSleep is a sleep of 47 seconds that no longer hears a plain stop, as when the stop came before it was ready.
const deafSleep = `#!/bin/sh
[ "$1" != 47 ] || trap '' TERM
exec /bin/sleep "$@"
`

func Test0008_2(t *testing.T) {
	t.Parallel()
	app, bin := shotApp(t), t.TempDir()
	mustDo(t, os.WriteFile(filepath.Join(bin, "sleep"), []byte(deafSleep), 0o755))
	began := time.Now()
	out, code, _ := shotsCapture(t, app, "SHOTS_BOOTED=", "SHOTS_TEST_EXIT=0", "SCREENSHOTS_CLONE_SECONDS=47", "SHOTS_TOOLS="+bin)
	sees(t, out, code, 0)
	if took := time.Since(began); took > 40*time.Second {
		t.Errorf("the capture took %v, so it waited out a timer it had stopped", took)
	}
}
