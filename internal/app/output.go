package app

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/altfins-com/altfins-cli/internal/altfins"
)

type tableData struct {
	Headers []string
	Rows    [][]string
}

func WriteOutput(w io.Writer, data any, format string, fields []string) error {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "table":
		tabular, err := toTableData(data, fields)
		if err != nil {
			return err
		}
		return writeTable(w, tabular)
	case "json":
		projected, err := projectJSONOutput(data, fields)
		if err != nil {
			return err
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(projected)
	case "jsonl":
		return writeJSONL(w, data, fields)
	case "csv":
		tabular, err := toTableData(data, fields)
		if err != nil {
			return err
		}
		return writeCSV(w, tabular)
	default:
		return fmt.Errorf("unsupported output format %q", format)
	}
}

func writeJSONL(w io.Writer, data any, fields []string) error {
	items, err := projectJSONItems(data, fields)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	for _, item := range items {
		if err := enc.Encode(item); err != nil {
			return err
		}
	}
	return nil
}

func writeCSV(w io.Writer, data tableData) error {
	writer := csv.NewWriter(w)
	if err := writer.Write(data.Headers); err != nil {
		return err
	}
	for _, row := range data.Rows {
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func writeTable(w io.Writer, data tableData) error {
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, strings.Join(data.Headers, "\t")); err != nil {
		return err
	}
	for _, row := range data.Rows {
		if _, err := fmt.Fprintln(tw, strings.Join(row, "\t")); err != nil {
			return err
		}
	}
	return tw.Flush()
}

func toJSONItems(data any) []any {
	switch value := data.(type) {
	case altfins.Page[map[string]any]:
		return toAnySlice(value.Content)
	case altfins.Page[altfins.ScreenerSearchResult]:
		return toAnySlice(value.Content)
	case altfins.Page[altfins.SignalFeedItem]:
		return toAnySlice(value.Content)
	case altfins.Page[altfins.NewsSummary]:
		return toAnySlice(value.Content)
	case altfins.Page[altfins.OHLCVData]:
		return toAnySlice(value.Content)
	case altfins.Page[altfins.AnalyticsHistoryData]:
		return toAnySlice(value.Content)
	case altfins.Page[altfins.TechnicalAnalysisSummary]:
		return toAnySlice(value.Content)
	case []altfins.AssetInfo:
		return toAnySlice(value)
	case []string:
		return toAnySlice(value)
	case []altfins.ValueType:
		return toAnySlice(value)
	case []altfins.SignalLabel:
		return toAnySlice(value)
	case []altfins.AnalyticsType:
		return toAnySlice(value)
	case []altfins.OHLCVData:
		return toAnySlice(value)
	case []map[string]any:
		return toAnySlice(value)
	case map[string]any:
		return []any{value}
	default:
		return []any{data}
	}
}

func toTableData(data any, fields []string) (tableData, error) {
	switch value := data.(type) {
	case map[string]any:
		headers := []string{"key", "value"}
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		rows := make([][]string, 0, len(keys))
		for _, key := range keys {
			rows = append(rows, []string{key, stringify(value[key])})
		}
		return projectTable(tableData{Headers: headers, Rows: rows}, fields), nil
	case []map[string]any:
		return tabularMaps(value, fields), nil
	case altfins.Page[map[string]any]:
		return tabularMaps(value.Content, fields), nil
	case altfins.Record:
		return tabularMaps([]map[string]any{value}, fields), nil
	case []altfins.AssetInfo:
		if len(fields) == 0 {
			fields = []string{"symbol", "assetType", "name"}
		}
		return projectTable(tableData{
			Headers: []string{"symbol", "assetType", "name", "friendlyName", "platforms"},
			Rows:    mapAssets(value),
		}, fields), nil
	case []string:
		rows := make([][]string, 0, len(value))
		for _, item := range value {
			rows = append(rows, []string{item})
		}
		return projectTable(tableData{Headers: []string{"value"}, Rows: rows}, fields), nil
	case []altfins.ValueType:
		if len(fields) == 0 {
			fields = []string{"id", "name"}
		}
		rows := make([][]string, 0, len(value))
		for _, item := range value {
			rows = append(rows, []string{item.ID, item.Name, item.FriendlyName})
		}
		return projectTable(tableData{Headers: []string{"id", "name", "friendlyName"}, Rows: rows}, fields), nil
	case []altfins.SignalLabel:
		rows := make([][]string, 0, len(value))
		for _, item := range value {
			rows = append(rows, []string{item.SignalKey, item.SignalType, fmt.Sprintf("%t", item.TrendSensitive), item.NameBullish, item.NameBearish})
		}
		return projectTable(tableData{Headers: []string{"signalKey", "signalType", "trendSensitive", "nameBullish", "nameBearish"}, Rows: rows}, fields), nil
	case []altfins.AnalyticsType:
		if len(fields) == 0 {
			fields = []string{"id", "name"}
			if slices.ContainsFunc(value, func(item altfins.AnalyticsType) bool { return item.IsNumerical != nil }) {
				fields = append(fields, "isNumerical")
			}
		}
		rows := make([][]string, 0, len(value))
		for _, item := range value {
			numeric := ""
			if item.IsNumerical != nil {
				numeric = fmt.Sprint(*item.IsNumerical)
			}
			rows = append(rows, []string{item.ID, item.Name, item.FriendlyName, numeric})
		}
		return projectTable(tableData{Headers: []string{"id", "name", "friendlyName", "isNumerical"}, Rows: rows}, fields), nil
	case int64:
		return tableData{Headers: []string{"value"}, Rows: [][]string{{fmt.Sprintf("%d", value)}}}, nil
	case altfins.PermitsInfo:
		return projectTable(tableData{
			Headers: []string{"availablePermits", "monthlyAvailablePermits", "minuteAvailableRateLimitUnits", "monthlyAvailableAiTradeSetupPrompts"},
			Rows:    [][]string{{counter(value.AvailablePermits), counter(value.MonthlyAvailablePermits), counter(value.MinuteAvailableRateLimitUnits), counter(value.MonthlyAvailableAiTradeSetupPrompts)}},
		}, fields), nil
	case altfins.Page[altfins.ScreenerSearchResult]:
		return tabularScreenerPage(value, fields), nil
	case altfins.Page[altfins.SignalFeedItem]:
		headers := []string{"timestamp", "symbol", "assetType", "symbolName", "direction", "bullish", "signalKey", "signalName", "signalPrice", "lastPrice", "priceChange", "marketCap", "eventKind", "levels"}
		withEvent := slices.Contains(fields, "eventDetails")
		if withEvent {
			headers = append(headers, "eventDetails")
		}
		rows := make([][]string, 0, len(value.Content))
		for _, item := range value.Content {
			var price, kind, levels, event string
			if e := item.EventDetails; e != nil {
				price, kind = e.SignalPrice, e.Kind
				if len(e.Levels) > 0 {
					levels = stringify(e.Levels)
				}
				if withEvent {
					event = stringify(e)
				}
			}
			row := []string{item.Timestamp.Format(time.RFC3339), item.Symbol, item.AssetType, item.SymbolName, item.DirectionLabel(), item.BullishText(), item.SignalKey, item.SignalName, price, item.LastPrice, item.PriceChange, item.MarketCap, kind, levels}
			if withEvent {
				row = append(row, event)
			}
			rows = append(rows, row)
		}
		return projectTable(tableData{Headers: headers, Rows: rows}, fields), nil
	case altfins.Page[altfins.NewsSummary]:
		rows := make([][]string, 0, len(value.Content))
		for _, item := range value.Content {
			rows = append(rows, []string{
				fmt.Sprintf("%d", item.MessageID),
				fmt.Sprintf("%d", item.SourceID),
				item.Timestamp.Format(time.RFC3339),
				item.SourceName,
				item.Title,
				item.URL,
			})
		}
		return projectTable(tableData{Headers: []string{"messageId", "sourceId", "timestamp", "sourceName", "title", "url"}, Rows: rows}, fields), nil
	case altfins.NewsSummary:
		return projectTable(tableData{
			Headers: []string{"messageId", "sourceId", "timestamp", "sourceName", "title", "url", "content"},
			Rows:    [][]string{{fmt.Sprintf("%d", value.MessageID), fmt.Sprintf("%d", value.SourceID), value.Timestamp.Format(time.RFC3339), value.SourceName, value.Title, value.URL, value.Content}},
		}, fields), nil
	case []altfins.OHLCVData:
		return ohlcvRows(value, fields), nil
	case altfins.Page[altfins.OHLCVData]:
		return ohlcvRows(value.Content, fields), nil
	case altfins.Page[altfins.AnalyticsHistoryData]:
		if len(value.Content) > 0 && len(value.Content[0].Analytics) > 0 {
			if len(fields) == 0 {
				fields = []string{"symbol", "assetType", "name", "time"}
				for _, metric := range value.Content[0].Analytics {
					fields = append(fields, metric.ID)
				}
			}
			rows := make([]map[string]any, 0, len(value.Content))
			for _, item := range value.Content {
				row, err := normalizeJSONValue(item)
				if err != nil {
					return tableData{}, err
				}
				rows = append(rows, flattenJSONObject(row.(map[string]any)))
			}
			return tabularMaps(rows, fields), nil
		}
		headers := []string{"symbol", "time", "value", "nonNumericalValue"}
		for _, item := range value.Content {
			if item.SupportResistance != nil {
				headers = append(headers, "supportResistance")
				break
			}
		}
		rows := make([][]string, 0, len(value.Content))
		for _, item := range value.Content {
			row := []string{item.Symbol, item.Time.Format(time.RFC3339), item.Value, item.NonNumericalValue}
			if len(headers) > len(row) {
				levels := ""
				if item.SupportResistance != nil {
					levels = stringify(item.SupportResistance)
				}
				row = append(row, levels)
			}
			rows = append(rows, row)
		}
		return projectTable(tableData{Headers: headers, Rows: rows}, fields), nil
	case altfins.Page[altfins.TechnicalAnalysisSummary]:
		rows := make([][]string, 0, len(value.Content))
		for _, item := range value.Content {
			rows = append(rows, []string{
				item.Symbol,
				item.FriendlyName,
				item.UpdatedDate.Format(time.RFC3339),
				item.NearTermOutlook,
				item.PatternType,
				item.PatternStage,
				item.Description,
				item.ImgChartURL,
			})
		}
		return projectTable(tableData{Headers: []string{"symbol", "friendlyName", "updatedDate", "nearTermOutlook", "patternType", "patternStage", "description", "imgChartUrl"}, Rows: rows}, fields), nil
	default:
		payload, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return tableData{}, fmt.Errorf("render table fallback: %w", err)
		}
		return tableData{Headers: []string{"json"}, Rows: [][]string{{string(payload)}}}, nil
	}
}

