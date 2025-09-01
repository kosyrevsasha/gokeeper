package commands

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"kosyrevsasha/gokeeper/client/crypto"
	"kosyrevsasha/gokeeper/client/httpx"
	"kosyrevsasha/gokeeper/client/localcfg"
)

// Edit updates an item on the server by re-encrypting and sending a new
// enc_blob and/or updating the meta_data. If plaintext is not provided
// via a flag, it is read from stdin.
func Edit(serverURL, id string) error {
	fs := flag.NewFlagSet("edit", flag.ExitOnError)
	data := fs.String("data", "", "new plaintext (если пусто — читаем из stdin, шифруем и обновляем enc_blob)")
	meta := fs.String("meta", "", "новая meta_data (строка)")
	fs.Parse(os.Args[3:])

	body := map[string]any{}

	if *data != "" || !stdinIsTTY() {
		var plain []byte
		if *data != "" {
			plain = []byte(*data)
		} else {
			b, err := io.ReadAll(os.Stdin)
			if err != nil {
				return fmt.Errorf("read stdin: %w", err)
			}
			plain = b
		}
		fmt.Print("Master password: ")
		pw, err := localcfg.ReadPasswordStdin()
		if err != nil {
			return err
		}

		enc, err := crypto.EncryptWithPassword(pw, plain)
		if err != nil {
			return fmt.Errorf("encrypt: %w", err)
		}
		body["enc_blob"] = enc
	}

	if strings.TrimSpace(*meta) != "" {
		body["meta_data"] = *meta
	}
	if len(body) == 0 {
		return fmt.Errorf("nothing to update: pass --data and/or --meta")
	}

	cl, err := httpx.New(serverURL)
	if err != nil {
		return err
	}
	return cl.DoJSON(http.MethodPut, "/items/"+id, body, nil)
}

// little util
func stdinIsTTY() bool {
	fi, _ := os.Stdin.Stat()
	return (fi.Mode() & os.ModeCharDevice) != 0
}
