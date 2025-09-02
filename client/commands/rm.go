package commands

import (
	"fmt"
	"net/http"

	"kosyrevsasha/gokeeper/client/httpx"
)

// Rm deletes an item by its ID from the server for the current user.
func Rm(serverURL, id string) error {
	cl, err := httpx.New(serverURL)
	if err != nil {
		return err
	}
	return cl.DoJSON(http.MethodDelete, "/items/"+id, nil, nil)
	fmt.Println("Deleted.")
	return nil
}
