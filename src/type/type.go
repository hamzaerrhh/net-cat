package types

import (
	"net"
	"sync"
	"time"
)

const WELCOME_MSG = `
Welcome to TCP-Chat!
         _nnnn_
        dGGGGMMb
       @p~qp~~qMb
       M|@||@) M|
       @,----.JM|
      JS^\__/  qKL
     dZP        qKRb
    dZP          qKKb
   fZP            SMMb
   HZM            MMMM
   FqM            MMMM
 __| ".        |\dS"qML
 |    '.       | '' \Zq
_)      \.___.,|     .'
\____   )MMMMMP|   .'
     '-'       '--'
`



type Message struct {
	Time    time.Time
	Sender  string
	Content string
}


type ChatRoom struct {
	Conn      net.Conn
	Addr      net.Addr
	Clients    map[string]net.Conn 
	MaxClient int
	Mu        sync.RWMutex
	History   []Message 
}
