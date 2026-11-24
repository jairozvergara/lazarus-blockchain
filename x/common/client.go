package common

import (
	"bytes"
	"net/http"
	"os"
	"time"
)

// PostTx envía una transacción mutable al endpoint HTTP especificando las cabeceras requeridas
func PostTx(url string, data []byte, timeout time.Duration) (*http.Response, error) {
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	apiKey := os.Getenv("LAZARUS_API_KEY")
	if apiKey == "" {
		apiKey = "lazarus-dev-key-2026"
	}
	req.Header.Set("X-Lazarus-Api-Key", apiKey)

	client := http.Client{Timeout: timeout}
	return client.Do(req)
}
