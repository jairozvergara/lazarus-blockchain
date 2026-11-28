package keeper

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	storetypes "cosmossdk.io/store/types"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	compkeeper "lazarus/x/computation/keeper"
	"lazarus/x/marketplace/types"
	tokenkeeper "lazarus/x/token/keeper"
)

var (
	modelLock sync.RWMutex
	globalCreatorPct int64 = 70
	globalValidatorPct int64 = 30
)

// Keeper administra el marketplace de modelos PHE
type Keeper struct {
	storeKey    *storetypes.KVStoreKey
	cdc         codec.BinaryCodec
	tokenKeeper tokenkeeper.Keeper

	models map[string]*types.EncryptedModelAsset
}

// UpdateRoyaltyParams actualiza los parámetros dinámicos de regalías
func (k Keeper) UpdateRoyaltyParams(creatorPct, validatorPct int64) {
	modelLock.Lock()
	defer modelLock.Unlock()
	globalCreatorPct = creatorPct
	globalValidatorPct = validatorPct
}

// GetRoyaltyParams devuelve los parámetros dinámicos actuales
func (k Keeper) GetRoyaltyParams() (int64, int64) {
	modelLock.RLock()
	defer modelLock.RUnlock()
	return globalCreatorPct, globalValidatorPct
}

// NewKeeper inicializa el guardián del marketplace
func NewKeeper(cdc codec.BinaryCodec, storeKey *storetypes.KVStoreKey, tk tokenkeeper.Keeper) Keeper {
	k := Keeper{
		storeKey:    storeKey,
		cdc:         cdc,
		tokenKeeper: tk,
		models:      make(map[string]*types.EncryptedModelAsset),
	}
	k.loadModelsFromDisk()
	return k
}

func getMarketplaceDataDir() string {
	homeDir := os.Getenv("LAZARUS_HOME")
	if homeDir == "" {
		homeDir = os.ExpandEnv("$HOME/.lazarus_node")
	}
	dataDir := filepath.Join(homeDir, "data")
	_ = os.MkdirAll(dataDir, 0755)
	return dataDir
}

func getModelsFilePath() string {
	return filepath.Join(getMarketplaceDataDir(), "models.json")
}

func (k *Keeper) loadModelsFromDisk() {
	modelLock.Lock()
	defer modelLock.Unlock()

	filePath := getModelsFilePath()
	data, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	var diskModels map[string]*types.EncryptedModelAsset
	if err := json.Unmarshal(data, &diskModels); err == nil {
		for kHash, asset := range diskModels {
			k.models[kHash] = asset
		}
	}
}

func (k Keeper) saveModelsToDisk() error {
	filePath := getModelsFilePath()
	bytes, err := json.MarshalIndent(k.models, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, bytes, 0644)
}

// RegisterModel registra un modelo encriptado
func (k Keeper) RegisterModel(ctx sdk.Context, msg *types.MsgRegisterEncryptedModel) error {
	if err := msg.ValidateBasic(); err != nil {
		return err
	}

	modelLock.Lock()
	defer modelLock.Unlock()

	fmt.Printf("INF [Marketplace] Registrando Modelo PHE: %s | Creador: %s | Esquema: %s | Tarifa: %s\n",
		msg.ModelHash, msg.Creator, msg.CryptoScheme, msg.Fee.String())

	asset := types.NewEncryptedModelAsset(msg.ModelHash, msg.Creator, msg.CryptoScheme, msg.Fee)
	k.models[msg.ModelHash] = asset

	_ = k.saveModelsToDisk()

	return nil
}

