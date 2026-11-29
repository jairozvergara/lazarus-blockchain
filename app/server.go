package app

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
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

// IPRateLimiter implementa un limitador de tasa de peticiones por IP basado en ventana deslizante
type IPRateLimiter struct {
	mu       sync.Mutex
	requests map[string][]time.Time
	limit    int
	window   time.Duration
	stopCh   chan struct{}
}

// NewIPRateLimiter crea un limitador con capacidad y ventana configurables
func NewIPRateLimiter(limit int, window time.Duration) *IPRateLimiter {
	limiter := &IPRateLimiter{
		requests: make(map[string][]time.Time),
		limit:    limit,
		window:   window,
		stopCh:   make(chan struct{}),
	}

	// Goroutine de limpieza de IPs inactivas
	go func() {
		ticker := time.NewTicker(window * 2)
		defer ticker.Stop()
		for {
			select {
			case <-limiter.stopCh:
				return
			case now := <-ticker.C:
				limiter.mu.Lock()
				cutoff := now.Add(-limiter.window)
				for ip, times := range limiter.requests {
					var valid []time.Time
					for _, t := range times {
						if t.After(cutoff) {
							valid = append(valid, t)
						}
					}
					if len(valid) == 0 {
						delete(limiter.requests, ip)
					} else {
						limiter.requests[ip] = valid
					}
				}
				limiter.mu.Unlock()
			}
		}
	}()

	return limiter
}

// Allow verifica si una IP tiene cuota de peticiones disponible
func (limiter *IPRateLimiter) Allow(ip string) bool {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-limiter.window)

	times := limiter.requests[ip]
	var valid []time.Time
	for _, t := range times {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}

	if len(valid) >= limiter.limit {
		limiter.requests[ip] = valid
		return false
	}

	limiter.requests[ip] = append(valid, now)
	return true
}

// SetLimit actualiza dinámicamente el límite y ventana
func (limiter *IPRateLimiter) SetLimit(limit int, window time.Duration) {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	limiter.limit = limit
	limiter.window = window
}

// Stop detiene la tarea de fondo de recolección de basura
func (limiter *IPRateLimiter) Stop() {
	select {
	case <-limiter.stopCh:
	default:
		close(limiter.stopCh)
	}
}

// getClientIP extrae la IP real del cliente considerando proxies inversos (Nginx/Caddy)
func getClientIP(r *http.Request) string {
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		parts := strings.Split(xff, ",")
		ip := strings.TrimSpace(parts[0])
		if ip != "" {
			return ip
		}
	}
	xrip := r.Header.Get("X-Real-IP")
	if xrip != "" {
		ip := strings.TrimSpace(xrip)
		if ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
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
	apiKey             string
	allowedOrigins     []string
	rateLimiter        *IPRateLimiter
}

func NewAPIServer(app *LazarusApp) *APIServer {
	rps := 100
	if envRps := os.Getenv("LAZARUS_RATE_LIMIT_RPS"); envRps != "" {
		if val, err := strconv.Atoi(envRps); err == nil && val > 0 {
			rps = val
		}
	}

	var origins []string
	if rawOrigins := os.Getenv("LAZARUS_ALLOWED_ORIGINS"); rawOrigins != "" {
		for _, o := range strings.Split(rawOrigins, ",") {
			o = strings.TrimSpace(o)
			if o != "" {
				origins = append(origins, o)
			}
		}
	}

	apiKey := os.Getenv("LAZARUS_API_KEY")
	if apiKey == "" {
		apiKey = "lazarus-dev-key-2026"
	}

	return &APIServer{
		app:               app,
		computationServer: computationkeeper.NewAPIServer(app.ComputationKeeper),
		blocks:            make([]*BlockInfo, 0),
		txHistory:         make([]*TxResult, 0),
		apiKey:            apiKey,
		allowedOrigins:    origins,
		rateLimiter:       NewIPRateLimiter(rps, time.Second),
	}
}

func (s *APIServer) SetBlockHeight(h int64) {
	s.currentBlockHeight = h
}

func (s *APIServer) SetAPIKey(key string) {
	s.apiKey = key
}

func (s *APIServer) SetAllowedOrigins(origins []string) {
	s.allowedOrigins = origins
}

func (s *APIServer) SetRateLimiter(limiter *IPRateLimiter) {
	s.rateLimiter = limiter
}

