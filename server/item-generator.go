package server

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net/http"
	"time"

	"github/pikachu0310/hackathon24spring-server/domain"
)

const (
	apiURL   = "https://online-data.trap.games/api/items"
	maxItems = 9
)

var httpClient = &http.Client{Timeout: 20 * time.Second}

func init() {
	go generateItems()
}

// 穴のない5つの部屋（中央と上下左右）。四隅の部屋は大きな穴があるので置かない
var spawnRooms = []domain.Vector3{{X: 0, Y: 0}, {X: 40, Y: 0}, {X: -40, Y: 0}, {X: 0, Y: 40}, {X: 0, Y: -40}}

// 中央の部屋の穴（中心と半径）
var holes = []struct{ x, y, r float64 }{
	{9, 9, 3.2}, {-9, 9, 3.2}, {9, -9, 3.2}, {-9, -9, 3.2}, {0, 0, 4.5},
}

func generateRandomPosition() domain.Vector3 {
	for i := 0; i < 30; i++ {
		room := spawnRooms[rand.Intn(len(spawnRooms))]
		x := float64(room.X) + rand.Float64()*20 - 10
		y := float64(room.Y) + rand.Float64()*20 - 10
		ok := true
		for _, h := range holes {
			if math.Hypot(x-h.x, y-h.y) < h.r {
				ok = false
				break
			}
		}
		if ok {
			return domain.Vector3{X: float32(x), Y: float32(y)}
		}
	}
	return domain.Vector3{X: 40, Y: 0}
}

func fetchItemFromAPI() (domain.ItemData, error) {
	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
	if err != nil {
		return domain.ItemData{}, err
	}
	// traP の入口は Go の既定の User-Agent を 404 で弾くので、名前を付ける
	req.Header.Set("User-Agent", "BilliardIo-GameServer/1.0")
	resp, err := httpClient.Do(req)
	if err != nil {
		return domain.ItemData{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return domain.ItemData{}, fmt.Errorf("failed to fetch item: %s", resp.Status)
	}

	var item domain.ItemData
	if err := json.NewDecoder(resp.Body).Decode(&item); err != nil {
		return domain.ItemData{}, err
	}
	item.Type = "item"
	item.Position = generateRandomPosition()
	item.Rotation = rand.Float32() * 360
	size := 0.85 + rand.Float32()*0.3
	item.Size = size
	item.Mass = 0.35 * size
	item.Speed = domain.Vector3{}
	item.LastTouched = ""
	return item, nil
}

func onlineCount() int {
	clientMutex.Lock()
	defer clientMutex.Unlock()
	return len(clients)
}

func generateItems() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// 遊んでいる人がいないときは何もしない（AI の費用もかけない）
		if onlineCount() == 0 {
			continue
		}

		// 触られたまま長く更新のないアイテム（触った人が抜けたなど）は片付ける
		for _, id := range StaleItems(90 * time.Second) {
			it, ok := GetItem(id)
			if !ok || it.LastTouched == "" {
				continue
			}
			RemoveItem(id)
			b, _ := json.Marshal(domain.ItemRemoveData{Type: "itemRemove", ID: id})
			sendToAllClients(b)
		}

		if ItemCount() >= maxItems {
			continue
		}

		item, err := fetchItemFromAPI()
		if err != nil {
			log.Printf("Error fetching item: %v", err)
			continue
		}
		SetItem(item, true)
		b, _ := json.Marshal(item)
		sendToAllClients(b)
	}
}
