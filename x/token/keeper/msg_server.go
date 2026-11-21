package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/token/types"
)

type MsgServer interface {
	Send(ctx sdk.Context, msg *types.MsgSend) error
}

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(keeper Keeper) MsgServer {
	return &msgServer{Keeper: keeper}
}

func (ms *msgServer) Send(ctx sdk.Context, msg *types.MsgSend) error {
	if err := msg.ValidateBasic(); err != nil {
		return err
	}
	return ms.Keeper.ProcessMsgSend(ctx, msg)
}
