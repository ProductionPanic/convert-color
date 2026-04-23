package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type format string

const (
	formatHex  format = "hex"
	formatRGB  format = "rgb"
	formatHSL  format = "hsl"
	formatVec3 format = "vec3"
)

type rgb struct {
	r float64
	g float64
	b float64
}

type hsl struct {
	h float64
	s float64
	l float64
}

func main() {
	var from string
	var fromShort string
	var to string
	var toShort string
	var precision int
	var precisionShort int

	flag.StringVar(&from, "from", "", "input format: hex|rgb|hsl|vec3 (optional; auto-detected when omitted)")
	flag.StringVar(&fromShort, "f", "", "alias for -from")
	flag.StringVar(&to, "to", "", "output format: hex|rgb|hsl|vec3")
	flag.StringVar(&toShort, "t", "", "alias for -to")
	flag.IntVar(&precision, "precision", 6, "decimal precision for rgb/hsl/vec3 output (0..12)")
	flag.IntVar(&precisionShort, "p", 6, "alias for -precision")
	flag.Usage = usage
	flag.Parse()

	resolvedFrom, err := resolveStringAlias(from, fromShort, "-from", "-f")
	if err != nil {
		exitWithError(err.Error())
	}
	resolvedTo, err := resolveStringAlias(to, toShort, "-to", "-t")
	if err != nil {
		exitWithError(err.Error())
	}
	resolvedPrecision, err := resolveIntAlias(precision, precisionShort, 6, "-precision", "-p")
	if err != nil {
		exitWithError(err.Error())
	}
	if err := validatePrecision(resolvedPrecision); err != nil {
		exitWithError(err.Error())
	}

	if resolvedTo == "" {
		exitWithError("missing required -to flag")
	}

	args := flag.Args()
	if len(args) == 0 {
		exitWithError("missing input color")
	}
	input := strings.TrimSpace(strings.Join(args, " "))

	toFmt, err := parseFormat(resolvedTo)
	if err != nil {
		exitWithError(err.Error())
	}

	var fromFmt format
	if strings.TrimSpace(resolvedFrom) == "" {
		fromFmt, err = detectFormat(input)
		if err != nil {
			exitWithError(err.Error())
		}
	} else {
		fromFmt, err = parseFormat(resolvedFrom)
		if err != nil {
			exitWithError(err.Error())
		}
	}

	parsed, err := parseToRGB(input, fromFmt)
	if err != nil {
		exitWithError(err.Error())
	}

	output, err := formatFromRGB(parsed, toFmt, resolvedPrecision)
	if err != nil {
		exitWithError(err.Error())
	}

	fmt.Println(output)
}

func usage() {
	fmt.Fprintf(flag.CommandLine.Output(), "convert-color converts colors between hex, rgb, hsl, and normalized vec3.\n\n")
	fmt.Fprintf(flag.CommandLine.Output(), "Usage:\n")
	fmt.Fprintf(flag.CommandLine.Output(), "  convert-color [-from format|-f format] -to format|-t format [-precision n|-p n] \"<color>\"\n\n")
	fmt.Fprintf(flag.CommandLine.Output(), "Examples:\n")
	fmt.Fprintf(flag.CommandLine.Output(), "  convert-color -t vec3 \"#ff8800\"\n")
	fmt.Fprintf(flag.CommandLine.Output(), "  convert-color -to hex \"rgb(12, 34, 56)\"\n")
	fmt.Fprintf(flag.CommandLine.Output(), "  convert-color -to rgb \"hsl(240, 100%%, 50%%)\"\n")
	fmt.Fprintf(flag.CommandLine.Output(), "  convert-color -f vec3 -t hsl -p 8 \"vec3(0.2, 0.4, 0.8)\"\n")
	fmt.Fprintf(flag.CommandLine.Output(), "\nFormats:\n")
	fmt.Fprintf(flag.CommandLine.Output(), "  hex  => #RRGGBB or RRGGBB (also #RGB/RGB)\n")
	fmt.Fprintf(flag.CommandLine.Output(), "  rgb  => rgb(r, g, b), values in 0..255\n")
	fmt.Fprintf(flag.CommandLine.Output(), "  hsl  => hsl(h, s%%, l%%), h in degrees, s/l in 0..100%%\n")
	fmt.Fprintf(flag.CommandLine.Output(), "  vec3 => vec3(r, g, b), normalized values in 0..1\n")
	fmt.Fprintf(flag.CommandLine.Output(), "\nPrecision:\n")
	fmt.Fprintf(flag.CommandLine.Output(), "  default is 6 and applies to rgb/hsl/vec3 output (valid range: 0..12)\n")
}

func resolveStringAlias(primary string, alias string, primaryName string, aliasName string) (string, error) {
	p := strings.TrimSpace(primary)
	a := strings.TrimSpace(alias)
	if p != "" && a != "" && p != a {
		return "", fmt.Errorf("conflicting values for %s and %s", primaryName, aliasName)
	}
	if p != "" {
		return p, nil
	}
	return a, nil
}