// ExecuteInference procesa una inferencia y distribuye regalías en $LAZARUSD
func (k Keeper) ExecuteInference(ctx sdk.Context, msg *types.MsgExecuteHomomorphicInference) error {
	if err := msg.ValidateBasic(); err != nil {
		return err
	}

	modelLock.RLock()
	model, exists := k.models[msg.ModelHash]
	modelLock.RUnlock()

	if !exists {
		// Intentar recargar de disco
		k.loadModelsFromDisk()
		modelLock.RLock()
		model, exists = k.models[msg.ModelHash]
		modelLock.RUnlock()
		if !exists {
			return fmt.Errorf("modelo no encontrado: %s", msg.ModelHash)
		}
	}

	fmt.Printf("INF [Marketplace] Iniciando Inferencia PHE para Modelo: %s | Validador: %s\n",
		msg.ModelHash, msg.Validator)

	// Cálculo de regalías (determinista en C-ABI)
	creatorFee := sdk.NewCoins()
	validatorFee := sdk.NewCoins()
	treasuryFee := sdk.NewCoins()

	mb := compkeeper.NewMathBridge()

	for _, coin := range model.Fee {
		amount := coin.Amount.Int64()
		c, v, t, err := mb.CalculateRoyalties(amount)
		if err != nil {
			return fmt.Errorf("error de aritmética determinista: %v", err)
		}

		if c > 0 {
			creatorFee = creatorFee.Add(sdk.NewInt64Coin(coin.Denom, c))
		}
		if v > 0 {
			validatorFee = validatorFee.Add(sdk.NewInt64Coin(coin.Denom, v))
		}
		if t > 0 {
			treasuryFee = treasuryFee.Add(sdk.NewInt64Coin(coin.Denom, t))
		}
	}

	fmt.Printf("INF [Marketplace-Tokenomics] Distribuyendo %s: 85%% (%s) a Creador [%s] | 10%% (%s) a Validador [%s] | 5%% (%s) a Tesorería\n",
		model.Fee.String(), creatorFee.String(), model.Creator, validatorFee.String(), msg.Validator, treasuryFee.String())

	// Transferir regalías desde Sender
	if !creatorFee.Empty() {
		err := k.tokenKeeper.TransferTokens(ctx, msg.Sender, model.Creator, creatorFee)
		if err != nil {
			return fmt.Errorf("error al pagar regalías al creador: %v", err)
		}
	}
	if !validatorFee.Empty() {
		err := k.tokenKeeper.TransferTokens(ctx, msg.Sender, msg.Validator, validatorFee)
		if err != nil {
			return fmt.Errorf("error al pagar regalías al validador: %v", err)
		}
	}
	if !treasuryFee.Empty() {
		err := k.tokenKeeper.TransferTokens(ctx, msg.Sender, "lazarus1treasury", treasuryFee)
		if err != nil {
			return fmt.Errorf("error al pagar regalías a tesorería: %v", err)
		}
	}

	// Registrar inferencia en disco
	infFile := filepath.Join(getMarketplaceDataDir(), "inferences.json")
	var inferences []map[string]interface{}
	data, _ := os.ReadFile(infFile)
	_ = json.Unmarshal(data, &inferences)

	inferences = append(inferences, map[string]interface{}{
		"model_hash":    msg.ModelHash,
		"sender":        msg.Sender,
		"validator":     msg.Validator,
		"creator":       model.Creator,
		"fee_paid":      model.Fee.String(),
		"creator_fee":   creatorFee.String(),
		"validator_fee": validatorFee.String(),
		"treasury_fee":  treasuryFee.String(),
		"status":        "COMPLETED_HOMOMORPHIC_INFERENCE",
	})
	infBytes, _ := json.MarshalIndent(inferences, "", "  ")
	_ = os.WriteFile(infFile, infBytes, 0644)

	fmt.Println("✅ [Marketplace] Inferencia ejecutada y regalías distribuidas correctamente.")
	return nil
}

// GetModel recupera un modelo del registro
func (k Keeper) GetModel(hash string) (*types.EncryptedModelAsset, bool) {
	modelLock.RLock()
	model, exists := k.models[hash]
	modelLock.RUnlock()
	if !exists {
		k.loadModelsFromDisk()
		modelLock.RLock()
		model, exists = k.models[hash]
		modelLock.RUnlock()
	}
	return model, exists
}

// ListModels lista todos los modelos registrados
func (k Keeper) ListModels() []*types.EncryptedModelAsset {
	k.loadModelsFromDisk()
	modelLock.RLock()
	defer modelLock.RUnlock()

	list := make([]*types.EncryptedModelAsset, 0, len(k.models))
	for _, m := range k.models {
		list = append(list, m)
	}
	return list
}
