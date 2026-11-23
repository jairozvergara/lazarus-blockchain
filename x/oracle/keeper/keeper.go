package keeper

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	storetypes "cosmossdk.io/store/types"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/oracle/types"
	compkeeper "lazarus/x/computation/keeper"
	comptypes "lazarus/x/computation/types"
)

var oracleLock sync.RWMutex

// Keeper gestiona los feeds de datos deterministas para IA on-chain
type Keeper struct {
	storeKey   storetypes.StoreKey
	cdc        codec.BinaryCodec
	feeds      map[string]*types.AIOracleFeed
	mathBridge *compkeeper.MathBridge
}

// NewKeeper crea una nueva instancia del guardián del oráculo
func NewKeeper(cdc codec.BinaryCodec, storeKey storetypes.StoreKey) Keeper {
	k := Keeper{
		storeKey:   storeKey,
		cdc:        cdc,
		feeds:      make(map[string]*types.AIOracleFeed),
		mathBridge: compkeeper.NewMathBridge(),
	}
	k.initDefaultFeeds()
	k.loadFeedsFromDisk()
	return k
}

func getOracleDataDir() string {
	homeDir := os.Getenv("LAZARUS_HOME")
	if homeDir == "" {
		homeDir = os.ExpandEnv("$HOME/.lazarus_node")
	}
	dataDir := filepath.Join(homeDir, "data")
	_ = os.MkdirAll(dataDir, 0755)
	return dataDir
}

func getOracleFilePath() string {
	return filepath.Join(getOracleDataDir(), "oracle_feeds.json")
}

func (k *Keeper) initDefaultFeeds() {
	// Feeds canónicos de IA por defecto
	defaultFeeds := []*types.AIOracleFeed{
		{
			FeedID:               "ai-model-loss-v1",
			Name:                 "PHE Model Validation Loss",
			Description:          "Reporte de función de pérdida determinista para inferencia heterogénea",
			DataType:             "loss",
			AggregatedValue:      types.FloatToQ32(0.0412),
			AggregatedValueFloat: 0.0412,
			LastUpdated:          time.Now().UTC(),
			Round:                1,
			Reports:              make([]*types.FeedReport, 0),
			DeterministicHash:    types.ComputeDeterministicHash("ai-model-loss-v1", 1, types.FloatToQ32(0.0412)),
		},
		{
			FeedID:               "ai-accuracy-shard42",
			Name:                 "Shard 42 zk-STARK Accuracy Benchmark",
			Description:          "Puntaje de precisión matemática de matrices Q32.32 en el clúster de sharding",
			DataType:             "accuracy",
			AggregatedValue:      types.FloatToQ32(0.9984),
			AggregatedValueFloat: 0.9984,
			LastUpdated:          time.Now().UTC(),
			Round:                1,
			Reports:              make([]*types.FeedReport, 0),
			DeterministicHash:    types.ComputeDeterministicHash("ai-accuracy-shard42", 1, types.FloatToQ32(0.9984)),
		},
		{
			FeedID:               "lazarusd-usd-rate",
			Name:                 "$LAZARUSD Oracle Price Rate",
			Description:          "Tasa de referencia para cotización de inferencia B2B y cálculo de gas",
			DataType:             "price",
			AggregatedValue:      types.FloatToQ32(1.50),
			AggregatedValueFloat: 1.50,
			LastUpdated:          time.Now().UTC(),
			Round:                1,
			Reports:              make([]*types.FeedReport, 0),
			DeterministicHash:    types.ComputeDeterministicHash("lazarusd-usd-rate", 1, types.FloatToQ32(1.50)),
		},
	}

	for _, f := range defaultFeeds {
		k.feeds[f.FeedID] = f
	}
}

func (k *Keeper) loadFeedsFromDisk() {
	oracleLock.Lock()
	defer oracleLock.Unlock()

	filePath := getOracleFilePath()
	data, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	var diskFeeds map[string]*types.AIOracleFeed
	if err := json.Unmarshal(data, &diskFeeds); err == nil {
		for id, feed := range diskFeeds {
			k.feeds[id] = feed
		}
	}
}

