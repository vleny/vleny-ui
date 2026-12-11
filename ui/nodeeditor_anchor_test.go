package vlenyui

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"

	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeEditorAnchorTester builds a canvas with one wire and the given labels.
func nodeEditorAnchorTester(t *testing.T, labels NodeEditorLabels) (*ui.Tester, *graph.Graph, *graph.Edge) {
	t.Helper()
	g, r := nodeEditorSample(t)
	src, _ := g.PortByKey(1, "out")
	dst, _ := g.PortByKey(3, "in")
	e := nodeEditorConnect(t, g, r, src, dst, "")
	tr := ui.NewTester(func() {
		NodeEditor(NodeEditorProps{
			Graph: g, Registry: r, State: NewNodeEditorState(),
			AccessibleName: "Graph", Labels: labels,
		})
	}, 600, 400)
	tr.Frame()
	return tr, g, e
}

// The add-anchor button names itself once the pointer rests on the button:
// the tip waits the theme's tooltip delay, so it never appears with the
// button in the same frame.
func TestNodeEditorAnchorTip(t *testing.T) {
	tr, _, _ := nodeEditorAnchorTester(t, NodeEditorLabels{AddAnchor: "Add anchor"})

	tr.MoveTo(ui.Point{X: 310, Y: 120})
	tr.Frame()
	tr.Advance(nodeAnchorDwell + 50*time.Millisecond)
	shown := tr.Image()

	// The pointer is already on the button, so the tip arms now.
	tr.MoveTo(ui.Point{X: 310, Y: 120})
	tr.Frame()
	early := tr.Image()
	tr.Advance(anchorTipDelay() + 50*time.Millisecond)
	settled := tr.Image()
	if bytes.Equal(early.Pix, settled.Pix) {
		t.Fatal("the anchor button's tooltip never painted")
	}
	if bytes.Equal(shown.Pix, settled.Pix) {
		t.Fatal("the button and its tooltip paint the same")
	}
}

// An empty Labels.AddAnchor leaves the button unnamed: the same wait paints
// no tip.
func TestNodeEditorAnchorTipNeedsLabel(t *testing.T) {
	tr, _, _ := nodeEditorAnchorTester(t, NodeEditorLabels{})

	tr.MoveTo(ui.Point{X: 310, Y: 120})
	tr.Frame()
	tr.Advance(nodeAnchorDwell + 50*time.Millisecond)
	tr.MoveTo(ui.Point{X: 310, Y: 120})
	tr.Frame()
	early := tr.Image()
	tr.Advance(anchorTipDelay() + 50*time.Millisecond)
	settled := tr.Image()
	if !bytes.Equal(early.Pix, settled.Pix) {
		t.Fatal("an unnamed anchor button painted a tooltip")
	}
}

// anchorTipDelay is the tip wait of the theme the test window paints.
func anchorTipDelay() time.Duration { return theme.Dark().TooltipDelay }
