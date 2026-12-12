package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestMarketScopeAndSnapshot(t *testing.T) {
	mockPublic(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case strings.HasSuffix(r.URL.Path, "/symbols"):
			if q.Get("assetType") == "FOREX" {
				fmt.Fprint(w, `[{"symbol":"FX_EURUSD","name":"Euro/US Dollar","assetType":"FOREX"}]`)
			} else {
				fmt.Fprint(w, `[{"symbol":"AMP","name":"Amp","assetType":"CRYPTO"},{"symbol":"AMP","name":"Ameriprise","assetType":"STOCKS"}]`)
			}
		case strings.HasSuffix(r.URL.Path, "/snapshot-requests"):
			if r.Method != "GET" || r.ContentLength != 0 || q.Get("timeInterval") != "DAILY" || strings.Join(q["symbols"], ",") != "AMP,FX_EURUSD" || strings.Join(q["assetType"], ",") != "STOCKS,FOREX" {
				t.Errorf("wrong snapshot %s %v", r.Method, q)
			}
			fmt.Fprint(w, `[{"symbol":"AMP","name":"Ameriprise","assetType":"STOCKS"}]`)
		default:
			t.Errorf("unexpected request %s", r.URL)
		}
	})
	out, err := runCLI(t, nil, "refs", "symbols", "-o", "jsonl")
	if err != nil || strings.Count(out, "AMP") != 2 || !strings.Contains(out, "FX_EURUSD") {
		t.Fatal(out, err)
	}
	out, err = runCLI(t, nil, "refs", "symbols", "--asset-type", "stock", "--search", "CS_AMP", "-o", "csv")
	if err != nil || !strings.Contains(out, "Ameriprise") || strings.Contains(out, "CRYPTO") {
		t.Fatal(out, err)
	}
	for _, args := range [][]string{{"--symbols", "AMP,EUR/USD", "--interval", "DAILY", "--asset-type", "stocks,forex"}, {"--stdin-json"}} {
		out, err = runCLI(t, []byte(`{"symbols":["AMP","EUR/USD"],"timeInterval":"DAILY","assetType":["STOCKS","FOREX"]}`), append([]string{"ohlcv", "snapshot", "--fields", "name,assetType", "-o", "csv"}, args...)...)
		if err != nil || !strings.Contains(out, "Ameriprise,STOCKS") {
			t.Fatal(out, err)
		}
	}
}

func TestAnalyticsAndEventProjection(t *testing.T) {
	mockPublic(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("assetType") != "CRYPTO" {
			t.Errorf("missing assetType %v", r.URL)
		}
		if strings.Contains(r.URL.Path, "analytics/") {
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || fmt.Sprint(body["analyticsType"]) != "[RSI14 SMA50 SUPPORT_RESISTANCE]" || body["assetType"] != nil {
				t.Errorf("bad body %v %v", body, err)
			}
			fmt.Fprint(w, `{"content":[{"symbol":"AMP","assetType":"CRYPTO","analytics":[{"id":"RSI14","name":"RSI 14","value":"0.00","rawValue":"0"},{"id":"SMA50","name":"SMA 50"},{"id":"SUPPORT_RESISTANCE","name":"Levels","candleEnd":"2026-12-01T00:00:00Z","supports":[{"slot":1,"price":null,"cross":"NONE"}],"resistances":[]}]}],"totalElements":4}`)
		} else {
			fmt.Fprint(w, `{"content":[{"symbol":"AMP","lastPrice":"1.45","assetType":"CRYPTO","eventDetails":{"kind":"SUPPORT_RESISTANCE","signalPrice":"1.4100","levels":[{"side":"SUPPORT","price":"1.421"}]}}]}`)
		}
	})
	for _, format := range []string{"json", "csv", "jsonl", "table"} {
		out, err := runCLI(t, nil, "analytics", "history", "--symbol", "AMP", "--type", "RSI14,SMA50", "--type", "SUPPORT_RESISTANCE", "--asset-type", "crypto", "--fields", "RSI14,SMA50,SUPPORT_RESISTANCE,assetType", "-o", format)
		if err != nil || !strings.Contains(out, "CRYPTO") || !strings.Contains(out, "null") || !strings.Contains(out, "RSI14") || strings.Contains(out, "0.00") {
			t.Fatal(out, err)
		}
		out, err = runCLI(t, nil, "signals", "list", "--asset-type", "crypto", "--fields", "signalPrice,eventKind,levels", "-o", format)
		if err != nil || !strings.Contains(out, "1.4100") || !strings.Contains(out, "1.421") || !strings.Contains(out, "SUPPORT_RESISTANCE") || strings.Contains(out, "1.45") {
			t.Fatal(out, err)
		}
	}
}

