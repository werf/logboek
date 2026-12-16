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
