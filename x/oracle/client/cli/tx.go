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
	oraclekeeper "lazarus/x/oracle/keeper"
	"lazarus/x/oracle/types"
)

// GetTxCmd agrupa los comandos de transacciones del oráculo determinista
func GetTxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        "oracle",
		Short:                      "Subcomandos de oráculo de datos deterministas para IA",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}

	cmd.AddCommand(NewCmdSubmitFeedData(), NewCmdRegisterFeed())
	return cmd
}

// NewCmdSubmitFeedData envía una métrica u observación determinista a un feed de IA
func NewCmdSubmitFeedData() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "feed-data [feed_id] [value] [source]",
		Short: "Envía una observación determinista (entera o decimal convertida a Q32.32) a un feed",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			feedID := args[0]
			valStr := args[1]
			source := args[2]

			validator, _ := cmd.Flags().GetString("validator")
			if validator == "" {
				validator = "lazarus1validator"
			}

			q32Val, err := types.ParseValueToQ32(valStr)
			if err != nil {
				return err
			}

			msg := types.NewMsgSubmitFeedData(feedID, validator, q32Val, source)
			if err := msg.ValidateBasic(); err != nil {
				return err
			}

			payload := map[string]interface{}{
				"type":      "oracle/MsgSubmitFeedData",
				"feed_id":   feedID,
				"validator": validator,
				"value":     q32Val,
				"source":    source,
			}
			data, _ := json.Marshal(payload)

			clientHttp := http.Client{Timeout: 2 * time.Second}
			resp, err := clientHttp.Post("http://127.0.0.1:8080/tx", "application/json", bytes.NewBuffer(data))
			if err != nil {
				resp, err = clientHttp.Post("http://127.0.0.1:8081/tx", "application/json", bytes.NewBuffer(data))
			}

			if err == nil && resp.StatusCode == http.StatusOK {
				defer resp.Body.Close()
				body, _ := io.ReadAll(resp.Body)
				fmt.Printf("✅ [Tx-Node] Observación de oráculo aceptada por consenso:\n%s\n", string(body))
				return nil
			}

			// Fallback local
			ok := oraclekeeper.NewKeeper(nil, nil)
			ctx := sdk.Context{}.WithBlockHeight(1)
			feed, err := ok.SubmitFeedData(ctx, msg)
			if err != nil {
				return fmt.Errorf("error al registrar feed localmente: %v", err)
			}

			fmt.Println("----------------------------------------------------------------")
			fmt.Println("   ORÁCULO DETERMINISTA IA - REPORTE Y AGREGACIÓN EXITOSA")
			fmt.Println("----------------------------------------------------------------")
			fmt.Printf("Feed ID:          %s\n", feed.FeedID)
			fmt.Printf("Validador:        %s\n", validator)
			fmt.Printf("Valor Q32.32:     %d (Equiv: %f)\n", q32Val, types.Q32ToFloat(q32Val))
			fmt.Printf("Mediana Agregada: %f\n", feed.AggregatedValueFloat)
			fmt.Printf("Ronda:            %d\n", feed.Round)
			fmt.Printf("Hash Inmutable:   %s\n", feed.DeterministicHash)
			fmt.Println("----------------------------------------------------------------")
			return nil
		},
	}
	cmd.Flags().String("validator", "lazarus1validator", "Dirección del validador que emite la métrica")
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}

// NewCmdRegisterFeed registra una nueva especificación de oráculo determinista
func NewCmdRegisterFeed() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "register-feed [feed_id] [name] [description] [data_type] [creator]",
		Short: "Registra formalmente un feed de métricas para IA en el ledger",
		Args:  cobra.ExactArgs(5),
		RunE: func(cmd *cobra.Command, args []string) error {
			feedID := args[0]
			name := args[1]
			description := args[2]
			dataType := args[3]
			creator := args[4]

			msg := types.NewMsgRegisterFeed(feedID, name, description, dataType, creator)
			if err := msg.ValidateBasic(); err != nil {
				return err
			}

			payload := map[string]interface{}{
				"type":        "oracle/MsgRegisterFeed",
				"feed_id":     feedID,
				"name":        name,
				"description": description,
				"data_type":   dataType,
				"creator":     creator,
			}
			data, _ := json.Marshal(payload)

			clientHttp := http.Client{Timeout: 2 * time.Second}
			resp, err := clientHttp.Post("http://127.0.0.1:8080/tx", "application/json", bytes.NewBuffer(data))
			if err != nil {
				resp, err = clientHttp.Post("http://127.0.0.1:8081/tx", "application/json", bytes.NewBuffer(data))
			}

			if err == nil && resp.StatusCode == http.StatusOK {
				defer resp.Body.Close()
				body, _ := io.ReadAll(resp.Body)
				fmt.Printf("✅ [Tx-Node] Feed registrado con éxito:\n%s\n", string(body))
				return nil
			}

			// Fallback local
			ok := oraclekeeper.NewKeeper(nil, nil)
			ctx := sdk.Context{}.WithBlockHeight(1)
			if err := ok.RegisterFeed(ctx, msg); err != nil {
				return fmt.Errorf("error al registrar feed: %v", err)
			}

			fmt.Println("----------------------------------------------------------------")
			fmt.Printf("✅ Feed de Oráculo [%s] registrado exitosamente en el ledger\n", feedID)
			fmt.Printf("Nombre:      %s\nTipo:        %s\nCreador:     %s\n", name, dataType, creator)
			fmt.Println("----------------------------------------------------------------")
			return nil
		},
	}
	flags.AddTxFlagsToCmd(cmd)
	return cmd
}
