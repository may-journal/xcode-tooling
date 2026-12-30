package capture

import (
	"errors"
	"os"
	"syscall"
)

// ErrBusy is an app that another run is taking pictures of.
var ErrBusy = errors.New("another capture runs in this app; try again later")

// Alone holds the app's root for one run, since every run there shares the capture script's folder. The caller lets go
// of it after its last file, and a run that dies lets go too.
func Alone() (letGo func(), err error) {
	root, err := os.Open(".")
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(root.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		root.Close()
		return nil, errors.Join(ErrBusy, notHeld(err))
	}
	return func() { root.Close() }, nil
}

// notHeld is an error other than that of a lock somebody holds.
func notHeld(err error) error {
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return nil
	}
	return err
}
