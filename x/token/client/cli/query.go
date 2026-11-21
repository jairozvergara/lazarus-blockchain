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
)

// GetQueryCmd expone las subrutinas de consulta del módulo de tokens
func GetQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "token",
		Short: "Consultas de saldos y economía en $LAZARUSD",
	}

	cmd.AddCommand(CmdGetBalance())
	return cmd
}

// CmdGetBalance consulta el saldo de una dirección
func CmdGetBalance() *cobra.Command {
	return &cobra.Command{
		Use:   "balance [address]",
		Short: "Consulta los saldos on-chain de una cuenta en $LAZARUSD",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			addr := args[0]

			// Intentar primero consultar el nodo vía API REST
			client := http.Client{Timeout: 1 * time.Second}
			url := fmt.Sprintf("http://127.0.0.1:8080/token/balance?address=%s", addr)
			resp, err := client.Get(url)
			if err == nil && resp.StatusCode == http.StatusOK {
				defer resp.Body.Close()
				body, _ := io.ReadAll(resp.Body)
				var res map[string]interface{}
				if err := json.Unmarshal(body, &res); err == nil {
					fmt.Println("----------------------------------------------------------------")
					fmt.Printf("🔍 [Balance-OnChain] Dirección: %s\n", addr)
					fmt.Printf("💰 Saldo Actual:    %v\n", res["balance"])
					fmt.Println("----------------------------------------------------------------")
					return nil
				}
			}

			// Fallback: leer directamente del almacenamiento persistente del nodo
			homeDir := os.ExpandEnv("$HOME/.lazarus_node/data")
			balancesFile := filepath.Join(homeDir, "balances.json")
			data, err := os.ReadFile(balancesFile)
			if err != nil {
				fmt.Printf("Dirección: %s\nSaldo: 0ulaz\n", addr)
				return nil
			}

			var balances map[string]map[string]int64
			if err := json.Unmarshal(data, &balances); err != nil {
				return fmt.Errorf("error al leer balances del almacenamiento: %v", err)
			}

			denoms, ok := balances[addr]
			if !ok || len(denoms) == 0 {
				fmt.Printf("Dirección: %s\nSaldo: 0ulaz\n", addr)
				return nil
			}

			fmt.Println("----------------------------------------------------------------")
			fmt.Printf("🔍 [Balance-DiskStore] Dirección: %s\n", addr)
			for denom, amt := range denoms {
				fmt.Printf("💰 Saldo: %d%s\n", amt, denom)
			}
			fmt.Println("----------------------------------------------------------------")
			return nil
		},
	}
}
