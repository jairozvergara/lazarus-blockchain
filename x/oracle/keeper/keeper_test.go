package keeper

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"lazarus/x/oracle/types"
)

func TestOracleKeeper_SubmitAndAggregate(t *testing.T) {
	t.Setenv("LAZARUS_HOME", t.TempDir())
	k := NewKeeper(nil, nil)
	ctx := sdk.Context{}

	feedID := "test-ai-loss"
	regMsg := types.NewMsgRegisterFeed(feedID, "Loss Model", "Test loss feed", "loss", "lazarus1creator")
	if err := k.RegisterFeed(ctx, regMsg); err != nil {
		t.Fatalf("Error al registrar feed: %v", err)
	}

	// 1. Primer reporte: val = 0.50 -> Q32 = FloatToQ32(0.50)
	rep1 := types.NewMsgSubmitFeedData(feedID, "val1", types.FloatToQ32(0.50), "safetensors")
	feed, err := k.SubmitFeedData(ctx, rep1)
	if err != nil {
		t.Fatalf("Error al enviar reporte 1: %v", err)
	}
	if feed.Round != 1 {
		t.Fatalf("Esperada ronda 1, obtenida: %d", feed.Round)
	}

	// 2. Segundo reporte: val = 0.10
	rep2 := types.NewMsgSubmitFeedData(feedID, "val2", types.FloatToQ32(0.10), "safetensors")
	feed, err = k.SubmitFeedData(ctx, rep2)
	if err != nil {
		t.Fatalf("Error al enviar reporte 2: %v", err)
	}

	// 3. Tercer reporte: val = 0.30
	rep3 := types.NewMsgSubmitFeedData(feedID, "val3", types.FloatToQ32(0.30), "safetensors")
	feed, err = k.SubmitFeedData(ctx, rep3)
	if err != nil {
		t.Fatalf("Error al enviar reporte 3: %v", err)
	}

	// Mediana de [0.10, 0.30, 0.50] debe ser 0.30
	if feed.AggregatedValueFloat < 0.29 || feed.AggregatedValueFloat > 0.31 {
		t.Fatalf("Esperada mediana agregada ~0.30, obtenida: %f", feed.AggregatedValueFloat)
	}

	gotFeed, found := k.GetFeed(feedID)
	if !found || gotFeed == nil {
		t.Fatalf("No se encontró el feed registrado")
	}

	feeds := k.ListFeeds()
	if len(feeds) < 4 { // 3 default + 1 custom
		t.Fatalf("Esperados al menos 4 feeds, obtenidos: %d", len(feeds))
	}
}
