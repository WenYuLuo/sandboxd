// Copyright (c) 2026 Ant Group Corporation.
// SPDX-License-Identifier: Apache-2.0

package resourcemanager

import (
	"context"
	"path/filepath"

	"go.opentelemetry.io/otel/metric"
)

// Read from sandboxd's network namespace. A host procfs mount can report
// a different count. Missing sysctls must not interrupt other observations.
func registerConntrackMetrics(meter metric.Meter, dir string) error {
	for _, stat := range []struct{ name, file, description string }{
		{"node.conntrack.entries", "nf_conntrack_count", "Tracked connections in the worker network namespace"},
		{"node.conntrack.max_entries", "nf_conntrack_max", "Effective conntrack entry limit per network namespace"},
	} {
		file := filepath.Join(dir, stat.file)
		_, err := meter.Int64ObservableGauge(stat.name, metric.WithDescription(stat.description),
			metric.WithInt64Callback(func(_ context.Context, observer metric.Int64Observer) error {
				if value, err := readInt64File(file); err == nil && value >= 0 {
					observer.Observe(value)
				}
				return nil
			}))
		if err != nil {
			return err
		}
	}
	return nil
}
