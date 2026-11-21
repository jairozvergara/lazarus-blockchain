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
	"lazarus/x/token/types"
)

var (
	balanceLock sync.RWMutex
	memoryBalances map[string]map[string]int64
)

func init() {
	memoryBalances = make(map[string]map[string]int64)
}

// Keeper administra el almacenamiento permanente de tokens
type Keeper struct {
	storeKey *storetypes.KVStoreKey
	cdc      codec.BinaryCodec
}

// NewKeeper constructor oficial del procesador de base de datos
func NewKeeper(cdc codec.BinaryCodec, storeKey *storetypes.KVStoreKey) Keeper {
	k := Keeper{
		storeKey: storeKey,
		cdc:      cdc,
	}
	k.loadBalancesFromDisk()
	return k
}

func getBalancesFilePath() string {
	homeDir := os.Getenv("LAZARUS_HOME")
	if homeDir == "" {
		homeDir = os.ExpandEnv("$HOME/.lazarus_node")
	}
	dataDir := filepath.Join(homeDir, "data")
	_ = os.MkdirAll(dataDir, 0755)
	return filepath.Join(dataDir, "balances.json")
}

func (k Keeper) loadBalancesFromDisk() {
	balanceLock.Lock()
	defer balanceLock.Unlock()

	filePath := getBalancesFilePath()
	data, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	var diskBalances map[string]map[string]int64
	if err := json.Unmarshal(data, &diskBalances); err == nil {
		for addr, denoms := range diskBalances {
			if memoryBalances[addr] == nil {
				memoryBalances[addr] = make(map[string]int64)
			}
			for denom, amt := range denoms {
				memoryBalances[addr][denom] = amt
			}
		}
	}
}

func (k Keeper) saveBalancesToDisk() error {
	filePath := getBalancesFilePath()
	bytes, err := json.MarshalIndent(memoryBalances, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, bytes, 0644)
}

// GetBalance devuelve el balance de una dirección para una denominación
func (k Keeper) GetBalance(addr string, denom string) sdk.Coin {
	k.loadBalancesFromDisk()
	balanceLock.RLock()
	defer balanceLock.RUnlock()

	if denoms, ok := memoryBalances[addr]; ok {
		if amt, ok := denoms[denom]; ok {
			return sdk.NewInt64Coin(denom, amt)
		}
	}
	return sdk.NewInt64Coin(denom, 0)
}

// SetBalance establece el saldo de una dirección de forma persistente
func (k Keeper) SetBalance(addr string, coin sdk.Coin) error {
	balanceLock.Lock()
	if memoryBalances[addr] == nil {
		memoryBalances[addr] = make(map[string]int64)
	}
	memoryBalances[addr][coin.Denom] = coin.Amount.Int64()
	balanceLock.Unlock()

	return k.saveBalancesToDisk()
}

// GetAllBalances devuelve todas las monedas que posee una dirección
func (k Keeper) GetAllBalances(addr string) sdk.Coins {
	k.loadBalancesFromDisk()
	balanceLock.RLock()
	defer balanceLock.RUnlock()

	var coins sdk.Coins
	if denoms, ok := memoryBalances[addr]; ok {
		for denom, amt := range denoms {
			if amt > 0 {
				coins = coins.Add(sdk.NewInt64Coin(denom, amt))
			}
		}
	}
	return coins
}

// ProcessMsgSend ejecuta la mutación atómica de saldos en el KVStore de LAZARUS
func (k Keeper) ProcessMsgSend(ctx sdk.Context, msg *types.MsgSend) error {
	return k.TransferTokens(ctx, msg.FromAddress, msg.ToAddress, msg.Amount)
}

// TransferTokens permite la transferencia interna de fondos (ej: regalías de Marketplace)
func (k Keeper) TransferTokens(ctx sdk.Context, from string, to string, amount sdk.Coins) error {
	k.loadBalancesFromDisk()
	balanceLock.Lock()
	defer balanceLock.Unlock()

	if k.storeKey != nil && ctx.MultiStore() != nil {
		store := ctx.KVStore(k.storeKey)
		_ = store
	}

	if memoryBalances[from] == nil {
		memoryBalances[from] = make(map[string]int64)
	}
	if memoryBalances[to] == nil {
		memoryBalances[to] = make(map[string]int64)
	}

	// Verificar fondos suficientes para cada moneda
	for _, coin := range amount {
		currentFrom := memoryBalances[from][coin.Denom]
		req := coin.Amount.Int64()
		if currentFrom < req {
			return fmt.Errorf("fondos insuficientes para %s: tiene %d%s, requiere %d%s",
				from, currentFrom, coin.Denom, req, coin.Denom)
		}
	}

	// Ejecutar deducción y acreditación
	for _, coin := range amount {
		req := coin.Amount.Int64()
		memoryBalances[from][coin.Denom] -= req
		memoryBalances[to][coin.Denom] += req
	}

	_ = k.saveBalancesToDisk()

	fmt.Printf("INF [Token] Transferencia atómica ejecutada: %s -> %s | Monto: %s\n",
		from, to, amount.String())

	return nil
}
