package server

import (
	"fmt"
	"net"
	"os"

	client "net-cat/src/client"
	helper "net-cat/src/helper"
)


// I think u are really cute :>
func Server() {
	port := helper.Parsing()
	url := "localhost" + port
	fmt.Println("Listen tp", url)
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

		go client.HandleClient(conn)
	}
}
