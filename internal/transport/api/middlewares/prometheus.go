package middlewares

import (
	"errors"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"

	"backend/internal/infra/metrics"
)

func PrometheusMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			metrics.HTTPRequestsInFlight.Inc()
			start := time.Now()

			err := next(c)

			metrics.HTTPRequestsInFlight.Dec()

			path := c.Path()
			if path == "" {
				path = c.Request().URL.Path
			}

			status := c.Response().Status
			if err != nil {
				var he *echo.HTTPError
				var httpErr *echo.HTTPError
				if errors.As(err, &httpErr) {
					he = httpErr
					status = he.Code
				}
			}

			method := c.Request().Method
			statusStr := strconv.Itoa(status)
			duration := time.Since(start).Seconds()

			metrics.HTTPRequestsTotal.WithLabelValues(method, path, statusStr).Inc()
			metrics.HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)

			return err
		}
	}
}
