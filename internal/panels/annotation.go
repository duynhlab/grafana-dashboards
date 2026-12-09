package panels

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"

	"github.com/duynhlab/grafana-dashboards/internal/standards"
)

// PromAnnotation marks every panel's time axis with the series a PromQL
// expression returns. titleFormat and textFormat take {{label}} templates.
func PromAnnotation(name, color, expr, titleFormat, textFormat string) cog.Builder[dashboardv2.AnnotationQueryKind] {
	return dashboardv2.NewAnnotationQueryBuilder().
		Name(name).
		Enable(true).
		IconColor(color).
		Query(annotationQuery{expr: expr}).
		// The Prometheus datasource reads these from the annotation itself.
		LegacyOptions(map[string]any{
			"expr":        expr,
			"step":        "60s",
			"titleFormat": titleFormat,
			"textFormat":  textFormat,
		})
}

type annotationQuery struct {
	expr string
}

func (q annotationQuery) Build() (dashboardv2.DataQueryKind, error) {
	datasource, err := standards.PrometheusDatasource().Build()
	if err != nil {
		return dashboardv2.DataQueryKind{}, err
	}
	return dashboardv2.DataQueryKind{
		Kind:       "DataQuery",
		Group:      standards.PrometheusPlugin,
		Version:    "v0",
		Datasource: &datasource,
		Spec: map[string]any{
			"expr":  q.expr,
			"refId": "Anno",
		},
	}, nil
}
