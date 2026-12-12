package altfins

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

// StringList accepts a single identifier or a JSON array, without silently dropping entries.
func StringList(v any) ([]string, error) {
	var out []string
	switch a := v.(type) {
	case string:
		out = []string{a}
	case []string:
		out = slices.Clone(a)
	case []any:
		for _, entry := range a {
			s, _ := entry.(string)
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("expected a non-empty list of strings")
	}
	for i, val := range out {
		out[i] = strings.TrimSpace(val)
		if out[i] == "" || strings.Contains(val, ",") {
			return nil, fmt.Errorf("expected one non-empty identifier per entry")
		}
	}
	return out, nil
}

// WithAssetTypes scopes a copy, so a chart can select one market independently of its list.
func (c Client) WithAssetTypes(values ...string) (*Client, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("asset type is required")
	}
	c.assetTypes = nil
	for _, value := range values {
		kind := strings.ToUpper(strings.TrimSpace(value))
		switch kind {
		case "STOCK":
			kind = "STOCKS"
		case "CRYPTO", "STOCKS", "FOREX":
		default:
			return nil, fmt.Errorf("unknown asset type %q (use crypto, stocks or forex)", value)
		}
		if !slices.Contains(c.assetTypes, kind) {
			c.assetTypes = append(c.assetTypes, kind)
		}
	}
	return &c, nil
}

func (c *Client) Symbols(ctx context.Context) ([]AssetInfo, error) {
	var rows []AssetInfo
	if err := c.do(ctx, http.MethodGet, PublicAPI+"symbols", nil, nil, &rows); err != nil {
		return nil, err
	}
	out := rows[:0]
	hasFX := false
	for _, a := range rows {
		if a.Symbol == "" {
			a.Symbol = a.Name
			if a.AssetType == "" {
				switch {
				case strings.HasPrefix(a.Symbol, "CS_"):
					a.AssetType = "STOCKS"
				case strings.HasPrefix(a.Symbol, "FX_"):
					a.AssetType = "FOREX"
				default:
					a.AssetType = "CRYPTO"
				}
			}
		} else if a.FriendlyName == "" {
			a.FriendlyName = a.Name
		}
		if len(c.assetTypes) > 0 && !slices.Contains(c.assetTypes, a.AssetType) {
			continue
		}
		hasFX = hasFX || a.AssetType == "FOREX"
		out = append(out, a)
	}
	// The unfiltered and all-three catalogues can omit the entire forex market.
	if !hasFX && (len(c.assetTypes) == 0 || len(c.assetTypes) == 3) {
		fx, _ := c.WithAssetTypes("FOREX")
		pairs, err := fx.Symbols(ctx)
		if err != nil {
			return nil, err
		}
		out = append(out, pairs...)
	}
	return out, nil
}

func pairCode(s string) string {
	return strings.ReplaceAll(strings.TrimPrefix(strings.ToUpper(s), "FX_"), "/", "")
}

// Use the current catalogue ID for a pair. A bare six-letter token is ambiguous
// outside a forex-only selection, so leave it unchanged there.
func (c *Client) resolvePairs(ctx context.Context, ids []string) error {
	var pairs map[string]string
	for i, id := range ids {
		slash := len(id) == 7 && id[3] == '/'
		compact := len(id) == 6 && len(c.assetTypes) == 1 && c.assetTypes[0] == "FOREX"
		if !slash && !compact {
			continue
		}
		code := pairCode(id)
		if c.dryRun {
			ids[i] = "FX_" + code
			continue
		}
		if pairs == nil {
			fx, _ := c.WithAssetTypes("FOREX")
			rows, err := fx.Symbols(ctx)
			if err != nil {
				return err
			}
			pairs = make(map[string]string, len(rows))
			for _, a := range rows {
				pairs[pairCode(a.Symbol)] = a.Symbol
			}
		}
		if pairs[code] == "" {
			return fmt.Errorf("unknown forex pair %q, check af refs symbols --asset-type forex", id)
		}
		ids[i] = pairs[code]
	}
	return nil
}

func (c *Client) resolveSymbols(ctx context.Context, filter map[string]any) error {
	for _, key := range []string{"symbol", "symbols"} {
		v, ok := filter[key]
		if !ok {
			continue
		}
		ids, err := StringList(v)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		if key == "symbol" && len(ids) != 1 {
			return fmt.Errorf("expected one symbol")
		}
		if err := c.resolvePairs(ctx, ids); err != nil {
			return err
		}
		if key == "symbol" {
			filter[key] = ids[0]
		} else {
			filter[key] = ids
		}
	}
	return nil
}

func (c *Client) OHLCVSnapshot(ctx context.Context, filter map[string]any) ([]OHLCVData, error) {
	var out []OHLCVData
	q := url.Values{}
	for k, v := range filter {
		switch k {
		case "symbols":
			ids, err := StringList(v)
			if err != nil {
				return nil, fmt.Errorf("symbols: %w", err)
			}
			q[k] = ids
		case "timeInterval":
			interval, err := scalarFilter(v)
			if err != nil {
				return nil, fmt.Errorf("timeInterval: %w", err)
			}
			q.Set(k, interval)
		default:
			return nil, fmt.Errorf("unsupported snapshot field %q", k)
		}
	}
	if err := c.resolvePairs(ctx, q["symbols"]); err != nil {
		return nil, err
	}
	return out, c.do(ctx, http.MethodGet, PublicAPI+"ohlcv/snapshot-requests", q, nil, &out)
}