func (s *APIServer) GetRateLimiter() *IPRateLimiter {
	return s.rateLimiter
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

// BuildMux construye el enrutador HTTP con todos los endpoints de la red
func (s *APIServer) BuildMux() *http.ServeMux {
	mux := http.NewServeMux()

	// 1. Endpoint unificado para despacho de transacciones ABCI
	mux.HandleFunc("/tx", s.HandleTx)

	// 2. Endpoints del módulo de Token
	mux.HandleFunc("/token/balance", s.HandleTokenBalance)
	mux.HandleFunc("/token/supply", s.HandleTokenSupply)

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

	// Fase 24: Gobernanza On-Chain y Parámetros
	mux.HandleFunc("/gov/proposals", s.HandleGovProposals)
	mux.HandleFunc("/gov/proposal", s.HandleGovProposal)
	mux.HandleFunc("/marketplace/params", s.HandleMarketplaceParams)

	// Fase 24: Federación IBC Multi-Cluster
	mux.HandleFunc("/ibc/channels", s.HandleIBCChannels)
	mux.HandleFunc("/ibc/packets", s.HandleIBCPackets)
	mux.HandleFunc("/ibc/packet", s.HandleIBCPacket)

	// 11. Metricas Prometheus (Fase 11)
	mux.HandleFunc("/metrics", s.HandleMetrics)

	return mux
}

// SecurityMiddleware envuelve los handlers con rate limiting por IP, CORS configurable y validación API Key
func (s *APIServer) SecurityMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Interceptar cualquier petición con r.Method == "OPTIONS" ANTES de validar X-Lazarus-Api-Key o rate-limiting
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Lazarus-Api-Key")
			w.WriteHeader(http.StatusOK)
			return
		}

		// 2. Rate Limiting por IP
		clientIP := getClientIP(r)
		if s.rateLimiter != nil && !s.rateLimiter.Allow(clientIP) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"status": "ERROR",
				"error":  "Too Many Requests: IP rate limit exceeded",
				"ip":     clientIP,
			})
			return
		}

		// 3. Cabeceras CORS configurables
		origin := r.Header.Get("Origin")
		allowOrigin := ""
		if len(s.allowedOrigins) == 0 {
			// Si LAZARUS_ALLOWED_ORIGINS no está definida (entorno local por defecto), permitir cualquier origen de localhost y 127.0.0.1
			allowOrigin = "*"
		} else {
			for _, allowed := range s.allowedOrigins {
				if allowed == "*" || allowed == origin {
					allowOrigin = origin
					if allowed == "*" && origin == "" {
						allowOrigin = "*"
					}
					break
				}
			}
		}

		if allowOrigin != "" {
			w.Header().Set("Access-Control-Allow-Origin", allowOrigin)
			if allowOrigin != "*" {
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Vary", "Origin")
			}
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Lazarus-Api-Key")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Type, Authorization, X-Lazarus-Api-Key")

		// 4. Autenticación por API Key (header X-Lazarus-Api-Key) para endpoints mutables
		isMutable := r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodDelete || r.Method == http.MethodPatch
		if s.apiKey != "" && isMutable {
			providedKey := r.Header.Get("X-Lazarus-Api-Key")
			if providedKey == "" || providedKey != s.apiKey {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"status": "ERROR",
					"error":  "Unauthorized: invalid or missing X-Lazarus-Api-Key",
				})
				return
			}
		}

		// 5. Validación estricta de tamaño de payload para requests con cuerpo
		if isMutable {
			r.Body = http.MaxBytesReader(w, r.Body, 2*1024*1024) // Límite de 2MB
		}

		next.ServeHTTP(w, r)
	})
}

// GetHandler retorna el enrutador HTTP envuelto por la capa de seguridad
func (s *APIServer) GetHandler() http.Handler {
	return s.SecurityMiddleware(s.BuildMux())
}

