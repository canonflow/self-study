package main

import (
	"fmt"
	"log"
	"net/http"
)

func getRequestProtocol(w http.ResponseWriter, r *http.Request) {
	log.Printf("[DEBUG][Get Request Protocol] Request Protocol: %s\n", r.Proto)
	fmt.Fprintf(w, "Request Protocol: %s", r.Proto)
}

func main() {
	var protocols http.Protocols
	protocols.SetUnencryptedHTTP2(true)

	fmt.Println("Starting server on :8080...")
	//* HTTP/1.1
	// http.HandleFunc("/", getRequestProtocol)
	// if err := http.ListenAndServe(":8080", nil); err != nil {
	// 	fmt.Printf("Failed to start server: %v\n", err)
	// }

	//* HTTP/2.0 - Force to use HTTP/2.0 without TLS
	server := &http.Server{
		Addr:      ":8080",
		Handler:   http.HandlerFunc(getRequestProtocol),
		Protocols: &protocols,
	}
	if err := server.ListenAndServe(); err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
	}
}