func TestInvalidScopesAndHistory(t *testing.T) {
	isolatedConfig(t)
	for _, args := range [][]string{
		{"markets", "search", "--asset-type", "bonds"},
		{"markets", "search", "--asset-class", "stock", "--asset-type", "crypto"},
		{"signals", "list", "--asset-type", "stocks", "--filter", `{"assetType":"CRYPTO"}`},
		{"analytics", "history", "--type", strings.Repeat("RSI14,", 20) + "SMA50"},
		{"analytics", "history", "--filter", `{"analyticsType":["RSI14",42]}`},
		{"analytics", "history", "--filter", `{"analyticsType":[]}`},
		{"ohlcv", "history", "--size", "1001"},
		{"ohlcv", "snapshot", "--filter", `{"symbol":"BTC"}`},
		{"ohlcv", "snapshot", "--symbols", ""},
	} {
		if _, err := runCLI(t, nil, append(args, "--dry-run")...); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestScopedPreviews(t *testing.T) {
	mockPublic(t, func(w http.ResponseWriter, r *http.Request) { t.Errorf("dry run sent %s", r.URL) })
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{[]string{"patterns", "list", "--asset-type", "stocks", "--stage", "breakout", "--direction", "buy", "--pattern-type", "chart_patterns"}, []string{"assetType=STOCKS", `"patternResultType": "BREAKOUT"`, `"patternDirection": "BUY"`, `"patternType": "CHART_PATTERNS"`}},
		{[]string{"setups", "generate", "--symbol", "EUR/USD", "--asset-type", "forex"}, []string{"assetType=FOREX", "symbol=FX_EURUSD"}},
		{[]string{"setups", "list", "--symbols", "EURUSD", "--asset-type", "forex"}, []string{"assetType=FOREX", "symbols=FX_EURUSD"}},
		{[]string{"analytics", "history", "--filter", `{"assetType":"stocks","symbol":"NVDA","analyticsType":["RSI14"]}`}, []string{"assetType=STOCKS", `"analyticsType": "RSI14"`}},
		{[]string{"markets", "preset", "--asset-type", "stocks", "--asset-type", "forex", "--preset", "SR_RESISTANCE_BREAKOUT"}, []string{"assetType=STOCKS", "assetType=FOREX"}},
	} {
		out, err := runCLI(t, nil, append(tc.args, "--dry-run")...)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range tc.want {
			if !strings.Contains(out, want) {
				t.Errorf("%v missing %s in %s", tc.args, want, out)
			}
		}
	}
}

func TestSingleAnalyticsCompatibility(t *testing.T) {
	mockPublic(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"content":[{"symbol":"BTC","analytics":[{"id":"RSI14","name":"RSI","rawValue":"0","value":"0.00"}]},{"symbol":"BTC","analytics":[{"id":"RSI14","name":"RSI"}]}],"totalElements":2}`)
	})
	out, err := runCLI(t, nil, "analytics", "history", "--type", "RSI14", "--symbol", "BTC", "-o", "json")
	if err != nil {
		t.Fatal(err)
	}
	var page struct {
		TotalElements int
		Content       []struct {
			Value     string
			Analytics []struct{ Value, RawValue string }
		}
	}
	if err := json.Unmarshal([]byte(out), &page); err != nil || page.TotalElements != 2 || len(page.Content) != 2 || page.Content[0].Value != "0" || len(page.Content[0].Analytics) != 1 || page.Content[0].Analytics[0].Value != "0.00" || page.Content[0].Analytics[0].RawValue != "0" || page.Content[1].Value != "" {
		t.Fatal(out, err)
	}
}
