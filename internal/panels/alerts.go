package panels

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"
)

// Alerts are evaluated and routed by VMAlert in homelab, never by Grafana.
// VMAlert remote-writes its state back to VictoriaMetrics as two series: ALERTS
// (one per active alert, labelled alertstate pending|firing) and
// ALERTS_FOR_STATE (the same alert without alertstate, valued at the unix time
// it became active). A board reads those to show what is firing beside the
// panels that explain it, without defining a rule of its own.
//
// matcher is a label-matcher list such as `alertname=~"Kube.*"`. Prefer
// alertname to namespace: node and control-plane alerts carry no namespace, so
// a namespace filter would hide exactly the alerts that matter most.

// FiringAlertsExpr returns the firing alerts the matcher selects.
func FiringAlertsExpr(matcher string) string {
	return `ALERTS{alertstate="firing", ` + matcher + `}`
}

// firingForExpr is how long each firing alert has been active, in seconds.
// ALERTS_FOR_STATE also covers pending alerts, so it is kept only where a
// firing ALERTS series exists; it lacks the alertstate label, hence ignoring.
func firingForExpr(matcher string) string {
	return `time() - ALERTS_FOR_STATE{` + matcher + `} and ignoring(alertstate) ` + FiringAlertsExpr(matcher)
}

// FiringAlertsAnnotation draws one region per firing alert on every time
// series panel of the board.
func FiringAlertsAnnotation(matcher string) cog.Builder[dashboardv2.AnnotationQueryKind] {
	return PromAnnotation("Firing alerts (VMAlert)", "red", FiringAlertsExpr(matcher),
		"{{alertname}}", "severity={{severity}}")
}

// ActiveAlertsTable lists the alerts firing now, longest-firing first.
func ActiveAlertsTable(matcher string) cog.Builder[dashboardv2.PanelKind] {
	return Describe(
		"Alerts VMAlert is firing now for this area. Rules live in homelab "+
			"(prometheusrules/); Grafana only reads their state. Empty is healthy.",
		Table("Firing alerts",
			[]cog.Builder[dashboardv2.PanelQueryKind]{QueryTable("A", firingForExpr(matcher))},
			[]cog.Builder[dashboardv2.TransformationKind]{
				Organize(
					map[string]bool{"Time": true, "__name__": true, "alertgroup": true, "prometheus": true},
					map[string]string{"alertname": "Alert", "severity": "Severity", "Value": "Firing for"},
				),
				SortBy("Firing for", true),
			},
			Column{Name: "Firing for", Unit: "dtdurations"},
			Column{Name: "Alert", Width: Ptr(260)},
		),
	)
}

// FiringAlertsElement is the element name of a board's firing-alerts table.
const FiringAlertsElement = "firing-alerts"

// FiringAlertsRow opens a board with its firing-alerts table at full width:
// what is broken now comes before the graphs that explain it.
func FiringAlertsRow() cog.Builder[dashboardv2.RowsLayoutRowKind] {
	return Row("Firing alerts", Stack(Full(8, FiringAlertsElement))...)
}
