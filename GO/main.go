package main

import (
	"log"
	"net/http"
	"os"

	"GO_with_C++/internal/rpc"
	"GO_with_C++/internal/web"
)

func main() {
	addr := os.Getenv("ENGINE_ADDR")
	if addr == "" {
		addr = "0.0.0.0:50051" // дефолт для локального запуска
	}
	rpcClient, err := rpc.NewClient(addr)
	if err != nil {
		log.Fatalf("Failed to connect to C++ engine: %v", err)
	}
	defer rpcClient.Conn.Close()

	h := &web.Handler{RPCClient: rpcClient}

	mux := http.NewServeMux()
	mux.HandleFunc("/do-action", h.ActionHandler)

	fs := http.FileServer(http.Dir("./internal/web/static"))
	mux.Handle("/", fs)

	log.Println("Server starting on :8080...")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
