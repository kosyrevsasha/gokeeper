package commands_test

import (
	"kosyrevsasha/gokeeper/client/localcfg"
	"os"
	"testing"

	"kosyrevsasha/gokeeper/client/commands"
)

// withArgs helper: change os.Args for command
func withArgs(t *testing.T, args []string, needPassword bool, fn func()) {
	t.Helper()

	oldArgs := os.Args
	os.Args = append([]string{"gokeeper"}, args...)

	var undoStdin func()
	if needPassword {
		undoStdin = injectStdin(t, "secret\n")
	}

	fn()

	if needPassword {
		undoStdin()
	}
	os.Args = oldArgs
}

// injectStdin for master password
func injectStdin(t *testing.T, s string) func() {
	t.Helper()
	pr, pw, _ := os.Pipe()
	_, _ = pw.Write([]byte(s))
	_ = pw.Close()
	old := os.Stdin
	os.Stdin = pr
	return func() { os.Stdin = old }
}

// TestClientCommands testing client side
func TestClientCommands(t *testing.T) {
	fs := newFakeServer(t)
	defer fs.srv.Close()

	cleanup := setupClientEnv(t, fs.srv.URL, func(c *localcfg.Config) {
		c.AccessToken, c.RefreshToken, c.UserID = "", "", ""
	})
	defer cleanup()

	// login
	withArgs(t, []string{"login", "--email", "alice@example.com"}, true, func() {
		if err := commands.Login(fs.srv.URL); err != nil {
			t.Fatalf("login: %v", err)
		}
	})

	// add-item
	withArgs(t, []string{"add-item", "--data", "hello", "--meta", "Name A"}, true, func() {
		if err := commands.AddItem(fs.srv.URL); err != nil {
			t.Fatalf("add-item: %v", err)
		}
	})

	// list-items
	withArgs(t, []string{"list-items"}, true, func() {
		if err := commands.ListItems(fs.srv.URL); err != nil {
			t.Fatalf("list-items: %v", err)
		}
	})

	// get
	withArgs(t, []string{"get", "2"}, true, func() { // id "2" по нашей генерации
		if err := commands.Get(fs.srv.URL, "2"); err != nil {
			t.Fatalf("get: %v", err)
		}
	})

	// edit
	withArgs(t, []string{"edit", "2", "--meta", "Renamed", "--data", "world"}, true, func() {
		if err := commands.Edit(fs.srv.URL, "2"); err != nil {
			t.Fatalf("edit: %v", err)
		}
	})

	// rm
	withArgs(t, []string{"rm", "2"}, false, func() {
		if err := commands.Rm(fs.srv.URL, "2"); err != nil {
			t.Fatalf("rm: %v", err)
		}
	})
}
