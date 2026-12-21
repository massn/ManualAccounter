package main

import (
	"flag"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/massn/ManualAccounter/pkg/chart"
)

// serve starts an HTTP server that draws the accounts in the data directory.
func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	defaultAddr := "127.0.0.1:8080"
	// portless (and similar tools) assign a port via $PORT.
	if port := os.Getenv("PORT"); port != "" {
		defaultAddr = "127.0.0.1:" + port
	}
	addr := fs.String("addr", defaultAddr, "listen address (default port taken from $PORT if set)")
	dataDir := fs.String("data", "data", "directory of account json files")
	if err := fs.Parse(args); err != nil {
		return err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		accounts, names, err := loadAccounts(*dataDir)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		groups := []chart.Group{
			overviewGroup("Valuation", accounts, names, func(e Entry) float64 { return e.Valuation }),
			overviewGroup("Gain", accounts, names, func(e Entry) float64 { return e.Gain }),
		}
		render(w, r, "All accounts", names, "", groups)
	})
	mux.HandleFunc("GET /account/{name}", func(w http.ResponseWriter, r *http.Request) {
		accounts, names, err := loadAccounts(*dataDir)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		name := r.PathValue("name")
		account, ok := accounts[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		render(w, r, name, names, name, accountGroups(account))
	})

	log.Printf("serving %s on http://%s", *dataDir, *addr)
	return http.ListenAndServe(*addr, mux)
}

// loadAccounts reads every *.json directly under dir. The key is the file name without extension.
func loadAccounts(dir string) (map[string][]Entry, []string, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, nil, err
	}
	accounts := map[string][]Entry{}
	names := []string{}
	for _, p := range paths {
		account, err := getLocalAcconut(p)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", p, err)
		}
		entries := *account
		sort.Slice(entries, func(i, j int) bool { return entries[i].Time.Before(entries[j].Time) })
		name := strings.TrimSuffix(filepath.Base(p), ".json")
		accounts[name] = entries
		names = append(names, name)
	}
	sort.Strings(names)
	return accounts, names, nil
}

// overviewGroup draws every account and their daily total in one chart.
func overviewGroup(title string, accounts map[string][]Entry, names []string, value func(Entry) float64) chart.Group {
	series := []chart.SeriesData{}
	for _, name := range names {
		points := make([]chart.PointData, 0, len(accounts[name]))
		for _, e := range accounts[name] {
			points = append(points, chart.PointData{Time: e.Time, Value: value(e)})
		}
		series = append(series, chart.SeriesData{Name: name, ChartData: points})
	}
	if len(names) > 1 {
		series = append(series, chart.SeriesData{Name: "Total", ChartData: dailyTotal(accounts, names, value)})
	}
	return chart.Group{Title: title, Series: series}
}

// dailyTotal sums the last value of each day per account, carrying a value forward
// on days an account has no entry. It starts on the first day every account has an entry.
func dailyTotal(accounts map[string][]Entry, names []string, value func(Entry) float64) []chart.PointData {
	const layout = "2006-01-02"
	perDay := map[string]map[string]float64{} // account -> day -> value
	daySet := map[string]bool{}
	for _, name := range names {
		perDay[name] = map[string]float64{}
		for _, e := range accounts[name] {
			day := e.Time.Local().Format(layout)
			perDay[name][day] = value(e)
			daySet[day] = true
		}
	}
	days := make([]string, 0, len(daySet))
	for d := range daySet {
		days = append(days, d)
	}
	sort.Strings(days)

	last := map[string]float64{}
	points := []chart.PointData{}
	for _, day := range days {
		for _, name := range names {
			if v, ok := perDay[name][day]; ok {
				last[name] = v
			}
		}
		if len(last) < len(names) {
			continue
		}
		sum := 0.0
		for _, v := range last {
			sum += v
		}
		t, _ := time.ParseInLocation(layout, day, time.Local)
		points = append(points, chart.PointData{Time: t, Value: sum})
	}
	return points
}

func render(w http.ResponseWriter, r *http.Request, title string, names []string, current string, groups []chart.Group) {
	logScale := r.URL.Query().Get("scale") == "log"
	query := ""
	if logScale {
		query = "?scale=log"
		for i := range groups {
			groups[i].LogScale = true
		}
	}

	var nav strings.Builder
	nav.WriteString(`<nav style="font-family:sans-serif;margin:12px 2.5vw;">`)
	link := func(href, label string, active bool) {
		href += query
		style := ""
		if active {
			style = ` style="font-weight:bold;"`
		}
		fmt.Fprintf(&nav, `<a href="%s"%s>%s</a> `, html.EscapeString(href), style, html.EscapeString(label))
	}
	link("/", "All", current == "")
	for _, name := range names {
		link("/account/"+url.PathEscape(name), name, name == current)
	}
	// Toggle between linear and log scale on the current page.
	toggleHref, toggleLabel := r.URL.Path+"?scale=log", "Log scale"
	if logScale {
		toggleHref, toggleLabel = r.URL.Path, "Linear scale"
	}
	fmt.Fprintf(&nav, ` | <a href="%s">%s</a>`, html.EscapeString(toggleHref), toggleLabel)
	if logScale {
		nav.WriteString(` <small>(values &le; 0 are hidden)</small>`)
	}
	nav.WriteString(`</nav>`)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := chart.RenderPage(w, "ManualAccounter - "+title, nav.String(), groups...); err != nil {
		log.Printf("render: %v", err)
	}
}
