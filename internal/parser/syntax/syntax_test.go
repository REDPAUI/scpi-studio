package syntax

import (
	"strings"
	"testing"

	"github.com/REDPAUI/scpi-studio/internal/domain/scpi"
	"github.com/REDPAUI/scpi-studio/internal/parser/layout"
)

func TestExpandCommand(t *testing.T) {
	cases := []struct {
		in, wantLong, wantShort string
	}{
		{"ACQuire:FASTAcq:PALEtte", "ACQUIRE:FASTACQ:PALETTE", "ACQ:FASTA:PALE"},
		{"ACQuire?", "ACQUIRE?", "ACQ?"},
		{"ACQuire:FASTAcq:PALEtte?", "ACQUIRE:FASTACQ:PALETTE?", "ACQ:FASTA:PALE?"},
		{"TRIGger:{A|B|B:RESET}", "TRIGGER:{A|B|B:RESET}", "TRIG:{A|B|B:RESET}"},
		{"POWer:POWer<x>:CLRESPONSE:FREQ[1-11]Val", "POWER:POWER<x>:CLRESPONSE:FREQ[1-11]Val", "POW:POW<x>:CLRESPONSE:FREQ[1-11]Val"},
		{"*IDN?", "*IDN?", "*IDN?"},
		{"DISplay:{CH<x>|Math<x>|REF<x>}:INVERTColor", "DISPLAY:{CH<x>|MATH<x>|REF<x>}:INVERTCOLOR", "DIS:{CH<x>|M<x>|REF<x>}:INVERTC"},
		{"ACQuire", "ACQUIRE", "ACQ"},
		{"ALL", "ALL", "ALL"},
	}
	for _, tc := range cases {
		long, short := ExpandCommand(tc.in)
		if long != tc.wantLong || short != tc.wantShort {
			t.Errorf("ExpandCommand(%q) = (%q, %q), want (%q, %q)", tc.in, long, short, tc.wantLong, tc.wantShort)
		}
	}
}

func TestCanonicalIDAndShortForm(t *testing.T) {
	if got := CanonicalID("ACQuire:MODe"); got != "ACQUIRE:MODE" {
		t.Errorf("CanonicalID = %q", got)
	}
	if got := CanonicalID("ACQuire?"); got != "ACQUIRE" {
		t.Errorf("CanonicalID(query) = %q", got)
	}
	if got := ShortForm("ACQuire:MODe"); got != "ACQ:MOD" {
		t.Errorf("ShortForm = %q", got)
	}
}

func TestParseFormSetAndQuery(t *testing.T) {
	form, warnings := ParseForm("ACQuire:FASTAcq:PALEtte {NORMal|TEMPerature|SPECtral|INVErted}")
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if form.Command != "ACQUIRE:FASTACQ:PALETTE" || form.ShortCommand != "ACQ:FASTA:PALE" || form.Query {
		t.Errorf("form = %+v", form)
	}
	if len(form.Parameters) != 1 {
		t.Fatalf("parameters = %+v, want 1", form.Parameters)
	}
	p := form.Parameters[0]
	if p.Name != "value" || p.Type != "enum" || len(p.Enum) != 4 || p.Enum[0].Value != "NORMal" || p.Enum[3].Value != "INVErted" {
		t.Errorf("parameter = %+v", p)
	}

	query, warnings := ParseForm("ACQuire:FASTAcq:PALEtte?")
	if len(warnings) != 0 || !query.Query || query.Command != "ACQUIRE:FASTACQ:PALETTE?" || len(query.Parameters) != 0 {
		t.Errorf("query form = %+v, warnings %v", query, warnings)
	}
}

func TestParseFormMixedPlaceholderAndEnum(t *testing.T) {
	form, _ := ParseForm("ACQuire:FASTAcq:STATE {<NR1>|OFF|ON}")
	if len(form.Parameters) != 1 {
		t.Fatalf("parameters = %+v", form.Parameters)
	}
	p := form.Parameters[0]
	if p.Name != "<NR1>" || p.Type != "NR1" {
		t.Errorf("param = %+v", p)
	}
	if len(p.Enum) != 2 || p.Enum[0].Value != "OFF" || p.Enum[1].Value != "ON" {
		t.Errorf("enum = %+v", p.Enum)
	}
}

