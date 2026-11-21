package types

type MsgSendPacket struct {
	Sender  string `json:"sender"`
	Channel string `json:"channel"`
	Payload string `json:"payload"`
	ZkProof string `json:"zk_proof"` // Proof to relay to external networks
}

type MsgRecvPacket struct {
	Relayer string `json:"relayer"`
	Packet  string `json:"packet"`
}
