package metrics

import "github.com/prometheus/client_golang/prometheus"

var GatewayRetriesTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "gateway_retries_total",
		Help: "Total number of retries when calling external services",
	},
	[]string{"service", "reason"},
)
