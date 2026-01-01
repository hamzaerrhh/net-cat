package helper

import (
	"bufio"
	"errors"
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

	formatted := fmt.Sprintf("\n[%s][System]: %s",
		msg.Time.Format("2006-01-02 15:04:05"),
		msg.Content,
	)

	for key, c := range room.Clients {

		newFormate := fmt.Sprintf("\n[%s][%s]:",
			msg.Time.Format("2006-01-02 15:04:05"),
			key,
		)

		if conn != c {
			c.Write([]byte(formatted))
			c.Write([]byte(newFormate))

		}

	}

	conn.Write([]byte(fmt.Sprintf("[%s][System]: Welcome, %s!\n",
		time.Now().Format("2006-01-02 15:04:05"), name)))

	// for _, messag := range room.History {
	// 	formatMessage := fmt.Sprintf("\n[%s][System]: %s",
	// 		messag.Time.Format("2006-01-02 15:04:05"),
	// 		messag.Content,
	// 	)
	// 	conn.Write([]byte(formatMessage))
	// }
}

func MsgBroadcast(name string, conn net.Conn, room *types.ChatRoom) error {
	reader := bufio.NewReader(conn)

	conn.Write([]byte(fmt.Sprintf("[%s][%s]: ",
		time.Now().Format("2006-01-02 15:04:05"), name)))

	message, err := reader.ReadString('\n')
	if err != nil {
		return err
	}

	message = strings.TrimSpace(message)
	if message == "exit" {
		return errors.New("user exit")
	}
	if message == "" {
		return nil
	}

	// user typed exit
	if strings.EqualFold(message, "exit") {
		return errors.New("user exit")
	}

	msg := types.Message{
		Time:    time.Now(),
		Sender:  name,
		Content: message,
	}

	BroadcastMsg(msg, room, name, conn, false)
	return nil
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

		if !info && clientName == senderName {
			continue
		}

		c.Write([]byte("\n" + formatted))

		prompt := fmt.Sprintf("[%s][%s]: ",
			time.Now().Format("2006-01-02 15:04:05"), clientName)
		c.Write([]byte(prompt))
	}

	fmt.Print(formatted)
}

func LeaveBroadcast(name string, room *types.ChatRoom) {
	room.Mu.Lock()
	delete(room.Clients, name)
	room.Mu.Unlock()

	msg := types.Message{
		Time:    time.Now(),
		Content: name + " has left the chat",
	}

	BroadcastMsg(msg, room, name, nil, true)
}
