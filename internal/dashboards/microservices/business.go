package microservices

import (
	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/dashboardv2"

	"github.com/duynhlab/grafana-dashboards/internal/panels"
	"github.com/duynhlab/grafana-dashboards/internal/standards"
)

// BusinessOTel builds the RFC-0017 business-KPI board (UID business-otel),
// ported from the helm-charts grafana-dashboards chart. One row per service
// domain, in the order a purchase travels through the platform.
//
// The board carries no template variables. The source had two — a datasource
// picker and a custom `rate` window — and both were dropped on the port: the
// helpers bind the logical prometheus datasource, and every rate window is now
// $__rate_interval. The two empty text panels the source used as layout spacers
// are dropped as well, and the rows are re-laid so the 24-column grid is filled.
//
// Only the first two rows (Payments, Orders / Saga) open expanded; the eight
// per-service rows below them are collapsed, matching the source.
func BusinessOTel() cog.Builder[dashboardv2.Dashboard] {
	b := dashboardv2.NewDashboardBuilder("Microservices — Business KPIs").
		Description("RFC-0017 business KPIs, one row per service domain, ported from the helm-charts grafana-dashboards chart.").
		Editable(true).
		Tags([]string{"microservices", "business", "otel", "kpi", "generated", "foundation-sdk"}).
		TimeSettings(standards.TimeSettings("now-30m", "now", "1m"))

	b = businessPayments(b)
	b = businessOrders(b)
	b = businessAuth(b)
	b = businessProduct(b)
	b = businessCart(b)
	b = businessShipping(b)
	b = businessUser(b)
	b = businessReview(b)
	b = businessNotification(b)
	b = businessCheckout(b)

	return b.RowsLayout(panels.RowsLayout(
		// The decline-rate stat sits beside the authorization outcomes it
		// summarises; money operations pair with their reconciliation.
		panels.Row("Payments", panels.Stack(
			panels.Half(8, "pay-decline-rate", "pay-authorization"),
			panels.Half(8, "pay-operations", "pay-reconciliation"),
			panels.Full(8, "pay-provider-latency"),
		)...),
		// The two stats open the row; saga outcomes pair with the
		// compensation steps that follow a failed saga.
		panels.Row("Orders / Saga", panels.Stack(
			panels.Half(5, "order-failed-compensations", "order-average-value"),
			panels.Half(8, "order-saga-outcomes", "order-compensation-steps"),
			panels.Half(8, "order-payment-activity", "order-stock-reservation"),
		)...),
		panels.CollapsedRow("Auth",
			panels.GridItem("auth-registrations", 0, 0, 12, 8),
			panels.GridItem("auth-refresh-rotations", 12, 0, 12, 8),
			panels.GridItem("auth-family-revocations", 0, 8, 12, 8),
			panels.GridItem("auth-bcrypt-latency", 12, 8, 12, 8),
		),
		// The cache panels stay together; stock reservation takes the
		// full-width line below them.
		panels.CollapsedRow("Product", panels.Stack(
			panels.Half(8, "product-cache-hit-ratio", "product-cache-gets"),
			panels.Half(8, "product-cache-pool", "product-cache-use-time"),
			panels.Full(8, "product-stock-reservation"),
		)...),
		panels.CollapsedRow("Cart",
			panels.GridItem("cart-items-added", 0, 0, 12, 8),
			panels.GridItem("cart-cleared", 12, 0, 12, 8),
			panels.GridItem("cart-snapshot-requests", 0, 8, 24, 8),
		),
		panels.CollapsedRow("Shipping",
			panels.GridItem("shipping-created", 0, 0, 12, 8),
			panels.GridItem("shipping-cancelled", 12, 0, 12, 8),
			panels.GridItem("shipping-lookups", 0, 8, 24, 8),
		),
		panels.CollapsedRow("User",
			panels.GridItem("user-profile-updates", 0, 0, 12, 8),
			panels.GridItem("user-profile-lookups", 12, 0, 12, 8),
		),
		panels.CollapsedRow("Review", panels.Stack(
			panels.Half(8, "review-rating-distribution", "review-average-rating"),
			panels.Full(8, "review-quality-signals"),
		)...),
		panels.CollapsedRow("Notification",
			panels.GridItem("notification-reads", 0, 0, 12, 8),
			panels.GridItem("notification-send-latency", 12, 0, 12, 8),
		),
		panels.CollapsedRow("Checkout", panels.Stack(
			panels.Half(8, "checkout-sessions-confirmed", "checkout-sessions-expired"),
			panels.Half(8, "checkout-promo", "checkout-price-changed"),
			panels.Full(8, "checkout-confirm-latency"),
		)...),
	))
}
