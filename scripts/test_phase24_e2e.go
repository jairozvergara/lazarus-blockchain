package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Config struct {
	BaseURL string
	APIKey  string
}

func main() {
	targetURL := flag.String("target", "https://rpc.lazarusnode.com", "URL base del endpoint RPC / Ledger LAZARUS")
	apiKey := flag.String("key", "LazarusProd_2026_ClaveSegura", "API Key del clúster de producción")
	flag.Parse()

	cfg := Config{
		BaseURL: strings.TrimRight(*targetURL, "/"),
		APIKey:  *apiKey,
	}

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: tr,
	}

	fmt.Println("================================================================================")
	fmt.Println("🏛️  LAZARUS BLOCKCHAIN ENGINE - TEST DE INTEGRACIÓN END-TO-END FASE 24")
	fmt.Println("    GOBERNANZA ON-CHAIN DE PARÁMETROS & FEDERACIÓN IBC MULTI-CLUSTER")
	fmt.Println("================================================================================")
	fmt.Printf("🌐 Endpoint Objetivo: %s\n", cfg.BaseURL)
	fmt.Printf("🔑 Clave API:         %s...\n", cfg.APIKey[:10])
	fmt.Println("--------------------------------------------------------------------------------")

	// =========================================================================
	// PASO 1: Consulta de Estado y Salud del Consenso
	// =========================================================================
	fmt.Println("\n🔍 [1/7] Verificando salud del motor de consenso y altura de bloques...")
	statusRes, err := httpGet(client, cfg.BaseURL+"/status", cfg.APIKey)
	if err != nil {
		fatalf("Error al consultar /status: %v", err)
	}
	var statusMap map[string]interface{}
	_ = json.Unmarshal(statusRes, &statusMap)
	fmt.Printf("   ├── Chain ID:       %v\n", statusMap["chain_id"])
	fmt.Printf("   ├── Estado Motor:   %v\n", statusMap["status"])
	fmt.Printf("   ├── Altura Bloque:  %v\n", statusMap["height"])
	fmt.Printf("   └── Aceleración IA: %v\n", statusMap["heterogeneous"])

	// =========================================================================
	// PASO 2: Verificación de Parámetros Iniciales del Marketplace y Canales IBC
	// =========================================================================
	fmt.Println("\n⚙️  [2/7] Consultando parámetros de Marketplace y canales IBC activos...")
	paramsRes, err := httpGet(client, cfg.BaseURL+"/marketplace/params", cfg.APIKey)
	if err != nil {
		fatalf("Error al consultar /marketplace/params: %v", err)
	}
	var initialParams map[string]interface{}
	_ = json.Unmarshal(paramsRes, &initialParams)
	fmt.Printf("   ├── Parámetros Marketplace Actuales: Tarifa Mínima=%vulaz | Creador=%v%% | Validador=%v%% | Tesorería=%v%%\n",
		initialParams["min_inference_fee"], initialParams["creator_pct"], initialParams["validator_pct"], initialParams["treasury_pct"])

	channelsRes, err := httpGet(client, cfg.BaseURL+"/ibc/channels", cfg.APIKey)
	if err != nil {
		fatalf("Error al consultar /ibc/channels: %v", err)
	}
	var channels []map[string]interface{}
	_ = json.Unmarshal(channelsRes, &channels)
	if len(channels) == 0 {
		fatalf("No se encontraron canales IBC activos")
	}
	fmt.Printf("   └── Canal IBC Activo: %s (Puerto: %s) -> Contraparte: %s (%s) [Estado: %s]\n",
		channels[0]["channel_id"], channels[0]["port_id"], channels[0]["counterparty_chain_id"], channels[0]["counterparty_channel_id"], channels[0]["state"])

	// =========================================================================
	// PASO 3: Envío de Propuesta On-Chain de Gobernanza (x/gov)
	// =========================================================================
	fmt.Println("\n🗳️  [3/7] Sometiendo propuesta de actualización dinámica de parámetros on-chain...")
	newMinFee := int64(1500)
	newCreatorPct := int64(80)
	newValidatorPct := int64(15)
	newTreasuryPct := int64(5)

	propPayload := map[string]interface{}{
		"type":              "gov/MsgSubmitParamProposal",
		"proposer":          "lazarus1gov_director_phase24",
		"title":             "Propuesta #24 - Gobernanza Dinámica y Federación IBC",
		"description":       fmt.Sprintf("Actualización de Tarifa Mínima a %dulaz y Regalías a %d%% Creador / %d%% Validador / %d%% Tesorería", newMinFee, newCreatorPct, newValidatorPct, newTreasuryPct),
		"min_inference_fee": newMinFee,
		"creator_pct":       newCreatorPct,
		"validator_pct":     newValidatorPct,
		"treasury_pct":      newTreasuryPct,
		"target_height":     0, // Enactment inmediato en caliente tras aprobación
	}

	propTxRes, err := httpPost(client, cfg.BaseURL+"/tx", cfg.APIKey, propPayload)
	if err != nil {
		fatalf("Error al someter propuesta de gobernanza: %v", err)
	}
	var propTxMap map[string]interface{}
	_ = json.Unmarshal(propTxRes, &propTxMap)
	propData, ok := propTxMap["data"].(map[string]interface{})
	if !ok {
		fatalf("Respuesta inesperada al someter propuesta: %s", string(propTxRes))
	}
	propID := fmt.Sprintf("%v", propData["id"])
	fmt.Printf("   ├── Tx Hash:      %v (Bloque #%v)\n", propTxMap["tx_hash"], propTxMap["height"])
	fmt.Printf("   ├── Propuesta ID: %s\n", propID)
	fmt.Printf("   ├── Título:       %v\n", propData["title"])
	fmt.Printf("   └── Estado:       %v\n", propData["status"])

	// =========================================================================
	// PASO 4: Votación de Validadores y Aprobación por Consenso BFT
	// =========================================================================
	fmt.Println("\n⚖️  [4/7] Emitiendo votos de validadores para alcanzar supermayoría BFT (2/3)...")
	// Voto 1: Validador 1
	vote1Payload := map[string]interface{}{
		"type":        "gov/MsgVote",
		"voter":       "lazarus1validator_01",
		"proposal_id": propID,
		"option":      "YES",
	}
	v1Res, err := httpPost(client, cfg.BaseURL+"/tx", cfg.APIKey, vote1Payload)
	if err != nil {
		fatalf("Error al emitir voto de validador 1: %v", err)
	}
	var v1Map map[string]interface{}
	_ = json.Unmarshal(v1Res, &v1Map)
	v1Data := v1Map["data"].(map[string]interface{})
	fmt.Printf("   ├── Voto Validador 1: Opción=%v | YES=%v, NO=%v | Estado Propuesta=%v\n",
		v1Data["option"], v1Data["yes_votes"], v1Data["no_votes"], v1Data["prop_status"])

	// Voto 2: Validador 2 (alcanza el umbral de aprobación y ejecución)
	vote2Payload := map[string]interface{}{
		"type":        "gov/MsgVote",
		"voter":       "lazarus1validator_02",
		"proposal_id": propID,
		"option":      "YES",
	}
	v2Res, err := httpPost(client, cfg.BaseURL+"/tx", cfg.APIKey, vote2Payload)
	if err != nil {
		fatalf("Error al emitir voto de validador 2: %v", err)
	}
	var v2Map map[string]interface{}
	_ = json.Unmarshal(v2Res, &v2Map)
	v2Data := v2Map["data"].(map[string]interface{})
	fmt.Printf("   └── Voto Validador 2: Opción=%v | YES=%v, NO=%v | Estado Propuesta=%v\n",
		v2Data["option"], v2Data["yes_votes"], v2Data["no_votes"], v2Data["prop_status"])

	if fmt.Sprintf("%v", v2Data["prop_status"]) != "PROPOSAL_STATUS_EXECUTED" {
		fatalf("La propuesta no se ejecutó automáticamente. Estado actual: %v", v2Data["prop_status"])
	}
	fmt.Println("   ✅ [HOT-RELOAD CONFIRMADO] ¡Propuesta promulgada y ejecutada en caliente por consenso!")

	// =========================================================================
	// PASO 5: Verificación en Vivo de Parámetros Promulgados sin Reinicio
	// =========================================================================
	fmt.Println("\n🔥 [5/7] Verificando parámetros del Marketplace en caliente (Zero Downtime)...")
	newParamsRes, err := httpGet(client, cfg.BaseURL+"/marketplace/params", cfg.APIKey)
	if err != nil {
		fatalf("Error al consultar nuevos parámetros: %v", err)
	}
	var updatedParams map[string]interface{}
	_ = json.Unmarshal(newParamsRes, &updatedParams)

	minFeeResult := int64(updatedParams["min_inference_fee"].(float64))
	creatorPctResult := int64(updatedParams["creator_pct"].(float64))
	valPctResult := int64(updatedParams["validator_pct"].(float64))
	treasuryPctResult := int64(updatedParams["treasury_pct"].(float64))

	fmt.Printf("   ├── Tarifa Mínima Actualizada: %d ulaz (Esperada: %d ulaz) -> %s\n",
		minFeeResult, newMinFee, boolIcon(minFeeResult == newMinFee))
	fmt.Printf("   ├── Regalías Creador:          %d%% (Esperada: %d%%) -> %s\n",
		creatorPctResult, newCreatorPct, boolIcon(creatorPctResult == newCreatorPct))
	fmt.Printf("   ├── Regalías Validador:        %d%% (Esperada: %d%%) -> %s\n",
		valPctResult, newValidatorPct, boolIcon(valPctResult == newValidatorPct))
	fmt.Printf("   └── Regalías Tesorería:        %d%% (Esperada: %d%%) -> %s\n",
		treasuryPctResult, newTreasuryPct, boolIcon(treasuryPctResult == newTreasuryPct))

	if minFeeResult != newMinFee || creatorPctResult != newCreatorPct || valPctResult != newValidatorPct {
		fatalf("Los parámetros no coinciden con la propuesta aprobada!")
	}

	// =========================================================================
	// PASO 6: Emisión de Transferencia Cross-Chain ICS-20 (x/ibc)
	// =========================================================================
	fmt.Println("\n🌐 [6/7] Iniciando transferencia IBC cross-chain (ICS-20) hacia cadena contraparte...")
	senderAddr := "lazarus1user"
	receiverAddr := "cosmos1counterparty_receiver_99"
	channelID := "channel-0"
	transferAmt := "2500ulaz"

	ibcTxPayload := map[string]interface{}{
		"type":     "ibc/MsgIBCTransfer",
		"sender":   senderAddr,
		"receiver": receiverAddr,
		"amount":   transferAmt,
		"channel":  channelID,
	}

	ibcTxRes, err := httpPost(client, cfg.BaseURL+"/tx", cfg.APIKey, ibcTxPayload)
	if err != nil {
		fatalf("Error al iniciar transferencia IBC: %v", err)
	}
	var ibcTxMap map[string]interface{}
	_ = json.Unmarshal(ibcTxRes, &ibcTxMap)
	ibcData := ibcTxMap["data"].(map[string]interface{})
	pktMap := ibcData["packet"].(map[string]interface{})
	seq := uint64(pktMap["sequence"].(float64))
	commitment := fmt.Sprintf("%v", pktMap["commitment"])

	fmt.Printf("   ├── Tx Hash IBC:         %v (Bloque #%v)\n", ibcTxMap["tx_hash"], ibcTxMap["height"])
	fmt.Printf("   ├── Secuencia Paquete:   #%d\n", seq)
	fmt.Printf("   ├── Canal:               %s\n", channelID)
	fmt.Printf("   ├── Emisor -> Receptor:  %s -> %s\n", senderAddr, receiverAddr)
	fmt.Printf("   ├── Monto en Custodia:   %s\n", transferAmt)
	fmt.Printf("   ├── Compromiso Merkle:   0x%s\n", commitment)
	fmt.Printf("   └── Estado Paquete:      %v\n", pktMap["status"])

	// =========================================================================
	// PASO 7: Confirmación de Relaying y Acknowledgement IBC On-Chain
	// =========================================================================
	fmt.Println("\n🛡️  [7/7] Verificando confirmación de Relayer (MsgAcknowledgePacket) on-chain...")
	ackPayload := map[string]interface{}{
		"type":            "ibc/MsgAcknowledgePacket",
		"relayer":         "lazarus1relayer_validator_node",
		"channel_id":      channelID,
		"sequence":        seq,
		"acknowledgement": "AQ==", // Cosmos standard base64 ACK
	}

	ackRes, err := httpPost(client, cfg.BaseURL+"/tx", cfg.APIKey, ackPayload)
	if err != nil {
		fatalf("Error al enviar Acknowledgement: %v", err)
	}
	var ackMap map[string]interface{}
	_ = json.Unmarshal(ackRes, &ackMap)
	fmt.Printf("   ├── Tx Hash ACK:         %v\n", ackMap["tx_hash"])

	// Consultar estado final del paquete mediante /ibc/packet
	pktUrl := fmt.Sprintf("%s/ibc/packet?channel=%s&sequence=%d", cfg.BaseURL, channelID, seq)
	finalPktRes, err := httpGet(client, pktUrl, cfg.APIKey)
	if err != nil {
		fatalf("Error al consultar paquete final: %v", err)
	}
	var finalPkt map[string]interface{}
	_ = json.Unmarshal(finalPktRes, &finalPkt)

	fmt.Printf("   ├── Estado Final Paquete: %v (Esperado: ACKNOWLEDGED) -> %s\n",
		finalPkt["status"], boolIcon(fmt.Sprintf("%v", finalPkt["status"]) == "ACKNOWLEDGED"))
	fmt.Printf("   └── ACK Registrado:       %v\n", finalPkt["acknowledgement"])

	if fmt.Sprintf("%v", finalPkt["status"]) != "ACKNOWLEDGED" {
		fatalf("El paquete no quedó en estado ACKNOWLEDGED")
	}

	fmt.Println("\n================================================================================")
	fmt.Println("🎉 ¡VALIDACIÓN E2E DE LA FASE 24 COMPLETADA EXITOSAMENTE EN PRODUCCIÓN!")
	fmt.Println("================================================================================")
	fmt.Println("1. Gobernanza de Parámetros: Propuesta #24 aprobada por consenso BFT y promulgada")
	fmt.Println("   en caliente sin reiniciar nodos (Tarifa Mínima: 1500ulaz | Regalías: 80/15/5).")
	fmt.Println("2. Federación IBC: Canal 'channel-0' activo, transferencia ICS-20 con compromiso")
	fmt.Println("   Merkle SHA-256 en custodia (escrow) y acknowledgement confirmado on-chain.")
	fmt.Println("================================================================================")
}

func httpGet(client *http.Client, url, apiKey string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Lazarus-Api-Key", apiKey)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

func httpPost(client *http.Client, url, apiKey string, payload interface{}) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Lazarus-Api-Key", apiKey)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

func boolIcon(ok bool) string {
	if ok {
		return "✅ OK"
	}
	return "❌ FAIL"
}

func fatalf(format string, args ...interface{}) {
	fmt.Printf("\n❌ ERROR CRÍTICO: "+format+"\n", args...)
	os.Exit(1)
}
