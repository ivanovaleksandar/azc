package azure

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/azc/internal/model"
)

// RateLimitCallback is called when rate limit information is extracted from response headers
type RateLimitCallback func(subscriptionID string, info *model.RateLimitInfo)

// rateLimitPolicy is a custom policy that extracts rate limit information from response headers
// Adapted from k9s rate limit tracking patterns
type rateLimitPolicy struct {
	subscriptionID string
	callback       RateLimitCallback
	mu             sync.Mutex
	debugFile      *os.File
}

// NewRateLimitPolicy creates a new rate limit tracking policy
func NewRateLimitPolicy(subscriptionID string, callback RateLimitCallback) policy.Policy {
	p := &rateLimitPolicy{
		subscriptionID: subscriptionID,
		callback:       callback,
	}

	// Open debug log file if debug mode is enabled
	if os.Getenv("AZC_DEBUG") != "" {
		// Try to open debug file, but don't fail if we can't
		f, err := os.OpenFile("/tmp/azc-debug.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err == nil {
			p.debugFile = f
			fmt.Fprintf(f, "\n=== AZC Debug Session Started ===\n")
		}
		// Silently ignore errors opening debug file
	}

	return p
}

// Do implements the policy.Policy interface
func (p *rateLimitPolicy) Do(req *policy.Request) (*http.Response, error) {
	// Call the next policy in the pipeline
	resp, err := req.Next()
	if err != nil {
		return resp, err
	}

	// Extract rate limit headers if response is successful
	if resp != nil && resp.StatusCode < 400 {
		p.extractRateLimits(resp)
	}

	return resp, err
}

// extractRateLimits extracts rate limit information from response headers
func (p *rateLimitPolicy) extractRateLimits(resp *http.Response) {
	info := &model.RateLimitInfo{}
	hasData := false

	// Debug: Check if we're receiving rate limit headers
	debug := p.debugFile != nil

	if debug {
		fmt.Fprintf(p.debugFile, "[DEBUG] Response from: %s\n", resp.Request.URL.Path)
		fmt.Fprintf(p.debugFile, "[DEBUG] All rate limit headers:\n")
		for k, v := range resp.Header {
			if len(k) >= 10 && (k[:10] == "X-Ms-Ratel" || k[:10] == "x-ms-ratel") {
				fmt.Fprintf(p.debugFile, "  %s: %v\n", k, v)
			}
		}
	}

	// Extract subscription-level rate limits
	if val := resp.Header.Get("x-ms-ratelimit-remaining-subscription-reads"); val != "" {
		if n, err := strconv.Atoi(val); err == nil {
			info.SubscriptionReads = n
			hasData = true
			if debug {
				fmt.Fprintf(p.debugFile, "[DEBUG] ✓ Found subscription reads: %d\n", n)
			}
		}
	}

	if val := resp.Header.Get("x-ms-ratelimit-remaining-subscription-writes"); val != "" {
		if n, err := strconv.Atoi(val); err == nil {
			info.SubscriptionWrites = n
			hasData = true
			if debug {
				fmt.Fprintf(p.debugFile, "[DEBUG] ✓ Found subscription writes: %d\n", n)
			}
		}
	}

	if val := resp.Header.Get("x-ms-ratelimit-remaining-subscription-resource-requests"); val != "" {
		if n, err := strconv.Atoi(val); err == nil {
			info.SubscriptionResourceRequests = n
			hasData = true
			if debug {
				fmt.Fprintf(p.debugFile, "[DEBUG] ✓ Found resource requests: %d\n", n)
			}
		}
	}

	// Extract tenant-level rate limits
	if val := resp.Header.Get("x-ms-ratelimit-remaining-tenant-reads"); val != "" {
		if n, err := strconv.Atoi(val); err == nil {
			info.TenantReads = n
			hasData = true
			if debug {
				fmt.Fprintf(p.debugFile, "[DEBUG] ✓ Found tenant reads: %d\n", n)
			}
		}
	}

	if val := resp.Header.Get("x-ms-ratelimit-remaining-tenant-writes"); val != "" {
		if n, err := strconv.Atoi(val); err == nil {
			info.TenantWrites = n
			hasData = true
			if debug {
				fmt.Fprintf(p.debugFile, "[DEBUG] ✓ Found tenant writes: %d\n", n)
			}
		}
	}

	// If we found any rate limit data, invoke the callback
	if hasData && p.callback != nil {
		p.mu.Lock()
		defer p.mu.Unlock()
		if debug {
			fmt.Fprintf(p.debugFile, "[DEBUG] ✓ Invoking callback with quota data (reads=%d, writes=%d)\n",
				info.SubscriptionReads, info.SubscriptionWrites)
		}
		p.callback(p.subscriptionID, info)
	} else if debug && !hasData {
		fmt.Fprintf(p.debugFile, "[DEBUG] ✗ No rate limit headers found in response\n")
	}
}
