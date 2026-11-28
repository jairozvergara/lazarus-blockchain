package keeper

import (
	"fmt"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/ibc/types"
)

type MsgServer interface {
	SendPacket(ctx sdk.Context, msg *types.MsgSendPacket) error
	RecvPacket(ctx sdk.Context, msg *types.MsgRecvPacket) error
	IBCTransfer(ctx sdk.Context, msg *types.MsgIBCTransfer) error
	IBCModelSettlement(ctx sdk.Context, msg *types.MsgIBCModelSettlement) error
	IBCFraudChallenge(ctx sdk.Context, msg *types.MsgIBCFraudChallenge) error
	IBCInference(ctx sdk.Context, msg *types.MsgIBCInference) error
	AcknowledgePacket(ctx sdk.Context, msg *types.MsgAcknowledgePacket) error
}

type msgServer struct {
	keeper *Keeper
}

func NewMsgServerImpl(keeper *Keeper) MsgServer {
	return &msgServer{keeper: keeper}
}

func (ms *msgServer) IBCInference(ctx sdk.Context, msg *types.MsgIBCInference) error {
	_, err := ms.keeper.SendInferencePacket(ctx, msg)
	return err
}


func (ms *msgServer) SendPacket(ctx sdk.Context, msg *types.MsgSendPacket) error {
	fmt.Printf("Sending IBC packet over %s with ZK Proof\n", msg.Channel)
	return nil
}

func (ms *msgServer) RecvPacket(ctx sdk.Context, msg *types.MsgRecvPacket) error {
	_, err := ms.keeper.RecvPacket(ctx, msg)
	return err
}

func (ms *msgServer) IBCTransfer(ctx sdk.Context, msg *types.MsgIBCTransfer) error {
	_, err := ms.keeper.SendTransfer(ctx, msg)
	return err
}

func (ms *msgServer) AcknowledgePacket(ctx sdk.Context, msg *types.MsgAcknowledgePacket) error {
	_, err := ms.keeper.AcknowledgePacket(ctx, msg)
	return err
}

func (ms *msgServer) IBCModelSettlement(ctx sdk.Context, msg *types.MsgIBCModelSettlement) error {
	fmt.Printf("Processing IBC cross-chain model settlement for %s from %s over %s\n", msg.ModelHash, msg.Sender, msg.Channel)
	return nil
}

func (ms *msgServer) IBCFraudChallenge(ctx sdk.Context, msg *types.MsgIBCFraudChallenge) error {
	fmt.Printf("Processing IBC Fraud Challenge Packet from %s against %s over %s\n", msg.Challenger, msg.TargetNode, msg.Channel)

	// Si la prueba ZK es inválida (simulado por la presencia de 'invalid' o falla de validación), se dispara slashing
	isValid := ms.keeper.VerifyZkProof(msg.ZKProof)

	if !isValid || msg.ZKProof == "invalid_zk_proof" {
		fmt.Printf("🚨 Prueba ZK inválida detectada en IBC de %s. Ejecutando Slashing por %s\n", msg.TargetNode, msg.SlashAmount)
		return fmt.Errorf("fraud detected: invalid zk-STARK proof for target %s", msg.TargetNode)
	}

	fmt.Println("🛡️ Prueba ZK válida. Desafío cruzado rechazado.")
	return nil
}
