package keeper

import (
	"fmt"
	"lazarus/x/ibc/types"
)

type MsgServer struct {
	keeper Keeper
}

func NewMsgServer(k Keeper) MsgServer {
	return MsgServer{keeper: k}
}

func (m MsgServer) SendPacket(msg types.MsgSendPacket) error {
	if m.keeper.VerifyZkProof(msg.ZkProof) {
		fmt.Printf("Sending IBC packet over %s with ZK Proof\n", msg.Channel)
	}
	return nil
}

func (m MsgServer) RecvPacket(msg types.MsgRecvPacket) error {
	fmt.Printf("Received IBC packet from relayer %s\n", msg.Relayer)
	return nil
}
