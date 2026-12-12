package openapi

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/altfins-com/altfins-cli/cmd"
)

type parameter struct {
	Name, In string
	Schema   struct {
		Type    string
		Maximum int
		Items   struct{ Enum []string }
	}
}

type operation struct {
	RequestBody json.RawMessage
	Parameters  []parameter
}

func (op operation) query(name string) *parameter {
	for i, p := range op.Parameters {
		if p.In == "query" && p.Name == name {
			return &op.Parameters[i]
		}
	}
	return nil
}

type contract struct {
	Paths      map[string]map[string]operation
	Components struct {
		Schemas map[string]struct{ Properties map[string]json.RawMessage }
	}
}

func readContract(t *testing.T) contract {
	t.Helper()
	var spec contract
	b, err := os.ReadFile("altfins-openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &spec); err != nil {
		t.Fatal(err)
	}
	return spec
}

// Compare the command discovery payload with every public v2 REST operation.
func TestPublicRESTCoverage(t *testing.T) {
	want := map[string]operation{}
	scoped := 0
	spec := readContract(t)
	for path, ops := range spec.Paths {
		if strings.HasPrefix(path, "/api/v2/public/") {
			for method, op := range ops {
				want[strings.ToUpper(method)+" "+path] = op
			}
		}
	}
	if len(want) != 21 {
		t.Fatalf("snapshot has %d v2 operations", len(want))
	}
	cli := cmd.NewRootCommand()
	var out bytes.Buffer
	cli.SetOut(&out)
	cli.SetArgs([]string{"commands", "-o", "json"})
	if err := cli.Execute(); err != nil {
		t.Fatal(err)
	}
	type flag struct{ Name string }
	type node struct {
		Endpoint struct{ Method, Path string }
		Flags    []flag
		Children []node
	}
	var root node
	if err := json.Unmarshal(out.Bytes(), &root); err != nil {
		t.Fatal(err)
	}
	var walk func(node)
	walk = func(n node) {
		if e := n.Endpoint; e.Method == "GET" || e.Method == "POST" {
			key := e.Method + " " + e.Path
			op, ok := want[key]
			if !ok {
				t.Errorf("unexpected operation %s", key)
			}
			asset := op.query("assetType")
			if asset != nil {
				scoped++
				if asset.Schema.Type != "array" || !slices.Equal(asset.Schema.Items.Enum, []string{"CRYPTO", "STOCKS", "FOREX"}) {
					t.Errorf("%s has an invalid assetType parameter", key)
				}
			}
			if slices.Contains(n.Flags, flag{"asset-type"}) != (asset != nil) {
				t.Errorf("%s --asset-type differs from the API contract", key)
			}
			delete(want, key)
		}
		for _, child := range n.Children {
			walk(child)
		}
	}
	walk(root)
	if scoped != 10 {
		t.Errorf("expected 10 operations with assetType, got %d", scoped)
	}
	for key := range want {
		t.Errorf("missing CLI command for %s", key)
	}
}

func TestSnapshotAndHistoryContract(t *testing.T) {
	spec := readContract(t)
	snapshot := spec.Paths["/api/v2/public/ohlcv/snapshot-requests"]["get"]
	if len(snapshot.RequestBody) != 0 || snapshot.query("symbols") == nil || snapshot.query("timeInterval") == nil || snapshot.query("assetType") == nil {
		t.Errorf("expected a bodyless GET snapshot, got %+v", snapshot)
	}
	for _, path := range []string{"ohlcv/history-requests", "analytics/search-requests"} {
		size := spec.Paths["/api/v2/public/"+path]["post"].query("size")
		if size == nil || size.Schema.Maximum != 1000 {
			t.Errorf("%s must cap the page size at 1000", path)
		}
	}
	schemas := spec.Components.Schemas
	var types struct {
		OneOf []struct {
			Type               string
			MinItems, MaxItems int
			Ref                string `json:"$ref"`
		}
	}
	if err := json.Unmarshal(schemas["AltfinsAnalyticsHistorySearchRequest"].Properties["analyticsType"], &types); err != nil {
		t.Fatal(err)
	}
	if len(types.OneOf) != 2 || types.OneOf[0].Type != "array" ||
		types.OneOf[0].MinItems != 1 || types.OneOf[0].MaxItems != 20 ||
		types.OneOf[1].Ref != "#/components/schemas/AnalyticsTypeID" {
		t.Errorf("expected 1 to 20 analytics IDs or one scalar ID, got %+v", types)
	}
}

func TestMarketResponseFields(t *testing.T) {
	schemas := readContract(t).Components.Schemas
	for model, fields := range map[string][]string{
		"AssetInfo":            {"symbol", "name", "assetType", "platforms"},
		"AnalyticsTypeDto":     {"id", "name"},
		"ValueTypeDto":         {"id", "name"},
		"PublicOHLCVData":      {"name", "assetType"},
		"AnalyticsHistoryData": {"symbol", "name", "assetType", "time", "analytics"},
		"AnalyticsValue":       {"id", "name", "value", "rawValue", "candleEnd", "supports", "resistances"},
		"ApiSignalFeed":        {"assetType", "eventDetails"},
		"SignalEventDetails":   {"kind"},
	} {
		for _, field := range fields {
			if schemas[model].Properties[field] == nil {
				t.Errorf("missing %s.%s", model, field)
			}
		}
	}
}
