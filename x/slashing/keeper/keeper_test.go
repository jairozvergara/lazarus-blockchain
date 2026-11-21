package keeper

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	computationkeeper "lazarus/x/computation/keeper"
	"lazarus/x/slashing/types"
	tokenkeeper "lazarus/x/token/keeper"
)

func TestSlashingKeeper_ChallengeFlow(t *testing.T) {
	tk := tokenkeeper.NewKeeper(nil, nil)
	mb := computationkeeper.NewMathBridge()
	sk := NewKeeper(nil, nil, tk, mb)

	ctx := sdk.Context{}.WithBlockHeight(1)

	validatorAddr := "lazarus1malicious_val"
	challengerAddr := "lazarus1bounty_hunter"
	modelHash := "QmModelPHE01"
	canonicalInput := "input_dataset_01"

	// Setup balances
	_ = tk.SetBalance(validatorAddr, sdk.NewInt64Coin("ulaz", 100000))
	_ = tk.SetBalance(challengerAddr, sdk.NewInt64Coin("ulaz", 0))

	// Compute canonical honest output
	canonicalOutput := sk.ComputeDeterministicExpectedOutput(modelHash, canonicalInput)

	// 1. Test challenging an honest output -> Must be rejected, no slashing
	honestChallenge := types.NewMsgChallengeInference(
		challengerAddr, validatorAddr, modelHash,
		canonicalOutput, canonicalInput,
		sdk.NewCoins(sdk.NewInt64Coin("ulaz", 40000)),
	)
	resHonest, err := sk.ChallengeInference(ctx, honestChallenge)
	if err != nil {
		t.Fatalf("ChallengeInference error: %v", err)
	}
	if resHonest.FraudProven {
		t.Fatalf("expected FraudProven=false for honest output, got true")
	}
	if resHonest.Status != "CHALLENGE_REJECTED" {
		t.Fatalf("expected CHALLENGE_REJECTED, got %s", resHonest.Status)
	}

	// Balances must remain unchanged
	if tk.GetBalance(validatorAddr, "ulaz").Amount.Int64() != 100000 {
		t.Fatalf("validator balance should remain 100000")
	}
	if tk.GetBalance(challengerAddr, "ulaz").Amount.Int64() != 0 {
		t.Fatalf("challenger balance should remain 0")
	}

	// 2. Test challenging a fraudulent output -> Must be SLASHED!
	fraudulentOutput := "0xfake_tampered_inference_result"
	fraudChallenge := types.NewMsgChallengeInference(
		challengerAddr, validatorAddr, modelHash,
		fraudulentOutput, canonicalInput,
		sdk.NewCoins(sdk.NewInt64Coin("ulaz", 40000)),
	)
	resFraud, err := sk.ChallengeInference(ctx, fraudChallenge)
	if err != nil {
		t.Fatalf("ChallengeInference failed on fraud: %v", err)
	}
	if !resFraud.FraudProven {
		t.Fatalf("expected FraudProven=true for fraudulent output")
	}
	if resFraud.Status != "VALIDATOR_SLASHED" {
		t.Fatalf("expected VALIDATOR_SLASHED, got %s", resFraud.Status)
	}

	// Verify Slashing Economics:
	// Total slashed: 40,000 ulaz
	// Challenger bounty (50%): 20,000 ulaz
	// Slashed/Burned (50%): 20,000 ulaz
	// Validator remaining: 100,000 - 40,000 = 60,000 ulaz
	challengerBal := tk.GetBalance(challengerAddr, "ulaz")
	if challengerBal.Amount.Int64() != 20000 {
		t.Fatalf("expected challenger bounty 20000ulaz, got %s", challengerBal.String())
	}

	valBal := tk.GetBalance(validatorAddr, "ulaz")
	if valBal.Amount.Int64() != 60000 {
		t.Fatalf("expected validator balance 60000ulaz after slashing, got %s", valBal.String())
	}

	// Verify history record
	records := sk.GetRecords()
	if len(records) == 0 {
		t.Fatalf("expected at least one slashing record")
	}
}

func TestSlashingKeeper_RustCGOIntegration(t *testing.T) {
	tk := tokenkeeper.NewKeeper(nil, nil)
	mb := computationkeeper.NewMathBridge()
	sk := NewKeeper(nil, nil, tk, mb)

	// 1. Test tensor fraud proof via Rust FFI
	input := []int64{1 << 32, 2 << 32, 3 << 32}
	expected, err := mb.ComputeDeterministicNormalization(input)
	if err != nil {
		t.Fatalf("ComputeDeterministicNormalization error: %v", err)
	}

	fraudHonest, err := sk.VerifyTensorFraudProof(expected, input)
	if err != nil || fraudHonest {
		t.Fatalf("expected fraud=false for honest tensor, got %v (err: %v)", fraudHonest, err)
	}

	tampered := make([]int64, len(expected))
	copy(tampered, expected)
	tampered[0] += 0x100
	fraudTampered, err := sk.VerifyTensorFraudProof(tampered, input)
	if err != nil || !fraudTampered {
		t.Fatalf("expected fraud=true for tampered tensor, got %v (err: %v)", fraudTampered, err)
	}

	// 2. Test zk-STARK discrepancy via Rust FFI
	a := []int64{1 << 32}
	b := []int64{2 << 32}
	dot, err := mb.ComputeDotProduct(a, b)
	if err != nil {
		t.Fatalf("ComputeDotProduct error: %v", err)
	}

	starkHonest, err := sk.VerifyStarkDiscrepancy(dot, a, b)
	if err != nil || starkHonest {
		t.Fatalf("expected stark fraud=false for honest dot, got %v", starkHonest)
	}

	starkFraud, err := sk.VerifyStarkDiscrepancy(dot+999, a, b)
	if err != nil || !starkFraud {
		t.Fatalf("expected stark fraud=true for tampered dot, got %v", starkFraud)
	}
}
