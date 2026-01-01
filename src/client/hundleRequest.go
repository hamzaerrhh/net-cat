package client

import (
	"net"

	controller "net-cat/src/controller"
	helper "net-cat/src/helper"
	types "net-cat/src/type"
)

func HandleClient(conn net.Conn, rooms map[string]*types.ChatRoom) {
	defer conn.Close()

	room := CreateRoomChat(conn, rooms)

	conn.Write([]byte(types.WELCOME_MSG))

	if room == nil {
		return
	}

	name := controller.HandleClient(room, conn)

	helper.JoinBroadcast(name, conn, room)

	for {
		if err := helper.MsgBroadcast(name, conn, room); err != nil {
			helper.LeaveBroadcast(name, room)
			return
		}
	}
}
