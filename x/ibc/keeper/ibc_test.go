package keeper

import (
	"encoding/json"
	"testing"

	storetypes "cosmossdk.io/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/ibc/types"
	tokenkeeper "lazarus/x/token/keeper"
)

func TestIBC_Federation_Lifecycle(t *testing.T) {
	t.Setenv("LAZARUS_HOME", t.TempDir())

	tokenKey := storetypes.NewKVStoreKey("token")
	tk := tokenkeeper.NewKeeper(nil, tokenKey)
	ibcKeeper := NewKeeper("ibc", tk)
	msgServer := NewMsgServerImpl(ibcKeeper)
	var ctx sdk.Context

	// 1. Verificar canal predeterminado configurado en estado OPEN
	channels := ibcKeeper.GetChannels()
	if len(channels) == 0 {
		t.Fatalf("Esperado al menos un canal IBC preconfigurado")
	}
	ch0 := channels[0]
	if ch0.ChannelID != "channel-0" || ch0.State != "OPEN" {
		t.Fatalf("Canal esperado 'channel-0' en estado OPEN, obtenido: %+v", ch0)
	}

	// 2. Fondear emisor
	senderAddr := "lazarus1sender_e2e"
	receiverAddr := "cosmos1counterparty_receiver"
	escrowAddr := "lazarus1ibc_escrow_channel-0"

	_ = tk.SetBalance(senderAddr, sdk.NewInt64Coin("ulaz", 50000))
	_ = tk.SetBalance(escrowAddr, sdk.NewInt64Coin("ulaz", 0))

	// 3. Iniciar transferencia ICS-20
	transferMsg := types.NewMsgIBCTransfer(senderAddr, receiverAddr, "10000ulaz", "channel-0")
	err := msgServer.IBCTransfer(ctx, transferMsg)
	if err != nil {
		t.Fatalf("Fallo al iniciar transferencia IBC: %v", err)
	}

	// 4. Validar retención de fondos en custodia (Escrow)
	senderBal := tk.GetBalance(senderAddr, "ulaz").Amount.Int64()
	if senderBal != 40000 {
		t.Fatalf("Esperado saldo emisor 40000ulaz tras escrow, obtenido %d", senderBal)
	}
	escrowBal := tk.GetBalance(escrowAddr, "ulaz").Amount.Int64()
	if escrowBal != 10000 {
		t.Fatalf("Esperado saldo escrow 10000ulaz, obtenido %d", escrowBal)
	}

	// 5. Validar registro de paquete y compromiso Merkle / SHA-256
	packets := ibcKeeper.GetPackets()
	if len(packets) != 1 {
		t.Fatalf("Esperado 1 paquete registrado, obtenidos %d", len(packets))
	}
	pkt := packets[0]
	if pkt.Sequence != 1 || pkt.Status != "COMMITTED" {
		t.Fatalf("Paquete esperado Seq #1 en COMMITTED, obtenido %+v", pkt)
	}
	if len(pkt.Commitment) != 64 {
		t.Fatalf("Esperado hash de compromiso Merkle SHA256 (64 hex), obtenido %s", pkt.Commitment)
	}

	// 6. Simular confirmación por Relayer vía MsgAcknowledgePacket
	ackMsg := types.MsgAcknowledgePacket{
		Relayer:         "lazarus1relayer_hub",
		ChannelID:       "channel-0",
		Sequence:        1,
		Acknowledgement: "AQ==",
	}
	err = msgServer.AcknowledgePacket(ctx, &ackMsg)
	if err != nil {
		t.Fatalf("Fallo en MsgAcknowledgePacket: %v", err)
	}

	// 7. Validar estado final del paquete
	pktConfirmed, exists := ibcKeeper.GetPacket("channel-0", 1)
	if !exists {
		t.Fatalf("Paquete confirmado no encontrado")
	}
	if pktConfirmed.Status != "ACKNOWLEDGED" {
		t.Fatalf("Esperado estado ACKNOWLEDGED, obtenido %s", pktConfirmed.Status)
	}
	if pktConfirmed.Acknowledgement != "AQ==" {
		t.Fatalf("Esperado ACK AQ==, obtenido %s", pktConfirmed.Acknowledgement)
	}

	// 8. Simular recepción de paquete contraparte hacia esta cadena
	recvData := `{"denom":"ulaz","amount":"5000","sender":"cosmos1counterparty_sender","receiver":"lazarus1receiver_local"}`
	recvMsg := types.NewMsgRecvPacket("lazarus1relayer_hub", recvData)
	recvMsg.ChannelID = "channel-0"
	recvMsg.Sequence = 2
	err = msgServer.RecvPacket(ctx, recvMsg)
	if err != nil {
		t.Fatalf("Fallo en MsgRecvPacket: %v", err)
	}

	receiverBal := tk.GetBalance("lazarus1receiver_local", "ulaz").Amount.Int64()
	if receiverBal != 5000 {
		t.Fatalf("Esperado saldo receptor local 5000ulaz, obtenido %d", receiverBal)
	}
}

