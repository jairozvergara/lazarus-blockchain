package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/slashing/types"
)

type MsgServer interface {
	ChallengeInference(ctx sdk.Context, msg *types.MsgChallengeInference) (*types.ChallengeResult, error)
}

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(keeper Keeper) MsgServer {
	return &msgServer{Keeper: keeper}
}

func (ms *msgServer) ChallengeInference(ctx sdk.Context, msg *types.MsgChallengeInference) (*types.ChallengeResult, error) {
	return ms.Keeper.ChallengeInference(ctx, msg)
}
