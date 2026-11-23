package keeper

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/wasm/types"
)

type MsgServer interface {
	StoreCode(ctx sdk.Context, msg *types.MsgStoreCode) (uint64, error)
	InstantiateContract(ctx sdk.Context, msg *types.MsgInstantiateContract) (string, error)
	ExecuteContract(ctx sdk.Context, msg *types.MsgExecuteContract) (string, error)
}

type msgServer struct {
	keeper *Keeper
}

func NewMsgServerImpl(keeper *Keeper) MsgServer {
	return &msgServer{keeper: keeper}
}

func (ms *msgServer) StoreCode(ctx sdk.Context, msg *types.MsgStoreCode) (uint64, error) {
	hasher := sha256.New()
	hasher.Write([]byte(msg.WASMByteCode))
	computedHash := hex.EncodeToString(hasher.Sum(nil))
	if computedHash != msg.ExpectedHash {
		return 0, fmt.Errorf("supply chain guard: hash mismatch. expected %s, got %s", msg.ExpectedHash, computedHash)
	}
	codeID := ms.keeper.StoreCode(ctx, msg.Creator, msg.WASMByteCode)
	return codeID, nil
}

func (ms *msgServer) InstantiateContract(ctx sdk.Context, msg *types.MsgInstantiateContract) (string, error) {
	contractID, err := ms.keeper.InstantiateContract(ctx, msg.Creator, msg.CodeID, msg.InitMsg)
	if err != nil {
		return "", err
	}
	return contractID, nil
}

func (ms *msgServer) ExecuteContract(ctx sdk.Context, msg *types.MsgExecuteContract) (string, error) {
	res, err := ms.keeper.ExecuteContract(ctx, msg.Creator, msg.ContractID, msg.ExecMsg)
	if err != nil {
		return "", err
	}
	return res, nil
}