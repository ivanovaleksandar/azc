package azure

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/azc/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestExtractRateLimits(t *testing.T) {
	tests := []struct {
		name     string
		headers  map[string]string
		expected *model.RateLimitInfo
	}{
		{
			name: "All headers present",
			headers: map[string]string{
				"x-ms-ratelimit-remaining-subscription-reads":             "11999",
				"x-ms-ratelimit-remaining-subscription-writes":            "1199",
				"x-ms-ratelimit-remaining-subscription-resource-requests": "99",
				"x-ms-ratelimit-remaining-tenant-reads":                   "9999",
				"x-ms-ratelimit-remaining-tenant-writes":                  "999",
			},
			expected: &model.RateLimitInfo{
				SubscriptionReads:            11999,
				SubscriptionWrites:           1199,
				SubscriptionResourceRequests: 99,
				TenantReads:                  9999,
				TenantWrites:                 999,
			},
		},
		{
			name: "Partial headers",
			headers: map[string]string{
				"x-ms-ratelimit-remaining-subscription-reads": "11999",
			},
			expected: &model.RateLimitInfo{
				SubscriptionReads: 11999,
			},
		},
		{
			name:     "No headers",
			headers:  map[string]string{},
			expected: &model.RateLimitInfo{},
		},
		{
			name: "Invalid values",
			headers: map[string]string{
				"x-ms-ratelimit-remaining-subscription-reads": "invalid",
			},
			expected: &model.RateLimitInfo{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a mock callback to capture the result
			var capturedInfo *model.RateLimitInfo
			callback := func(subID string, info *model.RateLimitInfo) {
				capturedInfo = info
			}

			p := &rateLimitPolicy{
				subscriptionID: "test-sub",
				callback:       callback,
			}

			// Create a response with headers
			resp := &http.Response{
				Header: make(http.Header),
				Request: &http.Request{
					URL: &url.URL{Path: "/test"},
				},
			}
			for k, v := range tt.headers {
				resp.Header.Set(k, v)
			}

			p.extractRateLimits(resp)

			if tt.name == "No headers" || tt.name == "Invalid values" {
				assert.Nil(t, capturedInfo)
			} else {
				assert.NotNil(t, capturedInfo)
				assert.Equal(t, tt.expected.SubscriptionReads, capturedInfo.SubscriptionReads)
				assert.Equal(t, tt.expected.SubscriptionWrites, capturedInfo.SubscriptionWrites)
				assert.Equal(t, tt.expected.SubscriptionResourceRequests, capturedInfo.SubscriptionResourceRequests)
				assert.Equal(t, tt.expected.TenantReads, capturedInfo.TenantReads)
				assert.Equal(t, tt.expected.TenantWrites, capturedInfo.TenantWrites)
			}
		})
	}
}