func counter(v *int64) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(*v)
}

func mapAssets(items []altfins.AssetInfo) [][]string {
	rows := make([][]string, 0, len(items))
	for _, item := range items {
		rows = append(rows, []string{item.Symbol, item.AssetType, item.Name, item.FriendlyName, stringify(item.Platforms)})
	}
	return rows
}

func ohlcvRows(items []altfins.OHLCVData, fields []string) tableData {
	rows := make([][]string, 0, len(items))
	for _, item := range items {
		rows = append(rows, []string{
			item.Symbol, item.AssetType, item.Name,
			item.Time.Format(time.RFC3339Nano),
			item.Open,
			item.High,
			item.Low,
			item.Close,
			item.Volume,
		})
	}
	return projectTable(tableData{Headers: []string{"symbol", "assetType", "name", "time", "open", "high", "low", "close", "volume"}, Rows: rows}, fields)
}

func tabularScreenerPage(page altfins.Page[altfins.ScreenerSearchResult], fields []string) tableData {
	headers := []string{"symbol", "name", "lastPrice"}
	hasType := slices.ContainsFunc(page.Content, func(row altfins.ScreenerSearchResult) bool { return row.AssetType != "" })
	if hasType {
		headers = append(headers, "assetType")
	}
	additional := make([]string, 0)
	keySet := map[string]struct{}{}
	for _, item := range page.Content {
		for key := range item.AdditionalData {
			if _, ok := keySet[key]; !ok {
				keySet[key] = struct{}{}
				additional = append(additional, key)
			}
		}
	}
	sort.Strings(additional)
	headers = append(headers, additional...)

	rows := make([][]string, 0, len(page.Content))
	for _, item := range page.Content {
		row := []string{item.Symbol, item.Name, item.LastPrice}
		if hasType {
			row = append(row, item.AssetType)
		}
		for _, key := range additional {
			row = append(row, stringify(item.AdditionalData[key]))
		}
		rows = append(rows, row)
	}
	return projectTable(tableData{Headers: headers, Rows: rows}, fields)
}

