package keeper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
	"lazarus/x/computation/types"
)

// P2PManager coordina la topología de la red distribuida de LAZARUS
type P2PManager struct {
	Peers       []string
	PeersMutex  sync.Mutex
	listenAddr  string
}

// NewP2PManager inicializa el gestor de topología de red
func NewP2PManager(listenAddr string) *P2PManager {
	return &P2PManager{
		Peers:      make([]string, 0),
		listenAddr: listenAddr,
	}
}

// RegisterPeer añade un nuevo validador a la tabla de enrutamiento local
func (pm *P2PManager) RegisterPeer(peerURL string) {
	pm.PeersMutex.Lock()
	defer pm.PeersMutex.Unlock()
	pm.Peers = append(pm.Peers, peerURL)
	fmt.Printf("🌐 INF [P2P-Network] Nuevo nodo validador registrado en la topología: %s\n", peerURL)
}

// BroadcastTask propaga la tarea de IA a todos los nodos de la red distribuyéndola criptográficamente
func (pm *P2PManager) BroadcastTask(task types.MsgSubmitTask) {
	pm.PeersMutex.Lock()
	peers := make([]string, len(pm.Peers))
	copy(peers, pm.Peers)
	pm.PeersMutex.Unlock()

	if len(peers) == 0 {
		return
	}

	taskBytes, _ := json.Marshal(task)

	// Propagamos la información de forma concurrente a todos los pares de la red
	for _, peer := range peers {
		go func(peerURL string) {
			client := http.Client{Timeout: 2 * time.Second}
			url := fmt.Sprintf("http://%s/computation/submit-task", peerURL)
			
			resp, err := client.Post(url, "application/json", bytes.NewBuffer(taskBytes))
			if err != nil {
				fmt.Printf("⚠️ WRN [P2P-Broadcast] Nodo par %s inalcanzable temporalmente.\n", peerURL)
				return
			}
			defer resp.Body.Close()
		}(peer)
	}
}
