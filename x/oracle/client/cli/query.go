package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/spf13/cobra"
	oraclekeeper "lazarus/x/oracle/keeper"
	"lazarus/x/oracle/types"
)

// GetQueryCmd agrupa los comandos de consulta para el oráculo determinista
func GetQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                        "oracle",
		Short:                      "Comandos de consulta para métricas y feeds de oráculo IA",
		DisableFlagParsing:         true,
		SuggestionsMinimumDistance: 2,
		RunE:                       client.ValidateCmd,
	}

	cmd.AddCommand(NewCmdGetFeed(), NewCmdListFeeds())
	return cmd
}

// NewCmdGetFeed consulta el estado y agregación determinista de un feed específico
func NewCmdGetFeed() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get-feed [feed_id]",
		Short: "Obtiene el valor agregado y reportes de un feed de oráculo",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			feedID := args[0]

			clientHttp := http.Client{Timeout: 2 * time.Second}
			url := fmt.Sprintf("http://127.0.0.1:8080/oracle/feed?id=%s", feedID)
			resp, err := clientHttp.Get(url)
			if err != nil {
				url = fmt.Sprintf("http://127.0.0.1:8081/oracle/feed?id=%s", feedID)
				resp, err = clientHttp.Get(url)
			}

			if err == nil && resp.StatusCode == http.StatusOK {
				defer resp.Body.Close()
				body, _ := io.ReadAll(resp.Body)
				var feed types.AIOracleFeed
				if err := json.Unmarshal(body, &feed); err == nil {
					printFeedDetails(&feed)
					return nil
				}
			}

			// Fallback local
			ok := oraclekeeper.NewKeeper(nil, nil)
			feed, exists := ok.GetFeed(feedID)
			if !exists {
				return fmt.Errorf("feed '%s' no encontrado", feedID)
			}
			printFeedDetails(feed)
			return nil
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

// NewCmdListFeeds lista todos los feeds de oráculo activos
func NewCmdListFeeds() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list-feeds",
		Short: "Lista todos los feeds de oráculos deterministas registrados",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			clientHttp := http.Client{Timeout: 2 * time.Second}
			resp, err := clientHttp.Get("http://127.0.0.1:8080/oracle/feeds")
			if err != nil {
				resp, err = clientHttp.Get("http://127.0.0.1:8081/oracle/feeds")
			}

			if err == nil && resp.StatusCode == http.StatusOK {
				defer resp.Body.Close()
				body, _ := io.ReadAll(resp.Body)
				var feeds []*types.AIOracleFeed
				if err := json.Unmarshal(body, &feeds); err == nil {
					printFeedList(feeds)
					return nil
				}
			}

			// Fallback local
			ok := oraclekeeper.NewKeeper(nil, nil)
			feeds := ok.ListFeeds()
			printFeedList(feeds)
			return nil
		},
	}
	flags.AddQueryFlagsToCmd(cmd)
	return cmd
}

func printFeedDetails(feed *types.AIOracleFeed) {
	fmt.Println("----------------------------------------------------------------")
	fmt.Printf("🔍 [Oracle-Feed] %s (%s)\n", feed.Name, feed.FeedID)
	fmt.Println("----------------------------------------------------------------")
	fmt.Printf("Descripción:     %s\n", feed.Description)
	fmt.Printf("Tipo de Dato:    %s\n", feed.DataType)
	fmt.Printf("Valor Q32.32:    %d\n", feed.AggregatedValue)
	fmt.Printf("Valor Decimal:   %f\n", feed.AggregatedValueFloat)
	fmt.Printf("Ronda de Consenso: %d\n", feed.Round)
	fmt.Printf("Hash Inmutable:  %s\n", feed.DeterministicHash)
	fmt.Printf("Reportes:        %d observaciones registradas\n", len(feed.Reports))
	fmt.Printf("Última Act.:     %s\n", feed.LastUpdated.Format(time.RFC3339))
	fmt.Println("----------------------------------------------------------------")
}

func printFeedList(feeds []*types.AIOracleFeed) {
	fmt.Println("----------------------------------------------------------------")
	fmt.Printf("🌐 FEEDS DE ORÁCULOS DETERMINISTAS REGISTRADOS: %d\n", len(feeds))
	fmt.Println("----------------------------------------------------------------")
	for i, f := range feeds {
		fmt.Printf("[%d] %-22s | Tipo: %-10s | Mediana: %-10.4f | Ronda: %d\n",
			i+1, f.FeedID, f.DataType, f.AggregatedValueFloat, f.Round)
	}
	fmt.Println("----------------------------------------------------------------")
}
