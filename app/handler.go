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

	case "marketplace/MsgExecuteHomomorphicInference":
		var msg struct {
			Sender    string `json:"sender"`
			ModelHash string `json:"model_hash"`
			InputData string `json:"input_data"`
			Validator string `json:"validator"`
		}
		if err := json.Unmarshal(rawTx, &msg); err != nil {
			return nil, fmt.Errorf("error al deserializar MsgExecuteHomomorphicInference: %v", err)
		}
		infMsg := marketplacetypes.NewMsgExecuteHomomorphicInference(msg.Sender, msg.ModelHash, msg.InputData, msg.Validator)
		if err := th.app.MarketplaceMsgServer.ExecuteHomomorphicInference(ctx, infMsg); err != nil {
			return nil, err
		}
		result.Data = infMsg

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

	default:
		return nil, fmt.Errorf("tipo de transacción desconocido: %s", genericTx.Type)
	}

	return result, nil
}
