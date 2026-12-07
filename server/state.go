package server

import (
	"sync"
	"time"

	"github/pikachu0310/hackathon24spring-server/domain"
)

type itemEntry struct {
	data      domain.ItemData
	updatedAt time.Time
}

var (
	players     = make(map[string]domain.PlayerData)
	items       = make(map[string]*itemEntry)
	playerMutex = &sync.Mutex{}
	itemMutex   = &sync.Mutex{}
)

// プレイヤー

func SetPlayer(player domain.PlayerData) {
	playerMutex.Lock()
	defer playerMutex.Unlock()
	players[player.ID] = player
}

func GetAllPlayers() []domain.PlayerData {
	playerMutex.Lock()
	defer playerMutex.Unlock()
	list := make([]domain.PlayerData, 0, len(players))
	for _, p := range players {
		list = append(list, p)
	}
	return list
}

func RemovePlayer(playerID string) {
	playerMutex.Lock()
	defer playerMutex.Unlock()
	delete(players, playerID)
}

// アイテム

// SetItem は、場にあるアイテムだけを更新する（拾われて消えたアイテムを古い通信で生き返らせない）
func SetItem(item domain.ItemData, create bool) bool {
	itemMutex.Lock()
	defer itemMutex.Unlock()
	if _, ok := items[item.ID]; !ok && !create {
		return false
	}
	items[item.ID] = &itemEntry{data: item, updatedAt: time.Now()}
	return true
}

func GetItem(itemID string) (domain.ItemData, bool) {
	itemMutex.Lock()
	defer itemMutex.Unlock()
	e, ok := items[itemID]
	if !ok {
		return domain.ItemData{}, false
	}
	return e.data, true
}

func GetAllItems() []domain.ItemData {
	itemMutex.Lock()
	defer itemMutex.Unlock()
	list := make([]domain.ItemData, 0, len(items))
	for _, e := range items {
		list = append(list, e.data)
	}
	return list
}

func ItemCount() int {
	itemMutex.Lock()
	defer itemMutex.Unlock()
	return len(items)
}

func RemoveItem(itemID string) (domain.ItemData, bool) {
	itemMutex.Lock()
	defer itemMutex.Unlock()
	e, ok := items[itemID]
	if !ok {
		return domain.ItemData{}, false
	}
	delete(items, itemID)
	return e.data, true
}

// StaleItems は、長く動きのないアイテム（触った人が抜けて宙に浮いたものなど）を返す
func StaleItems(age time.Duration) []string {
	itemMutex.Lock()
	defer itemMutex.Unlock()
	var ids []string
	for id, e := range items {
		if time.Since(e.updatedAt) > age {
			ids = append(ids, id)
		}
	}
	return ids
}
