package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type MetricsMiddleware struct {
	requestDuration metric.Float64Histogram
	requestCounter  metric.Int64Counter
}

func NewMetricsMiddleware(meter metric.Meter) (*MetricsMiddleware, error) {
	requestDuration, err := meter.Float64Histogram(
		"http_request_duration_seconds",
		metric.WithDescription("HTTP request duration in seconds"),
	)
	if err != nil {
		return nil, err
	}
	
	requestCounter, err := meter.Int64Counter(
		"http_requests_total",
		metric.WithDescription("Total number of HTTP requests"),
	)
	if err != nil {
		return nil, err
	}
	
	return &MetricsMiddleware{
		requestDuration: requestDuration,
		requestCounter:  requestCounter,
	}, nil
}

func (m *MetricsMiddleware) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		
		c.Next()
		
		duration := time.Since(start).Seconds()
		statusCode := strconv.Itoa(c.Writer.Status())
		
		m.requestDuration.Record(c.Request.Context(), duration,
			metric.WithAttributes(
				attribute.String("method", c.Request.Method),
				attribute.String("endpoint", c.FullPath()),
				attribute.String("status_code", statusCode),
			),
		)
		
		m.requestCounter.Add(c.Request.Context(), 1,
			metric.WithAttributes(
				attribute.String("method", c.Request.Method),
				attribute.String("endpoint", c.FullPath()),
				attribute.String("status_code", statusCode),
			),
		)
	}
}