package engine

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Per-pane content zoom (mod+= / mod+- / mod+0) for every widget kind.
//
// A terminal cannot draw a glyph bigger or smaller than one cell, so zoom is
// done the way an image viewer does it: the widget is asked to draw into a
// *virtual* body of innerW/scale x bodyH/scale cells, and that grid is
// nearest-neighbour resampled back onto the pane's real body — magnified
// (cells repeated) when zoomed in, condensed (cells skipped) when zoomed
// out. The pane's rectangle never changes (that is mod+arrows, resize.go),
// the title row is never scaled, and other panes are untouched: the level
// lives on the leaf. A widget that implements widget.Zoomer opts out of the
// resample and receives the level instead, to scale itself.
//
// Steps are gradual: each mod+= adds a quarter (125%, 150%, … 300%), each
// mod+- below 100% divides by the same steps (80%, 67%, 57%, 50%).
const (
	contentZoomMin = -4 // 50%
	contentZoomMax = 8  // 300%
)

// zoomScale is the magnification for a content-zoom level: 1 + level/4 when
// zoomed in, its reciprocal when zoomed out, 1 at level 0.
func zoomScale(level int) float64 {
	if level >= 0 {
		return 1 + float64(level)/4
	}
	return 1 / (1 + float64(-level)/4)
}

// zoomPercent is the level as a whole percent, for the pane title.
func zoomPercent(level int) int {
	return int(zoomScale(level)*100 + 0.5)
}

// zoomedView renders view at the virtual size level implies and resamples it
// to exactly w x h cells.
func zoomedView(view func(w, h int) string, w, h, level int) string {
	s := zoomScale(level)
	vw := max(1, int(float64(w)/s+0.5))
	vh := max(1, int(float64(h)/s+0.5))
	return resample(view(vw, vh), vw, vh, w, h)
}

// zcell is one terminal cell of a parsed frame: the SGR state active when it
// was drawn (the concatenated sequences since the last reset), the grapheme,
// and which half of a wide grapheme this column is (cont = right half).
type zcell struct {
	sgr  string
	g    string
	cont bool
}

// parseCells splits an ANSI frame into a vw x vh cell grid. SGR state is
// carried across lines like a terminal does; other escape sequences (cursor
// moves, OSC hyperlinks) carry no cell content and are dropped.
func parseCells(frame string, vw, vh int) [][]zcell {
	grid := make([][]zcell, vh)
	lines := strings.Split(frame, "\n")
	sgr := ""
	var p *ansi.Parser
	for y := 0; y < vh; y++ {
		row := make([]zcell, 0, vw)
		if y < len(lines) {
			ln := lines[y]
			var state byte
			for len(ln) > 0 {
				seq, width, n, ns := ansi.DecodeSequence(ln, state, p)
				state = ns
				ln = ln[n:]
				switch {
				case width > 0:
					row = append(row, zcell{sgr: sgr, g: seq})
					for i := 1; i < width; i++ {
						row = append(row, zcell{sgr: sgr, cont: true})
					}
				case strings.HasPrefix(seq, "\x1b[") && strings.HasSuffix(seq, "m"):
					if seq == "\x1b[m" || seq == "\x1b[0m" {
						sgr = ""
					} else {
						sgr += seq
					}
				}
			}
		}
		for len(row) < vw {
			row = append(row, zcell{sgr: "", g: " "})
		}
		grid[y] = row[:vw]
	}
	return grid
}

// sourceRow picks the virtual row output row y shows. Magnifying, that is
// plain nearest neighbour. Condensing (vh > h), several source rows fold into
// one, and the first non-blank of them wins — blank spacer lines (markdown is
// full of them) are dropped before a line of text is.
func sourceRow(grid [][]zcell, y, vh, h int) int {
	lo := min(vh-1, y*vh/h)
	if vh <= h {
		return lo
	}
	hi := min(vh, (y+1)*vh/h)
	for r := lo; r < hi; r++ {
		for _, c := range grid[r] {
			if !c.cont && c.g != " " {
				return r
			}
		}
	}
	return lo
}

// resample maps a vw x vh frame onto w x h cells by nearest neighbour. A wide
// grapheme is emitted only when both of its halves land side by side in the
// output; a lone half becomes a space so every row stays exactly w cells.
func resample(frame string, vw, vh, w, h int) string {
	grid := parseCells(frame, vw, vh)
	var b strings.Builder
	for y := 0; y < h; y++ {
		row := grid[sourceRow(grid, y, vh, h)]
		cur := ""
		for x := 0; x < w; x++ {
			sx := min(vw-1, x*vw/w)
			c := row[sx]
			g := c.g
			if c.cont {
				g = " "
			} else if g != " " && ansi.StringWidth(g) > 1 {
				if x+1 < w && min(vw-1, (x+1)*vw/w) == sx+1 && sx+1 < vw && row[sx+1].cont {
					x++ // both halves fit: draw the whole grapheme
				} else {
					g = " "
				}
			}
			if c.sgr != cur {
				b.WriteString("\x1b[0m")
				b.WriteString(c.sgr)
				cur = c.sgr
			}
			b.WriteString(g)
		}
		if cur != "" {
			b.WriteString("\x1b[0m")
		}
		if y < h-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}
