package helper

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"

	types "net-cat/src/type"
)

// JoinBroadcast announces when a user joins the chatroom
func JoinBroadcast(name string, conn net.Conn, room *types.ChatRoom) {
	room.Mu.Lock()
	defer room.Mu.Unlock()

	// Create the system join message
	msg := types.Message{
		Time:    time.Now(),
		Sender:  "System",
		Content: fmt.Sprintf("%s has joined our chat.", name),
	}

	formatted := fmt.Sprintf("[%s][System]: %s\n",
		msg.Time.Format("2006-01-02 15:04:05"),
		msg.Content)

	for _, c := range room.Clients {
		c.Write([]byte(formatted))
	}

	conn.Write([]byte(fmt.Sprintf("[%s][System]: Welcome, %s!\n",
		time.Now().Format("2006-01-02 15:04:05"), name)))

	// write the history
	for _, messag := range room.History {
		conn.Write([]byte(fmt.Sprintf("[%s][System]: Welcome, %s!\n",
			time.Now().Format("2006-01-02 15:04:05"), messag)))
	}
}

// MsgBroadcast reads a message from one client and broadcasts it to all others.
func MsgBroadcast(name string, conn net.Conn, room *types.ChatRoom) {
	reader := bufio.NewReader(conn)

	conn.Write([]byte(fmt.Sprintf("[%s][%s]: ",
		time.Now().Format("2006-01-02 15:04:05"), name)))

	message, err := reader.ReadString('\n')
	if err != nil {
		// LeaveBroadcast(name, room)
		return
	}

	message = strings.TrimSpace(message)
	if message == "" {
		return
	}

	msg := types.Message{
		Time:    time.Now(),
		Sender:  name,
		Content: message,
	}

	BroadcastMsg(msg, room, name, conn, false)
}

func BroadcastMsg(msg types.Message, room *types.ChatRoom, senderName string, senderConn net.Conn, info bool) {
	room.Mu.Lock()
	defer room.Mu.Unlock()

	if msg.Time.IsZero() {
		msg.Time = time.Now()
	}

	room.History = append(room.History, msg)

	var formatted string
	if info {
		formatted = fmt.Sprintf("[%s][System]: %s\n",
			msg.Time.Format("2006-01-02 15:04:05"),
			msg.Content)
	} else {
		formatted = fmt.Sprintf("[%s][%s]: %s\n",
			msg.Time.Format("2006-01-02 15:04:05"),
			msg.Sender, msg.Content)
	}

	for clientName, c := range room.Clients {
		// Skip echo to sender unless system message
		if !info && clientName == senderName {
			continue
		}

		c.Write([]byte(formatted))

		// Always reprint a prompt for every client
		prompt := fmt.Sprintf("[%s][%s]: ",
			time.Now().Format("2006-01-02 15:04:05"), clientName)
		c.Write([]byte(prompt))
	}

	fmt.Print(formatted)
}

//todo signql sigint /exit
// welocom message promet (existing user)
//[2025-12-30 16:19:20][_dfjsk23___]: [2025-12-30 16:22:21][dsa]: dfsdads -> \\[2025-12-30 16:19:20][_dfjsk23___]:
// 																			[2025-12-30 16:22:21][dsa]: dfsdads
