package keeper_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/wasm/keeper"
	"lazarus/x/wasm/types"
)

func TestSupplyChainGuard(t *testing.T) {
	k := keeper.NewKeeper()
	msgServer := keeper.NewMsgServerImpl(k)
	ctx := sdk.Context{}

	code := "0x00asm"
	hasher := sha256.New()
	hasher.Write([]byte(code))
	validHash := hex.EncodeToString(hasher.Sum(nil))

	// 1. Valid hash
	msg := types.NewMsgStoreCode("creator", code, validHash)
	codeID, err := msgServer.StoreCode(ctx, msg)
	if err != nil {
		t.Fatalf("expected no error for valid hash, got: %v", err)
	}
	if codeID == 0 {
		t.Fatalf("expected valid codeID, got 0")
	}

	// 2. Invalid hash
	msgInvalid := types.NewMsgStoreCode("creator", code, "invalidhash")
	_, err = msgServer.StoreCode(ctx, msgInvalid)
	if err == nil {
		t.Fatalf("expected error for invalid hash, got nil")
	}
}

func TestSandboxGuard(t *testing.T) {
	k := keeper.NewKeeper()
	msgServer := keeper.NewMsgServerImpl(k)
	ctx := sdk.Context{}

	code := "0x00asm"
	hasher := sha256.New()
	hasher.Write([]byte(code))
	validHash := hex.EncodeToString(hasher.Sum(nil))

	msgStore := types.NewMsgStoreCode("creator", code, validHash)
	codeID, _ := msgServer.StoreCode(ctx, msgStore)

	msgInstantiate := types.NewMsgInstantiateContract("creator", codeID, "{}")
	contractID, _ := msgServer.InstantiateContract(ctx, msgInstantiate)

	// 1. Valid Sandbox Target (x/marketplace)
	msgExecValid := types.NewMsgExecuteContract("creator", contractID, `{"target":"x/marketplace"}`)
	_, err := msgServer.ExecuteContract(ctx, msgExecValid)
	if err != nil {
		t.Fatalf("expected no error for valid sandbox target, got: %v", err)
	}

	// 2. Invalid Sandbox Target
	msgExecInvalidTarget := types.NewMsgExecuteContract("creator", contractID, `{"target":"x/bank"}`)
	_, err = msgServer.ExecuteContract(ctx, msgExecInvalidTarget)
	if err == nil {
		t.Fatalf("expected error for invalid sandbox target, got nil")
	}

	// 3. Syscall Violation
	msgExecSyscall := types.NewMsgExecuteContract("creator", contractID, `{"target":"x/marketplace", "cmd": "syscall"}`)
	_, err = msgServer.ExecuteContract(ctx, msgExecSyscall)
	if err == nil {
		t.Fatalf("expected error for syscall violation, got nil")
	}
}
