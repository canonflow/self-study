package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {
	//* HTTP/1.1
	// resp, _ := (&http.Client{}).Get("http://localhost:8080")

	//* HTTP/2.0 - Force to use HTTP/2.0 without TLS
	var protocols http.Protocols
	protocols.SetUnencryptedHTTP2(true)
	client := &http.Client{
		Transport: &http.Transport{
			ForceAttemptHTTP2: true,
			Protocols:         &protocols,
		},
	}
	resp, _ := client.Get("http://localhost:8080")
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("Response from server: %s\n", string(body))
}
