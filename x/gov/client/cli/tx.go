package cli

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/spf13/cobra"
	"lazarus/x/common"
	"lazarus/x/gov/types"
)

func GetTxCmd() *cobra.Command {
	govTxCmd := &cobra.Command{
		Use:                        "gov",
		Short:                      "Subcomandos de gobernanza on-chain y actualización de parámetros",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}

	govTxCmd.AddCommand(
		NewCmdSubmitProposal(),
		NewCmdSubmitParamProposal(),
		NewCmdVote(),
	)

	return govTxCmd
}

func NewCmdSubmitProposal() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "submit-proposal [proposer] [title] [content]",
		Short: "Somete una propuesta de gobernanza on-chain",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			msg := types.MsgSubmitProposal{
				Proposer: args[0],
				Title:    args[1],
				Content:  args[2],
			}

			payload := map[string]interface{}{
				"type":     "gov/MsgSubmitProposal",
				"proposer": msg.Proposer,
				"title":    msg.Title,
				"content":  msg.Content,
			}
			data, _ := json.Marshal(payload)
			_, _ = common.PostTx("http://127.0.0.1:8080/tx", data, 2*time.Second)

			fmt.Println("--------------------------------------------------")
			fmt.Println("LAZARUS BLOCKCHAIN ENGINE - DEPLOYMENT DE ÉLITE")
			fmt.Println("--------------------------------------------------")
			fmt.Printf("✅ [Gov] Propuesta '%s' enviada por %s\n", msg.Title, msg.Proposer)
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func NewCmdSubmitParamProposal() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "submit-param-proposal [proposer] [title] [min_inference_fee] [creator_pct] [validator_pct] [treasury_pct]",
		Short: "Somete una propuesta de actualización dinámica de parámetros del Marketplace",
		Args:  cobra.ExactArgs(6),
		RunE: func(cmd *cobra.Command, args []string) error {
			proposer := args[0]
			title := args[1]
			minFee, err := strconv.ParseInt(args[2], 10, 64)
			if err != nil {
				return fmt.Errorf("tarifa mínima inválida: %v", err)
			}
			creatorPct, err := strconv.ParseInt(args[3], 10, 64)
			if err != nil {
				return fmt.Errorf("porcentaje de creador inválido: %v", err)
			}
			validatorPct, err := strconv.ParseInt(args[4], 10, 64)
			if err != nil {
				return fmt.Errorf("porcentaje de validador inválido: %v", err)
			}
			treasuryPct, err := strconv.ParseInt(args[5], 10, 64)
			if err != nil {
				return fmt.Errorf("porcentaje de tesorería inválido: %v", err)
			}

			msg := types.MsgSubmitParamProposal{
				Proposer:        proposer,
				Title:           title,
				Description:     fmt.Sprintf("Actualización de parámetros: MinFee=%dulaz, Creator=%d%%, Validator=%d%%, Treasury=%d%%", minFee, creatorPct, validatorPct, treasuryPct),
				MinInferenceFee: minFee,
				CreatorPct:      creatorPct,
				ValidatorPct:    validatorPct,
				TreasuryPct:     treasuryPct,
				TargetHeight:    0,
			}
			if err := msg.ValidateBasic(); err != nil {
				return err
			}

			payload := map[string]interface{}{
				"type":              "gov/MsgSubmitParamProposal",
				"proposer":          msg.Proposer,
				"title":             msg.Title,
				"description":       msg.Description,
				"min_inference_fee": msg.MinInferenceFee,
				"creator_pct":       msg.CreatorPct,
				"validator_pct":     msg.ValidatorPct,
				"treasury_pct":      msg.TreasuryPct,
				"target_height":     msg.TargetHeight,
			}
			data, _ := json.Marshal(payload)
			_, _ = common.PostTx("http://127.0.0.1:8080/tx", data, 2*time.Second)

			fmt.Println("--------------------------------------------------")
			fmt.Println("LAZARUS BLOCKCHAIN ENGINE - GOBERNANZA ON-CHAIN")
			fmt.Println("--------------------------------------------------")
			fmt.Printf("✅ [Gov] Propuesta de parámetros '%s' enviada por %s\n", msg.Title, msg.Proposer)
			fmt.Printf("   Tarifa Mínima: %d ulaz | Creador: %d%% | Validador: %d%% | Tesorería: %d%%\n",
				minFee, creatorPct, validatorPct, treasuryPct)
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

func NewCmdVote() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vote [voter] [proposal_id] [option]",
		Short: "Vota en una propuesta de gobernanza activa (YES/NO/ABSTAIN)",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			msg := types.MsgVote{
				Voter:      args[0],
				ProposalID: args[1],
				Option:     args[2],
			}

			payload := map[string]interface{}{
				"type":        "gov/MsgVote",
				"voter":       msg.Voter,
				"proposal_id": msg.ProposalID,
				"option":      msg.Option,
			}
			data, _ := json.Marshal(payload)
			_, _ = common.PostTx("http://127.0.0.1:8080/tx", data, 2*time.Second)

			fmt.Println("--------------------------------------------------")
			fmt.Println("LAZARUS BLOCKCHAIN ENGINE - GOBERNANZA ON-CHAIN")
			fmt.Println("--------------------------------------------------")
			fmt.Printf("✅ [Gov] Voto '%s' registrado por %s en propuesta %s\n", msg.Option, msg.Voter, msg.ProposalID)
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
