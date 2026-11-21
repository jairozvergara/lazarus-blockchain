package app

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	sdk "github.com/cosmos/cosmos-sdk/types"
	computationkeeper "lazarus/x/computation/keeper"
)

// APIServer expone la interfaz REST/RPC del nodo LAZARUS
type APIServer struct {
	app                *LazarusApp
	computationServer  *computationkeeper.APIServer
	currentBlockHeight int64
}

func NewAPIServer(app *LazarusApp) *APIServer {
	return &APIServer{
		app:               app,
		computationServer: computationkeeper.NewAPIServer(app.ComputationKeeper),
	}
}

func (s *APIServer) SetBlockHeight(h int64) {
	s.currentBlockHeight = h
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

	// 6. Estado y salud del nodo
	mux.HandleFunc("/status", s.HandleStatus)

	fmt.Printf("INF [Lazarus-API] Servidor REST de Consenso y Marketplace activo en el puerto %s...\n", port)

	corsHandler := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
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
		"address":  addr,
		"balance":  coin.String(),
		"amount":   coin.Amount.Int64(),
		"denom":    coin.Denom,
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

func (s *APIServer) HandleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"engine":       "LAZARUS_BLOCKCHAIN_V1",
		"chain_id":     "lazarus-chain",
		"height":       s.currentBlockHeight,
		"status":       "VALIDATOR_ONLINE",
		"heterogeneous": "AVX512_x86_DETERMINISTIC",
	})
}
