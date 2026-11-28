package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	computationtypes "lazarus/x/computation/types"
	marketplacetypes "lazarus/x/marketplace/types"
	slashingtypes "lazarus/x/slashing/types"
	tokentypes "lazarus/x/token/types"
	oracletypes "lazarus/x/oracle/types"
	wasmtypes "lazarus/x/wasm/types"
	ibctypes "lazarus/x/ibc/types"
	govtypes "lazarus/x/gov/types"
)

// TxResult representa el recibo de ejecución de una transacción en el ledger
type TxResult struct {
	TxHash    string      `json:"tx_hash"`
	Height    int64       `json:"height"`
	Type      string      `json:"type"`
	Status    string      `json:"status"`
	Timestamp string      `json:"timestamp"`
	Data      interface{} `json:"data,omitempty"`
}

// TxHandler despacha y procesa transacciones a través de los MsgServers
type TxHandler struct {
	app *LazarusApp
}

func NewTxHandler(app *LazarusApp) *TxHandler {
	return &TxHandler{app: app}
}

// HandleTx procesa cualquier transacción codificada en JSON y la enruta al MsgServer correspondiente
func (th *TxHandler) HandleTx(ctx sdk.Context, rawTx []byte) (*TxResult, error) {
	var genericTx struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(rawTx, &genericTx); err != nil {
		return nil, fmt.Errorf("error al decodificar encabezado de transacción: %v", err)
	}

	hashBytes := sha256.Sum256(rawTx)
	txHash := "0x" + hex.EncodeToString(hashBytes[:])
	result := &TxResult{
		TxHash:    txHash,
		Height:    ctx.BlockHeight(),
		Type:      genericTx.Type,
		Status:    "SUCCESS",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	switch genericTx.Type {
	case "token/MsgSend":
		var msg struct {
			FromAddress string `json:"from_address"`
			ToAddress   string `json:"to_address"`
			Amount      string `json:"amount"`
		}
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgSend: %v", err)
		}
		coins, err := sdk.ParseCoinsNormalized(msg.Amount)
		if err != nil {
			return nil, fmt.Errorf("monto inválido: %v", err)
		}
		sendMsg := tokentypes.NewMsgSend(msg.FromAddress, msg.ToAddress, coins)
		if err := th.app.TokenMsgServer.Send(ctx, sendMsg); err != nil {
			return nil, err
		}
		result.Data = sendMsg

	case "computation/MsgSubmitTask":
		var msg computationtypes.MsgSubmitTask
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgSubmitTask: %v", err)
		}
		if err := th.app.ComputationMsgServer.SubmitTask(ctx, &msg); err != nil {
			return nil, err
		}
		result.Data = msg

	case "computation/MsgSubmitProof":
		var msg computationtypes.MsgSubmitProof
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgSubmitProof: %v", err)
		}
		if err := th.app.ComputationMsgServer.SubmitProof(ctx, &msg); err != nil {
			return nil, err
		}
		result.Data = msg

	case "computation/MsgSubmitZKShardProof":
		var msg computationtypes.MsgSubmitZKShardProof
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgSubmitZKShardProof: %v", err)
		}
		record, err := th.app.ComputationMsgServer.SubmitZKShardProof(ctx, &msg)
		if err != nil {
			return nil, err
		}
		result.Data = record

	case "marketplace/MsgRegisterEncryptedModel":
		var msg struct {
			Creator      string `json:"creator"`
			ModelHash    string `json:"model_hash"`
			CryptoScheme string `json:"crypto_scheme"`
			Fee          string `json:"fee"`
		}
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgRegisterEncryptedModel: %v", err)
		}
		coins, err := sdk.ParseCoinsNormalized(msg.Fee)
		if err != nil {
			return nil, fmt.Errorf("tarifa inválida: %v", err)
		}
		regMsg := marketplacetypes.NewMsgRegisterEncryptedModel(msg.Creator, msg.ModelHash, msg.CryptoScheme, coins)
		if err := th.app.MarketplaceMsgServer.RegisterEncryptedModel(ctx, regMsg); err != nil {
			return nil, err
		}
		result.Data = regMsg

	case "marketplace/MsgExecuteHomomorphicInference", "marketplace/MsgExecuteInference":
		var msg struct {
			Sender            string `json:"sender"`
			User              string `json:"user"`
			ModelHash         string `json:"model_hash"`
			InputData         string `json:"input_data"`
			CiphertextInput   string `json:"ciphertext_input"`
			Validator         string `json:"validator"`
			ValidatorAddress  string `json:"validator_address"`
			Value             struct {
				User             string `json:"user"`
				ModelHash        string `json:"model_hash"`
				CiphertextInput  string `json:"ciphertext_input"`
				ValidatorAddress string `json:"validator_address"`
			} `json:"value"`
		}
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgExecuteHomomorphicInference: %v", err)
		}

		sender := msg.Sender
		if sender == "" {
			sender = msg.User
		}
		if sender == "" {
			sender = msg.Value.User
		}
		if sender == "" {
			sender = "lazarus1user"
		}

		modelHash := msg.ModelHash
		if modelHash == "" {
			modelHash = msg.Value.ModelHash
		}

		inputData := msg.InputData
		if inputData == "" {
			inputData = msg.CiphertextInput
		}
		if inputData == "" {
			inputData = msg.Value.CiphertextInput
		}

		validator := msg.Validator
		if validator == "" {
			validator = msg.ValidatorAddress
		}
		if validator == "" {
			validator = msg.Value.ValidatorAddress
		}
		if validator == "" {
			validator = "lazarus1validator"
		}

		infMsg := marketplacetypes.NewMsgExecuteHomomorphicInference(sender, modelHash, inputData, validator)
		if err := th.app.MarketplaceMsgServer.ExecuteHomomorphicInference(ctx, infMsg); err != nil {
			return nil, err
		}
		result.Data = infMsg

	case "oracle/MsgSubmitFeedData":
		var msg struct {
			FeedID    string `json:"feed_id"`
			Validator string `json:"validator"`
			Value     int64  `json:"value"`
			Source    string `json:"source"`
		}
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgSubmitFeedData: %v", err)
		}
		subMsg := oracletypes.NewMsgSubmitFeedData(msg.FeedID, msg.Validator, msg.Value, msg.Source)
		if err := subMsg.ValidateBasic(); err != nil {
			return nil, err
		}
		feed, err := th.app.OracleMsgServer.SubmitFeedData(ctx, subMsg)
		if err != nil {
			return nil, err
		}
		result.Data = feed

	case "oracle/MsgRegisterFeed":
		var msg struct {
			FeedID      string `json:"feed_id"`
			Name        string `json:"name"`
			Description string `json:"description"`
			DataType    string `json:"data_type"`
			Creator     string `json:"creator"`
		}
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgRegisterFeed: %v", err)
		}
		regMsg := oracletypes.NewMsgRegisterFeed(msg.FeedID, msg.Name, msg.Description, msg.DataType, msg.Creator)
		if err := regMsg.ValidateBasic(); err != nil {
			return nil, err
		}
		if err := th.app.OracleMsgServer.RegisterFeed(ctx, regMsg); err != nil {
			return nil, err
		}
		result.Data = regMsg

	case "slashing/MsgChallengeInference":
		var msg struct {
			Challenger     string `json:"challenger"`
			Validator      string `json:"validator"`
			ModelHash      string `json:"model_hash"`
			ReportedOutput string `json:"reported_output"`
			ActualInput    string `json:"actual_input"`
			SlashAmount    string `json:"slash_amount"`
		}
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgChallengeInference: %v", err)
		}
		slashCoins, err := sdk.ParseCoinsNormalized(msg.SlashAmount)
		if err != nil {
			return nil, fmt.Errorf("monto de slashing inválido: %v", err)
		}
		chMsg := slashingtypes.NewMsgChallengeInference(
			msg.Challenger, msg.Validator, msg.ModelHash,
			msg.ReportedOutput, msg.ActualInput, slashCoins,
		)
		chRes, err := th.app.SlashingMsgServer.ChallengeInference(ctx, chMsg)
		if err != nil {
			return nil, err
		}
		result.Data = chRes

	case "wasm/MsgStoreCode":
		var msg struct {
			Creator      string `json:"creator"`
			WASMByteCode string `json:"wasm_byte_code"`
			ExpectedHash string `json:"expected_hash"`
		}
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgStoreCode: %v", err)
		}
		storeMsg := wasmtypes.NewMsgStoreCode(msg.Creator, msg.WASMByteCode, msg.ExpectedHash)
		if err := storeMsg.ValidateBasic(); err != nil {
			return nil, err
		}
		codeID, err := th.app.WasmMsgServer.StoreCode(ctx, storeMsg)
		if err != nil {
			return nil, err
		}
		result.Data = map[string]interface{}{"code_id": codeID}

	case "wasm/MsgInstantiateContract":
		var msg struct {
			Creator string `json:"creator"`
			CodeID  uint64 `json:"code_id"`
			InitMsg string `json:"init_msg"`
		}
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgInstantiateContract: %v", err)
		}
		instMsg := wasmtypes.NewMsgInstantiateContract(msg.Creator, msg.CodeID, msg.InitMsg)
		if err := instMsg.ValidateBasic(); err != nil {
			return nil, err
		}
		res, err := th.app.WasmMsgServer.InstantiateContract(ctx, instMsg)
		if err != nil {
			return nil, err
		}
		result.Data = map[string]string{"contract_id": res}

	case "wasm/MsgExecuteContract":
		var msg struct {
			Creator    string `json:"creator"`
			ContractID string `json:"contract_id"`
			ExecMsg    string `json:"exec_msg"`
		}
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgExecuteContract: %v", err)
		}
		execMsg := wasmtypes.NewMsgExecuteContract(msg.Creator, msg.ContractID, msg.ExecMsg)
		if err := execMsg.ValidateBasic(); err != nil {
			return nil, err
		}
		res, err := th.app.WasmMsgServer.ExecuteContract(ctx, execMsg)
		if err != nil {
			return nil, err
		}
		result.Data = map[string]string{"response": res}

	case "ibc/MsgIBCTransfer":
		var msg struct {
			Sender   string `json:"sender"`
			Receiver string `json:"receiver"`
			Amount   string `json:"amount"`
			Channel  string `json:"channel"`
		}
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgIBCTransfer: %v", err)
		}
		transferMsg := ibctypes.NewMsgIBCTransfer(msg.Sender, msg.Receiver, msg.Amount, msg.Channel)
		if err := transferMsg.ValidateBasic(); err != nil {
			return nil, err
		}
		if err := th.app.IbcMsgServer.IBCTransfer(ctx, transferMsg); err != nil {
			return nil, err
		}
		packets := th.app.IbcKeeper.GetPackets()
		var lastPkt *ibctypes.IBCPacket
		if len(packets) > 0 {
			lastPkt = packets[len(packets)-1]
		}
		result.Data = map[string]interface{}{
			"status":   "transfer_initiated",
			"sender":   msg.Sender,
			"receiver": msg.Receiver,
			"amount":   msg.Amount,
			"channel":  msg.Channel,
			"packet":   lastPkt,
		}

	case "ibc/MsgIBCFraudChallenge":
		var msg struct {
			Challenger  string `json:"challenger"`
			TargetNode  string `json:"target_node"`
			ZKProof     string `json:"zk_proof"`
			Channel     string `json:"channel"`
			SlashAmount string `json:"slash_amount"`
		}
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgIBCFraudChallenge: %v", err)
		}
		challengeMsg := ibctypes.NewMsgIBCFraudChallenge(msg.Challenger, msg.TargetNode, msg.ZKProof, msg.Channel, msg.SlashAmount)
		if err := challengeMsg.ValidateBasic(); err != nil {
			return nil, err
		}
		
		err := th.app.IbcMsgServer.IBCFraudChallenge(ctx, challengeMsg)
		if err != nil && err.Error() == fmt.Sprintf("fraud detected: invalid zk-STARK proof for target %s", msg.TargetNode) {
			// Trigger automatic slashing
			slashCoins, parseErr := sdk.ParseCoinsNormalized(msg.SlashAmount)
			if parseErr == nil {
				burnAddr := "lazarus1community_pool_burn"
				_ = th.app.TokenKeeper.TransferTokens(ctx, msg.TargetNode, burnAddr, slashCoins)
				fmt.Printf("🔪 [IBC-Slashing] Slashed %s from %s due to remote ZK challenge\n", msg.SlashAmount, msg.TargetNode)
			}
			result.Data = map[string]string{"status": "fraud_detected_and_slashed", "slashed_node": msg.TargetNode, "amount": msg.SlashAmount}
		} else if err != nil {
			return nil, err
		} else {
			result.Data = map[string]string{"status": "challenge_rejected_valid_proof"}
		}

	case "gov/MsgSubmitParamProposal":
		var msg govtypes.MsgSubmitParamProposal
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgSubmitParamProposal: %v", err)
		}
		prop, err := th.app.GovMsgServer.SubmitParamProposal(msg)
		if err != nil {
			return nil, err
		}
		result.Data = prop

	case "gov/MsgSubmitProposal":
		var msg govtypes.MsgSubmitProposal
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgSubmitProposal: %v", err)
		}
		if err := th.app.GovMsgServer.SubmitProposal(msg); err != nil {
			return nil, err
		}
		result.Data = map[string]string{"status": "proposal submitted", "title": msg.Title, "proposer": msg.Proposer}

	case "gov/MsgVote":
		var msg govtypes.MsgVote
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgVote: %v", err)
		}
		prop, err := th.app.GovMsgServer.Vote(msg)
		if err != nil {
			return nil, err
		}
		result.Data = map[string]interface{}{
			"status":      "vote recorded",
			"proposal_id": prop.ID,
			"voter":       msg.Voter,
			"option":      msg.Option,
			"prop_status": string(prop.Status),
			"yes_votes":   prop.YesVotes,
			"no_votes":    prop.NoVotes,
		}

	case "ibc/MsgSendPacket":
		var msg struct {
			Sender  string `json:"sender"`
			Channel string `json:"channel"`
			Data    string `json:"data"`
			ZKProof string `json:"zk_proof"`
		}
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgSendPacket: %v", err)
		}
		sendMsg := ibctypes.NewMsgSendPacket(msg.Sender, msg.Channel, msg.Data, msg.ZKProof)
		if err := sendMsg.ValidateBasic(); err != nil {
			return nil, err
		}
		if err := th.app.IbcMsgServer.SendPacket(ctx, sendMsg); err != nil {
			return nil, err
		}
		result.Data = map[string]string{"status": "packet sent", "channel": msg.Channel, "sender": msg.Sender}

	case "ibc/MsgRecvPacket":
		var msg ibctypes.MsgRecvPacket
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgRecvPacket: %v", err)
		}
		if err := msg.ValidateBasic(); err != nil {
			return nil, err
		}
		if err := th.app.IbcMsgServer.RecvPacket(ctx, &msg); err != nil {
			return nil, err
		}
		result.Data = map[string]string{"status": "packet received", "relayer": msg.Relayer}

	case "ibc/MsgAcknowledgePacket":
		var msg ibctypes.MsgAcknowledgePacket
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgAcknowledgePacket: %v", err)
		}
		if err := msg.ValidateBasic(); err != nil {
			return nil, err
		}
		if err := th.app.IbcMsgServer.AcknowledgePacket(ctx, &msg); err != nil {
			return nil, err
		}
		result.Data = map[string]interface{}{
			"status":          "packet acknowledged",
			"relayer":         msg.Relayer,
			"channel_id":      msg.ChannelID,
			"sequence":        msg.Sequence,
			"acknowledgement": msg.Acknowledgement,
		}

	default:
		return nil, fmt.Errorf("tipo de transacción desconocido: %s", genericTx.Type)
	}

	return result, nil
}
