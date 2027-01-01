package requirements

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// chromiumStandIn says where it listens, as Chromium does, and ends once a file is there.
const chromiumStandIn = `#!/bin/sh
echo "DevTools listening on ws://$CHROMIUM_AT/" >&2
until [ -e "$CHROMIUM_ENDS" ]; do sleep 0.05; done
`

// crashes fails the test unless the check stops at once when its browser does. The browser's end of the one connection
// is talks, which ends the browser with the function it gets.
func crashes(t *testing.T, talks func(net.Conn, func())) {
	t.Helper()
	t.Parallel()
	home, site, temporary := t.TempDir(), t.TempDir(), t.TempDir()
	writesText(t, site, "index.html", neverAnswers)
	const program = "Library/Caches/ms-playwright/chromium-1/mac/Chromium.app/Contents/MacOS/Google Chrome for Testing"
	writesText(t, home, program, chromiumStandIn)
	mustDo(t, os.Chmod(filepath.Join(home, program), 0o755))
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	mustDo(t, err)
	defer listener.Close()
	ended := filepath.Join(home, "ended")
	go func() {
		// Unless talks closes it, the connection outlives the browser, so only the browser's own end tells of the crash.
		if line, err := listener.Accept(); err == nil {
			t.Cleanup(func() { line.Close() })
			talks(line, func() { _ = os.WriteFile(ended, nil, 0o644) })
		}
	}()
	ctx, stop := context.WithTimeout(t.Context(), 20*time.Second)
	defer stop()
	check := exec.CommandContext(ctx, "node", "../internal/site/check/main.ts", "--sizes", "390x844", "--limit", "600000", site)
	check.Env = append(os.Environ(), "HOME="+home, "TMPDIR="+temporary, "CHROMIUM_AT="+listener.Addr().String(), "CHROMIUM_ENDS="+ended)
	out, _ := check.CombinedOutput()
	sees(t, string(out), check.ProcessState.ExitCode(), 1, "journey-check: Chromium ended early")
	leavesNothing(t, temporary)
}

// neverOpens is a browser that ends before its socket is open.
func neverOpens(_ net.Conn, ends func()) { ends() }

// endsInAPause is a browser that answers every call, then ends after the last one before the check waits for a while.
func endsInAPause(line net.Conn, ends func()) {
	reader := bufio.NewReader(line)
	request, err := http.ReadRequest(reader)
	if err != nil {
		return
	}
	key := sha1.Sum([]byte(request.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	_, _ = io.WriteString(line, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: "+
		base64.StdEncoding.EncodeToString(key[:])+"\r\n\r\n")
	for {
		asked, err := readsMessage(reader)
		if err != nil {
			return
		}
		answers(line, asked)
		if strings.Contains(asked, `"media":"print"`) {
			ends()
			_ = line.Close()
			return
		}
	}
}

// answers gives each tab a name, a page that loaded and a map with nothing in it.
func answers(line io.Writer, asked string) {
	var call struct {
		ID     int
		Method string
	}
	_ = json.Unmarshal([]byte(asked), &call)
	writesMessage(line, map[string]any{"id": call.ID, "result": map[string]any{"targetId": "tab", "sessionId": "tab",
		"result": map[string]any{"value": []string{}}}})
	if call.Method == "Page.navigate" {
		writesMessage(line, map[string]any{"method": "Page.loadEventFired", "sessionId": "tab"})
	}
}

// readsMessage is the text of one WebSocket message from a client, which masks what it sends.
func readsMessage(from io.Reader) (string, error) {
	head := make([]byte, 2)
	if _, err := io.ReadFull(from, head); err != nil {
		return "", err
	}
	// A length of 126 or 127 says that the real one follows, in two bytes or in eight.
	length := uint64(head[1] & 127)
	if more := map[uint64]int{126: 2, 127: 8}[length]; more > 0 {
		long := make([]byte, 8)
		if _, err := io.ReadFull(from, long[8-more:]); err != nil {
			return "", err
		}
		length = binary.BigEndian.Uint64(long)
	}
	body := make([]byte, 4+length)
	_, err := io.ReadFull(from, body)
	text := body[4:]
	for at := range text {
		text[at] ^= body[at%4]
	}
	return string(text), err
}

// writesMessage sends one short message, as a server does.
func writesMessage(to io.Writer, message any) {
	body, _ := json.Marshal(message)
	_, _ = to.Write(append([]byte{0x81, 126, byte(len(body) >> 8), byte(len(body))}, body...))
}
