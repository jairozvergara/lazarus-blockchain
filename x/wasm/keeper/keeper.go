package keeper

import (
	"fmt"
	"sync"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

type Contract struct {
	ID      string `json:"id"`
	CodeID  uint64 `json:"code_id"`
	Creator string `json:"creator"`
	State   string `json:"state"`
}

type Keeper struct {
	codes     map[uint64]string
	contracts map[string]*Contract
	nextCode  uint64
	nextID    uint64
	mu        sync.RWMutex
}

func NewKeeper() *Keeper {
	return &Keeper{
		codes:     make(map[uint64]string),
		contracts: make(map[string]*Contract),
		nextCode:  1,
		nextID:    1,
	}
}

func (k *Keeper) StoreCode(ctx sdk.Context, creator, code string) uint64 {
	k.mu.Lock()
	defer k.mu.Unlock()
	id := k.nextCode
	k.codes[id] = code
	k.nextCode++
	return id
}

func (k *Keeper) InstantiateContract(ctx sdk.Context, creator string, codeID uint64, initMsg string) (string, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if _, ok := k.codes[codeID]; !ok {
		return "", fmt.Errorf("code id not found")
	}
	idStr := fmt.Sprintf("contract_%d", k.nextID)
	k.nextID++
	k.contracts[idStr] = &Contract{
		ID:      idStr,
		CodeID:  codeID,
		Creator: creator,
		State:   initMsg,
	}
	return idStr, nil
}

func (k *Keeper) ExecuteContract(ctx sdk.Context, creator, contractID, execMsg string) (string, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	c, ok := k.contracts[contractID]
	if !ok {
		return "", fmt.Errorf("contract not found")
	}
	// Simulate execution by updating state
	c.State = c.State + "|" + execMsg
	return "wasm_exec_ok", nil
}

func (k *Keeper) ListContracts() []*Contract {
	k.mu.RLock()
	defer k.mu.RUnlock()
	var list []*Contract
	for _, v := range k.contracts {
		list = append(list, v)
	}
	return list
}