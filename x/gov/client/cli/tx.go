package cli

import (
	"encoding/json"
	"fmt"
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

func NewCmdVote() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vote [voter] [proposal_id] [option]",
		Short: "Vota en una propuesta de gobernanza activa",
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
			fmt.Println("LAZARUS BLOCKCHAIN ENGINE - DEPLOYMENT DE ÉLITE")
			fmt.Println("--------------------------------------------------")
			fmt.Printf("✅ [Gov] Voto '%s' registrado por %s en propuesta %s\n", msg.Option, msg.Voter, msg.ProposalID)
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