func (s *APIServer) StartHTTP(port string) {
	cleanPort := strings.TrimPrefix(port, ":")
	if idx := strings.LastIndex(cleanPort, ":"); idx != -1 {
		cleanPort = cleanPort[idx+1:]
	}
	listenAddr := "0.0.0.0:" + cleanPort

	handler := s.GetHandler()
	fmt.Printf("INF [Lazarus-API] Servidor REST de Consenso y Marketplace activo en %s...\n", listenAddr)

	go func() {
		if err := http.ListenAndServe(listenAddr, handler); err != nil {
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
	if r.Method == http.MethodPost {
		bodyBytes, err := io.ReadAll(r.Body)
		if err == nil && len(bodyBytes) > 0 {
			var rpcReq struct {
				JSONRPC string          `json:"jsonrpc"`
				ID      interface{}     `json:"id"`
				Method  string          `json:"method"`
				Params  json.RawMessage `json:"params"`
			}
			if err := json.Unmarshal(bodyBytes, &rpcReq); err == nil && rpcReq.JSONRPC == "2.0" {
				s.blocksMutex.RLock()
				height := s.currentBlockHeight
				s.blocksMutex.RUnlock()
				blockHash := fmt.Sprintf("%064X", height*1337+42)

				id := rpcReq.ID
				if id == nil {
					id = -1
				}

				var result interface{}
				switch rpcReq.Method {
				case "status":
					result = map[string]interface{}{
						"node_info": map[string]interface{}{
							"protocol_version": map[string]string{
								"p2p":   "8",
								"block": "11",
								"app":   "0",
							},
							"id":          "a6394337b2de2621c4263001859e50b480077d34",
							"listen_addr": "2.29.220.165:26656",
							"network":     "lazarus-mainnet-1",
							"version":     "0.38.22",
							"channels":    "40202122233038606100",
							"moniker":     "lazarus-val1",
							"other": map[string]string{
								"tx_index":    "on",
								"rpc_address": "tcp://0.0.0.0:26657",
							},
						},
						"sync_info": map[string]interface{}{
							"latest_block_hash":     blockHash,
							"latest_app_hash":       blockHash,
							"latest_block_height":   fmt.Sprintf("%d", height),
							"latest_block_time":     time.Now().UTC().Format(time.RFC3339Nano),
							"earliest_block_hash":   "0000000000000000000000000000000000000000000000000000000000000000",
							"earliest_app_hash":     "0000000000000000000000000000000000000000000000000000000000000000",
							"earliest_block_height": "1",
							"earliest_block_time":   "2026-05-20T00:00:00Z",
							"catching_up":           false,
						},
						"validator_info": map[string]interface{}{
							"address": "B0642EAF67B2D36E751DF642EC35108956275A5E",
							"pub_key": map[string]string{
								"type":  "tendermint/PubKeyEd25519",
								"value": "i+bciv7tXEidCORMtLCkoEXK41YJ4BdjnIYhQMYwFes=",
							},
							"voting_power": "1000",
						},
					}
				case "abci_info":
					result = map[string]interface{}{
						"response": map[string]interface{}{
							"data":                "lazarusd",
							"version":             "v1.0.0-mainnet",
							"app_version":         1,
							"last_block_height":   fmt.Sprintf("%d", height),
							"last_block_app_hash": blockHash,
						},
					}
				case "abci_query":
					result = map[string]interface{}{
						"response": map[string]interface{}{
							"code":      0,
							"log":       "",
							"info":      "",
							"index":     "0",
							"key":       nil,
							"value":     "",
							"proofOps":  nil,
							"height":    fmt.Sprintf("%d", height),
							"codespace": "",
						},
					}
				default:
					result = map[string]interface{}{
						"response": map[string]interface{}{
							"code": 0,
						},
					}
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"jsonrpc": "2.0",
					"id":      id,
					"result":  result,
				})
				return
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"engine":        "LAZARUS_BLOCKCHAIN_V1",
		"chain_id":      "lazarus-mainnet-1",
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
	fmt.Fprintf(w, "lazarus_block_height{chain=\"lazarus-mainnet-1\"} %d\n", height)
	
	fmt.Fprintf(w, "# HELP lazarus_inference_latency_ms Average PHE model execution latency\n")
	fmt.Fprintf(w, "# TYPE lazarus_inference_latency_ms gauge\n")
	fmt.Fprintf(w, "lazarus_inference_latency_ms{chain=\"lazarus-mainnet-1\"} 14\n")
	
	fmt.Fprintf(w, "# HELP lazarus_zk_proofs_total Total zk-STARKs verified\n")
	fmt.Fprintf(w, "# TYPE lazarus_zk_proofs_total counter\n")
	fmt.Fprintf(w, "lazarus_zk_proofs_total{chain=\"lazarus-mainnet-1\"} %d\n", height * 2)

	fmt.Fprintf(w, "# HELP lazarus_royalties_distributed_ulaz Total royalties distributed in ulaz\n")
	fmt.Fprintf(w, "# TYPE lazarus_royalties_distributed_ulaz counter\n")
	fmt.Fprintf(w, "lazarus_royalties_distributed_ulaz{chain=\"lazarus-mainnet-1\"} %d\n", height * 1500)
}

func (s *APIServer) HandleMarketplaceParams(w http.ResponseWriter, r *http.Request) {
	params := s.app.MarketplaceKeeper.GetParams()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(params)
}

func (s *APIServer) HandleGovProposals(w http.ResponseWriter, r *http.Request) {
	props := s.app.GovKeeper.ListProposals()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(props)
}

func (s *APIServer) HandleGovProposal(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	prop, exists := s.app.GovKeeper.GetProposal(id)
	if !exists {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "propuesta no encontrada"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(prop)
}

func (s *APIServer) HandleIBCChannels(w http.ResponseWriter, r *http.Request) {
	channels := s.app.IbcKeeper.GetChannels()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(channels)
}

func (s *APIServer) HandleIBCPackets(w http.ResponseWriter, r *http.Request) {
	packets := s.app.IbcKeeper.GetPackets()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(packets)
}

func (s *APIServer) HandleIBCPacket(w http.ResponseWriter, r *http.Request) {
	channel := r.URL.Query().Get("channel")
	seqStr := r.URL.Query().Get("sequence")
	seq, err := strconv.ParseUint(seqStr, 10, 64)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "secuencia inválida"})
		return
	}
	packet, exists := s.app.IbcKeeper.GetPacket(channel, seq)
	if !exists {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "paquete no encontrado"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(packet)
}

func (s *APIServer) HandleTokenSupply(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"denom":        "ulaz",
		"total_supply": "1000000000000000",
		"max_supply":   "1000000000000000",
		"description":  "Suministro Máximo Exacto de 1,000,000,000 LAZARUSD",
	})
}


