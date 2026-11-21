package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"lazarus/x/slashing/types"
)

// GetQueryCmd expone las subrutinas de consulta para el módulo de slashing
func GetQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "slashing",
		Short: "Consultas de auditoría sobre retos de fraude y validadores penalizados",
	}

	cmd.AddCommand(CmdListSlashed())
	return cmd
}

// CmdListSlashed lista el historial de slashing y retos
func CmdListSlashed() *cobra.Command {
	return &cobra.Command{
		Use:   "list-records",
		Short: "Lista el registro inmutable de fraudes comprobados y validadores penalizados",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Intentar vía HTTP API
			client := http.Client{Timeout: 1 * time.Second}
			url := "http://127.0.0.1:8080/slashing/records"
			resp, err := client.Get(url)
			if err == nil && resp.StatusCode == http.StatusOK {
				defer resp.Body.Close()
				body, _ := io.ReadAll(resp.Body)
				var records []*types.ChallengeResult
				if err := json.Unmarshal(body, &records); err == nil && len(records) > 0 {
					printRecords(records)
					return nil
				}
			}

			// Fallback: leer del disco
			homeDir := os.ExpandEnv("$HOME/.lazarus_node/data")
			slashingFile := filepath.Join(homeDir, "slashing.json")
			data, err := os.ReadFile(slashingFile)
			if err != nil {
				fmt.Println("No hay registros de slashing o penalizaciones activas en la red.")
				return nil
			}

			var records []*types.ChallengeResult
			if err := json.Unmarshal(data, &records); err != nil || len(records) == 0 {
				fmt.Println("No hay registros de slashing o penalizaciones activas en la red.")
				return nil
			}

			printRecords(records)
			return nil
		},
	}
}

func printRecords(records []*types.ChallengeResult) {
	fmt.Println("----------------------------------------------------------------")
	fmt.Printf("⚖️  AUDITORÍAS DE ARBITRAJE Y SLASHING REGISTRADAS: %d\n", len(records))
	fmt.Println("----------------------------------------------------------------")
	for idx, r := range records {
		fmt.Printf("[%d] Validador:    %s\n", idx+1, r.Validator)
		fmt.Printf("    Desafiante:   %s\n", r.Challenger)
		fmt.Printf("    Estado:       %s (Fraude Probado: %v)\n", r.Status, r.FraudProven)
		fmt.Printf("    Stake Slashed:%s\n", r.SlashedAmount.String())
		fmt.Printf("    Recompensa:   %s\n", r.RewardAmount.String())
		fmt.Printf("    Motivo:       %s\n", r.Reason)
		fmt.Println("----------------------------------------------------------------")
	}
}
