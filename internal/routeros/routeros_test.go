package routeros

import (
	"testing"
	"time"
)

func TestParseDuration(t *testing.T) {
	for in, want := range map[string]time.Duration{
		"1w2d3h4m5s": 9*24*time.Hour + 3*time.Hour + 4*time.Minute + 5*time.Second,
		"12m3s450ms": 12*time.Minute + 3*time.Second + 450*time.Millisecond,
		"45s":        45 * time.Second,
	} {
		if got, ok := parseDuration(in); !ok || got != want {
			t.Errorf("parseDuration(%q) = %v, %v, want %v", in, got, ok, want)
		}
	}
	if _, ok := parseDuration(""); ok {
		t.Error("empty duration parsed")
	}
}

func TestBandName(t *testing.T) {
	for in, want := range map[string]string{"5ghz-ax": "5 GHz", "2ghz-b/g/n": "2.4 GHz", "6ghz-ax": "6 GHz", "": ""} {
		if got := bandName(in); got != want {
			t.Errorf("bandName(%q) = %q, want %q", in, got, want)
		}
	}
}
