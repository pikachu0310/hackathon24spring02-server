package server

import (
	"log"
	"time"

	"github.com/gorilla/websocket"
)

func clientReadLoop(client *Client) {
	defer func() {
		RemoveClient(client)
		client.Ws.Close()
	}()

	client.Ws.SetReadLimit(64 * 1024)
	client.Ws.SetReadDeadline(time.Now().Add(pongWait))
	client.Ws.SetPongHandler(func(string) error {
		client.Ws.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, data, err := client.Ws.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure, websocket.CloseNoStatusReceived) {
				log.Printf("read error: %v", err)
			}
			return
		}
		client.Ws.SetReadDeadline(time.Now().Add(pongWait))
		handleMessage(data, client)
	}
}

func clientWriteLoop(client *Client) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		client.Ws.Close() // 読む側も止まり、RemoveClient が呼ばれる
	}()

	for {
		select {
		case message, ok := <-client.send:
			client.Ws.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				client.Ws.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := client.Ws.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("write error to %s: %v", client.ID, err)
				return
			}
		case <-ticker.C:
			client.Ws.SetWriteDeadline(time.Now().Add(writeWait))
			if err := client.Ws.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
