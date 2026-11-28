package types

import (
	"errors"
	"time"
)

// FungibleTokenPacketData define el formato de datos estándar de transferencia ICS-20
type FungibleTokenPacketData struct {
	Denom    string `json:"denom"`
	Amount   string `json:"amount"`
	Sender   string `json:"sender"`
	Receiver string `json:"receiver"`
	Memo     string `json:"memo,omitempty"`
}

// IBCChannel representa el estado de un canal de comunicación IBC
type IBCChannel struct {
	ChannelID             string `json:"channel_id"`
	PortID                string `json:"port_id"`
	CounterpartyChannelID string `json:"counterparty_channel_id"`
	CounterpartyPortID    string `json:"counterparty_port_id"`
	CounterpartyChainID   string `json:"counterparty_chain_id"`
	State                 string `json:"state"` // "OPEN", "INIT", "CLOSED"
	Order                 string `json:"order"` // "UNORDERED", "ORDERED"
	Version               string `json:"version"`
}

// IBCPacket representa un paquete transmitido o recibido vía IBC con prueba de compromiso de estado
type IBCPacket struct {
	Sequence           uint64    `json:"sequence"`
	SourcePort         string    `json:"source_port"`
	SourceChannel      string    `json:"source_channel"`
	DestinationPort    string    `json:"destination_port"`
	DestinationChannel string    `json:"destination_channel"`
	Data               string    `json:"data"`
	TimeoutHeight      int64     `json:"timeout_height"`
	TimeoutTimestamp   int64     `json:"timeout_timestamp"`
	Commitment         string    `json:"commitment"` // SHA-256 Merkle State Commitment
	Status             string    `json:"status"`     // "COMMITTED", "RELAYED", "RECEIVED", "ACKNOWLEDGED"
	Acknowledgement    string    `json:"acknowledgement,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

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
	Relayer    string `json:"relayer"`
	Data       string `json:"data"`
	Proof      string `json:"proof,omitempty"`
	ChannelID  string `json:"channel_id,omitempty"`
	Sequence   uint64 `json:"sequence,omitempty"`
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

type MsgAcknowledgePacket struct {
	Relayer         string `json:"relayer"`
	ChannelID       string `json:"channel_id"`
	Sequence        uint64 `json:"sequence"`
	Acknowledgement string `json:"acknowledgement"`
}

func (msg MsgAcknowledgePacket) ValidateBasic() error {
	if msg.Relayer == "" || msg.ChannelID == "" || msg.Sequence == 0 {
		return errors.New("solicitud de acknowledgement inválida")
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

type InferencePacketData struct {
	ModelHash       string  `json:"model_hash"`
	EncryptedInputs []int64 `json:"encrypted_inputs"`
	Sender          string  `json:"sender"`
}

type MsgIBCInference struct {
	Sender          string  `json:"sender"`
	Channel         string  `json:"channel"`
	ModelHash       string  `json:"model_hash"`
	EncryptedInputs []int64 `json:"encrypted_inputs"`
}

func NewMsgIBCInference(sender, channel, modelHash string, inputs []int64) *MsgIBCInference {
	return &MsgIBCInference{
		Sender:          sender,
		Channel:         channel,
		ModelHash:       modelHash,
		EncryptedInputs: inputs,
	}
}

func (msg *MsgIBCInference) ValidateBasic() error {
	if msg.Sender == "" || msg.Channel == "" || msg.ModelHash == "" || len(msg.EncryptedInputs) == 0 {
		return errors.New("invalid MsgIBCInference")
	}
	return nil
}
