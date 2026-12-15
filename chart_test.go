package kumo

import (
	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/ui"
	"math"
	"testing"
	"time"
)

func TestTimeseriesChart(t *testing.T) {
	each(t, func(t *testing.T, dark bool) {
		start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
		middle, end := start.Add(time.Hour), start.Add(2*time.Hour)
		data := []TimeseriesData{
			{Name: "A", Data: []TimeseriesPoint{{end, 1}, {start, -2}, {middle, math.NaN()}, {end, 5}}},
			{Name: "B", Data: []TimeseriesPoint{{middle, 3}, {end, 0}}},
		}
		for _, kind := range []ChartType{ChartLine, ChartArea, ChartBar} {
			tt := ui.NewTester(func() {
				theme.Apply()
				TimeseriesChart(data, TimeseriesChartOptions{Label: "Traffic", Type: kind, Thresholds: []TimeseriesThreshold{{Name: "Limit", Value: 8}}, TooltipTimestampFormat: func(t time.Time) string { return t.Format("15:04") }})
			}, 600, 350)
			t.Cleanup(tt.Close)
			tt.SetDark(dark)
			if !tt.HasText("Limit 8") {
				t.Fatal(tt.Texts())
			}
			tt.MoveTo(ui.Point{X: 300, Y: 120})
			if !tt.HasText("13:00  ·  B: 3") {
				t.Fatalf("hover %v: %v", kind, tt.Texts())
			}
			tt.MoveTo(ui.Point{X: 650, Y: 300})
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnd)
			if !tt.HasText("14:00  ·  A: 5  ·  B: 0") {
				t.Fatal(tt.Texts())
			}
			tt.Key(0, ui.KeyHome)
			if !tt.HasText("12:00  ·  A: -2") {
				t.Fatal(tt.Texts())
			}
			tt.Key(0, ui.KeyEscape)
			if tt.HasText("12:00  ·  A: -2") {
				t.Fatal("selection not cleared")
			}
		}
		if data[0].Data[0].Time != end {
			t.Fatal("input changed")
		}
	})
}
func TestTimeseriesNoSamples(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		TimeseriesChart([]TimeseriesData{{Name: "A", Data: []TimeseriesPoint{{time.Unix(0, 0), math.Inf(1)}}}})
		TimeseriesChart([]TimeseriesData{{Name: "B", Data: []TimeseriesPoint{{time.Unix(0, 0), 0}}}})
	}, 480, 400)
	defer tt.Close()
	if !tt.HasText(Strings.NoResults) || !tt.HasText("B") {
		t.Fatal(tt.Texts())
	}
}