func TestIBC_Inference_Lifecycle(t *testing.T) {
	t.Setenv("LAZARUS_HOME", t.TempDir())

	tokenKey := storetypes.NewKVStoreKey("token")
	tk := tokenkeeper.NewKeeper(nil, tokenKey)
	ibcKeeper := NewKeeper("ibc", tk)
	msgServer := NewMsgServerImpl(ibcKeeper)
	var ctx sdk.Context

	// 1. Send Inference Packet
	sender := "lazarus1sender_e2e"
	channel := "channel-0"
	modelHash := "sha256:abcd1234efgh5678"
	inputs := []int64{100 << 32, 200 << 32, 300 << 32} // Q32.32 dummy data

	sendMsg := types.NewMsgIBCInference(sender, channel, modelHash, inputs)
	err := msgServer.IBCInference(ctx, sendMsg)
	if err != nil {
		t.Fatalf("Fallo al enviar MsgIBCInference: %v", err)
	}

	packets := ibcKeeper.GetPackets()
	if len(packets) != 1 {
		t.Fatalf("Esperado 1 paquete, obtenidos %d", len(packets))
	}
	pkt := packets[0]
	if pkt.Status != "COMMITTED" {
		t.Fatalf("Estado esperado COMMITTED, obtenido %s", pkt.Status)
	}

	// 2. Simular recepción en la misma cadena como si fuera contraparte para ver la ejecución
	recvMsg := types.NewMsgRecvPacket("relayer", pkt.Data)
	recvMsg.ChannelID = channel
	recvMsg.Sequence = pkt.Sequence

	err = msgServer.RecvPacket(ctx, recvMsg)
	if err != nil {
		t.Fatalf("Fallo en MsgRecvPacket para Inferencia: %v", err)
	}

	// 3. Validar que el ACK tenga el zk_proof y status success
	pktConfirmed, _ := ibcKeeper.GetPacket(channel, pkt.Sequence)
	if pktConfirmed.Status != "RECEIVED" {
		t.Fatalf("Esperado estado RECEIVED, obtenido %s", pktConfirmed.Status)
	}

	ack := pktConfirmed.Acknowledgement
	if ack == "AQ==" {
		t.Fatalf("Se esperaba un payload JSON en el ACK, no el default AQ==")
	}

	// Verificar que el ACK sea válido
	var ackData map[string]interface{}
	if err := json.Unmarshal([]byte(ack), &ackData); err != nil {
		t.Fatalf("ACK no es JSON: %v", err)
	}

	if ackData["status"] != "success" {
		t.Fatalf("Esperado status success, obtenido %v", ackData["status"])
	}

	if ackData["zk_proof"] == nil || ackData["zk_proof"] == "" || ackData["zk_proof"] == "error_zk" {
		t.Fatalf("Prueba ZK no fue generada correctamente, valor: %v", ackData["zk_proof"])
	}

	// El relayer mandaría MsgAcknowledgePacket a la origen...
	ackMsg := &types.MsgAcknowledgePacket{
		Relayer: "relayer",
		ChannelID: channel,
		Sequence: pkt.Sequence,
		Acknowledgement: ack,
	}
	err = msgServer.AcknowledgePacket(ctx, ackMsg)
	if err != nil {
		t.Fatalf("Fallo al procesar AcknowledgePacket: %v", err)
	}

	pktAcked, _ := ibcKeeper.GetPacket(channel, pkt.Sequence)
	if pktAcked.Status != "ACKNOWLEDGED" {
		t.Fatalf("Esperado estado ACKNOWLEDGED, obtenido %s", pktAcked.Status)
	}
}

