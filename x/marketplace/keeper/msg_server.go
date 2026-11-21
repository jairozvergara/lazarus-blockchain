package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/marketplace/types"
)

type MsgServer interface {
	RegisterEncryptedModel(ctx sdk.Context, msg *types.MsgRegisterEncryptedModel) error
	ExecuteHomomorphicInference(ctx sdk.Context, msg *types.MsgExecuteHomomorphicInference) error
}

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(keeper Keeper) MsgServer {
	return &msgServer{Keeper: keeper}
}

func (ms *msgServer) RegisterEncryptedModel(ctx sdk.Context, msg *types.MsgRegisterEncryptedModel) error {
	return ms.Keeper.RegisterModel(ctx, msg)
}

func (ms *msgServer) ExecuteHomomorphicInference(ctx sdk.Context, msg *types.MsgExecuteHomomorphicInference) error {
	return ms.Keeper.ExecuteInference(ctx, msg)
}