func TestParseFormLiteralArgument(t *testing.T) {
	form, warnings := ParseForm("TRIGger:{A|B|B:RESET} SETLevel")
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if len(form.Parameters) != 1 || form.Parameters[0].Type != "enum" || form.Parameters[0].Enum[0].Value != "SETLevel" {
		t.Errorf("parameters = %+v", form.Parameters)
	}
	if form.Command != "TRIGGER:{A|B|B:RESET}" || form.ShortCommand != "TRIG:{A|B|B:RESET}" {
		t.Errorf("form = %+v", form)
	}
}

func TestParseFormMultipleArgumentsAndOptional(t *testing.T) {
	form, _ := ParseForm("MEASUrement:MEAS<x>:VALue <NR3> [<QString>]")
	if len(form.Parameters) != 2 {
		t.Fatalf("parameters = %+v", form.Parameters)
	}
	if form.Parameters[0].Type != "NR3" || form.Parameters[0].Optional {
		t.Errorf("param0 = %+v", form.Parameters[0])
	}
	if form.Parameters[1].Type != "QString" || !form.Parameters[1].Optional {
		t.Errorf("param1 = %+v", form.Parameters[1])
	}
}

func TestParseFormWarningsForOddToken(t *testing.T) {
	_, warnings := ParseForm("BAD$TOKEN {ON|OFF}")
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want 1", warnings)
	}
}

func TestParseLinesJoinsWrappedExpressions(t *testing.T) {
	mono := layout.Span{Font: "LucidaConsole", Size: 9.8, Monospace: true}
	lines := []layout.CleanLine{
		{Text: "TRIGger:{A|B}:BUS:B<x>:ARINC429A:CONDition", Spans: []layout.Span{mono}},
		{Text: "{SOW|LABel|DATa|LABELANDDATA |EOW|ERRor}", Spans: []layout.Span{mono}},
		{Text: "TRIGger:{A|B}:BUS:B<x>:ARINC429A:CONDition?", Spans: []layout.Span{mono}},
	}
	forms, warnings := ParseLines(lines)
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if len(forms) != 2 {
		t.Fatalf("forms = %d, want 2: %+v", len(forms), forms)
	}
	wantRaw := "TRIGger:{A|B}:BUS:B<x>:ARINC429A:CONDition {SOW|LABel|DATa|LABELANDDATA |EOW|ERRor}"
	if forms[0].Raw != wantRaw {
		t.Errorf("form0 raw = %q, want %q", forms[0].Raw, wantRaw)
	}
	if len(forms[0].Parameters) != 1 || len(forms[0].Parameters[0].Enum) != 6 {
		t.Errorf("form0 params = %+v", forms[0].Parameters)
	}
	if !forms[1].Query {
		t.Errorf("form1 should be query: %+v", forms[1])
	}
}

func TestParseRange(t *testing.T) {
	cases := []struct {
		text    string
		min     float64
		max     float64
		unit    string
		wantNil bool
	}{
		{"Ranges from 2 to 10240.", 2, 10240, "", false},
		{"The argument range is -8 V to +8 V.", -8, 8, "V", false},
		{"Minimum is 0.0%, maximum is 100.0% and increment is 1.0%.", 0, 100, "%", false},
		{"The minimum is 10.0%, maximum is 90.0% and increment is 0.10%.", 10, 90, "%", false},
		{"no numbers here", 0, 0, "", true},
		{"", 0, 0, "", true},
	}
	for _, tc := range cases {
		rng, unit := ParseRange(tc.text)
		if tc.wantNil {
			if rng != nil {
				t.Errorf("ParseRange(%q) = %+v, want nil", tc.text, rng)
			}
			continue
		}
		if rng == nil || rng.Min == nil || rng.Max == nil {
			t.Errorf("ParseRange(%q) = %+v, want range", tc.text, rng)
			continue
		}
		if *rng.Min != tc.min || *rng.Max != tc.max || unit != tc.unit {
			t.Errorf("ParseRange(%q) = [%v, %v] %q, want [%v, %v] %q", tc.text, *rng.Min, *rng.Max, unit, tc.min, tc.max, tc.unit)
		}
		if rng.Raw == "" {
			t.Errorf("ParseRange(%q) raw is empty", tc.text)
		}
	}
}

