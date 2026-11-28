package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProxyRouter(t *testing.T) {
	// 1. Crear servidores mock para val1, val2 y val3
	val1Server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-Lazarus-Api-Key")
		if r.URL.Path == "/status" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status":"VALIDATOR_ONLINE","val":"val1"}`))
			return
		}
		if r.URL.Path == "/tx" && r.Method == http.MethodPost {
			body, _ := io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"status":"SUCCESS","key":"` + apiKey + `","body":"` + string(body) + `"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer val1Server.Close()

	val2Server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("lazarus_phe_latency_ms{chain=\"lazarus-mainnet-1\"} 14"))
			return
		}
		http.NotFound(w, r)
	}))
	defer val2Server.Close()

	val3Server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/explorer/blocks" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`[{"height":10,"hash":"0xabc"}]`))
			return
		}
		http.NotFound(w, r)
	}))
	defer val3Server.Close()

	// 2. Crear directorio temporal con index.html para dashboard
	tmpDir := t.TempDir()
	indexFile := filepath.Join(tmpDir, "index.html")
	if err := os.WriteFile(indexFile, []byte("<html><body>LAZARUS DASHBOARD TEST</body></html>"), 0644); err != nil {
		t.Fatalf("Error creando index.html de prueba: %v", err)
	}

	// 3. Inicializar router
	router, err := SetupRouter(tmpDir, val1Server.URL, val2Server.URL, val3Server.URL)
	if err != nil {
		t.Fatalf("SetupRouter falló: %v", err)
	}

	proxyServer := httptest.NewServer(router)
	defer proxyServer.Close()

	client := proxyServer.Client()

	// Prueba 1: Servir dashboard estático en la raíz /
	t.Run("Serve Static Dashboard", func(t *testing.T) {
		resp, err := client.Get(proxyServer.URL + "/")
		if err != nil {
			t.Fatalf("GET / falló: %v", err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Esperado 200, obtenido %d", resp.StatusCode)
		}
		if !strings.Contains(string(body), "LAZARUS DASHBOARD TEST") {
			t.Errorf("Contenido inesperado: %s", string(body))
		}
	})

	// Prueba 2: GET /api/val1/status -> debe responder VALIDATOR_ONLINE
	t.Run("Proxy Val1 /status", func(t *testing.T) {
		resp, err := client.Get(proxyServer.URL + "/api/val1/status")
		if err != nil {
			t.Fatalf("GET /api/val1/status falló: %v", err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Esperado 200, obtenido %d", resp.StatusCode)
		}
		if !strings.Contains(string(body), "VALIDATOR_ONLINE") {
			t.Errorf("Respuesta inesperada: %s", string(body))
		}
	})

	// Prueba 3: GET /api/val2/metrics -> debe responder métricas de Val2
	t.Run("Proxy Val2 /metrics", func(t *testing.T) {
		resp, err := client.Get(proxyServer.URL + "/api/val2/metrics")
		if err != nil {
			t.Fatalf("GET /api/val2/metrics falló: %v", err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Esperado 200, obtenido %d", resp.StatusCode)
		}
		if !strings.Contains(string(body), "lazarus_phe_latency_ms") {
			t.Errorf("Respuesta inesperada: %s", string(body))
		}
	})

	// Prueba 4: GET /api/val3/explorer/blocks -> debe responder bloques de Val3
	t.Run("Proxy Val3 /explorer/blocks", func(t *testing.T) {
		resp, err := client.Get(proxyServer.URL + "/api/val3/explorer/blocks")
		if err != nil {
			t.Fatalf("GET /api/val3/explorer/blocks falló: %v", err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Esperado 200, obtenido %d", resp.StatusCode)
		}
		if !strings.Contains(string(body), "0xabc") {
			t.Errorf("Respuesta inesperada: %s", string(body))
		}
	})

	// Prueba 5: POST /api/val1/tx con headers y body
	t.Run("Proxy Val1 POST /tx con X-Lazarus-Api-Key", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPost, proxyServer.URL+"/api/val1/tx", bytes.NewBufferString(`{"action":"test"}`))
		req.Header.Set("X-Lazarus-Api-Key", "test-secret-key")
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("POST /api/val1/tx falló: %v", err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Esperado 200, obtenido %d", resp.StatusCode)
		}
		if !strings.Contains(string(body), "test-secret-key") || !strings.Contains(string(body), "test") {
			t.Errorf("Respuesta inesperada: %s", string(body))
		}
	})

	// Prueba 6: OPTIONS preflight request
	t.Run("CORS OPTIONS Preflight", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodOptions, proxyServer.URL+"/api/val1/status", nil)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("OPTIONS falló: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Esperado 200 en OPTIONS preflight, obtenido %d", resp.StatusCode)
		}
		if resp.Header.Get("Access-Control-Allow-Origin") != "*" {
			t.Errorf("Header CORS faltante o incorrecto: %s", resp.Header.Get("Access-Control-Allow-Origin"))
		}
	})

	// Prueba 7: 404 en ruta desconocida de /api/
	t.Run("404 en ruta api no registrada", func(t *testing.T) {
		resp, err := client.Get(proxyServer.URL + "/api/val99/status")
		if err != nil {
			t.Fatalf("GET /api/val99/status falló: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("Esperado 404 para api desconocida, obtenido %d", resp.StatusCode)
		}
	})

	// Prueba 8: Proxy directo /rpc -> status de val1
	t.Run("Proxy Direct /rpc", func(t *testing.T) {
		resp, err := client.Get(proxyServer.URL + "/rpc")
		if err != nil {
			t.Fatalf("GET /rpc falló: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Esperado 200 en /rpc, obtenido %d", resp.StatusCode)
		}
	})

	// Prueba 9: Proxy directo POST /tx -> val1
	t.Run("Proxy Direct POST /tx", func(t *testing.T) {
		payload := `{"type":"marketplace/MsgExecuteInference"}`
		req, _ := http.NewRequest(http.MethodPost, proxyServer.URL+"/tx", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Lazarus-Api-Key", "LazarusProd_2026_ClaveSegura")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("POST /tx falló: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Esperado 200 en POST /tx, obtenido %d", resp.StatusCode)
		}
	})
}
