package main

import (
	"fmt"
	"os"

	"net-cat/src/helper"
	"net-cat/src/server"
	types "net-cat/src/type"
)

func main() {
	port := ""
	fmt.Println("hi")
	switch len(os.Args) {
	case 1:
		// Default port if none is given
		port = ":9898"
	case 2:
		arguments := os.Args[1]

		if !helper.IsValidPortName(arguments) {
			fmt.Println("❌ Invalid port number. Must be between 1024 and 65535.")
			os.Exit(1)
		}
		port = ":" + arguments
	default:
		fmt.Println("❌ Too many arguments. Usage: ./program [port]")
		os.Exit(1)
	}
	fmt.Println("Listen tp", "localhost"+port)
	rooms := make(map[string]*types.ChatRoom)

	server.Server(port, rooms)
}
