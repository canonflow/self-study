package main

import (
	"fmt"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
)

type Service struct{}

type Args struct {
	Message string `json:"message"`
}

type Result struct {
	Response string `json:"response"`
}

func (h *Service) Hello(request string, reply *string) error {
	fmt.Printf("[Service - Hello] Request: %v\n", request)
	*reply = "Hello, " + request + "!"
	return nil
}

func (h *Service) HelloV2(request Args, reply *Result) error {
	fmt.Printf("[Service - HelloV2] Request: %v\n", request)
	reply.Response = "Hello, " + request.Message + "!"
	return nil
}

func main() {
	_ = rpc.Register(new(Service))

	listener, _ := net.Listen("tcp", ":8080")
	fmt.Println("Running on localhost:8080")

	// Accept connections and serve them in separate goroutines
	for {
		conn, _ := listener.Accept()
		//* Using GOB (Go's built-in binary encoding) for RPC communication
		// go rpc.ServeConn(conn)

		//* Using Codec (e.g., JSON, Protobuf) for RPC communication
		go rpc.ServeCodec(jsonrpc.NewServerCodec(conn))
	}
}
