package commands

import (
	"flag"
	"fmt"
	"io"
	"kosyrevsasha/gokeeper/client/crypto"
	"kosyrevsasha/gokeeper/client/httpx"
	"kosyrevsasha/gokeeper/client/localcfg"
	"net/http"
	"os"
)

// AddItem encrypts the plaintext with the user's master password and
// sends the encrypted blob (enc_blob) and meta_data to the server.
func AddItem(serverURL string) error {
	fs := flag.NewFlagSet("add-item", flag.ExitOnError)
	dataFlag := fs.String("data", "", "plaintext data (если пусто — читаем из stdin)")
	metaFlag := fs.String("meta", "", "meta_data string (например, название записи)")
	fs.Parse(os.Args[2:])

	var plain []byte
	if *dataFlag != "" {
		plain = []byte(*dataFlag)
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

	body := map[string]any{
		"enc_blob":  enc,
		"meta_data": *metaFlag,
	}

	cl, err := httpx.New(serverURL)
	if err != nil {
		return err
	}
	return cl.DoJSON(http.MethodPost, "/items", body, nil)
}
