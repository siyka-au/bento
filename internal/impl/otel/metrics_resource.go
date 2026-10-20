package otel

import (
	"context"

	"github.com/warpstreamlabs/bento/internal/bundle"
	"github.com/warpstreamlabs/bento/internal/component/metrics"
	"github.com/warpstreamlabs/bento/internal/docs"
	"github.com/warpstreamlabs/bento/public/service"
)

func init() {
	err := bundle.AllMetrics.Add(func(conf metrics.Config, nm bundle.NewManagement) (metrics.Type, error) {
		res, err := telemetryResourceFromManager(nm, conf.Plugin)
		if err != nil {
			return nil, err
		}
		provider, err := res.MeterProvider(context.Background())
		if err != nil {
			return nil, err
		}
		if res.RuntimeMetricsEnabled() {
			if err := startRuntimeMetrics(provider); err != nil {
				return nil, err
			}
		}
		// newOtelMetrics is the same MetricsExporter the "otel" metrics
		// exporter (metrics_otel.go) builds its instruments with; wrapping it
		// in service.NewAirGapMetrics gives this internal bundle component
		// the identical instrument mapping (counters starting at zero,
		// second-based timer buckets, histogram_buckets override) without
		// duplicating it.
		return service.NewAirGapMetrics(newOtelMetrics(provider)), nil
	}, docs.ComponentSpec{
		Name:    "resource",
		Status:  docs.StatusExperimental,
		Plugin:  true,
		Summary: "Exports metrics to a named [telemetry resource](/docs/configuration/resources#telemetry-resources).",
		Description: `
This metrics type exports to an OpenTelemetry collector resource defined in
the top level ` + "`telemetry_resources`" + ` field, identified by its label, rather
than configuring its own OTLP export. Per-signal settings, such as the
metrics push interval, histogram buckets and opt-in Go runtime metrics, are
configured on the telemetry resource itself.`,
		Config: resourceConfigField,
	})
	if err != nil {
		panic(err)
	}
}
