package server

import (
	"fmt"
	"net"
	"os"

	client "net-cat/src/client"
	types "net-cat/src/type"
)

func Server(port string, rooms map[string]*types.ChatRoom) {
	ls, err := net.Listen("tcp", port)
	if err != nil {
		fmt.Println("Error", err.Error())
		os.Exit(1)
	}

	for {
		conn, err := ls.Accept()
		if err != nil {
			fmt.Println("Error", err.Error())
			os.Exit(1)
		}
		
		go client.HandleClient(conn, rooms)
	}
}
