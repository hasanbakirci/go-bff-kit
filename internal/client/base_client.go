package client

import (
	"context"
	"fmt"
	"go-bff-kit/internal/config"
	"go-bff-kit/internal/errorx"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/sony/gobreaker"
)

const (
	ErrCircuitBreakerOpen      = "circuit breaker is open"
	ErrDownstreamServiceFailed = "downstream service failed"

	ProductAPIName = "product-api"
	UserAPIName    = "user-api"
)

type BaseClient struct {
	client *resty.Client
	cb     *gobreaker.CircuitBreaker
}

func NewBaseClient(cfg config.Client, name string) *BaseClient {
	st := gobreaker.Settings{
		Name:        name,
		MaxRequests: 5,
		Interval:    60 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return counts.Requests >= 3 && failureRatio >= cfg.CircuitBreakerCB
		},
	}

	r := resty.New()
	r.SetTimeout(cfg.Timeout)
	r.SetRetryCount(cfg.RetryCount)
	r.SetRetryWaitTime(100 * time.Millisecond)
	r.SetRetryMaxWaitTime(2 * time.Second)
	// Add a simple linear backoff or use default exponential-ish
	// Resty default backoff is exponential jitter.

	return &BaseClient{
		client: r,
		cb:     gobreaker.NewCircuitBreaker(st),
	}
}

// Request performs an HTTP request with retry (handled by resty) and circuit breaker.
func (c *BaseClient) Request(ctx context.Context, method, url string, body interface{}, target interface{}) error {
	// Execute with Circuit Breaker
	_, err := c.cb.Execute(func() (interface{}, error) {
		req := c.client.R().SetContext(ctx)

		if body != nil {
			req.SetBody(body)
		}

		if target != nil {
			req.SetResult(target)
		}

		// Resty handles retries for us based on client config
		resp, err := req.Execute(method, url)
		if err != nil {
			return nil, err
		}

		if resp.IsError() {
			return nil, fmt.Errorf("server error: %d - %s", resp.StatusCode(), resp.String())
		}

		return resp, nil
	})

	if err != nil {
		if err == gobreaker.ErrOpenState {
			return errorx.NewDependencyError(err, ErrCircuitBreakerOpen)
		}
		// Go-resty errors or non-2xx status codes (if configured to be errors)
		return errorx.NewDependencyError(err, ErrDownstreamServiceFailed)
	}

	return nil
}
