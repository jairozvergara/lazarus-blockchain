package types

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"time"
)

const Q32Scale = int64(1) << 32

// FloatToQ32 convierte un float64 a representación entera de punto fijo Q32.32
func FloatToQ32(val float64) int64 {
	return int64(val * float64(Q32Scale))
}

// Q32ToFloat convierte un entero Q32.32 a float64 para visualización externa
func Q32ToFloat(val int64) float64 {
	return float64(val) / float64(Q32Scale)
}

// FeedReport contiene el reporte enviado por un validador para un oráculo determinista
type FeedReport struct {
	FeedID    string    `json:"feed_id"`
	Validator string    `json:"validator"`
	RawValue  int64     `json:"raw_value"` // Formato Q32.32
	Source    string    `json:"source"`
	Timestamp time.Time `json:"timestamp"`
	Signature string    `json:"signature,omitempty"`
}

// AIOracleFeed representa un feed de datos deterministas para IA on-chain
type AIOracleFeed struct {
	FeedID               string        `json:"feed_id"`
	Name                 string        `json:"name"`
	Description          string        `json:"description"`
	DataType             string        `json:"data_type"` // "loss", "accuracy", "price", "metric"
	AggregatedValue      int64         `json:"aggregated_value"` // Mediana determinista Q32.32
	AggregatedValueFloat float64       `json:"aggregated_value_float"`
	LastUpdated          time.Time     `json:"last_updated"`
	Round                uint64        `json:"round"`
	Reports              []*FeedReport `json:"reports"`
	DeterministicHash    string        `json:"deterministic_hash"`
}

// ComputeDeterministicHash calcula el hash criptográfico inmutable de un reporte o agregación
func ComputeDeterministicHash(feedID string, round uint64, val int64) string {
	payload := fmt.Sprintf("%s:%d:%d", feedID, round, val)
	hash := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(hash[:])
}

// DeterministicMedian calcula la mediana de una colección de enteros sin flotantes
func DeterministicMedian(values []int64) int64 {
	if len(values) == 0 {
		return 0
	}
	sorted := make([]int64, len(values))
	copy(sorted, values)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}
	// Promedio entero determinista para evitar no determinismo de flotantes
	return (sorted[n/2-1] + sorted[n/2]) / 2
}
