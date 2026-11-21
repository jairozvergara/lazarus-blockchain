package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/oracle/types"
)

// MsgServer define las transacciones expuestas por el módulo x/oracle
type MsgServer interface {
	RegisterFeed(ctx sdk.Context, msg *types.MsgRegisterFeed) error
	SubmitFeedData(ctx sdk.Context, msg *types.MsgSubmitFeedData) (*types.AIOracleFeed, error)
}

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(keeper Keeper) MsgServer {
	return &msgServer{Keeper: keeper}
}

func (ms *msgServer) RegisterFeed(ctx sdk.Context, msg *types.MsgRegisterFeed) error {
	return ms.Keeper.RegisterFeed(ctx, msg)
}

func (ms *msgServer) SubmitFeedData(ctx sdk.Context, msg *types.MsgSubmitFeedData) (*types.AIOracleFeed, error) {
	return ms.Keeper.SubmitFeedData(ctx, msg)
}
