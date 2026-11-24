package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAPIServer_IPRateLimiter(t *testing.T) {
	limiter := NewIPRateLimiter(3, 500*time.Millisecond)
	defer limiter.Stop()

	ip := "192.168.1.100"
	otherIP := "192.168.1.200"

	// Las primeras 3 peticiones deben permitirse
	for i := 0; i < 3; i++ {
		if !limiter.Allow(ip) {
			t.Fatalf("petición %d de %s debió ser permitida", i+1, ip)
		}
	}

	// La 4ta petición de la misma IP debe ser rechazada
	if limiter.Allow(ip) {
		t.Fatalf("la 4ta petición de %s debió ser rechazada por rate-limit", ip)
	}

	// Una IP diferente no debe verse afectada
	if !limiter.Allow(otherIP) {
		t.Fatalf("petición de una IP diferente (%s) debió ser permitida", otherIP)
	}

	// Esperar que la ventana expire y verificar que vuelve a permitirse
	time.Sleep(550 * time.Millisecond)
	if !limiter.Allow(ip) {
		t.Fatalf("petición de %s debió ser permitida tras expirar la ventana", ip)
	}
}

func TestAPIServer_SecurityMiddleware_RateLimitingHTTP(t *testing.T) {
	app := NewLazarusApp(nil, nil, nil, true, nil)
	server := NewAPIServer(app)
	// Establecer un límite bajo para la prueba (2 peticiones por segundo)
	limiter := NewIPRateLimiter(2, time.Second)
	defer limiter.Stop()
	server.SetRateLimiter(limiter)

	handler := server.GetHandler()

	// 1ra petición GET /status
	req1 := httptest.NewRequest("GET", "/status", nil)
	req1.RemoteAddr = "10.0.0.1:12345"
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("esperado 200 en req1, obtenido %d", rec1.Code)
	}

	// 2da petición GET /status
	req2 := httptest.NewRequest("GET", "/status", nil)
	req2.RemoteAddr = "10.0.0.1:12345"
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("esperado 200 en req2, obtenido %d", rec2.Code)
	}

	// 3ra petición GET /status (excede el límite de 2)
	req3 := httptest.NewRequest("GET", "/status", nil)
	req3.RemoteAddr = "10.0.0.1:12345"
	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusTooManyRequests {
		t.Fatalf("esperado 429 Too Many Requests en req3, obtenido %d", rec3.Code)
	}
}

func TestAPIServer_SecurityMiddleware_APIKeyProtection(t *testing.T) {
	app := NewLazarusApp(nil, nil, nil, true, nil)
	server := NewAPIServer(app)
	secretKey := "lazarus_secret_production_key_42"
	server.SetAPIKey(secretKey)

	handler := server.GetHandler()

	// 1. Endpoint mutable (POST /tx) SIN cabecera X-Lazarus-Api-Key -> Debe retornar 401
	txPayload := map[string]interface{}{"type": "token/MsgSend"}
	bodyBytes, _ := json.Marshal(txPayload)

	reqNoKey := httptest.NewRequest("POST", "/tx", bytes.NewReader(bodyBytes))
	reqNoKey.Header.Set("Content-Type", "application/json")
	recNoKey := httptest.NewRecorder()
	handler.ServeHTTP(recNoKey, reqNoKey)

	if recNoKey.Code != http.StatusUnauthorized {
		t.Fatalf("esperado 401 Unauthorized sin API key, obtenido %d", recNoKey.Code)
	}

	var errResp map[string]interface{}
	_ = json.Unmarshal(recNoKey.Body.Bytes(), &errResp)
	if errResp["status"] != "ERROR" {
		t.Fatalf("esperado status ERROR en respuesta de 401, obtenido %v", errResp)
	}

	// 2. Endpoint mutable (POST /tx) con cabecera X-Lazarus-Api-Key INCORRECTA -> Debe retornar 401
	reqWrongKey := httptest.NewRequest("POST", "/tx", bytes.NewReader(bodyBytes))
	reqWrongKey.Header.Set("Content-Type", "application/json")
	reqWrongKey.Header.Set("X-Lazarus-Api-Key", "invalid_key_xyz")
	recWrongKey := httptest.NewRecorder()
	handler.ServeHTTP(recWrongKey, reqWrongKey)

	if recWrongKey.Code != http.StatusUnauthorized {
		t.Fatalf("esperado 401 con API key errónea, obtenido %d", recWrongKey.Code)
	}

	// 3. Endpoint mutable (POST /tx) con cabecera X-Lazarus-Api-Key VÁLIDA -> Debe pasar autenticación
	reqValidKey := httptest.NewRequest("POST", "/tx", bytes.NewReader(bodyBytes))
	reqValidKey.Header.Set("Content-Type", "application/json")
	reqValidKey.Header.Set("X-Lazarus-Api-Key", secretKey)
	recValidKey := httptest.NewRecorder()
	handler.ServeHTTP(recValidKey, reqValidKey)

	// La respuesta puede ser 400 por campos faltantes en MsgSend, pero NO 401
	if recValidKey.Code == http.StatusUnauthorized {
		t.Fatalf("no debió retornar 401 con API key válida")
	}

	// 4. Endpoint no mutable (GET /status) SIN cabecera -> Debe responder 200 OK libremente
	reqGet := httptest.NewRequest("GET", "/status", nil)
	recGet := httptest.NewRecorder()
	handler.ServeHTTP(recGet, reqGet)

	if recGet.Code != http.StatusOK {
		t.Fatalf("esperado 200 en GET /status público sin API key, obtenido %d", recGet.Code)
	}
}

