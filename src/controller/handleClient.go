package controller

import (
	"bufio"
	"net"
	"strings"

	types "net-cat/src/type"
)

// HandleClient manages a single client connection.
func HandleClient(room *types.ChatRoom, conn net.Conn) string {
	name := RequestClientName(conn, room)

	StoreClient(room, name, conn)

	return name
}

func RequestClientName(conn net.Conn, room *types.ChatRoom) string {
	conn.Write([]byte("[ENTER YOUR NAME]: "))
	reader := bufio.NewReader(conn)

	for {
		name, _ := reader.ReadString('\n')
		name = strings.TrimSpace(name)

		if !isValidName(name) {
			conn.Write([]byte("Invalid name. Use only letters, digits, or _\n should be lesss than 15 caracter\n[ENTER YOUR NAME]: "))

			continue
		}

		if isRepeatedName(room, name) {
			conn.Write([]byte("That name is already taken. Try another:\n[ENTER YOUR NAME]: "))
			continue
		}

		return name
	}
}

func StoreClient(room *types.ChatRoom, name string, conn net.Conn) {
	room.Mu.Lock()
	room.Clients[name] = conn
	room.Mu.Unlock()
}

func DeleteClient(room *types.ChatRoom, name string) {
	room.Mu.Lock()
	if c, ok := room.Clients[name]; ok {
		c.Close()
		delete(room.Clients, name)
	}
	room.Mu.Unlock()

	// msg := types.Message{
	// 	Time:    time.Now(),
	// 	Sender:  "System",
	// 	Content: fmt.Sprintf("%s has left our chat.", name),
	// }
	// helper.BroadcastMsg(msg, room, name, nil, true)
}

func isValidName(name string) bool {
	if name == "" {
		return false
	}
	if len(name) > 15 {
		return false
	}
	for _, r := range name {
		if !isValidChar(r) {
			return false
		}
	}
	return true
}

func isRepeatedName(room *types.ChatRoom, name string) bool {
	room.Mu.RLock()

	defer room.Mu.RUnlock()

	for existing := range room.Clients {
		if existing == name {
			return true
		}
	}
	return false
}

func isValidChar(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') ||
		r == '_'
}
