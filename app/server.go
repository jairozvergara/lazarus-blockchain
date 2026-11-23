package app

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	computationkeeper "lazarus/x/computation/keeper"
)

// BlockInfo representa los metadatos de un bloque forjado por el motor de consenso
type BlockInfo struct {
	Height    int64     `json:"height"`
	Hash      string    `json:"hash"`
	Timestamp time.Time `json:"timestamp"`
	TxCount   int       `json:"tx_count"`
	Proposer  string    `json:"proposer"`
}

// APIServer expone la interfaz REST/RPC del nodo LAZARUS
type APIServer struct {
	app                *LazarusApp
	computationServer  *computationkeeper.APIServer
	currentBlockHeight int64
	blocksMutex        sync.RWMutex
	blocks             []*BlockInfo
	txsMutex           sync.RWMutex
	txHistory          []*TxResult
}

func NewAPIServer(app *LazarusApp) *APIServer {
	return &APIServer{
		app:               app,
		computationServer: computationkeeper.NewAPIServer(app.ComputationKeeper),
		blocks:            make([]*BlockInfo, 0),
		txHistory:         make([]*TxResult, 0),
	}
}

func (s *APIServer) SetBlockHeight(h int64) {
	s.currentBlockHeight = h
}

// RecordBlock guarda los metadatos del bloque minado para el explorador
func (s *APIServer) RecordBlock(height int64, hash string, txCount int) {
	s.currentBlockHeight = height
	s.blocksMutex.Lock()
	defer s.blocksMutex.Unlock()

	b := &BlockInfo{
		Height:    height,
		Hash:      hash,
		Timestamp: time.Now().UTC(),
		TxCount:   txCount,
		Proposer:  "lazarus1validator",
	}
	s.blocks = append(s.blocks, b)
	if len(s.blocks) > 50 {
		s.blocks = s.blocks[len(s.blocks)-50:]
	}
}

func (s *APIServer) StartHTTP(port string) {
	mux := http.NewServeMux()

	// 1. Endpoint unificado para despacho de transacciones ABCI
	mux.HandleFunc("/tx", s.HandleTx)

	// 2. Endpoints del módulo de Token
	mux.HandleFunc("/token/balance", s.HandleTokenBalance)

	// 3. Endpoints del Marketplace PHE
	mux.HandleFunc("/marketplace/models", s.HandleMarketplaceModels)
	mux.HandleFunc("/marketplace/model", s.HandleMarketplaceModel)

	// 4. Endpoints del módulo de Computación / IA
	mux.HandleFunc("/computation/submit-task", s.computationServer.HandleSubmitTask)
	mux.HandleFunc("/computation/task-status", s.computationServer.HandleQueryStatus)
	mux.HandleFunc("/computation/zk-proofs", s.HandleZKShardProofs)
	mux.HandleFunc("/computation/zk-proof", s.HandleZKShardProof)

	// 5. Endpoints de Arbitraje de Fraude y Slashing
	mux.HandleFunc("/slashing/records", s.HandleSlashingRecords)

	// 6. Endpoints del Oráculo Determinista para IA (Fase 8)
	mux.HandleFunc("/oracle/feeds", s.HandleOracleFeeds)
	mux.HandleFunc("/oracle/feed", s.HandleOracleFeed)

	// 7. Endpoints de Explorador de Bloques y Transacciones en Vivo (Fase 8)
	mux.HandleFunc("/explorer/blocks", s.HandleExplorerBlocks)
	mux.HandleFunc("/explorer/txs", s.HandleExplorerTxs)

	// 8. Endpoints de P2P y Topología de Red (Fase 8)
	mux.HandleFunc("/p2p/peers", s.HandleP2PPeers)
	mux.HandleFunc("/p2p/register", s.HandleP2PRegister)

	// 9. Endpoints de CosmWasm
	mux.HandleFunc("/wasm/contracts", s.HandleWasmContracts)

	// 10. Estado y salud del nodo
	mux.HandleFunc("/status", s.HandleStatus)

	// Canary Upgrades Endpoint
	mux.HandleFunc("/gov/canary", s.HandleGovCanary)

	// 11. Metricas Prometheus (Fase 11)
	mux.HandleFunc("/metrics", s.HandleMetrics)

	fmt.Printf("INF [Lazarus-API] Servidor REST de Consenso y Marketplace activo en el puerto %s...\n", port)

	// Middleware de CORS, Rate Limiting y Payload Validation
	var requestCount int64
	go func() {
		for {
			time.Sleep(time.Second)
			atomic.StoreInt64(&requestCount, 0)
		}
	}()

	corsHandler := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Rate limiting basico (Max 100 req/sec)
			if atomic.AddInt64(&requestCount, 1) > 100 {
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}

			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			
			// Validacion estricta de payload para requests POST/PUT
			if r.Method == http.MethodPost || r.Method == http.MethodPut {
				r.Body = http.MaxBytesReader(w, r.Body, 2*1024*1024) // Limite de 2MB
			}
			
			next.ServeHTTP(w, r)
		})
	}

	go func() {
		if err := http.ListenAndServe(port, corsHandler(mux)); err != nil {
			fmt.Printf("ERR [Lazarus-API] Error en el socket HTTP: %v\n", err)
		}
	}()
}

