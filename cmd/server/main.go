package main

import (
	"test-backend-1-W1zzK1/internal/api"
)

func main() {
	server := api.NewServer()
	server.Start()
}
