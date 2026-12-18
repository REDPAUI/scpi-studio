package integration_test

import (
	"context"
	"testing"

	"github.com/REDPAUI/scpi-studio/internal/domain/instrument"
	"github.com/REDPAUI/scpi-studio/tests/mocks/instrumentmock"
)

func TestMockTransportSatisfiesTransportContract(t *testing.T) {
	mock := instrumentmock.New()
	mock.OnQuery("*IDN?", "Mock,Scope,0,1.0")
	var tr instrument.Transport = mock

	ctx := context.Background()
	if err := tr.Open(ctx); err != nil {
		t.Fatalf("Open() = %v", err)
	}
	defer tr.Close()

	if err := tr.Write(ctx, ":CHAN1:SCALE 1.0"); err != nil {
		t.Fatalf("Write() = %v", err)
	}
	idn, err := tr.Query(ctx, "*IDN?")
	if err != nil {
		t.Fatalf("Query() = %v", err)
	}
	if idn != "Mock,Scope,0,1.0" {
		t.Fatalf("Query(*IDN?) = %q, want Mock,Scope,0,1.0", idn)
	}
}
