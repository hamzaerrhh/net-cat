package controller

import (
	"bufio"
	"net"
	"strings"

	"unicode"

	types "net-cat/src/type"
)

// HandleClient manages a single client connection.
func HandleClient(room *types.ChatRoom, conn net.Conn) string {
	// Ask for client name
	name := RequestClientName(conn, room)
	StoreClient(room, name, conn)

	return name
}

// RequestClientName prompts the user and validates the name.
func RequestClientName(conn net.Conn, room *types.ChatRoom) string {
	conn.Write([]byte("[ENTER YOUR NAME]: "))
	reader := bufio.NewReader(conn)

	for {
		name, _ := reader.ReadString('\n')
		name = strings.TrimSpace(name)

		if !isValidName(name) {
			conn.Write([]byte("Invalid name. Use only letters, digits, or _\n[ENTER YOUR NAME]: "))
			continue
		}

		if isRepeatedName(room, name) {
			conn.Write([]byte("That name is already taken. Try another:\n[ENTER YOUR NAME]: "))
			continue
		}

		return name
	}
}

// StoreClient safely adds a client to the chatroom.
func StoreClient(room *types.ChatRoom, name string, conn net.Conn) {
	room.Mu.Lock()
	room.Clients[name] = conn
	room.Mu.Unlock()
}

// DeleteClient removes a client from the chatroom and notifies others.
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

// Helpers
func isValidName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') {
			return false
		}
	}
	return true
}

func isRepeatedName(room *types.ChatRoom, name string) bool {
	room.Mu.RLock()
	defer room.Mu.RUnlock()
	for existing := range room.Clients {
		if strings.EqualFold(existing, name) {
			return true
		}
	}
	return false
}
