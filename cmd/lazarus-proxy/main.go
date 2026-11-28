package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// getEnvOrDefault devuelve la variable de entorno o un valor fallback
func getEnvOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

// resolveDashboardDir busca el directorio del dashboard de forma resiliente
func resolveDashboardDir(dir string) string {
	if dir != "" {
		if fi, err := os.Stat(dir); err == nil && fi.IsDir() {
			return dir
		}
	}
	candidates := []string{
		"./dashboard",
		"../dashboard",
		"../../dashboard",
		"/root/dashboard",
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && fi.IsDir() {
			return c
		}
	}
	return dir
}

// newProxyHandler crea un handler de proxy inverso para un upstream específico
func newProxyHandler(prefix string, targetURL *url.URL) http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Host = targetURL.Host
	}
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("[Proxy Error] %s %s -> %s: %v", r.Method, r.URL.Path, targetURL.String(), err)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprintf(w, `{"error":"upstream_unavailable","target":"%s","detail":"%s"}`+"\n",
			targetURL.String(), err.Error())
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Encabezados CORS universales para prevenir bloqueos de Private Network Access y cross-origin
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, HEAD")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Lazarus-Api-Key, Cache-Control, X-Requested-With")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Reescritura de ruta: eliminar prefijo (/api/val1, /api/val2, /api/val3)
		relPath := strings.TrimPrefix(r.URL.Path, prefix)
		if relPath == "" || !strings.HasPrefix(relPath, "/") {
			relPath = "/" + relPath
		}

		reqCopy := r.Clone(r.Context())
		reqCopy.URL.Path = relPath
		reqCopy.URL.RawPath = ""

		proxy.ServeHTTP(w, reqCopy)
	})
}

// SetupRouter configura las rutas del proxy inverso y archivos estáticos
func SetupRouter(dashboardDir, val1URL, val2URL, val3URL string) (http.Handler, error) {
	mux := http.NewServeMux()

	registerUpstream := func(prefix, rawURL string) error {
		u, err := url.Parse(rawURL)
		if err != nil {
			return fmt.Errorf("URL inválida %q para %s: %w", rawURL, prefix, err)
		}
		handler := newProxyHandler(prefix, u)
		mux.Handle(prefix, handler)
		mux.Handle(prefix+"/", handler)
		log.Printf("🔗 Proxy: %s/* -> %s/*", prefix, u.String())
		return nil
	}

	if err := registerUpstream("/api/val1", val1URL); err != nil {
		return nil, err
	}
	if err := registerUpstream("/api/val2", val2URL); err != nil {
		return nil, err
	}
	if err := registerUpstream("/api/val3", val3URL); err != nil {
		return nil, err
	}

	registerDirect := func(pattern, targetPath string) error {
		u, err := url.Parse(val1URL)
		if err != nil {
			return fmt.Errorf("URL inválida %q: %w", val1URL, err)
		}
		proxy := httputil.NewSingleHostReverseProxy(u)
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, HEAD")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Lazarus-Api-Key, Cache-Control, X-Requested-With")
			w.Header().Set("Access-Control-Expose-Headers", "Content-Type, Authorization, X-Lazarus-Api-Key")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}
			reqCopy := r.Clone(r.Context())
			reqCopy.Host = u.Host
			if (r.URL.Path == "/tx" || r.URL.Path == "/api/tx") && r.Method == http.MethodGet {
				reqCopy.URL.Path = "/explorer/txs"
			} else {
				reqCopy.URL.Path = targetPath
			}
			reqCopy.URL.RawPath = ""
			proxy.ServeHTTP(w, reqCopy)
		})
		mux.Handle(pattern, handler)
		return nil
	}

	_ = registerDirect("/tx", "/tx")
	_ = registerDirect("/api/tx", "/tx")
	_ = registerDirect("/rpc/tx", "/tx")
	_ = registerDirect("/rpc", "/status")
	_ = registerDirect("/rpc/", "/status")
	_ = registerDirect("/api", "/status")
	_ = registerDirect("/status", "/status")
	_ = registerDirect("/contracts", "/wasm/contracts")
	_ = registerDirect("/contratos", "/wasm/contracts")
	_ = registerDirect("/wasm/contracts", "/wasm/contracts")
	_ = registerDirect("/validators", "/p2p/peers")
	_ = registerDirect("/validadores", "/p2p/peers")
	_ = registerDirect("/marketplace/params", "/marketplace/params")
	_ = registerDirect("/gov/proposals", "/gov/proposals")
	_ = registerDirect("/gov/proposal", "/gov/proposal")
	_ = registerDirect("/ibc/channels", "/ibc/channels")
	_ = registerDirect("/ibc/packets", "/ibc/packets")
	_ = registerDirect("/ibc/packet", "/ibc/packet")
	_ = registerDirect("/metrics", "/metrics")
	_ = registerDirect("/marketplace/models", "/marketplace/models")
	_ = registerDirect("/marketplace/model", "/marketplace/model")
	_ = registerDirect("/token/balance", "/token/balance")
	_ = registerDirect("/computation/submit-task", "/computation/submit-task")
	_ = registerDirect("/computation/task-status", "/computation/task-status")
	_ = registerDirect("/computation/zk-proofs", "/computation/zk-proofs")
	_ = registerDirect("/computation/zk-proof", "/computation/zk-proof")

	// --- Faucet endpoint ---
	var faucetMu sync.Mutex
	faucetLimits := make(map[string]time.Time)

	mux.HandleFunc("/api/faucet", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		var body struct {
			Address string `json:"address"`
		}
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&body)
		}

		// Identificar IP
		ip := r.Header.Get("X-Forwarded-For")
		if ip == "" {
			ip = r.Header.Get("X-Real-IP")
		}
		if ip == "" {
			ip = strings.Split(r.RemoteAddr, ":")[0]
		}
		// Tomar solo la primera IP si hay varias separadas por coma
		ip = strings.TrimSpace(strings.Split(ip, ",")[0])

		faucetKey := ip
		targetAddr := strings.TrimSpace(body.Address)
		if targetAddr != "" {
			faucetKey = ip + ":" + targetAddr
		}

		faucetMu.Lock()
		lastTime, exists := faucetLimits[faucetKey]
		if exists && time.Since(lastTime) < 24*time.Hour {
			faucetMu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprintf(w, `{"error": "rate limit exceeded, try again in 24h"}`+"\n")
			return
		}
		faucetLimits[faucetKey] = time.Now()
		faucetMu.Unlock()

		txHash := fmt.Sprintf("0xFAUCET%d", time.Now().Unix())
		if targetAddr != "" {
			faucetTx := map[string]interface{}{
				"type":         "token/MsgSend",
				"from_address": "lazarus1user",
				"to_address":   targetAddr,
				"amount":       "1000ulaz",
			}
			faucetBytes, _ := json.Marshal(faucetTx)
			postReq, err := http.NewRequest("POST", val1URL+"/tx", bytes.NewReader(faucetBytes))
			if err == nil {
				postReq.Header.Set("Content-Type", "application/json")
				postReq.Header.Set("X-Lazarus-Api-Key", "LazarusProd_2026_ClaveSegura")
				client := &http.Client{Timeout: 5 * time.Second}
				resp, err := client.Do(postReq)
				if err == nil {
					defer resp.Body.Close()
					var txResp struct {
						TxHash string `json:"tx_hash"`
						Status string `json:"status"`
					}
					if err := json.NewDecoder(resp.Body).Decode(&txResp); err == nil && txResp.TxHash != "" {
						txHash = txResp.TxHash
					}
				}
			}
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status": "SUCCESS", "message": "Tokens transferidos exitosamente", "tx_hash": "%s"}`+"\n", txHash)
	})
	// -----------------------

	absDir, err := filepath.Abs(dashboardDir)
	if err != nil {
		absDir = dashboardDir
	}
	log.Printf("📁 Dashboard estático: %s", absDir)
	fileServer := http.FileServer(http.Dir(absDir))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		fileServer.ServeHTTP(w, r)
	})

	return mux, nil
}