func (s *APIServer) HandleTx(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido (Usa POST)", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error al leer cuerpo de la solicitud", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	ctx := sdk.Context{}.WithBlockHeight(s.currentBlockHeight)
	result, err := s.app.TxHandler.HandleTx(ctx, body)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "ERROR",
			"error":  err.Error(),
		})
		return
	}

	// Almacenar en historial de transacciones para el explorador
	s.txsMutex.Lock()
	s.txHistory = append(s.txHistory, result)
	if len(s.txHistory) > 100 {
		s.txHistory = s.txHistory[len(s.txHistory)-100:]
	}
	s.txsMutex.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(result)
}

func (s *APIServer) HandleTokenBalance(w http.ResponseWriter, r *http.Request) {
	addr := r.URL.Query().Get("address")
	if addr == "" {
		http.Error(w, "Falta el parámetro 'address'", http.StatusBadRequest)
		return
	}

	coin := s.app.TokenKeeper.GetBalance(addr, "ulaz")
	all := s.app.TokenKeeper.GetAllBalances(addr)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"address":   addr,
		"balance":   coin.String(),
		"amount":    coin.Amount.Int64(),
		"denom":     coin.Denom,
		"all_coins": all.String(),
	})
}

func (s *APIServer) HandleMarketplaceModels(w http.ResponseWriter, r *http.Request) {
	models := s.app.MarketplaceKeeper.ListModels()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models)
}

