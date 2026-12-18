package normalize

import (
	"testing"

	"github.com/REDPAUI/scpi-studio/internal/domain/scpi"
)

func TestNormalizeSetsIDsAndDetectsDuplicates(t *testing.T) {
	in := []scpi.CommandSpec{
		{
			Name: "ACQuire:MODe", Source: scpi.Source{Page: 157},
			Syntax: []scpi.SyntaxForm{{Raw: "ACQuire:MODe {SAMple|AVErage}"}},
		},
		{
			Name: "ACQuire:MODe", Source: scpi.Source{Page: 200},
			Syntax: []scpi.SyntaxForm{{Raw: "ACQuire:MODe {SAMple|AVErage}"}},
		},
		{
			Name: "TRIGger:A?", QueryOnly: true, Source: scpi.Source{Page: 300},
			Syntax: []scpi.SyntaxForm{{Raw: "TRIGger:A?"}},
		},
		{
			Name: "TRIGger:A", Source: scpi.Source{Page: 301},
			Syntax: []scpi.SyntaxForm{{Raw: "TRIGger:A {ON|OFF}"}},
		},
	}
	out, dups := Normalize(in)
	if out[0].ID != "ACQUIRE:MODE" || out[0].ShortName != "ACQ:MOD" {
		t.Errorf("out0 = %+v", out[0])
	}
	if out[2].ID != "TRIGGER:A" || out[3].ID != "TRIGGER:A" {
		t.Errorf("IDs = %q, %q", out[2].ID, out[3].ID)
	}
	if len(dups) != 2 {
		t.Fatalf("duplicates = %+v, want 2", dups)
	}
	if dups[0].ID != "ACQUIRE:MODE" || dups[0].Conflict || len(dups[0].Pages) != 2 || dups[0].Pages[0] != 157 {
		t.Errorf("dup0 = %+v", dups[0])
	}
	if dups[1].ID != "TRIGGER:A" || !dups[1].Conflict {
		t.Errorf("dup1 = %+v, want conflict", dups[1])
	}
}

func TestNormalizePreservesExistingID(t *testing.T) {
	out, dups := Normalize([]scpi.CommandSpec{{ID: "CUSTOM:ID", Name: "ACQuire:MODe"}})
	if len(dups) != 0 || out[0].ID != "CUSTOM:ID" {
		t.Fatalf("out=%+v dups=%+v", out, dups)
	}
}

func TestSyntaxSignature(t *testing.T) {
	cmd := scpi.CommandSpec{Syntax: []scpi.SyntaxForm{{Raw: "A?"}, {Raw: "A {ON|OFF}"}}}
	if got := SyntaxSignature(cmd); got != "A?;A {ON|OFF};" {
		t.Errorf("SyntaxSignature = %q", got)
	}
}

func TestNormalizeDetectsFlagAndSyntaxCountConflicts(t *testing.T) {
	in := []scpi.CommandSpec{
		{Name: "ACQuire:MODe", Source: scpi.Source{Page: 10}, Syntax: []scpi.SyntaxForm{{Raw: "ACQuire:MODe {ON|OFF}"}}},
		{Name: "ACQuire:MODe", NoQueryForm: true, Source: scpi.Source{Page: 11}, Syntax: []scpi.SyntaxForm{{Raw: "ACQuire:MODe {ON|OFF}"}}},
		{Name: "TRIGger:A", Source: scpi.Source{Page: 20}, Syntax: []scpi.SyntaxForm{{Raw: "TRIGger:A {ON|OFF}"}}},
		{Name: "TRIGger:A", Source: scpi.Source{Page: 21}, Syntax: []scpi.SyntaxForm{{Raw: "TRIGger:A {ON|OFF}"}, {Raw: "TRIGger:A?"}}},
	}
	_, dups := Normalize(in)
	if len(dups) != 2 {
		t.Fatalf("duplicates = %+v, want 2", dups)
	}
	if !dups[0].Conflict || dups[0].Pages[1] != 11 {
		t.Errorf("dup0 = %+v, want flag conflict", dups[0])
	}
	if !dups[1].Conflict || dups[1].Pages[1] != 21 {
		t.Errorf("dup1 = %+v, want syntax count conflict", dups[1])
	}
}
