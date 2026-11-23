package types

import (
	"errors"
)

type MsgSendPacket struct {
	Sender  string `json:"sender"`
	Channel string `json:"channel"`
	Data    string `json:"data"`
	ZKProof string `json:"zk_proof"`
}

func NewMsgSendPacket(sender, channel, data, zkProof string) *MsgSendPacket {
	return &MsgSendPacket{Sender: sender, Channel: channel, Data: data, ZKProof: zkProof}
}

func (msg *MsgSendPacket) ValidateBasic() error {
	if msg.Sender == "" || msg.Channel == "" || msg.Data == "" {
		return errors.New("invalid request")
	}
	return nil
}

type MsgRecvPacket struct {
	Relayer string `json:"relayer"`
	Data    string `json:"data"`
}

func NewMsgRecvPacket(relayer, data string) *MsgRecvPacket {
	return &MsgRecvPacket{Relayer: relayer, Data: data}
}

func (msg *MsgRecvPacket) ValidateBasic() error {
	if msg.Relayer == "" || msg.Data == "" {
		return errors.New("invalid request")
	}
	return nil
}

type MsgIBCTransfer struct {
	Sender   string `json:"sender"`
	Receiver string `json:"receiver"`
	Amount   string `json:"amount"`
	Channel  string `json:"channel"`
}

func NewMsgIBCTransfer(sender, receiver, amount, channel string) *MsgIBCTransfer {
	return &MsgIBCTransfer{Sender: sender, Receiver: receiver, Amount: amount, Channel: channel}
}

func (msg *MsgIBCTransfer) ValidateBasic() error {
	if msg.Sender == "" || msg.Receiver == "" || msg.Amount == "" {
		return errors.New("invalid request")
	}
	return nil
}

type MsgIBCModelSettlement struct {
	Sender    string `json:"sender"`
	ModelHash string `json:"model_hash"`
	Channel   string `json:"channel"`
}

func NewMsgIBCModelSettlement(sender, modelHash, channel string) *MsgIBCModelSettlement {
	return &MsgIBCModelSettlement{Sender: sender, ModelHash: modelHash, Channel: channel}
}

func (msg *MsgIBCModelSettlement) ValidateBasic() error {
	if msg.Sender == "" || msg.ModelHash == "" {
		return errors.New("invalid request")
	}
	return nil
}

type MsgIBCFraudChallenge struct {
	Challenger  string `json:"challenger"`
	TargetNode  string `json:"target_node"`
	ZKProof     string `json:"zk_proof"`
	Channel     string `json:"channel"`
	SlashAmount string `json:"slash_amount"`
}

func NewMsgIBCFraudChallenge(challenger, targetNode, zkProof, channel, slashAmount string) *MsgIBCFraudChallenge {
	return &MsgIBCFraudChallenge{
		Challenger:  challenger,
		TargetNode:  targetNode,
		ZKProof:     zkProof,
		Channel:     channel,
		SlashAmount: slashAmount,
	}
}

func (msg *MsgIBCFraudChallenge) ValidateBasic() error {
	if msg.Challenger == "" || msg.TargetNode == "" || msg.ZKProof == "" {
		return errors.New("invalid request: missing challenge details")
	}
	return nil
}