// Unless explicitly stated otherwise all files in this repository are licensed under the Apache License, Version 2.0.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2026 Datadog, Inc.

package yamlutil

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/DataDog/experiments-metric-sync-cli/internal/model"
	"github.com/DataDog/experiments-metric-sync-cli/internal/payload"
	"github.com/DataDog/experiments-metric-sync-cli/internal/validate"
)

// TestTeamOmittedVersusExplicitClear covers the four shapes a YAML reader can
// write for teams, because the server treats them differently: an absent key
// preserves existing teams while an empty list clears them. A bare `teams:` (or
// `teams: ~`) decodes to null, which the model cannot tell apart from omission,
// so it preserves teams and is documented as doing so.
func TestTeamOmittedVersusExplicitClear(t *testing.T) {
	for _, tc := range []struct {
		name    string
		yaml    string
		present bool
		want    string
	}{
		{name: "omitted"},
		{name: "null", yaml: "    teams:\n"},
		{name: "explicit clear", yaml: "    teams: []\n", present: true, want: `"teams":[]`},
		{name: "list", yaml: "    teams: [checkout, growth]\n", present: true, want: `"teams":["checkout","growth"]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeYAML(t, "schema_version: 1\nsync_tag: test\nmetrics:\n  - sync_id: revenue\n    name: Revenue\n    metric_type: simple\n"+tc.yaml)
			config, err := LoadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(config.Metrics[0])
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(string(raw), `"teams"`); got != tc.present {
				t.Fatalf("teams presence = %t, want %t in %s", got, tc.present, raw)
			}
			if tc.want != "" && !strings.Contains(string(raw), tc.want) {
				t.Fatalf("teams = %s, want %s", raw, tc.want)
			}

			request, _, err := payload.Build([]model.FileConfig{{Path: path, Config: config}})
			if err != nil {
				t.Fatal(err)
			}
			requestRaw, err := json.Marshal(request)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(string(requestRaw), `"teams"`); got != tc.present {
				t.Fatalf("submitted payload teams presence = %t, want %t in %s", got, tc.present, requestRaw)
			}
		})
	}
}

func TestTeamYAMLValidatesEndToEnd(t *testing.T) {
	path := writeYAML(t, `schema_version: 1
sync_tag: test
warehouse_metric_sources:
  - sync_id: src
    name: Src
    sql: select user_id, ts, v from events
    timestamp_column: ts
    subject_types:
      - name: User
        column_name: user_id
    measures:
      - sync_id: v
        name: v
        column_name: v
        column_type: FLOAT
metrics:
  - sync_id: revenue
    name: Revenue
    metric_type: simple
    teams: [checkout]
    simple_metric_aggregation:
      operation: count
      measure:
        warehouse_metric_source_sync_id: src
        kind: each_record
`)
	config, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	files := []model.FileConfig{{Path: path, Config: config}}
	if issues := validate.ValidateFiles(files); len(issues) != 0 {
		t.Fatalf("validation: %v", issues)
	}
}
