package main

import (
	"fmt"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
)

func main() {
	//* Using GOB (Go's built-in binary encoding) for RPC communication
	// Connect to server at localhost:8080
	// client, _ := rpc.Dial("tcp", ":8080") // Handshake (SYN, SYN-ACK, ACK)
	// defer client.Close()

	//* Using Codec (e.g., JSON, Protobuf) for RPC communication
	conn, _ := net.Dial("tcp", "localhost:8080") // Handshake (SYN, SYN-ACK, ACK)
	defer conn.Close()
	client := rpc.NewClientWithCodec(jsonrpc.NewClientCodec(conn))

	var reply map[string]string
	err := client.Call(
		"Service.HelloV2",
		map[string]string{"message": "World"},
		&reply,
	)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Reply from server: %v\n", reply)
	}
}
