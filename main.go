package main

import (
	"fmt"

	"net-cat/src/helper"
	"net-cat/src/server"
	types "net-cat/src/type"
)

func main() {
	port := helper.Parsing()

	fmt.Println("Listening on the port " + port)
	rooms := make(map[string]*types.ChatRoom)

	server.Server(port, rooms)
}
