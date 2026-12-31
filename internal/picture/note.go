package picture

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

// noteWord starts a note, and tells it from a comment that another program wrote. A comment is a JPG's own place for
// text, so whatever shows the picture passes over it.
const noteWord = "journey "

// comment and scan are kinds of a JPG's parts. The picture itself starts at its first scan, after every comment.
const (
	comment = 0xFE
	scan    = 0xDA
)

// errLong is a note that one comment has no room for.
var errLong = errors.New("the note is too long for a picture")

// Note is what a picture's note says, or nothing without one.
func Note(jpg []byte) string {
	head, _ := split(jpg)
	for _, part := range head {
		if says, ok := noteIn(part); ok {
			return says
		}
	}
	return ""
}

// withNote is the same picture with that note in place of the one it had, or with none when the note is empty.
func withNote(jpg []byte, note string) ([]byte, error) {
	made, err := partOf(note)
	head, rest := split(jpg)
	if err != nil || head == nil {
		// Only a JPG has a place for a note.
		return jpg, err
	}
	head = slices.DeleteFunc(head, func(part []byte) bool {
		_, old := noteIn(part)
		return old
	})
	// The note goes after what programs look for first, such as the colors the picture is in.
	at := 1
	for at < len(head) && describes(head[at]) {
		at++
	}
	return append(slices.Concat(slices.Insert(head, at, made)...), rest...), nil
}

// partOf is the part of a JPG that holds a note, or nothing for an empty one.
func partOf(note string) ([]byte, error) {
	size := 2 + len(noteWord) + len(note)
	switch {
	case note == "":
		return nil, nil
	case size > 0xFFFF:
		return nil, errLong
	}
	return append(binary.BigEndian.AppendUint16([]byte{0xFF, comment}, uint16(size)), noteWord+note...), nil
}

// Annotate puts the note in a picture file, or takes out the one it had when the note is empty.
func Annotate(path, note string) error {
	body, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	body, err = withNote(body, note)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return write(path, body)
}

// split cuts a JPG into the parts of its head, the first of which only says that it is one, and the rest.
func split(jpg []byte) (head [][]byte, rest []byte) {
	if len(jpg) < 2 || jpg[0] != 0xFF || jpg[1] != 0xD8 {
		return nil, jpg
	}
	head, rest = append(head, jpg[:2]), jpg[2:]
	for size := sizeOf(rest); size > 0; size = sizeOf(rest) {
		head, rest = append(head, rest[:size]), rest[size:]
	}
	return head, rest
}

// sizeOf is how long the part is that the bytes start with, or 0 where the head ends.
func sizeOf(body []byte) int {
	at := kindAt(body)
	if at == 0 || at+3 > len(body) || body[at] == scan {
		return 0
	}
	if size := at + 1 + int(binary.BigEndian.Uint16(body[at+1:])); size <= len(body) {
		return size
	}
	return 0
}

// kindAt is where a part has its kind, after one or more bytes of 0xFF.
func kindAt(part []byte) int {
	at := 0
	for at < len(part) && part[at] == 0xFF {
		at++
	}
	return at
}

func noteIn(part []byte) (string, bool) {
	at := kindAt(part)
	if at+3 > len(part) || part[at] != comment {
		return "", false
	}
	return strings.CutPrefix(string(part[at+3:]), noteWord)
}

// describes says whether a part tells of the picture, and is no piece of it.
func describes(part []byte) bool {
	kind := part[kindAt(part)]
	return kind >= 0xE0 && kind <= 0xEF
}
