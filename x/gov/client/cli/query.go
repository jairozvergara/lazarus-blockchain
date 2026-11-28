package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/spf13/cobra"
	"lazarus/x/gov/types"
)

func GetQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        "gov",
		Short:                      "Comandos de consulta de gobernanza y propuestas",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}

	cmd.AddCommand(
		CmdGetProposal(),
		CmdListProposals(),
	)

	return cmd
}

func CmdGetProposal() *cobra.Command {
	return &cobra.Command{
		Use:   "proposal [proposal_id]",
		Short: "Consulta los detalles y estado de una propuesta de gobernanza",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]
			httpClient := http.Client{Timeout: 3 * time.Second}
			url := fmt.Sprintf("http://127.0.0.1:8080/gov/proposal?id=%s", id)
			resp, err := httpClient.Get(url)
			if err != nil {
				return fmt.Errorf("error al conectar con el nodo: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				return fmt.Errorf("error de consulta (%d): %s", resp.StatusCode, string(body))
			}

			var prop types.Proposal
			if err := json.NewDecoder(resp.Body).Decode(&prop); err != nil {
				return fmt.Errorf("error al deserializar respuesta: %v", err)
			}

			fmt.Println("--------------------------------------------------")
			fmt.Println("LAZARUS GOVERNANCE - DETALLE DE PROPUESTA")
			fmt.Println("--------------------------------------------------")
			fmt.Printf("ID:             %s\n", prop.ID)
			fmt.Printf("Título:         %s\n", prop.Title)
			fmt.Printf("Tipo:           %s\n", prop.Type)
			fmt.Printf("Proponente:     %s\n", prop.Proposer)
			fmt.Printf("Estado:         %s\n", prop.Status)
			fmt.Printf("Tarifa Mínima:  %d ulaz\n", prop.MinInferenceFee)
			fmt.Printf("Distribución:   Creador=%d%% | Validador=%d%% | Tesorería=%d%%\n",
				prop.CreatorPct, prop.ValidatorPct, prop.TreasuryPct)
			fmt.Printf("Votos:          YES=%d | NO=%d\n", prop.YesVotes, prop.NoVotes)
			for voter, opt := range prop.Votes {
				fmt.Printf("   ├── %s: %s\n", voter, opt)
			}
			fmt.Println("--------------------------------------------------")
			return nil
		},
	}
}

func CmdListProposals() *cobra.Command {
	return &cobra.Command{
		Use:   "list-proposals",
		Short: "Lista todas las propuestas de gobernanza registradas on-chain",
		RunE: func(cmd *cobra.Command, args []string) error {
			httpClient := http.Client{Timeout: 3 * time.Second}
			url := "http://127.0.0.1:8080/gov/proposals"
			resp, err := httpClient.Get(url)
			if err != nil {
				return fmt.Errorf("error al conectar con el nodo: %v", err)
			}
			defer resp.Body.Close()

			var props []*types.Proposal
			if err := json.NewDecoder(resp.Body).Decode(&props); err != nil {
				return fmt.Errorf("error al deserializar respuesta: %v", err)
			}

			fmt.Println("--------------------------------------------------")
			fmt.Println("LAZARUS GOVERNANCE - PROPUESTAS ON-CHAIN")
			fmt.Println("--------------------------------------------------")
			if len(props) == 0 {
				fmt.Println("No hay propuestas registradas.")
				return nil
			}
			for _, p := range props {
				fmt.Printf("[%s] %s | Estado: %s | YES: %d, NO: %d\n",
					p.ID, p.Title, p.Status, p.YesVotes, p.NoVotes)
			}
			fmt.Println("--------------------------------------------------")
			return nil
		},
	}
}
