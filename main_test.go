package main

import (
	"strings"
	"testing"
)

func TestDetectFormat(t *testing.T) {
	tests := []struct {
		input string
		want  format
	}{
		{"#FF8800", formatHex},
		{"ff8800", formatHex},
		{"rgb(12, 34, 56)", formatRGB},
		{"hsl(240, 100%, 50%)", formatHSL},
		{"vec3(0.1, 0.2, 0.3)", formatVec3},
	}

	for _, tc := range tests {
		got, err := detectFormat(tc.input)
		if err != nil {
			t.Fatalf("detectFormat(%q) unexpected error: %v", tc.input, err)
		}
		if got != tc.want {
			t.Fatalf("detectFormat(%q)=%q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestRoundTrips(t *testing.T) {
	cases := []struct {
		name  string
		input string
		from  format
		to    format
		want  string
	}{
		{name: "hex to vec3", input: "#FF0000", from: formatHex, to: formatVec3, want: "vec3(1.000000, 0.000000, 0.000000)"},
		{name: "vec3 to hex", input: "vec3(0.0, 1.0, 0.0)", from: formatVec3, to: formatHex, want: "#00FF00"},
		{name: "hsl to rgb", input: "hsl(240, 100%, 50%)", from: formatHSL, to: formatRGB, want: "rgb(0.000000, 0.000000, 255.000000)"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := parseToRGB(tc.input, tc.from)
			if err != nil {
				t.Fatalf("parseToRGB error: %v", err)
			}
			got, err := formatFromRGB(c, tc.to, 6)
			if err != nil {
				t.Fatalf("formatFromRGB error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseVec3RejectsOutOfRange(t *testing.T) {
	_, err := parseVec3("vec3(1.2, 0.5, 0.5)")
	if err == nil {
		t.Fatal("expected out-of-range error")
	}
	if !strings.Contains(err.Error(), "out of range") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFormatFromRGBPrecision(t *testing.T) {
	c := rgb{r: 0.5, g: 1.0 / 3.0, b: 0.0}

	got, err := formatFromRGB(c, formatVec3, 3)
	if err != nil {
		t.Fatalf("formatFromRGB error: %v", err)
	}
	want := "vec3(0.500, 0.333, 0.000)"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestValidatePrecision(t *testing.T) {
	if err := validatePrecision(0); err != nil {
		t.Fatalf("expected precision 0 to be valid: %v", err)
	}
	if err := validatePrecision(12); err != nil {
		t.Fatalf("expected precision 12 to be valid: %v", err)
	}
	if err := validatePrecision(-1); err == nil {
		t.Fatal("expected precision -1 to be invalid")
	}
	if err := validatePrecision(13); err == nil {
		t.Fatal("expected precision 13 to be invalid")
	}
}

func TestResolveAliasConflicts(t *testing.T) {
	if _, err := resolveStringAlias("rgb", "hsl", "-from", "-f"); err == nil {
		t.Fatal("expected string alias conflict error")
	}

	if _, err := resolveIntAlias(3, 8, 6, "-precision", "-p"); err == nil {
		t.Fatal("expected int alias conflict error")
	}
}


