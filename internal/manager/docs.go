package manager

import (
	"errors"

	"github.com/Jeffail/gabs/v2"

	"github.com/warpstreamlabs/bento/internal/docs"
	"github.com/warpstreamlabs/bento/internal/telemetry"
)

func lintResource(ctx docs.LintContext, line, col int, v any) []docs.Lint {
	if _, ok := v.(map[string]any); !ok {
		return nil
	}
	gObj := gabs.Wrap(v)
	label, _ := gObj.S("label").Data().(string)
	if label == "" {
		return []docs.Lint{
			docs.NewLintError(line, docs.LintBadLabel, errors.New("the label field for resources must be unique and not empty")),
		}
	}
	return nil
}

// Spec returns a field spec for the manager configuration.
func Spec() docs.FieldSpecs {
	return docs.FieldSpecs{
		docs.FieldInput(
			"input_resources", "A list of input resources, each must have a unique label.",
		).Array().LinterFunc(lintResource).HasDefault([]any{}).Advanced(),

		docs.FieldProcessor(
			"processor_resources", "A list of processor resources, each must have a unique label.",
		).Array().LinterFunc(lintResource).HasDefault([]any{}).Advanced(),

		docs.FieldOutput(
			"output_resources", "A list of output resources, each must have a unique label.",
		).Array().LinterFunc(lintResource).HasDefault([]any{}).Advanced(),

		docs.FieldCache(
			"cache_resources", "A list of cache resources, each must have a unique label.",
		).Array().LinterFunc(lintResource).HasDefault([]any{}).Advanced(),

		docs.FieldRateLimit(
			"rate_limit_resources", "A list of rate limit resources, each must have a unique label.",
		).Array().LinterFunc(lintResource).HasDefault([]any{}).Advanced(),

		docs.FieldObject(
			"telemetry_resources", "A list of telemetry resources (named OpenTelemetry collectors) that the logger, metrics and tracer can reference by label; fixed at startup.",
		).WithChildren(telemetry.FieldSpecs()...).Array().LinterFunc(lintResource).HasDefault([]any{}).Advanced(),

		docs.FieldResource(
			"resources", "A list of plugin resources, each must have a unique label. A plugin resource is a long-lived object, such as a shared connection, that components find by label. They are constructed before any other resource, closed after all of them, and are fixed at startup: they are not reloaded from resource files or managed through the streams API.",
		).Array().LinterFunc(lintResource).HasDefault([]any{}).Advanced(),
	}
}
