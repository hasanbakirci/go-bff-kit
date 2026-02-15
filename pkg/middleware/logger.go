package middleware

import (
	"time"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

func CustomLogger(l *logrus.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			req := c.Request()

			// Extract request ID
			reqID, _ := c.Get(RequestIDContextKey).(string)

			err := next(c)

			latency := time.Since(start)

			fields := logrus.Fields{
				"request_id": reqID,
				"method":     req.Method,
				"uri":        req.RequestURI,
				"status":     c.Response().Status,
				"latency":    latency.String(),
				"remote_ip":  c.RealIP(),
				"user_agent": req.UserAgent(),
			}

			if err != nil {
				c.Error(err)
				fields["error"] = err.Error()
				l.WithFields(fields).Error("request handled with error")
			} else {
				l.WithFields(fields).Info("request handled")
			}

			return err
		}
	}
}
