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
	"lazarus/x/marketplace/types"
)

// GetQueryCmd expone las subrutinas de consulta del marketplace
func GetQueryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "marketplace",
		Short: "Consultas y auditorías para el Marketplace de Modelos Encriptados",
	}

	cmd.AddCommand(CmdGetModel(), CmdListModels())
	return cmd
}

// CmdGetModel consulta un modelo específico
func CmdGetModel() *cobra.Command {
	return &cobra.Command{
		Use:   "get-model [model_hash]",
		Short: "Obtiene los metadatos y tarifas de un modelo encriptado registrado",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			modelHash := args[0]

			// Intentar vía HTTP API
			client := http.Client{Timeout: 1 * time.Second}
			url := fmt.Sprintf("http://127.0.0.1:8080/marketplace/model?hash=%s", modelHash)
			resp, err := client.Get(url)
			if err == nil && resp.StatusCode == http.StatusOK {
				defer resp.Body.Close()
				body, _ := io.ReadAll(resp.Body)
				var model types.EncryptedModelAsset
				if err := json.Unmarshal(body, &model); err == nil {
					printModel(&model)
					return nil
				}
			}

			// Fallback: leer del disco
			homeDir := os.ExpandEnv("$HOME/.lazarus_node/data")
			modelsFile := filepath.Join(homeDir, "models.json")
			data, err := os.ReadFile(modelsFile)
			if err != nil {
				return fmt.Errorf("modelo no encontrado en la red: %s", modelHash)
			}

			var models map[string]*types.EncryptedModelAsset
			if err := json.Unmarshal(data, &models); err != nil {
				return fmt.Errorf("error al leer modelos: %v", err)
			}

			model, exists := models[modelHash]
			if !exists {
				return fmt.Errorf("modelo con hash %s no encontrado", modelHash)
			}

			printModel(model)
			return nil
		},
	}
}

// CmdListModels lista todos los modelos encriptados
func CmdListModels() *cobra.Command {
	return &cobra.Command{
		Use:   "list-models",
		Short: "Lista todos los modelos PHE (.safetensors) registrados en el Marketplace",
		RunE: func(cmd *cobra.Command, args []string) error {
			homeDir := os.ExpandEnv("$HOME/.lazarus_node/data")
			modelsFile := filepath.Join(homeDir, "models.json")
			data, err := os.ReadFile(modelsFile)
			if err != nil {
				fmt.Println("No hay modelos registrados actualmente.")
				return nil
			}

			var models map[string]*types.EncryptedModelAsset
			if err := json.Unmarshal(data, &models); err != nil {
				return fmt.Errorf("error al leer modelos: %v", err)
			}

			if len(models) == 0 {
				fmt.Println("No hay modelos registrados actualmente.")
				return nil
			}

			fmt.Println("----------------------------------------------------------------")
			fmt.Printf("📦 MODELOS PHE REGISTRADOS EN MARKETPLACE: %d\n", len(models))
			fmt.Println("----------------------------------------------------------------")
			for _, m := range models {
				printModel(m)
			}
			return nil
		},
	}
}

func printModel(m *types.EncryptedModelAsset) {
	fmt.Printf("Hash:           %s\n", m.ModelHash)
	fmt.Printf("Creador:        %s\n", m.Creator)
	fmt.Printf("Esquema Cripto: %s\n", m.CryptoScheme)
	fmt.Printf("Tarifa:         %s\n", m.Fee.String())
	fmt.Println("----------------------------------------------------------------")
}
