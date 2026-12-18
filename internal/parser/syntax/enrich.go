package syntax

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/REDPAUI/scpi-studio/internal/domain/scpi"
	"github.com/REDPAUI/scpi-studio/internal/parser/layout"
)

var (
	rangeFromRe   = regexp.MustCompile(`(?i)ranges?\s+from\s+([+-]?\d+(?:\.\d+)?)\s*([A-Za-z%°/µ]*)\s+to\s+([+-]?\d+(?:\.\d+)?)\s*([A-Za-z%°/µ]*)`)
	rangeIsRe     = regexp.MustCompile(`(?i)range\s+(?:is|of)\s+([+-]?\d+(?:\.\d+)?)\s*([A-Za-z%°/µ]*)\s+to\s+([+-]?\d+(?:\.\d+)?)\s*([A-Za-z%°/µ]*)`)
	rangeMinMaxRe = regexp.MustCompile(`(?i)minimum(?:\s+is|\s+of)?\s+([+-]?\d+(?:\.\d+)?)\s*([A-Za-z%°/µ]*)[^.]{0,200}?maximum(?:\s+is|\s+of)?\s+([+-]?\d+(?:\.\d+)?)\s*([A-Za-z%°/µ]*)`)
	rangeBareRe   = regexp.MustCompile(`(?i)\bfrom\s+([+-]?\d+(?:\.\d+)?)\s*([A-Za-z%°/µ]*)\s+to\s+([+-]?\d+(?:\.\d+)?)\s*([A-Za-z%°/µ]*)`)
	responseTagRe = regexp.MustCompile(`<([^<>]+)>`)
	argKeyRe      = regexp.MustCompile(`^(<[^<>]+>|[A-Za-z0-9_.+\-]+)$`)
	unitPercentRe = regexp.MustCompile(`(?i)\b(?:in percent|as a percentage|percent|percentage)\b`)
	unitVoltRe    = regexp.MustCompile(`(?i)\bin volts?\b`)
	unitAmpRe     = regexp.MustCompile(`(?i)\bin amperes?\b`)
	unitHertzRe   = regexp.MustCompile(`(?i)\bin hertz\b`)
	unitSecondRe  = regexp.MustCompile(`(?i)\bin seconds?\b`)
)

// ParseRange extracts a numeric range and unit from argument documentation.
func ParseRange(text string) (*scpi.Range, string) {
	if strings.TrimSpace(text) == "" {
		return nil, ""
	}
	patterns := []*regexp.Regexp{rangeMinMaxRe, rangeFromRe, rangeIsRe, rangeBareRe}
	for _, re := range patterns {
		m := re.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		min, err1 := strconv.ParseFloat(strings.TrimPrefix(m[1], "+"), 64)
		max, err2 := strconv.ParseFloat(strings.TrimPrefix(m[3], "+"), 64)
		if err1 != nil || err2 != nil {
			continue
		}
		rng := &scpi.Range{Min: &min, Max: &max, Raw: m[0]}
		unit := normalizeUnit(m[2])
		if unit == "" {
			unit = normalizeUnit(m[4])
		}
		return rng, unit
	}
	return nil, ""
}

func normalizeUnit(unit string) string {
	unit = strings.TrimSpace(unit)
	switch strings.ToLower(unit) {
	case "":
		return ""
	case "v", "volt", "volts":
		return "V"
	case "mv":
		return "mV"
	case "a", "amp", "amps", "ampere", "amperes":
		return "A"
	case "ma":
		return "mA"
	case "hz", "hertz":
		return "Hz"
	case "khz":
		return "kHz"
	case "mhz":
		return "MHz"
	case "ghz":
		return "GHz"
	case "s", "sec", "secs", "second", "seconds":
		return "s"
	case "ms":
		return "ms"
	case "us":
		return "us"
	case "ns":
		return "ns"
	case "%", "percent", "percentage":
		return "%"
	case "db":
		return "dB"
	case "dbm":
		return "dBm"
	case "w", "watt", "watts":
		return "W"
	case "degree", "degrees":
		return "°"
	default:
		return unit
	}
}

func inferUnitFromDescription(desc string) string {
	switch {
	case unitPercentRe.MatchString(desc):
		return "%"
	case unitVoltRe.MatchString(desc):
		return "V"
	case unitAmpRe.MatchString(desc):
		return "A"
	case unitHertzRe.MatchString(desc):
		return "Hz"
	case unitSecondRe.MatchString(desc):
		return "s"
	default:
		return ""
	}
}

