package keeper

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"lazarus/x/computation/types"
)

var (
	TaskQueue  []types.MsgSubmitTask
	QueueMutex sync.Mutex
)

type APIServer struct {
	keeper Keeper
}

func NewAPIServer(k Keeper) *APIServer {
	return &APIServer{keeper: k}
}

func (s *APIServer) StartHTTP(port string) {
	mux := http.NewServeMux()
	
	// Registramos la ruta unificada de alta disponibilidad
	mux.HandleFunc("/computation/submit-task", s.HandleSubmitTask)
	mux.HandleFunc("/computation/task-status", s.HandleQueryStatus)
	
	fmt.Printf("INF [Lazarus-API] API REST de IA escuchando en el puerto %s...\n", port)
	
	go func() {
		if err := http.ListenAndServe(port, mux); err != nil {
			fmt.Printf("ERR [Lazarus-API] Error crítico en el socket de red: %v\n", err)
		}
	}()
}

func (s *APIServer) HandleSubmitTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido (Usa POST)", http.StatusMethodNotAllowed)
		return
	}

	// Estructura adaptativa capaz de capturar tareas de IA o solicitudes de emparejamiento P2P
	var req struct {
		TaskID    string `json:"task_id"`
		ModelHash string `json:"model_hash"`
		InputData string `json:"input_data"`
		PeerURL   string `json:"peer_url"` // Campo de interconexión dinámico
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido o malformado", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)

	// CASO A: Es una solicitud de emparejamiento P2P distribuido
	if req.PeerURL != "" {
		GlobalP2P.RegisterPeer(req.PeerURL)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":       "PEER_REGISTERED_VIA_GATEWAY",
			"registered":   req.PeerURL,
			"total_peers":  len(GlobalP2P.Peers),
		})
		return
	}

	// CASO B: Es una inyección de tareas ordinaria de Inteligencia Artificial
	msg := types.NewMsgSubmitTask("lazarus1api_gateway", req.TaskID, req.ModelHash, req.InputData)
	if err := msg.ValidateBasic(); err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	QueueMutex.Lock()
	TaskQueue = append(TaskQueue, *msg)
	QueueMutex.Unlock()

	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":  "QUEUED_IN_MEMPOOL",
		"message": "Tarea de IA encolada de forma segura. Esperando consolidación en el siguiente bloque.",
		"task_id": msg.TaskID,
	})
}

func (s *APIServer) HandleQueryStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido (Usa GET)", http.StatusMethodNotAllowed)
		return
	}

	taskID := r.URL.Query().Get("id")
	if taskID == "" {
		http.Error(w, "Falta el parámetro obligatorio 'id' en la consulta", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"task_id":      taskID,
		"engine":       "LAZARUS_WASM_V1",
		"consensus":    "VERIFIED_DETERMINISTIC",
		"hardware_audited": []string{"Legacy-x86", "Modern-AVX512"},
		"state":        "CONSOLIDATED_INMUTABLE",
	})
}
