package font

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/tdewolff/test"
)

func TestSFNTWriteDeterministic(t *testing.T) {
	// Write used to stamp the current time into head.modified, so the same
	// font (or subset) wrote different bytes from one second to the next,
	// which breaks reproducible output for anything embedding it (e.g. PDFs).
	b, err := os.ReadFile("resources/DejaVuSerif.ttf")
	test.Error(t, err)
	sfnt, err := ParseSFNT(b, 0)
	test.Error(t, err)

	a := sfnt.Write()
	time.Sleep(1100 * time.Millisecond)
	c := sfnt.Write()
	test.T(t, bytes.Equal(a, c), true, "Write is byte-identical across a second boundary")

	back, err := ParseSFNT(a, 0)
	test.Error(t, err)
	test.T(t, back.Head.Modified.Equal(sfnt.Head.Modified), true, "the source font's modified date is kept")
}
