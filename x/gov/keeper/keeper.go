package keeper

import (
	"fmt"
	"sync"
	marketplacekeeper "lazarus/x/marketplace/keeper"
	oraclekeeper "lazarus/x/oracle/keeper"
)

type CanaryUpgrade struct {
	ProposalID     string
	TargetHeight   int64
	OldCreatorPct  int64
	OldValidatorPct int64
	NewCreatorPct  int64
	NewValidatorPct int64
	Status         string // "pending", "active", "rolled_back", "committed"
}

type Keeper struct {
	storeKey string
	marketplaceKeeper marketplacekeeper.Keeper
	oracleKeeper oraclekeeper.Keeper
	activeUpgrades map[string]*CanaryUpgrade
	mu sync.Mutex
}

func NewKeeper(storeKey string, mk marketplacekeeper.Keeper, ok oraclekeeper.Keeper) *Keeper {
	return &Keeper{
		storeKey: storeKey,
		marketplaceKeeper: mk,
		oracleKeeper: ok,
		activeUpgrades: make(map[string]*CanaryUpgrade),
	}
}

// ExecuteProposal encola la actualización canario
func (k *Keeper) ExecuteProposal(proposalID string, newCreatorPct, newValidatorPct, targetHeight int64) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	fmt.Printf("Auto-executing proposal %s (Canary Upgrade scheduled at height %d)\n", proposalID, targetHeight)
	
	oldC, oldV := k.marketplaceKeeper.GetRoyaltyParams()
	
	k.activeUpgrades[proposalID] = &CanaryUpgrade{
		ProposalID: proposalID,
		TargetHeight: targetHeight,
		OldCreatorPct: oldC,
		OldValidatorPct: oldV,
		NewCreatorPct: newCreatorPct,
		NewValidatorPct: newValidatorPct,
		Status: "pending",
	}
	
	return nil
}

// CheckCanaryUpgrades revisa el circuito breaker en cada bloque
func (k *Keeper) CheckCanaryUpgrades(currentHeight int64) {
	k.mu.Lock()
	defer k.mu.Unlock()

	for id, up := range k.activeUpgrades {
		if up.Status == "pending" && currentHeight >= up.TargetHeight {
			up.Status = "active"
			k.marketplaceKeeper.UpdateRoyaltyParams(up.NewCreatorPct, up.NewValidatorPct)
			fmt.Printf("✅ [Canary Upgrade] Propuesta %s activada optimísticamente.\n", id)
		}
		
		if up.Status == "active" {
			// Check Oracle for Q32.32 anomalies
			feed, exists := k.oracleKeeper.GetFeed("ai-model-loss-v1")
			if exists {
				// Umbral de desviación > 0.05 float para rollback automático en Q32.32
				if feed.AggregatedValueFloat > 0.05 {
					fmt.Printf("🚨 [Circuit Breaker] Anomalía detectada en oráculo Q32.32 (>0.05)! Rollback automático de propuesta %s\n", id)
					k.marketplaceKeeper.UpdateRoyaltyParams(up.OldCreatorPct, up.OldValidatorPct)
					up.Status = "rolled_back"
				} else if currentHeight > up.TargetHeight + 10 {
					// Consolidar después de 10 bloques estables
					fmt.Printf("✅ [Canary Upgrade] Propuesta %s consolidada exitosamente tras 10 bloques estables.\n", id)
					up.Status = "committed"
				}
			}
		}
	}
}