// InferResponseType derives a coarse response type from a Returns section text.
func InferResponseType(returns string) string {
	returns = strings.TrimSpace(returns)
	if returns == "" {
		return ""
	}
	if m := responseTagRe.FindStringSubmatch(returns); m != nil {
		return normalizePlaceholderType(strings.TrimSpace(m[1]))
	}
	lower := strings.ToLower(returns)
	switch {
	case strings.Contains(lower, "string"):
		return "String"
	case strings.Contains(lower, "block"):
		return "Block"
	case strings.Contains(lower, "boolean") || strings.Contains(lower, "true or false"):
		return "Boolean"
	case strings.Contains(lower, "integer"):
		return "Integer"
	case strings.Contains(lower, "number") || strings.Contains(lower, "numeric") || strings.Contains(lower, "value"):
		return "Numeric"
	default:
		return ""
	}
}

type argEntry struct {
	key         string
	description string
}

// EnrichParameters attaches argument descriptions, enum descriptions, ranges
// and units found in the Arguments section to parsed syntax parameters.
func EnrichParameters(params []scpi.Parameter, argLines []layout.CleanLine) []scpi.Parameter {
	if len(params) == 0 {
		return params
	}
	entries := parseArgEntries(argLines)
	descByKey := make(map[string]string, len(entries))
	lowerByKey := make(map[string]string, len(entries))
	for _, e := range entries {
		if _, exists := descByKey[e.key]; !exists {
			descByKey[e.key] = e.description
		}
		lowerKey := strings.ToLower(e.key)
		if _, exists := lowerByKey[lowerKey]; !exists {
			lowerByKey[lowerKey] = e.description
		}
	}
	lookup := func(key string) string {
		if d, ok := descByKey[key]; ok {
			return d
		}
		return lowerByKey[strings.ToLower(key)]
	}

	rawArgs := make([]string, 0, len(argLines))
	for _, l := range argLines {
		rawArgs = append(rawArgs, l.Text)
	}
	argsText := strings.Join(rawArgs, " ")
	rng, unit := ParseRange(argsText)

	out := make([]scpi.Parameter, len(params))
	for i, p := range params {
		out[i] = p
		if len(p.Enum) > 0 {
			enums := make([]scpi.EnumValue, len(p.Enum))
			for j, ev := range p.Enum {
				enums[j] = ev
				if ev.Description == "" {
					if d := lookup(ev.Value); d != "" {
						enums[j].Description = d
					}
				}
			}
			out[i].Enum = enums
		}
		if out[i].Description == "" && strings.HasPrefix(p.Name, "<") {
			for _, key := range strings.Split(p.Name, "|") {
				if d := lookup(strings.TrimSpace(key)); d != "" {
					out[i].Description = d
					break
				}
			}
		}
		if out[i].Unit == "" {
			out[i].Unit = inferUnitFromDescription(out[i].Description)
		}
	}

	if rng != nil {
		for i := range out {
			if !isNumericType(out[i].Type) {
				continue
			}
			out[i].Range = rng
			if out[i].Unit == "" {
				out[i].Unit = unit
			}
			break
		}
	}
	return out
}

func isNumericType(t string) bool {
	for _, part := range strings.Split(t, "|") {
		switch strings.ToLower(strings.TrimSpace(part)) {
		case "nr1", "nr2", "nr3", "nrf", "nra", "nrb", "numeric", "number", "integer":
			return true
		}
	}
	return false
}

func parseArgEntries(lines []layout.CleanLine) []argEntry {
	var entries []argEntry
	for _, line := range lines {
		key, rest, ok := leadingArgKey(line)
		if ok {
			entries = append(entries, argEntry{key: key, description: rest})
			continue
		}
		if len(entries) > 0 && line.Text != "" {
			last := &entries[len(entries)-1]
			if last.description != "" {
				last.description += " "
			}
			last.description += line.Text
		}
	}
	return entries
}

func leadingArgKey(line layout.CleanLine) (key, rest string, ok bool) {
	var first *layout.Span
	for i := range line.Spans {
		if line.Spans[i].Text == "" {
			continue
		}
		first = &line.Spans[i]
		break
	}
	if first == nil || !first.Monospace {
		return "", "", false
	}
	fields := strings.Fields(line.Text)
	if len(fields) == 0 {
		return "", "", false
	}
	key = fields[0]
	if !argKeyRe.MatchString(key) {
		return "", "", false
	}
	rest = strings.TrimSpace(strings.TrimPrefix(line.Text, key))
	rest = strings.TrimSpace(strings.TrimPrefix(rest, "="))
	return key, rest, true
}