func TestAPIServer_SecurityMiddleware_CORS(t *testing.T) {
	app := NewLazarusApp(nil, nil, nil, true, nil)
	server := NewAPIServer(app)
	server.SetAllowedOrigins([]string{"https://lazarus.network", "http://localhost:8080"})

	handler := server.GetHandler()

	// 1. Origen permitido
	reqAllowed := httptest.NewRequest("GET", "/status", nil)
	reqAllowed.Header.Set("Origin", "https://lazarus.network")
	recAllowed := httptest.NewRecorder()
	handler.ServeHTTP(recAllowed, reqAllowed)

	if recAllowed.Header().Get("Access-Control-Allow-Origin") != "https://lazarus.network" {
		t.Fatalf("esperado Access-Control-Allow-Origin https://lazarus.network, obtenido %s",
			recAllowed.Header().Get("Access-Control-Allow-Origin"))
	}
	if recAllowed.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("esperado Access-Control-Allow-Credentials true")
	}

	// 2. Origen no permitido
	reqDenied := httptest.NewRequest("GET", "/status", nil)
	reqDenied.Header.Set("Origin", "https://malicious-site.com")
	recDenied := httptest.NewRecorder()
	handler.ServeHTTP(recDenied, reqDenied)

	if recDenied.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("no debió establecer Access-Control-Allow-Origin para origen no permitido")
	}

	// 3. Pre-flight OPTIONS
	reqOptions := httptest.NewRequest("OPTIONS", "/tx", nil)
	reqOptions.Header.Set("Origin", "https://lazarus.network")
	recOptions := httptest.NewRecorder()
	handler.ServeHTTP(recOptions, reqOptions)

	if recOptions.Code != http.StatusOK {
		t.Fatalf("esperado 200 en pre-flight OPTIONS, obtenido %d", recOptions.Code)
	}
	allowedHeaders := recOptions.Header().Get("Access-Control-Allow-Headers")
	if !bytes.Contains([]byte(allowedHeaders), []byte("X-Lazarus-Api-Key")) {
		t.Fatalf("esperado X-Lazarus-Api-Key en Access-Control-Allow-Headers, obtenido %s", allowedHeaders)
	}

	// 4. Modo por defecto (entorno local sin LAZARUS_ALLOWED_ORIGINS definida): comodín '*'
	serverDefault := NewAPIServer(app)
	handlerDefault := serverDefault.GetHandler()

	reqLocal := httptest.NewRequest("GET", "/status", nil)
	reqLocal.Header.Set("Origin", "http://127.0.0.1:8080")
	recLocal := httptest.NewRecorder()
	handlerDefault.ServeHTTP(recLocal, reqLocal)

	if recLocal.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("esperado Access-Control-Allow-Origin '*' en entorno local por defecto, obtenido %s",
			recLocal.Header().Get("Access-Control-Allow-Origin"))
	}

	// Pre-flight OPTIONS con cabecera X-Lazarus-Api-Key en entorno local
	reqOptionsLocal := httptest.NewRequest("OPTIONS", "/tx", nil)
	reqOptionsLocal.Header.Set("Origin", "http://localhost:8080")
	reqOptionsLocal.Header.Set("Access-Control-Request-Headers", "X-Lazarus-Api-Key, Content-Type")
	recOptionsLocal := httptest.NewRecorder()
	handlerDefault.ServeHTTP(recOptionsLocal, reqOptionsLocal)

	if recOptionsLocal.Code != http.StatusOK {
		t.Fatalf("esperado 200 en pre-flight OPTIONS local, obtenido %d", recOptionsLocal.Code)
	}
	if recOptionsLocal.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("esperado Access-Control-Allow-Origin '*' en pre-flight OPTIONS local, obtenido %s",
			recOptionsLocal.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestAPIServer_DefaultAPIKey(t *testing.T) {
	app := NewLazarusApp(nil, nil, nil, true, nil)
	server := NewAPIServer(app)
	handler := server.GetHandler()

	// Petición mutable con la clave por defecto 'lazarus-dev-key-2026'
	txPayload := map[string]interface{}{"type": "token/MsgSend"}
	bodyBytes, _ := json.Marshal(txPayload)

	reqDefaultKey := httptest.NewRequest("POST", "/tx", bytes.NewReader(bodyBytes))
	reqDefaultKey.Header.Set("Content-Type", "application/json")
	reqDefaultKey.Header.Set("X-Lazarus-Api-Key", "lazarus-dev-key-2026")
	recDefaultKey := httptest.NewRecorder()
	handler.ServeHTTP(recDefaultKey, reqDefaultKey)

	// No debe ser 401
	if recDefaultKey.Code == http.StatusUnauthorized {
		t.Fatalf("la clave por defecto 'lazarus-dev-key-2026' debió ser aceptada")
	}

	// Petición mutable sin clave debe ser rechazada con 401
	reqNoKey := httptest.NewRequest("POST", "/tx", bytes.NewReader(bodyBytes))
	reqNoKey.Header.Set("Content-Type", "application/json")
	recNoKey := httptest.NewRecorder()
	handler.ServeHTTP(recNoKey, reqNoKey)

	if recNoKey.Code != http.StatusUnauthorized {
		t.Fatalf("esperado 401 Unauthorized sin API key, obtenido %d", recNoKey.Code)
	}
}

func TestAPIServer_SecurityMiddleware_PreflightOPTIONS(t *testing.T) {
	app := NewLazarusApp(nil, nil, nil, true, nil)
	server := NewAPIServer(app)
	server.SetAPIKey("super_secret_key_123")
	// Forzar límite 0 en rate limiter para probar que OPTIONS se atiende antes de rate-limiting
	limiter := NewIPRateLimiter(0, time.Minute)
	defer limiter.Stop()
	server.SetRateLimiter(limiter)

	handler := server.GetHandler()

	req := httptest.NewRequest("OPTIONS", "/status", nil)
	req.RemoteAddr = "203.0.113.195:54321"
	req.Header.Set("Origin", "http://127.0.0.1:8080")
	req.Header.Set("Access-Control-Request-Headers", "X-Lazarus-Api-Key")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("esperado HTTP 200 en preflight OPTIONS, obtenido %d", rec.Code)
	}

	if origin := rec.Header().Get("Access-Control-Allow-Origin"); origin != "*" {
		t.Fatalf("esperado Access-Control-Allow-Origin: *, obtenido %s", origin)
	}

	if methods := rec.Header().Get("Access-Control-Allow-Methods"); methods != "GET, POST, OPTIONS" {
		t.Fatalf("esperado Access-Control-Allow-Methods: GET, POST, OPTIONS, obtenido %s", methods)
	}

	if headers := rec.Header().Get("Access-Control-Allow-Headers"); headers != "Content-Type, X-Lazarus-Api-Key" {
		t.Fatalf("esperado Access-Control-Allow-Headers: Content-Type, X-Lazarus-Api-Key, obtenido %s", headers)
	}
}
