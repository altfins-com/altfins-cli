package altfins

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

func (a AssetInfo) alias() string {
	switch a.AssetType {
	case "STOCKS":
		return "CS_" + strings.TrimPrefix(a.Symbol, "CS_")
	case "FOREX":
		return "FX_" + pairCode(a.Symbol)
	}
	return a.Symbol
}

func FilterSymbols(catalogue []AssetInfo, class, search string) ([]AssetInfo, error) {
	kind := strings.ToUpper(class)
	switch kind {
	case "STOCK":
		kind = "STOCKS"
	case "", "FOREX":
	default:
		return nil, fmt.Errorf("unknown asset class %q (use stock or forex)", class)
	}
	needle := strings.ToUpper(strings.TrimSpace(search))
	matches := []AssetInfo{}
	for _, asset := range catalogue {
		if kind != "" && asset.AssetType != kind {
			continue
		}
		if strings.Contains(strings.ToUpper(asset.Symbol), needle) ||
			strings.Contains(strings.ToUpper(asset.Name), needle) ||
			strings.Contains(strings.ToUpper(asset.FriendlyName), needle) ||
			strings.Contains(strings.ToUpper(asset.alias()), needle) ||
			(asset.AssetType == "FOREX" && pairCode(asset.Symbol) == pairCode(needle)) {
			matches = append(matches, asset)
		}
	}
	return matches, nil
}

// Accept legacy single-item arrays, but never widen an unsupported multi-value filter.
func scalarFilter(v any) (string, error) {
	switch v := v.(type) {
	case string:
		if s := strings.TrimSpace(v); s != "" && !strings.Contains(s, ",") {
			return s, nil
		}
	case []any:
		if len(v) == 1 {
			if s, ok := v[0].(string); ok {
				return scalarFilter(s)
			}
		}
	}
	return "", fmt.Errorf("expected exactly one value")
}

func normalizeMarketFilter(filter map[string]any) error {
	for _, key := range []string{"tradingTypeFilter", "exchangeFilter"} {
		if v, ok := filter[key]; ok {
			s, err := scalarFilter(v)
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			filter[key] = s
		}
	}
	if v, ok := filter["supportResistanceLookBackIntervals"]; ok {
		n, err := strconv.Atoi(fmt.Sprint(v))
		if err != nil || n < 1 || n > 5 {
			return fmt.Errorf("supportResistanceLookBackIntervals must be an integer from 1 to 5")
		}
		filter["supportResistanceLookBackIntervals"] = n
	}
	return nil
}

func emptyMarketPage(paging Paging) Page[ScreenerSearchResult] {
	return Page[ScreenerSearchResult]{Size: paging.Size, Number: paging.Page, First: paging.Page == 0, Last: true, Sort: []OrderModel{}, Content: []ScreenerSearchResult{}}
}

func (c *Client) MarketsByClass(ctx context.Context, paging Paging, filter map[string]any, class string) (Page[ScreenerSearchResult], error) {
	empty := emptyMarketPage(paging)
	if _, err := FilterSymbols(nil, class, ""); err != nil {
		return empty, err
	}
	// Narrow to an explicitly supplied list, including an explicitly empty one.
	var requested map[string]bool
	if v, ok := filter["symbols"]; ok {
		switch ids := v.(type) {
		case []string:
			if len(ids) == 0 {
				return empty, nil
			}
		case []any:
			if len(ids) == 0 {
				return empty, nil
			}
		default:
			return empty, fmt.Errorf("symbols must be an array of identifiers")
		}
		ids, err := StringList(v)
		if err != nil {
			return empty, err
		}
		requested = map[string]bool{}
		for _, id := range ids {
			requested[strings.ToUpper(strings.ReplaceAll(id, "/", ""))] = true
		}
	}
	catalogue, err := c.Symbols(ctx)
	if preview, ok := IsDryRun(err); ok {
		_, searchErr := c.MarketsSearch(ctx, paging, filter)
		if search, ok := IsDryRun(searchErr); ok {
			search.Preview.Discovery = &preview.Preview
			search.Preview.Selection = "Resolve " + class + " catalogue IDs, intersect any supplied symbols, then search once with all matching IDs. Skip search on an empty selection."
		}
		return empty, searchErr
	}
	if err != nil {
		return empty, err
	}
	matches, err := FilterSymbols(catalogue, class, "")
	if err != nil {
		return empty, err
	}
	ids := []string{}
	for _, asset := range matches {
		if requested == nil || requested[asset.Symbol] || requested[asset.alias()] || (asset.AssetType == "FOREX" && requested[pairCode(asset.Symbol)]) {
			ids = append(ids, asset.Symbol)
		}
	}
	if len(ids) == 0 {
		return empty, nil
	}
	filter["symbols"] = ids
	return c.MarketsSearch(ctx, paging, filter)
}