func TestInferResponseType(t *testing.T) {
	cases := map[string]string{
		"Returns <NR3>.":                    "NR3",
		"The query returns a string value.": "String",
		"Returns the frequency in Hertz.":   "",
		"Returns a block of data.":          "Block",
		"":                                  "",
	}
	for in, want := range cases {
		if got := InferResponseType(in); got != want {
			t.Errorf("InferResponseType(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseFormSpaceBeforeQueryMark(t *testing.T) {
	form, warnings := ParseForm("BUS:B<x>:EUSB:THRESHold ?")
	if len(warnings) != 0 || !form.Query || form.Command != "BUS:B<x>:EUSB:THRESHOLD?" || len(form.Parameters) != 0 {
		t.Fatalf("form = %+v warnings = %v", form, warnings)
	}
}

func TestParseLinesJoinsWrappedCommandToken(t *testing.T) {
	mono := layout.Span{Text: "x", Font: "LucidaConsole", Size: 9.8, Monospace: true}
	forms, warnings := ParseLines([]layout.CleanLine{
		{Text: "POWer:POWer<x>:RESUlts:ALLAcqs:", Spans: []layout.Span{mono}},
		{Text: "MAXimum? {InputPwr|TotalEfficiency}", Spans: []layout.Span{mono}},
	})
	if len(warnings) != 0 {
		t.Fatalf("warnings = %v", warnings)
	}
	if len(forms) != 1 {
		t.Fatalf("forms = %+v, want 1", forms)
	}
	f := forms[0]
	if !f.Query || f.Command != "POWER:POWER<x>:RESULTS:ALLACQS:MAXIMUM?" {
		t.Errorf("form = %+v", f)
	}
	if len(f.Parameters) != 1 || len(f.Parameters[0].Enum) != 2 {
		t.Errorf("params = %+v", f.Parameters)
	}
}

func TestParseLinesMalformedBraceDoesNotSwallowNextForm(t *testing.T) {
	mono := layout.Span{Text: "x", Font: "LucidaConsole", Size: 9.8, Monospace: true}
	forms, _ := ParseLines([]layout.CleanLine{
		{Text: "DISplay:MATHFFTView<x>:AUTOScale {OFF|ON|<NR1>", Spans: []layout.Span{mono}},
		{Text: "DISplay:MATHFFTView<x>:AUTOScale?", Spans: []layout.Span{mono}},
	})
	if len(forms) != 2 {
		t.Fatalf("forms = %+v, want 2", forms)
	}
	if !forms[1].Query || len(forms[1].Parameters) != 0 {
		t.Errorf("second form = %+v", forms[1])
	}
	if len(forms[0].Parameters) != 1 || len(forms[0].Parameters[0].Enum) != 2 {
		t.Errorf("first form params = %+v", forms[0].Parameters)
	}
}

func TestParseFormSpecialArgumentSyntax(t *testing.T) {
	cases := []struct {
		name        string
		expr        string
		wantQuery   bool
		wantParams  int
		checkFirst  func(t *testing.T, p scpi.Parameter)
		wantWarning bool
	}{
		{
			name: "quoted placeholder", expr: `MEASUrement:ADDNew "QString"`, wantParams: 1,
			checkFirst: func(t *testing.T, p scpi.Parameter) {
				if p.Type != "QString" || p.Name != "<QString>" {
					t.Errorf("param = %+v", p)
				}
			},
		},
		{
			name: "quoted literal after query", expr: `POWer:POWer<x>:RESUlts:CURRentacq:F1MAG? "harmonics"`, wantQuery: true, wantParams: 1,
			checkFirst: func(t *testing.T, p scpi.Parameter) {
				if len(p.Enum) != 1 || p.Enum[0].Value != "harmonics" {
					t.Errorf("param = %+v", p)
				}
			},
		},
		{
			name: "comma separated arguments", expr: `FILESystem:COPy {<source_file_path>,<destination_file_path>}`, wantParams: 2,
			checkFirst: func(t *testing.T, p scpi.Parameter) {
				if p.Type != "source_file_path" {
					t.Errorf("param = %+v", p)
				}
			},
		},
		{
			name: "comma list syntax", expr: `ALIas:DEFine <QString><,>{<QString>|<Block>}`, wantParams: 1,
			checkFirst: func(t *testing.T, p scpi.Parameter) {
				if p.Type != "QString" {
					t.Errorf("param = %+v", p)
				}
			},
		},
		{
			name: "curly quoted list", expr: `VISual:AREA<x>:VERTICES “<NR3>, <NR3>, ... [,<NR3>, <NR3>, ...]”`, wantParams: 1,
			checkFirst: func(t *testing.T, p scpi.Parameter) {
				if p.Type != "String" {
					t.Errorf("param = %+v", p)
				}
			},
		},
		{
			name: "missing separator between options", expr: `POWer:POWer<x>:POWERQUALITY:CCYCles {ON | OFF 1 | 0}`, wantParams: 1,
			checkFirst: func(t *testing.T, p scpi.Parameter) {
				if len(p.Enum) != 4 {
					t.Errorf("enum = %+v", p.Enum)
				}
			},
		},
		{
			name: "indexed mnemonic with bracket suffix", expr: `SAVe:WAVEform {CH<x>[_DALL|_SV_NORMal]|MATH<x>|ALL},<QString>`, wantParams: 2,
			checkFirst: func(t *testing.T, p scpi.Parameter) {
				if len(p.Enum) != 3 || p.Enum[0].Value != "CH<x>[_DALL|_SV_NORMal]" {
					t.Errorf("param = %+v", p)
				}
			},
		},
		{
			name: "malformed placeholder typo", expr: `BUS:B<x>:AUTOETHERnet:SOUrce {CH<x>|MATH<x>|REF<x<>}`, wantParams: 1,
			checkFirst: func(t *testing.T, p scpi.Parameter) {
				if len(p.Enum) != 3 {
					t.Errorf("enum = %+v", p.Enum)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			form, warnings := ParseForm(tc.expr)
			if tc.wantWarning != (len(warnings) > 0) {
				t.Fatalf("warnings = %v, wantWarning=%v", warnings, tc.wantWarning)
			}
			if form.Query != tc.wantQuery {
				t.Errorf("Query = %v, want %v", form.Query, tc.wantQuery)
			}
			if len(form.Parameters) != tc.wantParams {
				t.Fatalf("params = %+v, want %d", form.Parameters, tc.wantParams)
			}
			if tc.checkFirst != nil {
				tc.checkFirst(t, form.Parameters[0])
			}
		})
	}
}

func TestParseRangeOverflowIsRejected(t *testing.T) {
	huge := strings.Repeat("9", 400)
	if rng, unit := ParseRange("Ranges from " + huge + " to 5"); rng != nil || unit != "" {
		t.Fatalf("ParseRange(overflow) = %+v, %q; want nil", rng, unit)
	}
}

func TestNormalizeUnitCases(t *testing.T) {
	cases := map[string]string{
		"":           "",
		"  V ":       "V",
		"volt":       "V",
		"VOLTS":      "V",
		"mv":         "mV",
		"a":          "A",
		"amp":        "A",
		"amps":       "A",
		"ampere":     "A",
		"amperes":    "A",
		"ma":         "mA",
		"hz":         "Hz",
		"hertz":      "Hz",
		"khz":        "kHz",
		"mhz":        "MHz",
		"ghz":        "GHz",
		"s":          "s",
		"sec":        "s",
		"secs":       "s",
		"second":     "s",
		"seconds":    "s",
		"ms":         "ms",
		"us":         "us",
		"ns":         "ns",
		"%":          "%",
		"percent":    "%",
		"percentage": "%",
		"db":         "dB",
		"dbm":        "dBm",
		"w":          "W",
		"watt":       "W",
		"watts":      "W",
		"degree":     "°",
		"degrees":    "°",
		"furlong":    "furlong",
		"customUnit": "customUnit",
	}
	for in, want := range cases {
		if got := normalizeUnit(in); got != want {
			t.Errorf("normalizeUnit(%q) = %q, want %q", in, got, want)
		}
	}
	if _, unit := ParseRange("Ranges from 1 mV to 5 mV"); unit != "mV" {
		t.Errorf("ParseRange unit = %q, want mV", unit)
	}
	if rng, unit := ParseRange("from 0 dBm to 10 dBm"); rng == nil || unit != "dBm" {
		t.Errorf("ParseRange dBm = %+v, %q", rng, unit)
	}
}

func TestInferUnitFromDescription(t *testing.T) {
	cases := map[string]string{
		"specifies a percentage.":           "%",
		"specifies the level in volts.":     "V",
		"specifies the current in amperes.": "A",
		"specifies the frequency in hertz.": "Hz",
		"specifies the delay in seconds.":   "s",
		"specifies a plain value.":          "",
	}
	for in, want := range cases {
		if got := inferUnitFromDescription(in); got != want {
			t.Errorf("inferUnitFromDescription(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestInferResponseTypeVariants(t *testing.T) {
	cases := map[string]string{
		"Returns true or false.":     "Boolean",
		"Returns an integer count.":  "Integer",
		"Returns a numeric reading.": "Numeric",
		"Returns the value.":         "Numeric",
		"Returns a boolean flag.":    "Boolean",
	}
	for in, want := range cases {
		if got := InferResponseType(in); got != want {
			t.Errorf("InferResponseType(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPlaceholderTypeVariants(t *testing.T) {
	form, warnings := ParseForm("MEAS:VAL {<NR2>|<NRa>|<NRb>}")
	if len(warnings) != 0 || len(form.Parameters) != 1 {
		t.Fatalf("form = %+v warnings = %v", form, warnings)
	}
	p := form.Parameters[0]
	if p.Type != "NR2|NRa|NRb" {
		t.Errorf("Type = %q, want NR2|NRa|NRb", p.Type)
	}
	if p.Name != "<NR2>|<NRa>|<NRb>" {
		t.Errorf("Name = %q", p.Name)
	}
	form, _ = ParseForm("MEAS:VAL {<NRf>|<QString>}")
	if len(form.Parameters) != 1 || form.Parameters[0].Type != "NRf|QString" {
		t.Errorf("parameters = %+v", form.Parameters)
	}
}

func TestExpandCommandDeepNestingAndOptional(t *testing.T) {
	deep := strings.Repeat("{", 64) + "A" + strings.Repeat("}", 64)
	long, short := ExpandCommand(deep)
	if long == "" || short == "" {
		t.Fatal("ExpandCommand(deep) returned empty result")
	}
	long, short = ExpandCommand("TRIGger[:SENSe]:VOLTage")
	if long != "TRIGGER[:SENSE]:VOLTAGE" || short != "TRIG[:SENS]:VOLT" {
		t.Fatalf("ExpandCommand(optional) = (%q, %q)", long, short)
	}
}

func TestParseFormEmptyExpression(t *testing.T) {
	form, warnings := ParseForm("   ")
	if len(warnings) != 1 || !strings.Contains(warnings[0], "empty syntax expression") {
		t.Fatalf("form = %+v warnings = %v", form, warnings)
	}
}

func TestParseFormNestedBraceOption(t *testing.T) {
	form, warnings := ParseForm("TRIGger:A {ON|{EDGE|PULSe}}")
	if len(warnings) != 0 || len(form.Parameters) != 1 {
		t.Fatalf("form = %+v warnings = %v", form, warnings)
	}
	p := form.Parameters[0]
	if p.Name != "value" || p.Type != "enum" || len(p.Enum) != 3 {
		t.Errorf("param = %+v", p)
	}
}

func TestParseFormPlaceholderListAndBlockQuoted(t *testing.T) {
	form, warnings := ParseForm("DATa:SOUrce <wfm>[<,><wfm>]")
	if len(warnings) != 0 || len(form.Parameters) != 1 || form.Parameters[0].Type != "wfm" || form.Parameters[0].Name != "<wfm>" {
		t.Errorf("placeholder list form = %+v warnings = %v", form, warnings)
	}
	form, warnings = ParseForm(`MEAS:VAL "Block"`)
	if len(warnings) != 0 || len(form.Parameters) != 1 || form.Parameters[0].Type != "Block" {
		t.Errorf("block quoted form = %+v warnings = %v", form, warnings)
	}
}

func TestParseFormMalformedOptionWarns(t *testing.T) {
	form, warnings := ParseForm("SEARCH:WHEn {OCCURS|EQual}NOTEQual")
	if len(warnings) != 1 || len(form.Parameters) != 1 {
		t.Fatalf("form = %+v warnings = %v", form, warnings)
	}
}

func TestEnrichParametersCaseInsensitiveAndCandidates(t *testing.T) {
	mono := layout.Span{Text: "x", Font: "LucidaConsole", Size: 9.8, Monospace: true}
	times := layout.Span{Text: "x", Font: "TimesNewRoman", Size: 11}
	lines := []layout.CleanLine{
		{Text: "normal lowercase description", Spans: []layout.Span{mono, times}},
		{Text: "<QString> quoted name.", Spans: []layout.Span{mono, times}},
	}
	params := []scpi.Parameter{
		{Name: "value", Type: "enum", Enum: []scpi.EnumValue{{Value: "NORMal"}}},
		{Name: "<NR1>|<QString>", Type: "NR1|QString"},
	}
	out := EnrichParameters(params, lines)
	if out[0].Enum[0].Description != "lowercase description" {
		t.Errorf("case-insensitive enum desc = %q", out[0].Enum[0].Description)
	}
	if out[1].Description != "quoted name." {
		t.Errorf("candidate placeholder desc = %q", out[1].Description)
	}
}

func TestEnrichParametersRangeOnlyFirstNumeric(t *testing.T) {
	times := layout.Span{Text: "x", Font: "TimesNewRoman", Size: 11}
	out := EnrichParameters([]scpi.Parameter{
		{Name: "value", Type: "enum", Enum: []scpi.EnumValue{{Value: "ON"}}},
		{Name: "<NR1>", Type: "NR1"},
		{Name: "<NR2>", Type: "NR2"},
	}, []layout.CleanLine{{Text: "Ranges from 1 to 5.", Spans: []layout.Span{times}}})
	if out[0].Range != nil {
		t.Errorf("enum param got range: %+v", out[0].Range)
	}
	if out[1].Range == nil || *out[1].Range.Min != 1 || *out[1].Range.Max != 5 {
		t.Errorf("first numeric param range = %+v", out[1].Range)
	}
	if out[2].Range != nil {
		t.Errorf("second numeric param should not share range: %+v", out[2].Range)
	}
}

func TestEnrichParametersEmpty(t *testing.T) {
	if got := EnrichParameters(nil, nil); len(got) != 0 {
		t.Fatalf("EnrichParameters(nil) = %+v", got)
	}
}

func TestLeadingArgKeyEdgeCases(t *testing.T) {
	mono := layout.Span{Text: "x", Font: "LucidaConsole", Size: 9.8, Monospace: true}
	times := layout.Span{Text: "x", Font: "TimesNewRoman", Size: 11}
	cases := []struct {
		line   layout.CleanLine
		wantOK bool
	}{
		{layout.CleanLine{}, false},
		{layout.CleanLine{Text: "no spans"}, false},
		{layout.CleanLine{Text: "KEY value", Spans: []layout.Span{{Text: "", Monospace: false}, times}}, false},
		{layout.CleanLine{Text: "   ", Spans: []layout.Span{mono}}, false},
		{layout.CleanLine{Text: "BAD$ value", Spans: []layout.Span{mono}}, false},
		{layout.CleanLine{Text: "KEY", Spans: []layout.Span{mono}}, true},
	}
	for i, tc := range cases {
		_, _, ok := leadingArgKey(tc.line)
		if ok != tc.wantOK {
			t.Errorf("case %d leadingArgKey() ok = %v, want %v", i, ok, tc.wantOK)
		}
	}
}

func TestSyntaxHelperEdgeCases(t *testing.T) {
	if endsWithContinuation("   ") {
		t.Error("endsWithContinuation(blank) = true")
	}
	if !looksLikeFullCommand("*IDN?") || !looksLikeFullCommand("A:B ?") || looksLikeFullCommand("ON") {
		t.Error("looksLikeFullCommand edge case failed")
	}
	if hasUnclosedGroup("   ") || hasUnclosedGroup("{A]") || !hasUnclosedGroup("{A|") {
		t.Error("hasUnclosedGroup edge case failed")
	}
	if startsNewForm(",x") || startsNewForm("\u201cquoted\u201d") || !startsNewForm("ON") {
		t.Error("startsNewForm edge case failed")
	}
	if isPlainLiteral("") || isPlainLiteral("a b") || isPlainLiteral("a|b") || !isPlainLiteral("CH<x>") {
		t.Error("isPlainLiteral edge case failed")
	}
	if got := findMatchingClose("abc", 0); got != -1 {
		t.Errorf("findMatchingClose(no open) = %d, want -1", got)
	}
	if got := findMatchingClose("[a[b]]", 0); got != 5 {
		t.Errorf("findMatchingClose(nested) = %d, want 5", got)
	}
	if got := findMatchingClose("{a", 0); got != -1 {
		t.Errorf("findMatchingClose(unclosed) = %d, want -1", got)
	}
	if _, ok := unquoteLiteral("plain"); ok {
		t.Error("unquoteLiteral(plain) = true, want false")
	}
	long, short := expandFragmentDepth(strings.Repeat("{", 40)+"A"+strings.Repeat("}", 40), maxExpansionDepth+1)
	if long == "" || short == "" {
		t.Error("expandFragmentDepth at limit returned empty")
	}
	long, short = ExpandCommand("ACQuire:FASTAcq[:SENSe]{ON|OFF}")
	if long != "ACQUIRE:FASTACQ[:SENSE]{ON|OFF}" || short != "ACQ:FASTA[:SENS]{ON|OFF}" {
		t.Errorf("ExpandCommand(suffix groups) = (%q, %q)", long, short)
	}
}

func TestParseFormDedupesAndSkipsEmptyQuoted(t *testing.T) {
	form, warnings := ParseForm("MEAS:VAL {ON|ON}")
	if len(warnings) != 0 || len(form.Parameters) != 1 || len(form.Parameters[0].Enum) != 1 {
		t.Errorf("duplicate options form = %+v warnings = %v", form, warnings)
	}
	form, warnings = ParseForm(`MEAS:VAL ""`)
	if len(warnings) != 0 || len(form.Parameters) != 1 || form.Parameters[0].Type != "String" {
		t.Errorf("empty quoted form = %+v warnings = %v", form, warnings)
	}
	form, warnings = ParseForm("MEAS:VAL {<NR1>|<NR1>}")
	if len(warnings) != 0 || len(form.Parameters) != 1 ||
		form.Parameters[0].Type != "NR1" || form.Parameters[0].Name != "<NR1>" {
		t.Errorf("duplicate placeholders form = %+v warnings = %v", form, warnings)
	}
}

func TestParseArgumentGroupNestedPlaceholder(t *testing.T) {
	form, warnings := ParseForm("MEAS:VAL {{<NR1>}}")
	if len(warnings) != 0 || len(form.Parameters) != 1 {
		t.Fatalf("form = %+v warnings = %v", form, warnings)
	}
	p := form.Parameters[0]
	if p.Name != "<NR1>" || p.Type != "NR1" {
		t.Errorf("nested placeholder param = %+v", p)
	}
}

func TestEnrichParameters(t *testing.T) {
	mono := layout.Span{Text: "x", Font: "LucidaConsole", Size: 9.8, Monospace: true}
	times := layout.Span{Text: "x", Font: "TimesNewRoman", Size: 11}
	argLines := []layout.CleanLine{
		{Text: "NORMal colors traces according to their channel.", Spans: []layout.Span{mono, times}},
		{Text: "This is the default color palette.", Spans: []layout.Span{times}},
		{Text: "TEMPerature colors all traces using a multicolored palette.", Spans: []layout.Span{mono, times}},
	}
	in := []scpi.Parameter{{
		Name: "value", Type: "enum",
		Enum: []scpi.EnumValue{{Value: "NORMal"}, {Value: "TEMPerature"}, {Value: "INVErted"}},
	}}
	out := EnrichParameters(in, argLines)
	if len(out) != 1 {
		t.Fatalf("out = %+v", out)
	}
	if got := out[0].Enum[0].Description; got != "colors traces according to their channel. This is the default color palette." {
		t.Errorf("NORMal description = %q", got)
	}
	if got := out[0].Enum[1].Description; got != "colors all traces using a multicolored palette." {
		t.Errorf("TEMPerature description = %q", got)
	}
	if got := out[0].Enum[2].Description; got != "" {
		t.Errorf("INVErted description = %q, want empty", got)
	}
	if in[0].Enum[0].Description != "" {
		t.Error("EnrichParameters mutated its input")
	}
}

func TestEnrichParametersNumericRangeAndDescription(t *testing.T) {
	mono := layout.Span{Text: "x", Font: "LucidaConsole", Size: 9.8, Monospace: true}
	times := layout.Span{Text: "x", Font: "TimesNewRoman", Size: 11}
	params := []scpi.Parameter{
		{Name: "value", Type: "enum", Enum: []scpi.EnumValue{{Value: "SETLevel"}}},
		{Name: "<NR1>", Type: "NR1"},
	}
	out := EnrichParameters(params, []layout.CleanLine{
		{Text: "SETLevel sets the trigger level to 50% of the range.", Spans: []layout.Span{mono, times}},
		{Text: "<NR1> = 0 disables FASTAcq; any other value turns this feature on.", Spans: []layout.Span{mono, times}},
		{Text: "Ranges from 2 to 10240.", Spans: []layout.Span{times}},
	})
	if out[0].Enum[0].Description != "sets the trigger level to 50% of the range." {
		t.Errorf("enum description = %q", out[0].Enum[0].Description)
	}
	if !strings.HasPrefix(out[1].Description, "0 disables FASTAcq; any other value turns this feature on.") {
		t.Errorf("NR1 description = %q", out[1].Description)
	}
	if out[1].Range == nil || *out[1].Range.Min != 2 || *out[1].Range.Max != 10240 {
		t.Errorf("NR1 range = %+v", out[1].Range)
	}
	if out[0].Range != nil {
		t.Errorf("enum parameter should not get a numeric range: %+v", out[0].Range)
	}
}

func TestEnrichParametersUnitFromDescription(t *testing.T) {
	mono := layout.Span{Text: "x", Font: "LucidaConsole", Size: 9.8, Monospace: true}
	times := layout.Span{Text: "x", Font: "TimesNewRoman", Size: 11}
	out := EnrichParameters([]scpi.Parameter{{Name: "<NR3>", Type: "NR3"}}, []layout.CleanLine{
		{Text: "<NR3> specifies the level in volts.", Spans: []layout.Span{mono, times}},
	})
	if out[0].Unit != "V" {
		t.Errorf("Unit = %q, want V", out[0].Unit)
	}
}
