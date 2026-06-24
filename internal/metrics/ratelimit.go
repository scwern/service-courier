package metrics

import "github.com/prometheus/client_golang/prometheus"

var RateLimitExceededTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "rate_limit_exceeded_total",
		Help: "Total number of requests rejected by the rate limiter",
	},
	[]string{"method", "path"},
)
