package keeper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"lazarus/x/computation/types"
)

// PeerNode representa la información de conectividad y estado de un nodo validador
type PeerNode struct {
	URL        string    `json:"url"`
	Moniker    string    `json:"moniker,omitempty"`
	LastSeen   time.Time `json:"last_seen"`
	IsActive   bool      `json:"is_active"`
}

// P2PManager coordina la topología y persistencia de la red distribuida de LAZARUS
type P2PManager struct {
	Peers      map[string]*PeerNode
	PeersMutex sync.RWMutex
	listenAddr string
	filePath   string
}

// NewP2PManager inicializa el gestor de topología de red con persistencia en disco
func NewP2PManager(listenAddr string) *P2PManager {
	pm := &P2PManager{
		Peers:      make(map[string]*PeerNode),
		listenAddr: listenAddr,
		filePath:   getP2PFilePath(),
	}
	pm.loadPeersFromDisk()
	return pm
}

func getP2PFilePath() string {
	homeDir := os.Getenv("LAZARUS_HOME")
	if homeDir == "" {
		homeDir = os.ExpandEnv("$HOME/.lazarus_node")
	}
	configDir := filepath.Join(homeDir, "config")
	_ = os.MkdirAll(configDir, 0755)
	return filepath.Join(configDir, "peers.json")
}

func (pm *P2PManager) loadPeersFromDisk() {
	pm.PeersMutex.Lock()
	defer pm.PeersMutex.Unlock()

	data, err := os.ReadFile(pm.filePath)
	if err != nil {
		return
	}

	var savedPeers []*PeerNode
	if err := json.Unmarshal(data, &savedPeers); err == nil {
		for _, p := range savedPeers {
			pm.Peers[p.URL] = p
		}
	}
}

func (pm *P2PManager) savePeersToDisk() {
	peersList := make([]*PeerNode, 0, len(pm.Peers))
	for _, p := range pm.Peers {
		peersList = append(peersList, p)
	}

	data, err := json.MarshalIndent(peersList, "", "  ")
	if err == nil {
		_ = os.WriteFile(pm.filePath, data, 0644)
	}
}

// RegisterPeer añade un nuevo validador a la tabla de enrutamiento local y persiste en disco
func (pm *P2PManager) RegisterPeer(peerURL string) {
	pm.PeersMutex.Lock()
	defer pm.PeersMutex.Unlock()

	node, exists := pm.Peers[peerURL]
	if !exists {
		node = &PeerNode{
			URL:      peerURL,
			LastSeen: time.Now().UTC(),
			IsActive: true,
		}
		pm.Peers[peerURL] = node
		pm.savePeersToDisk()
		fmt.Printf("🌐 INF [P2P-Network] Nuevo nodo validador registrado en la topología: %s\n", peerURL)
	} else {
		node.LastSeen = time.Now().UTC()
		node.IsActive = true
		pm.savePeersToDisk()
	}
}

// GetPeers devuelve la lista de nodos pares activos
func (pm *P2PManager) GetPeers() []*PeerNode {
	pm.PeersMutex.RLock()
	defer pm.PeersMutex.RUnlock()

	list := make([]*PeerNode, 0, len(pm.Peers))
	for _, p := range pm.Peers {
		list = append(list, p)
	}
	return list
}

// BroadcastTask propaga la tarea de IA a todos los nodos pares concurrentemente
func (pm *P2PManager) BroadcastTask(task types.MsgSubmitTask) {
	peers := pm.GetPeers()
	if len(peers) == 0 {
		return
	}

	taskBytes, _ := json.Marshal(task)

	for _, peer := range peers {
		go func(peerURL string) {
			client := http.Client{Timeout: 2 * time.Second}
			url := fmt.Sprintf("http://%s/computation/submit-task", peerURL)
			
			resp, err := client.Post(url, "application/json", bytes.NewBuffer(taskBytes))
			if err != nil {
				pm.PeersMutex.Lock()
				if p, ok := pm.Peers[peerURL]; ok {
					p.IsActive = false
				}
				pm.PeersMutex.Unlock()
				return
			}
			defer resp.Body.Close()
			pm.PeersMutex.Lock()
			if p, ok := pm.Peers[peerURL]; ok {
				p.LastSeen = time.Now().UTC()
				p.IsActive = true
			}
			pm.PeersMutex.Unlock()
		}(peer.URL)
	}
}