func resolveIntAlias(primary int, alias int, defaultValue int, primaryName string, aliasName string) (int, error) {
	primarySet := primary != defaultValue
	aliasSet := alias != defaultValue
	if primarySet && aliasSet && primary != alias {
		return 0, fmt.Errorf("conflicting values for %s and %s", primaryName, aliasName)
	}
	if primarySet {
		return primary, nil
	}
	if aliasSet {
		return alias, nil
	}
	return defaultValue, nil
}

func validatePrecision(precision int) error {
	if precision < 0 || precision > 12 {
		return fmt.Errorf("precision out of range: %d (expected 0..12)", precision)
	}
	return nil
}

func exitWithError(msg string) {
	fmt.Fprintf(os.Stderr, "Error: %s\n\n", msg)
	usage()
	os.Exit(1)
}

func parseFormat(raw string) (format, error) {
	switch format(strings.ToLower(strings.TrimSpace(raw))) {
	case formatHex, formatRGB, formatHSL, formatVec3:
		return format(strings.ToLower(strings.TrimSpace(raw))), nil
	default:
		return "", fmt.Errorf("unsupported format %q (expected one of: hex, rgb, hsl, vec3)", raw)
	}
}

func detectFormat(input string) (format, error) {
	v := strings.TrimSpace(strings.ToLower(input))
	if isHexToken(v) {
		return formatHex, nil
	}
	if strings.HasPrefix(v, "rgb(") && strings.HasSuffix(v, ")") {
		return formatRGB, nil
	}
	if strings.HasPrefix(v, "hsl(") && strings.HasSuffix(v, ")") {
		return formatHSL, nil
	}
	if strings.HasPrefix(v, "vec3(") && strings.HasSuffix(v, ")") {
		return formatVec3, nil
	}

	return "", fmt.Errorf("could not auto-detect format for %q", input)
}

func parseToRGB(input string, f format) (rgb, error) {
	switch f {
	case formatHex:
		return parseHex(input)
	case formatRGB:
		return parseRGB(input)
	case formatHSL:
		h, err := parseHSL(input)
		if err != nil {
			return rgb{}, err
		}
		return hslToRGB(h), nil
	case formatVec3:
		return parseVec3(input)
	default:
		return rgb{}, fmt.Errorf("unsupported input format %q", f)
	}
}

func formatFromRGB(c rgb, f format, precision int) (string, error) {
	switch f {
	case formatHex:
		return formatHexColor(c), nil
	case formatRGB:
		return fmt.Sprintf("rgb(%s, %s, %s)", formatFloatWithPrecision(c.r*255, precision), formatFloatWithPrecision(c.g*255, precision), formatFloatWithPrecision(c.b*255, precision)), nil
	case formatHSL:
		h := rgbToHSL(c)
		return fmt.Sprintf("hsl(%s, %s%%, %s%%)", formatFloatWithPrecision(h.h, precision), formatFloatWithPrecision(h.s*100, precision), formatFloatWithPrecision(h.l*100, precision)), nil
	case formatVec3:
		return fmt.Sprintf("vec3(%s, %s, %s)", formatFloatWithPrecision(c.r, precision), formatFloatWithPrecision(c.g, precision), formatFloatWithPrecision(c.b, precision)), nil
	default:
		return "", fmt.Errorf("unsupported output format %q", f)
	}
}

func formatFloatWithPrecision(v float64, precision int) string {
	return strconv.FormatFloat(v, 'f', precision, 64)
}

func parseHex(input string) (rgb, error) {
	v := strings.TrimSpace(strings.TrimPrefix(strings.ToLower(input), "#"))
	if len(v) == 3 {
		v = strings.Repeat(string(v[0]), 2) + strings.Repeat(string(v[1]), 2) + strings.Repeat(string(v[2]), 2)
	}
	if len(v) != 6 || !isHexToken(v) {
		return rgb{}, fmt.Errorf("invalid hex color %q", input)
	}

	r64, err := strconv.ParseUint(v[0:2], 16, 8)
	if err != nil {
		return rgb{}, err
	}
	g64, err := strconv.ParseUint(v[2:4], 16, 8)
	if err != nil {
		return rgb{}, err
	}
	b64, err := strconv.ParseUint(v[4:6], 16, 8)
	if err != nil {
		return rgb{}, err
	}

	return rgb{r: float64(r64) / 255, g: float64(g64) / 255, b: float64(b64) / 255}, nil
}

func parseRGB(input string) (rgb, error) {
	values, err := parseTuple(input, "rgb")
	if err != nil {
		return rgb{}, err
	}

	r, err := parseFloatInRange(values[0], 0, 255, "rgb red")
	if err != nil {
		return rgb{}, err
	}
	g, err := parseFloatInRange(values[1], 0, 255, "rgb green")
	if err != nil {
		return rgb{}, err
	}
	b, err := parseFloatInRange(values[2], 0, 255, "rgb blue")
	if err != nil {
		return rgb{}, err
	}

	return rgb{r: r / 255, g: g / 255, b: b / 255}, nil
}