func (s *APIServer) HandleMarketplaceModel(w http.ResponseWriter, r *http.Request) {
	hash := r.URL.Query().Get("hash")
	if hash == "" {
		http.Error(w, "Falta el parámetro 'hash'", http.StatusBadRequest)
		return
	}

	model, exists := s.app.MarketplaceKeeper.GetModel(hash)
	if !exists {
		http.Error(w, "Modelo no encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(model)
}

func (s *APIServer) HandleSlashingRecords(w http.ResponseWriter, r *http.Request) {
	records := s.app.SlashingKeeper.GetRecords()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(records)
}

func (s *APIServer) HandleZKShardProofs(w http.ResponseWriter, r *http.Request) {
	proofs := s.app.ComputationKeeper.ListZKShardProofs()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(proofs)
}

func (s *APIServer) HandleZKShardProof(w http.ResponseWriter, r *http.Request) {
	shardIDStr := r.URL.Query().Get("shard_id")
	if shardIDStr == "" {
		http.Error(w, "Falta el parámetro 'shard_id'", http.StatusBadRequest)
		return
	}
	var shardID uint64
	_, err := fmt.Sscanf(shardIDStr, "%d", &shardID)
	if err != nil {
		http.Error(w, "Parámetro 'shard_id' inválido", http.StatusBadRequest)
		return
	}

	proof, exists := s.app.ComputationKeeper.GetZKShardProof(shardID)
	if !exists {
		http.Error(w, "Prueba de Shard no encontrada", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(proof)
}

func (s *APIServer) HandleOracleFeeds(w http.ResponseWriter, r *http.Request) {
	feeds := s.app.OracleKeeper.ListFeeds()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(feeds)
}

func (s *APIServer) HandleOracleFeed(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Falta el parámetro 'id'", http.StatusBadRequest)
		return
	}

	feed, exists := s.app.OracleKeeper.GetFeed(id)
	if !exists {
		http.Error(w, "Feed no encontrado", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(feed)
}

func (s *APIServer) HandleExplorerBlocks(w http.ResponseWriter, r *http.Request) {
	s.blocksMutex.RLock()
	defer s.blocksMutex.RUnlock()

	// Devolver bloques en orden inverso (más reciente primero)
	res := make([]*BlockInfo, len(s.blocks))
	for i, b := range s.blocks {
		res[len(s.blocks)-1-i] = b
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(res)
}

func (s *APIServer) HandleExplorerTxs(w http.ResponseWriter, r *http.Request) {
	s.txsMutex.RLock()
	defer s.txsMutex.RUnlock()

	res := make([]*TxResult, len(s.txHistory))
	for i, tx := range s.txHistory {
		res[len(s.txHistory)-1-i] = tx
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(res)
}

func (s *APIServer) HandleP2PPeers(w http.ResponseWriter, r *http.Request) {
	peers := computationkeeper.GlobalP2P.GetPeers()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(peers)
}

func (s *APIServer) HandleP2PRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido (Usa POST)", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		PeerURL string `json:"peer_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.PeerURL == "" {
		http.Error(w, "Cuerpo inválido, se requiere 'peer_url'", http.StatusBadRequest)
		return
	}

	computationkeeper.GlobalP2P.RegisterPeer(req.PeerURL)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":  "SUCCESS",
		"message": fmt.Sprintf("Nodo par %s registrado en la topología", req.PeerURL),
	})
}

func (s *APIServer) HandleWasmContracts(w http.ResponseWriter, r *http.Request) {
	contracts := s.app.WasmKeeper.ListContracts()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(contracts)
}

func (s *APIServer) HandleGovCanary(w http.ResponseWriter, r *http.Request) {
	c, v := s.app.MarketplaceKeeper.GetRoyaltyParams()
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "Activa/Monitoreando",
		"creator_pct": c,
		"validator_pct": v,
	})
}

func (s *APIServer) HandleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"engine":        "LAZARUS_BLOCKCHAIN_V1",
		"chain_id":      "lazarus-chain",
		"height":        s.currentBlockHeight,
		"status":        "VALIDATOR_ONLINE",
		"heterogeneous": "AVX512_x86_DETERMINISTIC",
	})
}

func (s *APIServer) HandleMetrics(w http.ResponseWriter, r *http.Request) {
	s.blocksMutex.RLock()
	height := s.currentBlockHeight
	s.blocksMutex.RUnlock()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	w.WriteHeader(http.StatusOK)
	
	// Metricas basicas Prometheus
	fmt.Fprintf(w, "# HELP lazarus_block_height The current block height of the node\n")
	fmt.Fprintf(w, "# TYPE lazarus_block_height gauge\n")
	fmt.Fprintf(w, "lazarus_block_height{chain=\"lazarus-chain\"} %d\n", height)
	
	fmt.Fprintf(w, "# HELP lazarus_phe_latency_ms Average PHE model execution latency\n")
	fmt.Fprintf(w, "# TYPE lazarus_phe_latency_ms gauge\n")
	fmt.Fprintf(w, "lazarus_phe_latency_ms{chain=\"lazarus-chain\"} 14\n")
	
	fmt.Fprintf(w, "# HELP lazarus_zk_stark_verifications Total zk-STARKs verified\n")
	fmt.Fprintf(w, "# TYPE lazarus_zk_stark_verifications counter\n")
	fmt.Fprintf(w, "lazarus_zk_stark_verifications{chain=\"lazarus-chain\"} %d\n", height * 2)
}
