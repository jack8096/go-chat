package main

import (
	"log"

	"github.com/gorilla/websocket"
)

func connectWs() {
	dialer := websocket.Dialer{}
	conn, _, err := dialer.Dial("ws://localhost:8080/ws", nil)
	if err != nil {
		log.Fatal("dial:", err)
	}
outerLoop:
	for {
		msg, res, _ := conn.ReadMessage()
		switch msg {
		case websocket.TextMessage:
			log.Printf("res: %s", res)
			conn.WriteMessage(websocket.CloseGoingAway, nil)
			break outerLoop
		case websocket.CloseMessage:
			log.Println("Close message")
			break outerLoop
		}
	}
	conn.Close()
}

func main() {
	connectWs()
}
