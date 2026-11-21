package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/spf13/cobra"
	computationkeeper "lazarus/x/computation/keeper"
	slashingkeeper "lazarus/x/slashing/keeper"
	"lazarus/x/slashing/types"
	tokenkeeper "lazarus/x/token/keeper"
)

// GetTxCmd agrupa los comandos de transacciones de arbitraje y slashing
func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        "slashing",
		Short:                      "Subcomandos de arbitraje de fraude y penalización de validadores",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}

	cmd.AddCommand(NewCmdChallengeInference())
	return cmd
}

// NewCmdChallengeInference emite un reto formal de fraude contra un validador
func NewCmdChallengeInference() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "challenge-inference [challenger] [validator] [model_hash] [reported_output] [actual_input] [slash_amount]",
		Short: "Desafía una inferencia discrepante ejecutada por un validador para confiscar su stake",
		Args:  cobra.ExactArgs(6),
		RunE: func(cmd *cobra.Command, args []string) error {
			challenger := args[0]
			validator := args[1]
			modelHash := args[2]
			reportedOutput := args[3]
			actualInput := args[4]
			slashStr := args[5]

			slashCoins, err := sdk.ParseCoinsNormalized(slashStr)
			if err != nil {
				return fmt.Errorf("formato de monto de slashing inválido: %v", err)
			}

			msg := types.NewMsgChallengeInference(challenger, validator, modelHash, reportedOutput, actualInput, slashCoins)
			if err := msg.ValidateBasic(); err != nil {
				return err
			}

			// Intentar emitir al nodo activo vía HTTP /tx
			payload := map[string]interface{}{
				"type":            "slashing/MsgChallengeInference",
				"challenger":      challenger,
				"validator":       validator,
				"model_hash":      modelHash,
				"reported_output": reportedOutput,
				"actual_input":    actualInput,
				"slash_amount":    slashStr,
			}
			data, _ := json.Marshal(payload)
			clientHttp := http.Client{Timeout: 2 * time.Second}
			resp, err := clientHttp.Post("http://127.0.0.1:8080/tx", "application/json", bytes.NewBuffer(data))
			if err == nil && resp.StatusCode == http.StatusOK {
				defer resp.Body.Close()
				body, _ := io.ReadAll(resp.Body)
				fmt.Printf("✅ [Tx-Node] Reto procesado por el árbitro en cadena:\n%s\n", string(body))
				return nil
			}

			// Fallback local
			tk := tokenkeeper.NewKeeper(nil, nil)
			mb := computationkeeper.NewMathBridge()
			sk := slashingkeeper.NewKeeper(nil, nil, tk, mb)
			ctx := sdk.Context{}.WithBlockHeight(1)

			res, err := sk.ChallengeInference(ctx, msg)
			if err != nil {
				return fmt.Errorf("error al procesar reto de arbitraje: %v", err)
			}

			fmt.Println("----------------------------------------------------------------")
			fmt.Println("   RESOLUCIÓN DE RETO DE FRAUDE - LAZARUS ARBITRATION ENGINE")
			fmt.Println("----------------------------------------------------------------")
			fmt.Printf("Estado:          %s\n", res.Status)
			fmt.Printf("Fraude Probado:  %v\n", res.FraudProven)
			fmt.Printf("Monto Slashed:   %s\n", res.SlashedAmount.String())
			fmt.Printf("Recompensa:      %s\n", res.RewardAmount.String())
			fmt.Printf("Detalle:         %s\n", res.Reason)
			fmt.Println("----------------------------------------------------------------")
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