func (k Keeper) saveFeedsToDiskUnsafe() error {
	filePath := getOracleFilePath()
	bytes, err := json.MarshalIndent(k.feeds, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, bytes, 0644)
}

// RegisterFeed registra una nueva especificación de oráculo
func (k Keeper) RegisterFeed(ctx sdk.Context, msg *types.MsgRegisterFeed) error {
	oracleLock.Lock()
	defer oracleLock.Unlock()

	if _, exists := k.feeds[msg.FeedID]; exists {
		return fmt.Errorf("el feed %s ya se encuentra registrado", msg.FeedID)
	}

	feed := &types.AIOracleFeed{
		FeedID:               msg.FeedID,
		Name:                 msg.Name,
		Description:          msg.Description,
		DataType:             msg.DataType,
		AggregatedValue:      0,
		AggregatedValueFloat: 0,
		LastUpdated:          time.Now().UTC(),
		Round:                0,
		Reports:              make([]*types.FeedReport, 0),
		DeterministicHash:    types.ComputeDeterministicHash(msg.FeedID, 0, 0),
	}

	k.feeds[msg.FeedID] = feed
	_ = k.saveFeedsToDiskUnsafe()
	return nil
}

// SubmitFeedData registra un reporte de dato determinista y recalcula la agregación
func (k Keeper) SubmitFeedData(ctx sdk.Context, msg *types.MsgSubmitFeedData) (*types.AIOracleFeed, error) {
	oracleLock.Lock()
	defer oracleLock.Unlock()

	feed, exists := k.feeds[msg.FeedID]
	if !exists {
		// Auto-registro para feeds dinámicos de IA
		feed = &types.AIOracleFeed{
			FeedID:      msg.FeedID,
			Name:        fmt.Sprintf("AI Feed %s", msg.FeedID),
			Description: fmt.Sprintf("Métrica automática desde %s", msg.Source),
			DataType:    "metric",
			Round:       0,
			Reports:     make([]*types.FeedReport, 0),
		}
		k.feeds[msg.FeedID] = feed
	}

	report := &types.FeedReport{
		FeedID:    msg.FeedID,
		Validator: msg.Validator,
		RawValue:  msg.Value,
		Source:    msg.Source,
		Timestamp: time.Now().UTC(),
	}

	feed.Reports = append(feed.Reports, report)
	feed.Round++
	feed.LastUpdated = time.Now().UTC()

	// Recalcular agregación determinista basada en mediana de enteros Q32.32
	values := make([]int64, len(feed.Reports))
	for i, r := range feed.Reports {
		values[i] = r.RawValue
	}
	feed.AggregatedValue = types.DeterministicMedian(values)
	feed.AggregatedValueFloat = types.Q32ToFloat(feed.AggregatedValue)
	feed.DeterministicHash = types.ComputeDeterministicHash(feed.FeedID, feed.Round, feed.AggregatedValue)

	_ = k.saveFeedsToDiskUnsafe()
	return feed, nil
}

// GetFeed obtiene un feed por su identificador
func (k Keeper) GetFeed(feedID string) (*types.AIOracleFeed, bool) {
	oracleLock.RLock()
	defer oracleLock.RUnlock()

	feed, exists := k.feeds[feedID]
	return feed, exists
}

// ListFeeds devuelve todos los feeds registrados
func (k Keeper) ListFeeds() []*types.AIOracleFeed {
	oracleLock.RLock()
	defer oracleLock.RUnlock()

	list := make([]*types.AIOracleFeed, 0, len(k.feeds))
	for _, feed := range k.feeds {
		list = append(list, feed)
	}
	return list
}

// ConsolidateZKProofs consolida múltiples pruebas zk-STARK en una prueba recursiva
func (k Keeper) ConsolidateZKProofs(ctx sdk.Context, proofs []*comptypes.ZKShardProof) (string, error) {
	if k.mathBridge == nil {
		return "", fmt.Errorf("math bridge no inicializado")
	}
	recProofJSON, err := k.mathBridge.AggregateZKProofs(proofs)
	if err != nil {
		return "", fmt.Errorf("error al consolidar pruebas zk-STARK: %w", err)
	}
	// Aquí se podría actualizar un feed especial con la prueba recursiva
	return recProofJSON, nil
}
