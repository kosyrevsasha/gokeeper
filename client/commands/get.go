package commands

import (
	"fmt"
	"kosyrevsasha/gokeeper/client/crypto"
	"kosyrevsasha/gokeeper/client/httpx"
	"kosyrevsasha/gokeeper/client/localcfg"
	"net/http"
)

// Get fetches an item by its ID from the server, decrypts it using the
// master password, and prints the contents to stdout.
func Get(serverURL, id string) error {
	cl, err := httpx.New(serverURL)
	if err != nil {
		return err
	}
	var it struct {
		ID        string `json:"id"`
		EncBlob   string `json:"enc_blob"`
		MetaData  string `json:"meta_data"`
		CreatedAt string `json:"created_at"`
	}
	if err := cl.DoJSON(http.MethodGet, "/items/"+id, nil, &it); err != nil {
		return err
	}

	fmt.Print("Master password: ")
	pw, err := localcfg.ReadPasswordStdin()
	if err != nil {
		return err
	}

	pt, err := crypto.DecryptWithPassword(pw, it.EncBlob)
	if err != nil {
		return fmt.Errorf("decrypt: %w", err)
	}
	fmt.Printf("[%s] %s\n", it.MetaData, string(pt))
	return nil
}
