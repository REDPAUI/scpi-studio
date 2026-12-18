package integration_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/REDPAUI/scpi-studio/internal/adapter/pdf/mupdf"
	"github.com/REDPAUI/scpi-studio/internal/domain/scpi"
	"github.com/REDPAUI/scpi-studio/internal/parser"
)

const sampleManual = "../fixtures/manuals/MSO-Programmer-Manual-077130513.pdf"

func findCommand(cmds []scpi.CommandSpec, id string) *scpi.CommandSpec {
	for i := range cmds {
		if cmds[i].ID == id {
			return &cmds[i]
		}
	}
	return nil
}

func TestParseSampleTektronixManual(t *testing.T) {
	doc, err := mupdf.New().Extract(context.Background(), sampleManual)
	if errors.Is(err, mupdf.ErrUnavailable) {
		t.Skip("MuPDF runtime unavailable in this build")
	}
	if err != nil {
		t.Fatalf("extract sample manual: %v", err)
	}

	res := parser.ParseDocument(doc, parser.Options{
		Manual: "MSO-Programmer-Manual-077130513.pdf",
		Rules:  parser.DefaultRules(),
	})
	if res.PageCount != 1770 {
		t.Fatalf("PageCount = %d, want 1770", res.PageCount)
	}
	if len(res.Commands) != 2429 {
		t.Fatalf("Commands = %d, want 2429", len(res.Commands))
	}
	if len(res.Duplicates) != 2 {
		t.Fatalf("Duplicates = %+v, want 2 conflicting duplicates", res.Duplicates)
	}
	for _, dup := range res.Duplicates {
		if !dup.Conflict {
			t.Errorf("duplicate %s should be flagged as conflict", dup.ID)
		}
	}
	if len(res.Issues) != 1 {
		t.Fatalf("Issues = %+v, want 1 malformed manual expression", res.Issues)
	}
	if res.Issues[0].Command != "SEARCH:SEARCH<x>:TRIGger:A:RUNT:WHEn" {
		t.Errorf("issue command = %q", res.Issues[0].Command)
	}

	palette := findCommand(res.Commands, "ACQUIRE:FASTACQ:PALETTE")
	if palette == nil {
		t.Fatal("ACQUIRE:FASTACQ:PALETTE not parsed")
	}
	if palette.ShortName != "ACQ:FASTA:PALE" || palette.Group != "Acquisition" {
		t.Errorf("palette header = %+v", palette)
	}
	if len(palette.Syntax) != 2 || palette.Syntax[0].Query || !palette.Syntax[1].Query {
		t.Errorf("palette syntax = %+v", palette.Syntax)
	}
	if len(palette.Parameters) != 1 || len(palette.Parameters[0].Enum) != 4 {
		t.Fatalf("palette parameters = %+v", palette.Parameters)
	}
	if palette.Parameters[0].Enum[0].Description == "" {
		t.Error("palette enum NORMal description was not extracted")
	}
	if palette.Source.Page != 155 {
		t.Errorf("palette source page = %d, want 155", palette.Source.Page)
	}

	state := findCommand(res.Commands, "ACQUIRE:FASTACQ:STATE")
	if state == nil || len(state.Parameters) != 1 || state.Parameters[0].Type != "NR1" {
		t.Fatalf("ACQUIRE:FASTACQ:STATE = %+v", state)
	}
	if state.Parameters[0].Description == "" {
		t.Error("FASTAcq:STATE <NR1> description missing")
	}

	acquire := findCommand(res.Commands, "ACQUIRE")
	if acquire == nil || !acquire.QueryOnly || len(acquire.Examples) != 1 {
		t.Errorf("ACQUIRE = %+v", acquire)
	}

	f1mag := findCommand(res.Commands, "POWER:POWER<x>:RESULTS:CURRENTACQ:F1MAG")
	if f1mag == nil || !strings.Contains(f1mag.Description, "first harmonics magnitude") ||
		len(f1mag.Parameters) != 1 || f1mag.Parameters[0].Enum[0].Value != "harmonics" {
		t.Errorf("F1MAG = %+v", f1mag)
	}

	oneOver := findCommand(res.Commands, "DISPLAY:WAVEVIEW<x>:CURSOR:CURSOR<x>:ONEOVERDELTATVALUE")
	if oneOver == nil || !oneOver.QueryOnly || oneOver.Source.Page != 511 || oneOver.Returns == "" {
		t.Errorf("ONEOVERDELTATVALUE = %+v", oneOver)
	}

	trigger := findCommand(res.Commands, "TRIGGER:{A|B|B:RESET}")
	if trigger == nil || len(trigger.Parameters) != 1 || trigger.Parameters[0].Enum[0].Value != "SETLevel" {
		t.Errorf("TRIGGER:{A|B|B:RESET} = %+v", trigger)
	}

	check := findCommand(res.Commands, "CH<x>:PROBE:STATUS")
	if check != nil && !hasQueryForm(check) {
		t.Errorf("CH<x>:PROBE:STATus? should expose a query form: %+v", check.Syntax)
	}
}

func hasQueryForm(cmd *scpi.CommandSpec) bool {
	for _, f := range cmd.Syntax {
		if f.Query {
			return true
		}
	}
	return false
}
