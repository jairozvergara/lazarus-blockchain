package keeper

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	storetypes "cosmossdk.io/store/types"
	"lazarus/x/marketplace/keeper"
	tokenkeeper "lazarus/x/token/keeper"
	oraclekeeper "lazarus/x/oracle/keeper"
	oracletypes "lazarus/x/oracle/types"
)

func TestCanaryUpgrade_CircuitBreaker(t *testing.T) {
	t.Setenv("LAZARUS_HOME", t.TempDir())

	// 1. Configuración de dependencias
	tokenKey := storetypes.NewKVStoreKey("token")
	marketKey := storetypes.NewKVStoreKey("marketplace")
	oracleKey := storetypes.NewKVStoreKey("oracle")

	tk := tokenkeeper.NewKeeper(nil, tokenKey)
	mk := keeper.NewKeeper(nil, marketKey, tk)
	mk.UpdateRoyaltyParams(70, 30)
	ok := oraclekeeper.NewKeeper(nil, oracleKey)
	govKeeper := NewKeeper("gov", mk, ok)

	// 2. Estado Inicial: 70% Creador, 30% Validador
	c, v := mk.GetRoyaltyParams()
	if c != 70 || v != 30 {
		t.Fatalf("Esperado 70/30, obtenido %d/%d", c, v)
	}

	// 3. Ejecutar Propuesta: Cambiar a 80% / 20% en el bloque 5
	err := govKeeper.ExecuteProposal("prop_canary_1", 80, 20, 5)
	if err != nil {
		t.Fatalf("Error al ejecutar propuesta: %v", err)
	}

	// Simulación bloque 4
	govKeeper.CheckCanaryUpgrades(4)
	c, v = mk.GetRoyaltyParams()
	if c != 70 {
		t.Fatalf("El parámetro no debió cambiar en bloque 4")
	}

	// Simulación bloque 5 (Activación Optimista)
	govKeeper.CheckCanaryUpgrades(5)
	c, v = mk.GetRoyaltyParams()
	if c != 80 || v != 20 {
		t.Fatalf("Esperado 80/20 en activación optimista, obtenido %d/%d", c, v)
	}

	// 4. Inyectar Anomalía en el Oráculo (Q32.32)
	ctx := sdk.Context{}.WithBlockHeight(6)
	msgFeed := oracletypes.NewMsgSubmitFeedData("ai-model-loss-v1", "val1", oracletypes.FloatToQ32(0.06), "anomalía")
	ok.SubmitFeedData(ctx, msgFeed)

	// Simulación bloque 6 (Detección y Rollback)
	govKeeper.CheckCanaryUpgrades(6)
	
	// Validar rollback
	c, v = mk.GetRoyaltyParams()
	if c != 70 || v != 30 {
		t.Fatalf("Esperado Rollback a 70/30 tras anomalía, obtenido %d/%d", c, v)
	}

	// Verificar estado de propuesta
	up := govKeeper.activeUpgrades["prop_canary_1"]
	if up.Status != "rolled_back" {
		t.Fatalf("Esperado status 'rolled_back', obtenido %s", up.Status)
	}
}