func parseHSL(input string) (hsl, error) {
	values, err := parseTuple(input, "hsl")
	if err != nil {
		return hsl{}, err
	}

	h, err := strconv.ParseFloat(strings.TrimSpace(values[0]), 64)
	if err != nil {
		return hsl{}, fmt.Errorf("invalid hue %q", values[0])
	}
	s, err := parsePercent(values[1], "hsl saturation")
	if err != nil {
		return hsl{}, err
	}
	l, err := parsePercent(values[2], "hsl lightness")
	if err != nil {
		return hsl{}, err
	}

	h = normalizeHue(h)
	return hsl{h: h, s: s / 100, l: l / 100}, nil
}

func parseVec3(input string) (rgb, error) {
	values, err := parseTuple(input, "vec3")
	if err != nil {
		return rgb{}, err
	}

	r, err := parseFloatInRange(values[0], 0, 1, "vec3 red")
	if err != nil {
		return rgb{}, err
	}
	g, err := parseFloatInRange(values[1], 0, 1, "vec3 green")
	if err != nil {
		return rgb{}, err
	}
	b, err := parseFloatInRange(values[2], 0, 1, "vec3 blue")
	if err != nil {
		return rgb{}, err
	}

	return rgb{r: r, g: g, b: b}, nil
}

func parseTuple(input, prefix string) ([3]string, error) {
	v := strings.TrimSpace(input)
	lower := strings.ToLower(v)
	expectedPrefix := prefix + "("
	if !strings.HasPrefix(lower, expectedPrefix) || !strings.HasSuffix(v, ")") {
		return [3]string{}, fmt.Errorf("invalid %s format %q", prefix, input)
	}

	inner := strings.TrimSpace(v[len(prefix)+1 : len(v)-1])
	parts := strings.Split(inner, ",")
	if len(parts) != 3 {
		return [3]string{}, fmt.Errorf("%s requires exactly 3 values", prefix)
	}

	return [3]string{parts[0], parts[1], parts[2]}, nil
}

func parsePercent(raw, name string) (float64, error) {
	v := strings.TrimSpace(raw)
	if !strings.HasSuffix(v, "%") {
		return 0, fmt.Errorf("%s must be a percent (e.g. 50%%)", name)
	}
	return parseFloatInRange(strings.TrimSuffix(v, "%"), 0, 100, name)
}

func parseFloatInRange(raw string, min float64, max float64, name string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s value %q", name, raw)
	}
	if v < min || v > max {
		return 0, fmt.Errorf("%s out of range: %.6f (expected %.6f..%.6f)", name, v, min, max)
	}
	return v, nil
}

func isHexToken(input string) bool {
	v := strings.TrimPrefix(strings.TrimSpace(strings.ToLower(input)), "#")
	if len(v) != 3 && len(v) != 6 {
		return false
	}
	for _, ch := range v {
		if !(ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f') {
			return false
		}
	}
	return true
}

func formatHexColor(c rgb) string {
	r := int(math.Round(clamp01(c.r) * 255))
	g := int(math.Round(clamp01(c.g) * 255))
	b := int(math.Round(clamp01(c.b) * 255))
	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}

func hslToRGB(h hsl) rgb {
	hue := normalizeHue(h.h) / 360
	s := clamp01(h.s)
	l := clamp01(h.l)

	if s == 0 {
		return rgb{r: l, g: l, b: l}
	}

	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - l*s
	}
	p := 2*l - q

	return rgb{
		r: hueToRGB(p, q, hue+1.0/3.0),
		g: hueToRGB(p, q, hue),
		b: hueToRGB(p, q, hue-1.0/3.0),
	}
}

func rgbToHSL(c rgb) hsl {
	r := clamp01(c.r)
	g := clamp01(c.g)
	b := clamp01(c.b)

	maxV := math.Max(r, math.Max(g, b))
	minV := math.Min(r, math.Min(g, b))
	l := (maxV + minV) / 2

	if maxV == minV {
		return hsl{h: 0, s: 0, l: l}
	}

	d := maxV - minV
	s := d / (1 - math.Abs(2*l-1))

	var h float64
	switch maxV {
	case r:
		h = 60 * math.Mod(((g-b)/d), 6)
	case g:
		h = 60 * (((b-r)/d) + 2)
	default:
		h = 60 * (((r-g)/d) + 4)
	}

	h = normalizeHue(h)
	return hsl{h: h, s: s, l: l}
}

func hueToRGB(p, q, t float64) float64 {
	if t < 0 {
		t += 1
	}
	if t > 1 {
		t -= 1
	}
	if t < 1.0/6.0 {
		return p + (q-p)*6*t
	}
	if t < 1.0/2.0 {
		return q
	}
	if t < 2.0/3.0 {
		return p + (q-p)*(2.0/3.0-t)*6
	}
	return p
}

func normalizeHue(h float64) float64 {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	return h
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
