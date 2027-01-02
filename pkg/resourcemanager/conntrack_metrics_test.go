// Copyright (c) 2026 Ant Group Corporation.
// SPDX-License-Identifier: Apache-2.0

package resourcemanager

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

func TestConntrackMetrics(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	defer provider.Shutdown(t.Context())
	dir := t.TempDir()
	require.NoError(t, registerConntrackMetrics(provider.Meter("resource-manager"), dir))
	sample := func() map[string]int64 {
		var result metricdata.ResourceMetrics
		require.NoError(t, reader.Collect(t.Context(), &result))
		values := map[string]int64{}
		for _, scope := range result.ScopeMetrics {
			for _, m := range scope.Metrics {
				points := m.Data.(metricdata.Gauge[int64]).DataPoints
				require.Len(t, points, 1)
				values[m.Name] = points[0].Value
			}
		}
		return values
	}
	require.Empty(t, sample())
	count, limit := filepath.Join(dir, "nf_conntrack_count"), filepath.Join(dir, "nf_conntrack_max")
	require.NoError(t, os.WriteFile(count, []byte("0\n"), 0600))
	require.NoError(t, os.WriteFile(limit, []byte("262144\n"), 0600))
	require.Equal(t, map[string]int64{"node.conntrack.entries": 0, "node.conntrack.max_entries": 262144}, sample())
	require.NoError(t, os.WriteFile(count, []byte("invalid"), 0600))
	require.NoError(t, os.WriteFile(limit, []byte("524288\n"), 0600))
	require.Equal(t, map[string]int64{"node.conntrack.max_entries": 524288}, sample())
	require.NoError(t, os.WriteFile(count, []byte("123"), 0600))
	require.NoError(t, os.Remove(limit))
	require.Equal(t, map[string]int64{"node.conntrack.entries": 123}, sample())
}
