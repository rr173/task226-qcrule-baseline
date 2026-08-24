package validation_test

import (
	"testing"

	"task226-qcrule/internal/model"
	"task226-qcrule/internal/validation"
)

func TestCheckUnit(t *testing.T) {
	if err := validation.CheckUnit("mmol/L", "mmol/L"); err != nil {
		t.Fatalf("matching units rejected: %v", err)
	}
	if err := validation.CheckUnit("mmol/L", "U/L"); err != model.ErrInvalidUnit {
		t.Fatalf("unexpected unit error: %v", err)
	}
}

func TestCheckSerialAndValue(t *testing.T) {
	for _, serial := range []string{"CTRL-001", "A12"} {
		if err := validation.CheckSerial(serial); err != nil {
			t.Fatalf("valid serial %q rejected: %v", serial, err)
		}
	}
	if validation.CheckSerial("bad serial") == nil {
		t.Fatal("invalid serial accepted")
	}
	if validation.CheckValue(5.2) != nil || validation.CheckValue(-1) == nil {
		t.Fatal("value validation boundary failed")
	}
}

func TestCheckInstrument(t *testing.T) {
	if validation.CheckInstrument("INST-1") != nil {
		t.Fatal("instrument rejected")
	}
	if validation.CheckInstrument("") != model.ErrUnknownInstrument {
		t.Fatal("empty instrument should be unknown")
	}
}
