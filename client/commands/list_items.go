package commands

import (
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"kosyrevsasha/gokeeper/client/crypto"
	"kosyrevsasha/gokeeper/client/httpx"
	"kosyrevsasha/gokeeper/client/localcfg"
)

// ListItems requests a page of items from the server, optionally filtered,
// decrypts each item using the master password, and prints it to stdout.
func ListItems(serverURL string) error {
	fs := flag.NewFlagSet("list-items", flag.ExitOnError)
	filter := fs.String("filter", "", "filter by meta_data substring (case-insensitive)")
	limit := fs.Int("limit", 100, "page size (1..500)")
	offset := fs.Int("offset", 0, "page offset")
	fs.Parse(os.Args[2:])

	cl, err := httpx.New(serverURL)
	if err != nil {
		return err
	}

	// query-параметры
	q := url.Values{}
	q.Set("limit", strconv.Itoa(*limit))
	q.Set("offset", strconv.Itoa(*offset))
	if strings.TrimSpace(*filter) != "" {
		q.Set("meta_contains", *filter)
	}
	p := "/items"
	if len(q) > 0 {
		p = p + "?" + q.Encode()
	}

	var payload struct {
		Items []struct {
			ID        string `json:"id"`
			EncBlob   string `json:"enc_blob"`
			MetaData  string `json:"meta_data"`
			CreatedAt string `json:"created_at"`
		} `json:"items"`
		Total  int64  `json:"total"`
		Limit  int    `json:"limit"`
		Offset int    `json:"offset"`
		Filter string `json:"filter"`
	}

	if err := cl.DoJSON(http.MethodGet, p, nil, &payload); err != nil {
		return err
	}

	fmt.Print("Master password: ")
	mpw, err := localcfg.ReadPasswordStdin()
	if err != nil {
		return err
	}

	for _, it := range payload.Items {
		pt, err := crypto.DecryptWithPassword(mpw, it.EncBlob)
		if err != nil {
			if it.MetaData != "" {
				fmt.Printf("%s  [%s]  [decrypt error]\n", it.ID, it.MetaData)
			} else {
				fmt.Printf("%s  [decrypt error]\n", it.ID)
			}
			continue
		}
		if it.MetaData != "" {
			fmt.Printf("%s  [%s]  %s\n", it.ID, it.MetaData, string(pt))
		} else {
			fmt.Printf("%s  %s\n", it.ID, string(pt))
		}
	}
	return nil
}
