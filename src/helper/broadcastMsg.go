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

func JoinBroadcast(name string, conn net.Conn, room *types.ChatRoom) {
	room.Mu.Lock()
	defer room.Mu.Unlock()

	msg := types.Message{
		Time:    time.Now(),
		Sender:  "System",
		Content: fmt.Sprintf("%s has joined our chat.", name),
	}
	// prodcat for others
	for key, c := range room.Clients {

		newFormate := fmt.Sprintf("\n[%s][%s]:",
			msg.Time.Format("2006-01-02 15:04:05"),
			key,
		)

		if conn != c {
			c.Write([]byte("\n" + msg.Content))
			c.Write([]byte(newFormate))

		}

	}

	// history messages
	for _, messag := range room.History {
		formatMessage := fmt.Sprintf("[%s][%s]: %s",
			messag.Time.Format("2006-01-02 15:04:05"),
			messag.Sender,
			messag.Content,
		)
		conn.Write([]byte(formatMessage + "55555"))
		conn.Write([]byte("\n"))

	}
}

func MsgBroadcast(name string, conn net.Conn, room *types.ChatRoom) error {
	reader := bufio.NewReader(conn)

	conn.Write([]byte(fmt.Sprintf("[%s][%s]: ",
		time.Now().Format("2006-01-02 15:04:05"), name)))

	message, err := reader.ReadString('\n')
	message = GetPrintableMessage(message)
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
	// todo fix non printable messages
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
}

func LeaveBroadcast(name string, room *types.ChatRoom) {
	room.Mu.Lock()

	delete(room.Clients, name)
	room.Mu.Unlock()

	msg := types.Message{
		Time:    time.Now(),
		Content: name + " has left the chat...",
	}

	for clientName, c := range room.Clients {

		prompt := fmt.Sprintf("[%s][%s]: ",
			time.Now().Format("2006-01-02 15:04:05"), clientName)

		c.Write([]byte("\n" + msg.Content + "\n"))
		c.Write([]byte(prompt))

	}
}
