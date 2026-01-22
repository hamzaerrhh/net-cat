# NetCat
### Description

This project recreates NetCat (nc) in Go using a server–client architecture.
Multiple clients can connect to a TCP server and chat in real-time.

### Features

TCP connection between one server and many clients

Clients must have a non-empty username

Broadcast messages with time and username:

[YYYY-MM-DD HH:MM:SS][username]: message


Empty messages are not sent

New clients receive previous messages

Notify when a client joins or leaves

Default port: 8989

Maximum 10 clients

### Usage
```bash
# Start the server
$ go run .
```
- Listening on port: 8989
```bash
$ go run . 2525
```
- Listening on port: 2525

Connect as a client
```bash
$ nc localhost 8989
```

- You will see a welcome message and be asked for your name.

#### Example
[2020-01-20 16:03:43][Yenlik]: Hello
[2020-01-20 16:03:46][Lee]: Hi everyone!
Lee has left our chat...

Requirements

Written in Go

Uses goroutines and mutexes

Handles server and client errors

Supports up to 10 clients

Follow Go best practices