package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/altfins-com/altfins-cli/internal/altfins"
	"github.com/altfins-com/altfins-cli/internal/app"
)

const (
	annotationEndpointMethod = "altfins:method"
	annotationEndpointPath   = "altfins:path"
)

type pagingFlags struct {
	page int
	size int
	sort []string
}

type jsonBodyFlags struct {
	filter    string
	stdinJSON bool
}

func (f *pagingFlags) bind(cmd *cobra.Command) {
	cmd.Flags().IntVar(&f.page, "page", 0, "Zero-based page index")
	cmd.Flags().IntVar(&f.size, "size", 0, "Page size")
	cmd.Flags().StringArrayVar(&f.sort, "sort", nil, "Sort expressions (repeatable)")
}

func (f *pagingFlags) value() altfins.Paging {
	return altfins.Paging{
		Page: f.page,
		Size: f.size,
		Sort: f.sort,
	}
}

func (f *jsonBodyFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.filter, "filter", "", "JSON filter or @path/to/filter.json")
	cmd.Flags().BoolVar(&f.stdinJSON, "stdin-json", false, "Read filter JSON from stdin")
}

func loadBodyFlags(cmd *cobra.Command, flags jsonBodyFlags) (map[string]any, error) {
	body, err := app.LoadJSONObject(flags.filter, flags.stdinJSON, cmd.InOrStdin())
	if err == nil && body == nil {
		return nil, fmt.Errorf("expected a JSON object")
	}
	if err == nil && cmd.Flags().Lookup("asset-type") != nil {
		if v, ok := body["assetType"]; ok {
			if cmd.Flags().Changed("asset-type") || (cmd.Flags().Lookup("asset-class") != nil && cmd.Flags().Changed("asset-class")) {
				return nil, fmt.Errorf("provide assetType in the filter or via a flag only once")
			}
			values, err := altfins.StringList(v)
			if err != nil {
				return nil, fmt.Errorf("assetType: %w", err)
			}
			if err := cmd.Flags().Set("asset-type", strings.Join(values, ",")); err != nil {
				return nil, err
			}
			delete(body, "assetType")
		}
	}
	return body, err
}

func csvValues(value string) []string {
	return app.ParseCSV(value)
}

func factoryFor(cmd *cobra.Command) (*app.Factory, error) {
	factory := app.FactoryFromContext(cmd.Context())
	if factory == nil {
		return nil, fmt.Errorf("internal error: command factory not initialized")
	}
	return factory, nil
}

func bindAssetTypes(cmd *cobra.Command) {
	cmd.Flags().StringSlice("asset-type", nil, "Filter by crypto, stocks or forex (comma-separated or repeated)")
	if cmd.Flags().Lookup("asset-class") != nil {
		cmd.MarkFlagsMutuallyExclusive("asset-class", "asset-type")
	}
}

func clientFor(cmd *cobra.Command) (*altfins.Client, error) {
	factory, err := factoryFor(cmd)
	if err != nil {
		return nil, err
	}
	client, err := factory.NewClient()
	if err != nil || cmd.Flags().Lookup("asset-type") == nil {
		return client, err
	}
	if cmd.Flags().Changed("asset-type") {
		values, err := cmd.Flags().GetStringSlice("asset-type")
		if err != nil {
			return nil, err
		}
		return client.WithAssetTypes(values...)
	}
	if flag := cmd.Flags().Lookup("asset-class"); flag != nil && flag.Changed {
		return client.WithAssetTypes(flag.Value.String())
	}
	return client, nil
}

func mcpClientFor(cmd *cobra.Command) (*altfins.MCPClient, error) {
	factory, err := factoryFor(cmd)
	if err != nil {
		return nil, err
	}
	return factory.NewMCPClient()
}

// mcpListValue normalizes a decoded MCP tool payload into the shape the output
// layer renders best: a list of objects when the payload is an array (or an
// object wrapping a `content`/`data`/`items` array), otherwise the object (or
// the raw value) as-is. It keeps unknown response shapes printable without
// pinning typed structs the server has not been sampled against yet.
func mcpListValue(raw json.RawMessage) any {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return []map[string]any{}
	}
	var asList []map[string]any
	if err := json.Unmarshal(raw, &asList); err == nil {
		return asList
	}
	var asObject map[string]any
	if err := json.Unmarshal(raw, &asObject); err == nil {
		for _, key := range []string{"content", "data", "items", "results", "events", "holdings", "wallets", "balances", "portfolio", "exchanges"} {
			if inner, ok := asObject[key].([]any); ok {
				return toMapSlice(inner)
			}
		}
		return asObject
	}
	var anyVal any
	if err := json.Unmarshal(raw, &anyVal); err == nil {
		return anyVal
	}
	return trimmed
}

func toMapSlice(items []any) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if m, ok := item.(map[string]any); ok {
			out = append(out, m)
		} else {
			out = append(out, map[string]any{"value": item})
		}
	}
	return out
}

func handleResult(cmd *cobra.Command, data any, err error) error {
	factory, factoryErr := factoryFor(cmd)
	if factoryErr != nil {
		return factoryErr
	}
	return factory.HandleCommandResult(data, err)
}

func annotateEndpoint(cmd *cobra.Command, method, path string) {
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations[annotationEndpointMethod] = method
	cmd.Annotations[annotationEndpointPath] = path
}

func endpointFor(cmd *cobra.Command) map[string]string {
	method := cmd.Annotations[annotationEndpointMethod]
	path := cmd.Annotations[annotationEndpointPath]
	if method == "" || path == "" {
		return nil
	}
	return map[string]string{
		"method": method,
		"path":   path,
	}
}

func mustJSON(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprintf("%v", value)
	}
	return string(data)
}

func writePlainTable(w io.Writer, headers []string, rows [][]string) error {
	return app.WriteOutput(w, []map[string]any{
		{"_headers": strings.Join(headers, ","), "_rows": mustJSON(rows)},
	}, "json", nil)
}
