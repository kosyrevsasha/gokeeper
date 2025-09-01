package localcfg

import (
	"bytes"
	"io"
	"os"

	"golang.org/x/term"
)

// ReadPasswordStdin reads a password from the terminal with hidden input,
// or from stdin if not attached to a TTY. It returns the bytes without
// trailing \r\n.
func ReadPasswordStdin() ([]byte, error) {
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		pw, err := term.ReadPassword(fd)
		return pw, err
	}
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		return nil, err
	}
	return bytes.TrimRight(b, "\r\n"), nil
}
