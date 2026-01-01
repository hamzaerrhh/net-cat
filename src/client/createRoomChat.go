package client

import (
	"fmt"
	"net"
	"strings"
	"sync"

	types "net-cat/src/type"
)

var mu sync.Mutex

func CreateRoomChat(conn net.Conn, rooms map[string]*types.ChatRoom) *types.ChatRoom {
	addr := conn.LocalAddr().String()
	parts := strings.Split(addr, ":")
	port := parts[len(parts)-1]

	mu.Lock()
	defer mu.Unlock()
	if room, ok := rooms[port]; ok {

		room.Mu.RLock()
		current := len(room.Clients)
		max := room.MaxClient
		room.Mu.RUnlock()
		
		if current >= max {
			conn.Write([]byte(fmt.Sprintf("[System]: The chatroom on port %s is full.\n", port)))
			conn.Close()
			return nil
		}
		return room
	}

	// create new room
	room := &types.ChatRoom{
		Addr:      conn.LocalAddr(),
		Clients:   make(map[string]net.Conn),
		MaxClient: 10,
		History:   []types.Message{},
	}

	rooms[port] = room
	return room
}
