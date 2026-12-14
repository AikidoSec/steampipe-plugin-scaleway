package scaleway

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/scaleway/scaleway-sdk-go/scw"
)

func TestShouldRetryRateLimited(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "429 response", err: &scw.ResponseError{StatusCode: http.StatusTooManyRequests}, want: true},
		{name: "wrapped 429 response", err: fmt.Errorf("list: %w", &scw.ResponseError{StatusCode: http.StatusTooManyRequests}), want: true},
		{name: "500 response", err: &scw.ResponseError{StatusCode: http.StatusInternalServerError}, want: false},
		{name: "403 response", err: &scw.ResponseError{StatusCode: http.StatusForbidden}, want: false},
		{name: "plain error", err: errors.New("boom"), want: false},
		{name: "nil", err: nil, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shouldRetryRateLimited()(nil, nil, nil, tt.err); got != tt.want {
				t.Errorf("shouldRetryRateLimited() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAPIRateLimiterIsValid(t *testing.T) {
	l := apiRateLimiter()
	if err := l.Initialise(); err != nil {
		t.Fatal(err)
	}
	if errs := l.Validate(); len(errs) > 0 {
		t.Errorf("invalid limiter: %v", errs)
	}
}
