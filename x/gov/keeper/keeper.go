package keeper

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"lazarus/x/gov/types"
	marketplacekeeper "lazarus/x/marketplace/keeper"
	marketplacetypes "lazarus/x/marketplace/types"
	oraclekeeper "lazarus/x/oracle/keeper"
)

type CanaryUpgrade struct {
	ProposalID      string
	TargetHeight    int64
	OldCreatorPct   int64
	OldValidatorPct int64
	NewCreatorPct   int64
	NewValidatorPct int64
	Status          string // "pending", "active", "rolled_back", "committed"
}

type Keeper struct {
	storeKey          string
	marketplaceKeeper marketplacekeeper.Keeper
	oracleKeeper      oraclekeeper.Keeper
	activeUpgrades    map[string]*CanaryUpgrade
	proposals         map[string]*types.Proposal
	nextPropID        int
	mu                sync.Mutex
}

func getGovDataDir() string {
	homeDir := os.Getenv("LAZARUS_HOME")
	if homeDir == "" {
		homeDir = os.ExpandEnv("$HOME/.lazarus_node")
	}
	dataDir := filepath.Join(homeDir, "data")
	_ = os.MkdirAll(dataDir, 0755)
	return dataDir
}

func getProposalsFilePath() string {
	return filepath.Join(getGovDataDir(), "gov_proposals.json")
}

func (k *Keeper) loadProposalsFromDisk() {
	filePath := getProposalsFilePath()
	data, err := os.ReadFile(filePath)
	if err != nil {
		return
	}
	var diskProps map[string]*types.Proposal
	if err := json.Unmarshal(data, &diskProps); err == nil {
		for id, p := range diskProps {
			k.proposals[id] = p
			var num int
			if n, _ := fmt.Sscanf(id, "prop-%d", &num); n == 1 && num >= k.nextPropID {
				k.nextPropID = num + 1
			}
		}
	}
}

func (k *Keeper) saveProposalsToDisk() error {
	filePath := getProposalsFilePath()
	bytes, err := json.MarshalIndent(k.proposals, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filePath, bytes, 0644)
}

func NewKeeper(storeKey string, mk marketplacekeeper.Keeper, ok oraclekeeper.Keeper) *Keeper {
	k := &Keeper{
		storeKey:          storeKey,
		marketplaceKeeper: mk,
		oracleKeeper:      ok,
		activeUpgrades:    make(map[string]*CanaryUpgrade),
		proposals:         make(map[string]*types.Proposal),
		nextPropID:        1,
	}
	k.loadProposalsFromDisk()
	return k
}

// SubmitParamProposal registra una propuesta on-chain de actualización de parámetros del marketplace
func (k *Keeper) SubmitParamProposal(msg types.MsgSubmitParamProposal) (*types.Proposal, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	k.mu.Lock()
	defer k.mu.Unlock()

	propID := fmt.Sprintf("prop-%d", k.nextPropID)
	k.nextPropID++

	prop := &types.Proposal{
		ID:              propID,
		Title:           msg.Title,
		Description:     msg.Description,
		Proposer:        msg.Proposer,
		Type:            "marketplace_params",
		MinInferenceFee: msg.MinInferenceFee,
		CreatorPct:      msg.CreatorPct,
		ValidatorPct:    msg.ValidatorPct,
		TreasuryPct:     msg.TreasuryPct,
		TargetHeight:    msg.TargetHeight,
		Status:          types.ProposalStatusVotingPeriod,
		Votes:           make(map[string]string),
		YesVotes:        0,
		NoVotes:         0,
		SubmittedAt:     time.Now().UTC(),
	}

	k.proposals[propID] = prop
	_ = k.saveProposalsToDisk()

	fmt.Printf("🗳️ [Gov] Propuesta de parámetros %s registrada por %s: MinFee=%dulaz | Creador=%d%% | Validador=%d%% | Tesorería=%d%%\n",
		propID, msg.Proposer, msg.MinInferenceFee, msg.CreatorPct, msg.ValidatorPct, msg.TreasuryPct)

	return prop, nil
}

