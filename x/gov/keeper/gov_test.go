package keeper

import (
	"testing"

	storetypes "cosmossdk.io/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/gov/types"
	marketplacekeeper "lazarus/x/marketplace/keeper"
	marketplacetypes "lazarus/x/marketplace/types"
	oraclekeeper "lazarus/x/oracle/keeper"
	tokenkeeper "lazarus/x/token/keeper"
)

func TestGovernance_ParamProposalEnactment(t *testing.T) {
	t.Setenv("LAZARUS_HOME", t.TempDir())

	// 1. Setup keepers
	tokenKey := storetypes.NewKVStoreKey("token")
	marketKey := storetypes.NewKVStoreKey("marketplace")
	oracleKey := storetypes.NewKVStoreKey("oracle")

	tk := tokenkeeper.NewKeeper(nil, tokenKey)
	mk := marketplacekeeper.NewKeeper(nil, marketKey, tk)
	_ = mk.UpdateParams(marketplacetypes.DefaultMarketplaceParams())
	ok := oraclekeeper.NewKeeper(nil, oracleKey)
	govKeeper := NewKeeper("gov", mk, ok)

	// Estado inicial de parámetros
	initialParams := mk.GetParams()
	if initialParams.CreatorPct != 85 || initialParams.ValidatorPct != 10 || initialParams.TreasuryPct != 5 {
		t.Fatalf("Parámetros iniciales inesperados: %+v", initialParams)
	}

	// 2. Proponer actualización de parámetros:
	// Tarifa mínima: 2000 ulaz
	// Regalías: 80% Creador, 15% Validador, 5% Tesorería
	// TargetHeight = 0 (Enactment en caliente inmediato al aprobar)
	msgProp := types.MsgSubmitParamProposal{
		Proposer:        "lazarus1proposer",
		Title:           "Ajuste Económico Q4 2026",
		Description:     "Aumento de incentivos para validadores al 15% y tarifa mínima 2000ulaz",
		MinInferenceFee: 2000,
		CreatorPct:      80,
		ValidatorPct:    15,
		TreasuryPct:     5,
		TargetHeight:    0,
	}

	prop, err := govKeeper.SubmitParamProposal(msgProp)
	if err != nil {
		t.Fatalf("Error al someter propuesta: %v", err)
	}
	if prop.Status != types.ProposalStatusVotingPeriod {
		t.Fatalf("Esperado estado VOTING_PERIOD, obtenido %s", prop.Status)
	}

	// 3. Validador 1 emite voto YES (1/2 votos necesarios)
	prop, err = govKeeper.Vote(types.MsgVote{
		Voter:      "lazarus1val1",
		ProposalID: prop.ID,
		Option:     "YES",
	})
	if err != nil {
		t.Fatalf("Error en voto 1: %v", err)
	}
	if prop.Status != types.ProposalStatusVotingPeriod {
		t.Fatalf("No debió aprobarse con solo 1 voto")
	}

	// Los parámetros en Marketplace NO deben haber cambiado aún
	currParams := mk.GetParams()
	if currParams.CreatorPct != 85 || currParams.MinInferenceFee != 500 {
		t.Fatalf("Los parámetros cambiaron prematuramente: %+v", currParams)
	}

	// 4. Validador 2 emite voto YES (2/2 votos - BFT supermajority alcanzada)
	prop, err = govKeeper.Vote(types.MsgVote{
		Voter:      "lazarus1val2",
		ProposalID: prop.ID,
		Option:     "YES",
	})
	if err != nil {
		t.Fatalf("Error en voto 2: %v", err)
	}

	// 5. Verificar que la propuesta pasó y se ejecutó en caliente
	if prop.Status != types.ProposalStatusExecuted {
		t.Fatalf("Esperado estado EXECUTED tras 2 votos YES, obtenido %s", prop.Status)
	}

	// 6. Verificar que MarketplaceKeeper ahora tiene los NUEVOS parámetros sin reiniciar
	updatedParams := mk.GetParams()
	if updatedParams.MinInferenceFee != 2000 {
		t.Fatalf("Esperada tarifa mínima 2000, obtenida %d", updatedParams.MinInferenceFee)
	}
	if updatedParams.CreatorPct != 80 || updatedParams.ValidatorPct != 15 || updatedParams.TreasuryPct != 5 {
		t.Fatalf("Esperado 80/15/5, obtenido %d/%d/%d",
			updatedParams.CreatorPct, updatedParams.ValidatorPct, updatedParams.TreasuryPct)
	}

	// 7. Validar que la nueva tarifa mínima sea exigida al registrar un modelo
	var ctx sdk.Context
	tooLowFee := sdk.NewCoins(sdk.NewInt64Coin("ulaz", 1500)) // < 2000ulaz
	msgLow := marketplacetypes.NewMsgRegisterEncryptedModel("creator1", "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "Paillier", tooLowFee)
	err = mk.RegisterModel(ctx, msgLow)
	if err == nil {
		t.Fatalf("Se esperaba rechazo del modelo por tarifa menor a la mínima de gobernanza (1500 < 2000)")
	}

	// Registrar con tarifa válida (>= 2000 ulaz)
	validFee := sdk.NewCoins(sdk.NewInt64Coin("ulaz", 2000))
	msgValid := marketplacetypes.NewMsgRegisterEncryptedModel("creator1", "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "Paillier", validFee)
	err = mk.RegisterModel(ctx, msgValid)
	if err != nil {
		t.Fatalf("Error al registrar modelo con tarifa válida: %v", err)
	}

	// 8. Ejecutar inferencia y validar distribución económica con los nuevos porcentajes (80% / 15% / 5%)
	_ = tk.SetBalance("creator1", sdk.NewInt64Coin("ulaz", 0))
	_ = tk.SetBalance("val1", sdk.NewInt64Coin("ulaz", 0))
	_ = tk.SetBalance("lazarus1treasury", sdk.NewInt64Coin("ulaz", 0))
	_ = tk.SetBalance("user1", sdk.NewInt64Coin("ulaz", 10000))

	infMsg := marketplacetypes.NewMsgExecuteHomomorphicInference("user1", "ca63ff9df33c5916d6a74861214bfd2d71606e5b0afa624ea0008c4faf8263ba", "enc_input", "val1")
	err = mk.ExecuteInference(ctx, infMsg)
	if err != nil {
		t.Fatalf("Error al ejecutar inferencia: %v", err)
	}

	// 2000 ulaz total:
	// Creator (80%): 1600
	// Validator (15%): 300
	// Treasury (5%): 100
	cBal := tk.GetBalance("creator1", "ulaz").Amount.Int64()
	vBal := tk.GetBalance("val1", "ulaz").Amount.Int64()
	tBal := tk.GetBalance("lazarus1treasury", "ulaz").Amount.Int64()

	if cBal != 1600 {
		t.Fatalf("Esperado creador 1600ulaz (80%%), obtenido %d", cBal)
	}
	if vBal != 300 {
		t.Fatalf("Esperado validador 300ulaz (15%%), obtenido %d", vBal)
	}
	if tBal != 100 {
		t.Fatalf("Esperado tesorería 100ulaz (5%%), obtenido %d", tBal)
	}
}
