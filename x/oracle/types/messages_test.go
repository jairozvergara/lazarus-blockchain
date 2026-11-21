package types

import (
	"testing"
)

func TestQ32Conversion(t *testing.T) {
	val := 42.5
	q := FloatToQ32(val)
	back := Q32ToFloat(q)

	if back < 42.49 || back > 42.51 {
		t.Fatalf("Esperado ~42.5, obtenido: %f", back)
	}

	parsed, err := ParseValueToQ32("123.456")
	if err != nil {
		t.Fatalf("Error al parsear: %v", err)
	}
	f := Q32ToFloat(parsed)
	if f < 123.45 || f > 123.46 {
		t.Fatalf("Esperado ~123.456, obtenido: %f", f)
	}
}

func TestDeterministicMedian(t *testing.T) {
	values := []int64{10, 50, 20, 40, 30}
	med := DeterministicMedian(values)
	if med != 30 {
		t.Fatalf("Esperada mediana 30, obtenida: %d", med)
	}

	evenValues := []int64{10, 20, 30, 40}
	evenMed := DeterministicMedian(evenValues)
	if evenMed != 25 {
		t.Fatalf("Esperada mediana 25, obtenida: %d", evenMed)
	}
}

func TestMsgValidation(t *testing.T) {
	msg := NewMsgSubmitFeedData("loss-feed", "lazarus1validator", 1000, "safetensors-v1")
	if err := msg.ValidateBasic(); err != nil {
		t.Fatalf("Validación falló: %v", err)
	}

	invalidMsg := NewMsgSubmitFeedData("", "lazarus1validator", 1000, "safetensors-v1")
	if err := invalidMsg.ValidateBasic(); err == nil {
		t.Fatalf("Debió fallar con feed_id vacío")
	}

	regMsg := NewMsgRegisterFeed("accuracy-01", "Model Accuracy", "Measures deterministic test accuracy", "accuracy", "lazarus1creator")
	if err := regMsg.ValidateBasic(); err != nil {
		t.Fatalf("Validación de registro falló: %v", err)
	}
}
