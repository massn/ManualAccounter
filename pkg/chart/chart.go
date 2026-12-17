package chart

import (
	"bytes"
	"io"
	"os"
	"strings"
	"time"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/components"
	"github.com/go-echarts/go-echarts/v2/opts"
)

// SeriesData is one line in a chart.
type SeriesData struct {
	Name      string
	ChartData []PointData
}

// PointData is one point of a series.
type PointData struct {
	Time  time.Time
	Value float64
}

// Group is one chart that holds one or more lines.
type Group struct {
	Title  string
	Series []SeriesData
	// LogScale draws the y axis on a log scale. Points with a non-positive value are skipped.
	LogScale bool
}

// RenderFile writes a page with one chart per group to filePath.
func RenderFile(filePath, title string, groups ...Group) error {
	f, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	return RenderPage(f, title, "", groups...)
}

// RenderPage writes a page with one chart per group to w.
// header is raw HTML inserted at the top of the body.
func RenderPage(w io.Writer, title, header string, groups ...Group) error {
	page := components.NewPage()
	page.PageTitle = title
	for _, g := range groups {
		page.AddCharts(line(g))
	}
	var buf bytes.Buffer
	if err := page.Render(&buf); err != nil {
		return err
	}
	html := buf.String()
	if header != "" {
		html = strings.Replace(html, "<body>", "<body>\n"+header, 1)
	}
	_, err := io.WriteString(w, html)
	return err
}

func line(g Group) *charts.Line {
	yAxis := opts.YAxis{Scale: true}
	if g.LogScale {
		yAxis.Type = "log"
	}
	l := charts.NewLine()
	l.SetGlobalOptions(
		charts.WithInitializationOpts(opts.Initialization{
			Theme:  "shine",
			Width:  "95vw",
			Height: "450px",
		}),
		charts.WithTitleOpts(opts.Title{Title: g.Title}),
		charts.WithTooltipOpts(opts.Tooltip{Show: true, Trigger: "axis"}),
		charts.WithLegendOpts(opts.Legend{Show: true, Right: "10%"}),
		charts.WithXAxisOpts(opts.XAxis{Type: "time"}),
		charts.WithYAxisOpts(yAxis),
		charts.WithDataZoomOpts(
			opts.DataZoom{Type: "inside"},
			opts.DataZoom{Type: "slider"},
		),
	)
	for _, s := range g.Series {
		data := make([]opts.LineData, 0, len(s.ChartData))
		for _, p := range s.ChartData {
			if g.LogScale && p.Value <= 0 {
				continue
			}
			data = append(data, opts.LineData{
				Value:  []interface{}{p.Time.UnixMilli(), p.Value},
				Symbol: "none",
			})
		}
		l.AddSeries(s.Name, data)
	}
	return l
}