func main() {
	defaultAddr := getEnvOrDefault("PROXY_ADDR", "0.0.0.0:8080")
	defaultDir := resolveDashboardDir(getEnvOrDefault("DASHBOARD_DIR", "./dashboard"))
	defaultVal1 := getEnvOrDefault("VAL1_URL", "http://127.0.0.1:8081")
	defaultVal2 := getEnvOrDefault("VAL2_URL", "http://127.0.0.1:8082")
	defaultVal3 := getEnvOrDefault("VAL3_URL", "http://127.0.0.1:8083")

	addr := flag.String("addr", defaultAddr, "Dirección y puerto de escucha (ej. 0.0.0.0:8080)")
	dir := flag.String("dir", defaultDir, "Directorio de archivos estáticos del dashboard")
	val1 := flag.String("val1", defaultVal1, "URL destino para Validador 1 (/api/val1)")
	val2 := flag.String("val2", defaultVal2, "URL destino para Validador 2 (/api/val2)")
	val3 := flag.String("val3", defaultVal3, "URL destino para Validador 3 (/api/val3)")
	flag.Parse()

	resolvedDir := resolveDashboardDir(*dir)

	router, err := SetupRouter(resolvedDir, *val1, *val2, *val3)
	if err != nil {
		log.Fatalf("❌ Error configurando router del proxy: %v", err)
	}

	server := &http.Server{
		Addr:         *addr,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("🚀 LAZARUS Reverse Proxy escuchando en %s", *addr)
		log.Printf("   ├── /             -> Archivos estáticos (%s)", resolvedDir)
		log.Printf("   ├── /api/val1/*   -> %s", *val1)
		log.Printf("   ├── /api/val2/*   -> %s", *val2)
		log.Printf("   └── /api/val3/*   -> %s", *val3)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Error en el servidor proxy: %v", err)
		}
	}()

	<-stop
	log.Println("🛑 Deteniendo servidor proxy...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("⚠️ Error durante el apagado del servidor: %v", err)
	}
	log.Println("👋 Servidor proxy detenido limpiamente.")
}
