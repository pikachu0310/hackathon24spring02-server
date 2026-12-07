package server

import (
	"encoding/json"
	"log"

	"github/pikachu0310/hackathon24spring-server/domain"
)

func handleMessage(data []byte, client *Client) {
	var base struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &base); err != nil {
		return
	}

	switch base.Type {
	case "player":
		var p domain.PlayerData
		if err := json.Unmarshal(data, &p); err != nil || p.ID == "" {
			return
		}
		SetPlayer(p)
		setClientPlayerID(client, p.ID)
		sendToOthers(data, client.ID)
	case "item":
		var it domain.ItemData
		if err := json.Unmarshal(data, &it); err != nil || it.ID == "" {
			return
		}
		it.Type = "item"
		if SetItem(it, false) {
			b, _ := json.Marshal(it)
			sendToOthers(b, client.ID)
		}
	case "bullet":
		sendToOthers(data, client.ID)
	case "kill":
		var k domain.KillData
		if err := json.Unmarshal(data, &k); err != nil {
			return
		}
		k.Type = "kill"
		log.Printf("kill: %s <- %s", k.KilledName, k.KillerName)
		b, _ := json.Marshal(k)
		sendToOthers(b, client.ID)
	case "pocket":
		var pk domain.PocketData
		if err := json.Unmarshal(data, &pk); err != nil {
			return
		}
		it, ok := RemoveItem(pk.ItemID)
		if !ok {
			return
		}
		b, _ := json.Marshal(domain.ItemRemoveData{
			Type: "itemRemove", ID: pk.ItemID, PlayerID: pk.PlayerID, PlayerName: pk.PlayerName, ItemName: it.Name,
		})
		sendToAllClients(b)
	}
}
