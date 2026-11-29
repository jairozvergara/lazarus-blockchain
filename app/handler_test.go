package app

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	slashingtypes "lazarus/x/slashing/types"
)

func TestTxHandler_FullLifecycle(t *testing.T) {
	t.Setenv("LAZARUS_HOME", t.TempDir())
	app := NewLazarusApp(nil, nil, nil, true, nil)
	ctx := sdk.Context{}.WithBlockHeight(1)

	// Set initial balance for sender
	userAddr := "lazarus1test_user"
	creatorAddr := "lazarus1test_creator"
	valAddr := "lazarus1test_validator"
	_ = app.TokenKeeper.SetBalance(userAddr, sdk.NewInt64Coin("ulaz", 100000))
	_ = app.TokenKeeper.SetBalance(creatorAddr, sdk.NewInt64Coin("ulaz", 0))
	_ = app.TokenKeeper.SetBalance(valAddr, sdk.NewInt64Coin("ulaz", 0))

	// 1. Test MsgRegisterEncryptedModel
	regTx := map[string]interface{}{
		"type":          "marketplace/MsgRegisterEncryptedModel",
		"creator":       creatorAddr,
		"model_hash":    "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba",
		"crypto_scheme": "Paillier",
		"fee":           "10000ulaz",
	}
	regBytes, _ := json.Marshal(regTx)
	res1, err := app.TxHandler.HandleTx(ctx, regBytes)
	if err != nil {
		t.Fatalf("HandleTx failed for MsgRegisterEncryptedModel: %v", err)
	}
	if res1.Status != "SUCCESS" {
		t.Fatalf("expected SUCCESS, got %s", res1.Status)
	}

	// Verify model exists
	model, exists := app.MarketplaceKeeper.GetModel("ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba")
	if !exists {
		t.Fatalf("registered model not found in keeper")
	}
	if model.CryptoScheme != "Paillier" {
		t.Fatalf("expected Paillier, got %s", model.CryptoScheme)
	}

	// 2. Test MsgExecuteHomomorphicInference
	infTx := map[string]interface{}{
		"type":       "marketplace/MsgExecuteHomomorphicInference",
		"sender":     userAddr,
		"model_hash": "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba",
		"input_data": "encrypted_vector_payload",
		"validator":  valAddr,
	}
	infBytes, _ := json.Marshal(infTx)
	res2, err := app.TxHandler.HandleTx(ctx, infBytes)
	if err != nil {
		t.Fatalf("HandleTx failed for MsgExecuteHomomorphicInference: %v", err)
	}
	if res2.Status != "SUCCESS" {
		t.Fatalf("expected SUCCESS, got %s", res2.Status)
	}

	// Verify Royalties: 85% to creator (8500ulaz), 10% to validator (1000ulaz), 5% to treasury (500ulaz)
	creatorBal := app.TokenKeeper.GetBalance(creatorAddr, "ulaz")
	if creatorBal.Amount.Int64() != 8500 {
		t.Fatalf("expected creator balance 8500ulaz, got %s", creatorBal.String())
	}

	valBal := app.TokenKeeper.GetBalance(valAddr, "ulaz")
	if valBal.Amount.Int64() != 1000 {
		t.Fatalf("expected validator balance 1000ulaz, got %s", valBal.String())
	}

	userBal := app.TokenKeeper.GetBalance(userAddr, "ulaz")
	if userBal.Amount.Int64() != 90000 {
		t.Fatalf("expected user balance 90000ulaz, got %s", userBal.String())
	}

	// 3. Test MsgSend
	sendTx := map[string]interface{}{
		"type":         "token/MsgSend",
		"from_address": userAddr,
		"to_address":   valAddr,
		"amount":       "5000ulaz",
	}
	sendBytes, _ := json.Marshal(sendTx)
	res3, err := app.TxHandler.HandleTx(ctx, sendBytes)
	if err != nil {
		t.Fatalf("HandleTx failed for MsgSend: %v", err)
	}
	if res3.Status != "SUCCESS" {
		t.Fatalf("expected SUCCESS, got %s", res3.Status)
	}

	if app.TokenKeeper.GetBalance(valAddr, "ulaz").Amount.Int64() != 6000 {
		t.Fatalf("expected validator balance 6000ulaz after send, got %s", app.TokenKeeper.GetBalance(valAddr, "ulaz").String())
	}

	// 4. Test MsgSubmitTask and MsgSubmitProof
	taskTx := map[string]interface{}{
		"type":       "computation/MsgSubmitTask",
		"creator":    userAddr,
		"task_id":    "task-test-01",
		"model_hash": "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba",
		"input_data": "sample_input",
	}
	taskBytes, _ := json.Marshal(taskTx)
	_, err = app.TxHandler.HandleTx(ctx, taskBytes)
	if err != nil {
		t.Fatalf("HandleTx failed for MsgSubmitTask: %v", err)
	}

	proofTx := map[string]interface{}{
		"type":          "computation/MsgSubmitProof",
		"validator":     valAddr,
		"task_id":       "task-test-01",
		"result_output": "0x1234abcd",
		"hardware_type": "Modern-AVX512",
	}
	proofBytes, _ := json.Marshal(proofTx)
	_, err = app.TxHandler.HandleTx(ctx, proofBytes)
	if err != nil {
		t.Fatalf("HandleTx failed for MsgSubmitProof: %v", err)
	}

	// 5. Test slashing/MsgChallengeInference
	// 5.1 Honest output test -> challenge must be rejected
	canonicalOutput := app.SlashingKeeper.ComputeDeterministicExpectedOutput("ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "canonical_input_01")
	honestTx := map[string]interface{}{
		"type":            "slashing/MsgChallengeInference",
		"challenger":      userAddr,
		"validator":       valAddr,
		"model_hash":      "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba",
		"reported_output": canonicalOutput,
		"actual_input":    "canonical_input_01",
		"slash_amount":    "1000ulaz",
	}
	honestBytes, _ := json.Marshal(honestTx)
	resHonest, err := app.TxHandler.HandleTx(ctx, honestBytes)
	if err != nil {
		t.Fatalf("HandleTx failed for MsgChallengeInference honest: %v", err)
	}
	chHonest, ok := resHonest.Data.(*slashingtypes.ChallengeResult)
	if !ok || chHonest.FraudProven {
		t.Fatalf("expected fraud_proven=false for honest output challenge")
	}

	// 5.2 Fraudulent output test -> validator must be slashed
	fraudTx := map[string]interface{}{
		"type":            "slashing/MsgChallengeInference",
		"challenger":      userAddr,
		"validator":       valAddr,
		"model_hash":      "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba",
		"reported_output": "0xfake_tampered_output",
		"actual_input":    "canonical_input_01",
		"slash_amount":    "2000ulaz",
	}
	fraudBytes, _ := json.Marshal(fraudTx)
	resFraud, err := app.TxHandler.HandleTx(ctx, fraudBytes)
	if err != nil {
		t.Fatalf("HandleTx failed for MsgChallengeInference fraud: %v", err)
	}
	chFraud, ok := resFraud.Data.(*slashingtypes.ChallengeResult)
	if !ok || !chFraud.FraudProven {
		t.Fatalf("expected fraud_proven=true for fraudulent challenge")
	}

	// Economic verification:
	// valAddr was 6000ulaz, slashed 2000ulaz -> 4000ulaz
	// userAddr was 85000ulaz (90000 - 5000 send), earned 1000ulaz bounty -> 86000ulaz
	if app.TokenKeeper.GetBalance(valAddr, "ulaz").Amount.Int64() != 4000 {
		t.Fatalf("expected validator balance 4000ulaz after slashing, got %s", app.TokenKeeper.GetBalance(valAddr, "ulaz").String())
	}
	if app.TokenKeeper.GetBalance(userAddr, "ulaz").Amount.Int64() != 86000 {
		t.Fatalf("expected user balance 86000ulaz after bounty, got %s", app.TokenKeeper.GetBalance(userAddr, "ulaz").String())
	}

	// Verify slashing records in keeper
	records := app.SlashingKeeper.GetRecords()
	if len(records) == 0 {
		t.Fatalf("expected at least one slashing record stored in keeper")
	}

	// 6. Test unknown transaction
	unknownTx := map[string]interface{}{"type": "unknown/MsgFoo"}
	unknownBytes, _ := json.Marshal(unknownTx)
	_, err = app.TxHandler.HandleTx(ctx, unknownBytes)
	if err == nil {
		t.Fatalf("expected error for unknown transaction type, got nil")
	}
}

func TestHandleStatus_JSONRPC(t *testing.T) {
	appInstance := NewLazarusApp(nil, nil, nil, true, nil)
	server := NewAPIServer(appInstance)
	server.SetBlockHeight(100)

	// 1. Test regular GET /status
	getReq := httptest.NewRequest("GET", "/status", nil)
	getRec := httptest.NewRecorder()
	server.HandleStatus(getRec, getReq)
	if getRec.Code != 200 {
		t.Fatalf("expected 200, got %d", getRec.Code)
	}
	var getResp map[string]interface{}
	if err := json.Unmarshal(getRec.Body.Bytes(), &getResp); err != nil {
		t.Fatalf("failed to decode get response: %v", err)
	}
	if getResp["status"] != "VALIDATOR_ONLINE" {
		t.Fatalf("expected VALIDATOR_ONLINE, got %v", getResp["status"])
	}

	// 2. Test CometBFT JSON-RPC status
	rpcBody := strings.NewReader(`{"jsonrpc":"2.0","id":"123","method":"status","params":null}`)
	postReq := httptest.NewRequest("POST", "/status", rpcBody)
	postRec := httptest.NewRecorder()
	server.HandleStatus(postRec, postReq)
	if postRec.Code != 200 {
		t.Fatalf("expected 200, got %d", postRec.Code)
	}
	var postResp struct {
		JSONRPC string                 `json:"jsonrpc"`
		ID      string                 `json:"id"`
		Result  map[string]interface{} `json:"result"`
	}
	if err := json.Unmarshal(postRec.Body.Bytes(), &postResp); err != nil {
		t.Fatalf("failed to decode JSON-RPC response: %v", err)
	}
	if postResp.JSONRPC != "2.0" || postResp.ID != "123" {
		t.Fatalf("unexpected JSON-RPC envelope: %+v", postResp)
	}
	nodeInfo, ok := postResp.Result["node_info"].(map[string]interface{})
	if !ok || nodeInfo["network"] != "lazarus-mainnet-1" {
		t.Fatalf("unexpected node_info: %+v", postResp.Result["node_info"])
	}
}

