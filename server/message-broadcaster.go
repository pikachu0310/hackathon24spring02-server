package server

func sendToAllClients(message []byte) {
	clientMutex.Lock()
	defer clientMutex.Unlock()
	for _, c := range clients {
		if c.initialized {
			enqueue(c, message)
		}
	}
}

func sendToOthers(message []byte, clientID string) {
	clientMutex.Lock()
	defer clientMutex.Unlock()
	for _, c := range clients {
		if c.ID != clientID && c.initialized {
			enqueue(c, message)
		}
	}
}