func projectTable(in tableData, fields []string) tableData {
	if len(fields) == 0 {
		return in
	}
	indexByHeader := make(map[string]int, len(in.Headers))
	for idx, header := range in.Headers {
		indexByHeader[header] = idx
	}
	headers := make([]string, 0, len(fields))
	indices := make([]int, 0, len(fields))
	for _, field := range fields {
		if idx, ok := indexByHeader[field]; ok {
			headers = append(headers, field)
			indices = append(indices, idx)
		}
	}
	if len(headers) == 0 {
		return in
	}
	rows := make([][]string, 0, len(in.Rows))
	for _, row := range in.Rows {
		projected := make([]string, 0, len(indices))
		for _, idx := range indices {
			if idx < len(row) {
				projected = append(projected, row[idx])
			} else {
				projected = append(projected, "")
			}
		}
		rows = append(rows, projected)
	}
	return tableData{Headers: headers, Rows: rows}
}

func tabularMaps(items []map[string]any, fields []string) tableData {
	headers := make([]string, 0)
	seen := map[string]struct{}{}
	for _, item := range items {
		for key := range item {
			if _, ok := seen[key]; !ok {
				seen[key] = struct{}{}
				headers = append(headers, key)
			}
		}
	}
	sort.Strings(headers)
	rows := make([][]string, 0, len(items))
	for _, item := range items {
		row := make([]string, 0, len(headers))
		for _, header := range headers {
			row = append(row, stringify(item[header]))
		}
		rows = append(rows, row)
	}
	return projectTable(tableData{Headers: headers, Rows: rows}, fields)
}

