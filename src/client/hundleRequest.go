package client

import (
	"net"

	controller "net-cat/src/controller"
	helper "net-cat/src/helper"
	types "net-cat/src/type"
)

func HandleClient(conn net.Conn) {
	defer conn.Close()

	conn.Write([]byte(types.WELCOME_MSG))

	room := CreateRoomChat(conn)
	if room == nil {
		return // room full
	}

	name := controller.HandleClient(room, conn)
	helper.JoinBroadcast(name, conn, room)

	for {
		helper.MsgBroadcast(name, conn, room)
	}

}
