package logboek

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrefixWithPercentIsPrintedVerbatim(t *testing.T) {
	var out bytes.Buffer
	l := NewLogger(&out, &out)
	l.Streams().SetPrefix("100% ")

	l.Default().LogLn("done")

	if !strings.Contains(out.String(), "100% done") {
		t.Fatalf("expected %q in output, got %q", "100% done", out.String())
	}
}

func TestTagWithPercentIsPrintedVerbatim(t *testing.T) {
	var out bytes.Buffer
	l := NewLogger(&out, &out)
	l.Streams().SetTag("50%")

	l.Default().LogLn("done")

	if !strings.Contains(out.String(), "50%") || strings.Contains(out.String(), "%!") {
		t.Fatalf("expected tag %q verbatim in output, got %q", "50%", out.String())
	}
}

func TestBlockTitleWithPercentIsPrintedVerbatim(t *testing.T) {
	var out bytes.Buffer
	l := NewLogger(&out, &out)

	l.Default().LogBlock("100% block").Do(func() {})

	if !strings.Contains(out.String(), "100% block") {
		t.Fatalf("expected %q in output, got %q", "100% block", out.String())
	}
}