func stringify(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case fmt.Stringer:
		return typed.String()
	case time.Time:
		return typed.Format(time.RFC3339)
	default:
		payload, err := json.Marshal(typed)
		if err != nil {
			return fmt.Sprintf("%v", typed)
		}
		return string(payload)
	}
}

func projectJSONOutput(data any, fields []string) (any, error) {
	if len(fields) == 0 {
		return data, nil
	}

	switch value := data.(type) {
	case altfins.Page[map[string]any], altfins.Page[altfins.ScreenerSearchResult],
		altfins.Page[altfins.SignalFeedItem],
		altfins.Page[altfins.NewsSummary],
		altfins.Page[altfins.OHLCVData],
		altfins.Page[altfins.AnalyticsHistoryData],
		altfins.Page[altfins.TechnicalAnalysisSummary]:
		generic, err := normalizeJSONValue(value)
		if err != nil {
			return nil, err
		}
		page, ok := generic.(map[string]any)
		if !ok {
			return generic, nil
		}
		content, ok := page["content"].([]any)
		if !ok {
			return page, nil
		}
		projected := cloneMap(page)
		projected["content"] = projectJSONArray(content, fields)
		return projected, nil
	default:
		generic, err := normalizeJSONValue(value)
		if err != nil {
			return nil, err
		}
		return projectJSONAny(generic, fields), nil
	}
}

func projectJSONItems(data any, fields []string) ([]any, error) {
	items := toJSONItems(data)
	if len(fields) == 0 {
		return items, nil
	}

	projected := make([]any, 0, len(items))
	for _, item := range items {
		generic, err := normalizeJSONValue(item)
		if err != nil {
			return nil, err
		}
		projected = append(projected, projectJSONAny(generic, fields))
	}
	return projected, nil
}

func normalizeJSONValue(data any) (any, error) {
	payload, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("normalize json output: %w", err)
	}
	var generic any
	decoder := json.NewDecoder(strings.NewReader(string(payload)))
	decoder.UseNumber()
	if err := decoder.Decode(&generic); err != nil {
		return nil, fmt.Errorf("decode json output: %w", err)
	}
	return generic, nil
}

func projectJSONAny(value any, fields []string) any {
	switch typed := value.(type) {
	case map[string]any:
		return projectJSONObject(typed, fields)
	case []any:
		return projectJSONArray(typed, fields)
	default:
		if len(fields) == 1 && fields[0] == "value" {
			return map[string]any{"value": typed}
		}
		return typed
	}
}

func projectJSONArray(items []any, fields []string) []any {
	projected := make([]any, 0, len(items))
	for _, item := range items {
		projected = append(projected, projectJSONAny(item, fields))
	}
	return projected
}

func projectJSONObject(item map[string]any, fields []string) map[string]any {
	flattened := flattenJSONObject(item)
	if len(fields) == 0 {
		return flattened
	}

	projected := make(map[string]any, len(fields))
	matched := false
	for _, field := range fields {
		if value, ok := flattened[field]; ok {
			projected[field] = value
			matched = true
		}
	}
	if matched {
		return projected
	}
	return flattened
}

func flattenJSONObject(item map[string]any) map[string]any {
	flattened := cloneMap(item)
	if e, ok := item["eventDetails"].(map[string]any); ok {
		flattened["eventKind"] = e["kind"]
		flattened["signalPrice"] = e["signalPrice"]
		flattened["levels"] = e["levels"]
	} else if _, signal := item["signalKey"]; signal && item["timestamp"] != nil {
		flattened["eventDetails"] = nil
		flattened["eventKind"], flattened["signalPrice"], flattened["levels"] = nil, nil, nil
	}
	if metrics, ok := item["analytics"].([]any); ok {
		for _, entry := range metrics {
			m, ok := entry.(map[string]any)
			if !ok {
				continue
			}
			id, ok := m["id"].(string)
			if !ok {
				continue
			}
			v := m["value"]
			if raw, ok := m["rawValue"]; ok {
				v = raw
			}
			if _, ok := m["candleEnd"]; ok {
				v = m
			}
			if _, exists := flattened[id]; !exists {
				flattened[id] = v
			}
		}
	}
	additional, _ := flattened["additionalData"].(map[string]any)
	for key, value := range additional {
		if _, exists := flattened[key]; !exists {
			flattened[key] = value
		}
	}
	return flattened
}

func cloneMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func toAnySlice[T any](items []T) []any {
	out := make([]any, 0, len(items))
	for _, item := range items {
		out = append(out, item)
	}
	return out
}
