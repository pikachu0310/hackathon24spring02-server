package server

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github/pikachu0310/hackathon24spring-server/domain"
)

// Client は、つながっている1つの WebSocket
type Client struct {
	Ws          *websocket.Conn
	ID          string
	PlayerID    string
	send        chan []byte
	initialized bool
}

var (
	clients     = make(map[string]*Client)
	clientMutex = &sync.Mutex{}
)

const (
	sendBuffer = 512
	writeWait  = 5 * time.Second
	pongWait   = 30 * time.Second
	pingPeriod = 10 * time.Second
)

func NewClient(ws *websocket.Conn) *Client {
	client := &Client{
		Ws:   ws,
		ID:   uuid.New().String(),
		send: make(chan []byte, sendBuffer),
	}
	go clientReadLoop(client)
	go clientWriteLoop(client)
	go clientInitialize(client)
	return client
}

func AddClient(client *Client) {
	clientMutex.Lock()
	clients[client.ID] = client
	n := len(clients)
	clientMutex.Unlock()
	log.Printf("client connected: %s (%d online)", client.ID, n)
}

// RemoveClient は何度呼んでもよい。抜けたプレイヤーを消し、ほかの人へ知らせる
func RemoveClient(client *Client) {
	clientMutex.Lock()
	if _, ok := clients[client.ID]; !ok {
		clientMutex.Unlock()
		return
	}
	delete(clients, client.ID)
	playerID := client.PlayerID
	close(client.send)
	n := len(clients)
	clientMutex.Unlock()

	log.Printf("client disconnected: %s (%d online)", client.ID, n)
	if playerID != "" {
		RemovePlayer(playerID)
		msg, _ := json.Marshal(domain.LeaveData{Type: "leave", ID: playerID})
		sendToAllClients(msg)
	}
}

func setClientPlayerID(client *Client, playerID string) {
	clientMutex.Lock()
	client.PlayerID = playerID
	clientMutex.Unlock()
}

// enqueue は送信待ちに積む。詰まっている相手には落として先へ進む（全体を止めない）
func enqueue(client *Client, message []byte) {
	select {
	case client.send <- message:
	default:
	}
}

// clientInitialize は、つないだ直後の人へいまの場（プレイヤーとアイテム）を送る
func clientInitialize(client *Client) {
	time.Sleep(500 * time.Millisecond)
	clientMutex.Lock()
	if _, ok := clients[client.ID]; !ok {
		clientMutex.Unlock()
		return
	}
	client.initialized = true
	for _, p := range GetAllPlayers() {
		if b, err := json.Marshal(p); err == nil {
			enqueue(client, b)
		}
	}
	for _, it := range GetAllItems() {
		if b, err := json.Marshal(it); err == nil {
			enqueue(client, b)
		}
	}
	clientMutex.Unlock()
}
