package kumo

import (
	"testing"

	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

func TestFlowLayout(t *testing.T) {
	fork := FlowNode{Parallel: [][]FlowNode{{{Label: "A"}}, {{Label: "B"}, {Label: "C"}}}}
	o := FlowOptions{NodeWidth: 100, NodeHeight: 40, Gap: 30, BranchGap: 10}
	g := o.layout([]FlowNode{{Label: "Start"}, fork, {Label: "End"}})
	if g.length != 490 || g.breadth != 90 || len(g.boxes) != 5 || len(g.edges) != 5 {
		t.Fatalf("layout: %+v", g)
	}
	if g.boxes[0].across != 25 || g.boxes[2].across != 50 || g.boxes[4].along != 390 {
		t.Fatal("misplaced nodes")
	}
	if g := o.layout([]FlowNode{fork, fork}); len(g.edges) != 2 {
		t.Fatal("unexpected parallel cross-links")
	}
	nested := FlowNode{Parallel: [][]FlowNode{{fork, {Label: "Finish"}}, {{Label: "Skip"}}}}
	if g := o.layout([]FlowNode{nested}); len(g.entry) != 3 || len(g.exit) != 2 || len(g.edges) != 3 {
		t.Fatalf("nested layout: %+v", g)
	}
}
func TestFlowActivation(t *testing.T) {
	each(t, func(t *testing.T, dark bool) {
		for _, vertical := range []bool{false, true} {
			n := 0
			tt := ui.NewTester(func() {
				theme.Apply()
				Flow([]FlowNode{{Label: "Source"}, {Parallel: [][]FlowNode{
					{{Label: "Enabled", OnClick: func() { n++ }}},
					{{Label: "Disabled", Disabled: true, OnClick: func() { n += 10 }}},
				}}, {Render: func() { ui.Text("Output") }}}, FlowOptions{Vertical: vertical})
			}, 580, 350)
			t.Cleanup(tt.Close)
			tt.SetDark(dark)
			if !tt.HasText("Output") {
				t.Fatal(tt.Texts())
			}
			if err := tt.Click("Enabled"); err != nil {
				t.Fatal(err)
			}
			_ = tt.Click("Disabled")
			if n != 1 {
				t.Fatalf("n=%d", n)
			}
		}
	})
}