// Vote emite un voto en una propuesta y evalúa la aprobación BFT
func (k *Keeper) Vote(msg types.MsgVote) (*types.Proposal, error) {
	if err := msg.ValidateBasic(); err != nil {
		return nil, err
	}

	k.mu.Lock()
	defer k.mu.Unlock()

	prop, exists := k.proposals[msg.ProposalID]
	if !exists {
		// Intentar buscar por coincidencia parcial si se envió el título
		for _, p := range k.proposals {
			if p.Title == msg.ProposalID || p.ID == msg.ProposalID {
				prop = p
				exists = true
				break
			}
		}
		if !exists {
			return nil, fmt.Errorf("propuesta no encontrada: %s", msg.ProposalID)
		}
	}

	if prop.Status != types.ProposalStatusVotingPeriod {
		return nil, fmt.Errorf("la propuesta %s ya no está en período de votación (estado actual: %s)", prop.ID, prop.Status)
	}

	opt := strings.ToUpper(strings.TrimSpace(msg.Option))
	if opt != "YES" && opt != "NO" && opt != "ABSTAIN" && opt != "VOTE_OPTION_YES" && opt != "VOTE_OPTION_NO" {
		return nil, fmt.Errorf("opción de voto inválida: %s. Use YES, NO o ABSTAIN", msg.Option)
	}

	prop.Votes[msg.Voter] = opt

	// Recuento de votos
	yesCount := 0
	noCount := 0
	for _, v := range prop.Votes {
		if v == "YES" || v == "VOTE_OPTION_YES" {
			yesCount++
		} else if v == "NO" || v == "VOTE_OPTION_NO" {
			noCount++
		}
	}
	prop.YesVotes = yesCount
	prop.NoVotes = noCount

	fmt.Printf("🗳️ [Gov] Voto '%s' recibido de %s para propuesta %s (Totales: YES=%d, NO=%d)\n",
		opt, msg.Voter, prop.ID, yesCount, noCount)

	// Regla de consenso: Quorum de 2 o más validadores aprobando (supermayoría BFT)
	if yesCount >= 2 {
		prop.Status = types.ProposalStatusPassed

		// Si no tiene target_height o es <= 0, se aplica inmediatamente on-chain
		if prop.TargetHeight <= 0 {
			if prop.Type == "marketplace_params" {
				newParams := marketplacetypes.MarketplaceParams{
					MinInferenceFee: prop.MinInferenceFee,
					CreatorPct:      prop.CreatorPct,
					ValidatorPct:    prop.ValidatorPct,
					TreasuryPct:     prop.TreasuryPct,
				}
				if err := k.marketplaceKeeper.UpdateParams(newParams); err != nil {
					return nil, fmt.Errorf("error al promulgar parámetros en marketplace: %v", err)
				}
			}
			prop.Status = types.ProposalStatusExecuted
			now := time.Now().UTC()
			prop.ExecutedAt = &now
			fmt.Printf("⚡ [Gov-Enactment] ¡Propuesta %s aprobada por consenso! Parámetros aplicados en caliente sin reiniciar validadores.\n", prop.ID)
		} else {
			// Encolar Canary Upgrade para la altura objetivo
			oldC, oldV := k.marketplaceKeeper.GetRoyaltyParams()
			k.activeUpgrades[prop.ID] = &CanaryUpgrade{
				ProposalID:      prop.ID,
				TargetHeight:    prop.TargetHeight,
				OldCreatorPct:   oldC,
				OldValidatorPct: oldV,
				NewCreatorPct:   prop.CreatorPct,
				NewValidatorPct: prop.ValidatorPct,
				Status:          "pending",
			}
			fmt.Printf("⏳ [Gov-Canary] Propuesta %s aprobada por consenso. Programada para ejecución en bloque #%d\n", prop.ID, prop.TargetHeight)
		}
	}

	_ = k.saveProposalsToDisk()
	return prop, nil
}

// GetProposal devuelve los detalles de una propuesta específica
func (k *Keeper) GetProposal(id string) (*types.Proposal, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()

	p, exists := k.proposals[id]
	return p, exists
}

// ListProposals lista todas las propuestas registradas
func (k *Keeper) ListProposals() []*types.Proposal {
	k.mu.Lock()
	defer k.mu.Unlock()

	list := make([]*types.Proposal, 0, len(k.proposals))
	for _, p := range k.proposals {
		list = append(list, p)
	}
	return list
}

// ExecuteProposal encola la actualización canario (compatibilidad previa)
func (k *Keeper) ExecuteProposal(proposalID string, newCreatorPct, newValidatorPct, targetHeight int64) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	fmt.Printf("Auto-executing proposal %s (Canary Upgrade scheduled at height %d)\n", proposalID, targetHeight)

	oldC, oldV := k.marketplaceKeeper.GetRoyaltyParams()

	k.activeUpgrades[proposalID] = &CanaryUpgrade{
		ProposalID:      proposalID,
		TargetHeight:    targetHeight,
		OldCreatorPct:   oldC,
		OldValidatorPct: oldV,
		NewCreatorPct:   newCreatorPct,
		NewValidatorPct: newValidatorPct,
		Status:          "pending",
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
			if prop, exists := k.proposals[id]; exists {
				prop.Status = types.ProposalStatusExecuted
				now := time.Now().UTC()
				prop.ExecutedAt = &now
			}
			fmt.Printf("✅ [Canary Upgrade] Propuesta %s activada optimísticamente.\n", id)
			continue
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
					if prop, exists := k.proposals[id]; exists {
						prop.Status = types.ProposalStatusRejected
					}
				} else if currentHeight > up.TargetHeight+10 {
					// Consolidar después de 10 bloques estables
					fmt.Printf("✅ [Canary Upgrade] Propuesta %s consolidada exitosamente tras 10 bloques estables.\n", id)
					up.Status = "committed"
				}
			}
		}
	}
	_ = k.saveProposalsToDisk()
}
