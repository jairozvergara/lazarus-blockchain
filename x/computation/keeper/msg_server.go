package keeper

import (
	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/computation/types"
)

type MsgServer interface {
	SubmitTask(ctx sdk.Context, msg *types.MsgSubmitTask) error
	SubmitProof(ctx sdk.Context, msg *types.MsgSubmitProof) error
	SubmitZKShardProof(ctx sdk.Context, msg *types.MsgSubmitZKShardProof) (*types.ShardProofRecord, error)
}

type msgServer struct {
	Keeper
}

func NewMsgServerImpl(keeper Keeper) MsgServer {
	return &msgServer{Keeper: keeper}
}

func (ms *msgServer) SubmitTask(ctx sdk.Context, msg *types.MsgSubmitTask) error {
	if err := msg.ValidateBasic(); err != nil {
		return err
	}
	ms.Keeper.SaveTask(ctx, msg)
	return nil
}

func (ms *msgServer) SubmitProof(ctx sdk.Context, msg *types.MsgSubmitProof) error {
	if err := msg.ValidateBasic(); err != nil {
		return err
	}
	return ms.Keeper.ProcessProof(ctx, msg)
}

func (ms *msgServer) SubmitZKShardProof(ctx sdk.Context, msg *types.MsgSubmitZKShardProof) (*types.ShardProofRecord, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}
	return ms.Keeper.ProcessZKShardProof(ctx, msg)
}
