# NetCat (Go TCP Chat Server)

A lightweight recreation of the `netcat (nc)` chat behavior built in Go, using a TCP server–client architecture.  
This project allows multiple clients to connect to a central server and communicate in real time.

---
[YYYY-MM-DD HH:MM:SS][username]: message
## 📌 Features

- TCP-based chat system (server ↔ multiple clients)
- Supports up to 10 concurrent clients
- Username required for each client (non-empty)
- Real-time message broadcasting
- Message format includes timestamp + username:


- Empty messages are ignored
- New clients receive previous chat history
- Join/leave notifications broadcasted to all users
- Built using goroutines and mutexes
- Handles connection and runtime errors gracefully

---

## 🧠 What I Learned

- Understanding TCP connections in Go (`net` package)
- Difference between TCP and UDP
- OSI model and how network layers interact
- Concurrency using goroutines
- Synchronization using mutexes
- Broadcast logic in chat systems
- Client/server architecture design

---

## 👨‍💻 Collaboration

This project was developed in collaboration with:
- hamza Errabbane ~hamzaerrhh
- Mohamed Mberrah ~ku-uhaku

---

## 📁 Project Structure

```
./
├── go.mod
├── main.go
├── README.md
├── assets
│   ├── preview.png
│   └── osi-modal.webp
└── src
    ├── client
    │   ├── createRoomChat.go
    │   └── hundleRequest.go
    ├── controller
    │   └── handleClient.go
    ├── helper
    │   ├── broadcastMsg.go
    │   ├── clean.go
    │   └── parsing.go
    ├── server
    │   └── server.go
    └── type
        └── type.go

```
## ⚙️ How to Run

### Start the server

Default port: 8989

go run .

Custom port:

go run . 2525

---

### Connect clients

Use netcat:

nc localhost 8989

---

## 💬 Example Output

[2020-01-20 16:03:43][Yenlik]: Hello  
[2020-01-20 16:03:46][Lee]: Hi everyone!  
Lee has left our chat...

---

## 🖼️ Preview

![Project Preview](./assets/preview.png)

---

## 🌐 OSI Model

![OSI Model](./assets/osi-modal.webp)

---

## 🚀 Key Concepts

- Goroutines for concurrent client handling  
- Mutex locking for shared data safety  
- TCP socket programming  
- Broadcast system design  
- Real-time chat synchronization  

---

## 📜 License

This project is for educational purposes.