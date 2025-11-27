package model

import (
	"fmt"
	"sync"
	"time"
)

// RateLimitInfo holds rate limit information from Azure ARM API response headers
type RateLimitInfo struct {
	SubscriptionReads            int       `json:"subscription_reads"`
	SubscriptionWrites           int       `json:"subscription_writes"`
	SubscriptionResourceRequests int       `json:"subscription_resource_requests"`
	TenantReads                  int       `json:"tenant_reads"`
	TenantWrites                 int       `json:"tenant_writes"`
	LastUpdated                  time.Time `json:"last_updated"`
}

// QuotaTracker tracks rate limits across multiple subscriptions
type QuotaTracker struct {
	mu     sync.RWMutex
	quotas map[string]*RateLimitInfo // key: subscription ID
}

// NewQuotaTracker creates a new quota tracker
func NewQuotaTracker() *QuotaTracker {
	return &QuotaTracker{
		quotas: make(map[string]*RateLimitInfo),
	}
}

// Update updates the rate limit information for a subscription
func (q *QuotaTracker) Update(subscriptionID string, info *RateLimitInfo) {
	q.mu.Lock()
	defer q.mu.Unlock()
	info.LastUpdated = time.Now()
	q.quotas[subscriptionID] = info
}

// Get retrieves the rate limit information for a subscription
func (q *QuotaTracker) Get(subscriptionID string) (*RateLimitInfo, bool) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	info, ok := q.quotas[subscriptionID]
	return info, ok
}

// GetStatusLevel returns the status level based on remaining quota
// Returns: "ok" (>70%), "warning" (30-70%), "critical" (<30%)
func (info *RateLimitInfo) GetStatusLevel() string {
	// Calculate the minimum percentage across all limits
	// Assume typical Azure limits: 12000 reads, 1200 writes
	minPercentage := 100.0

	if info.SubscriptionReads > 0 {
		percentage := float64(info.SubscriptionReads) / 12000.0 * 100.0
		if percentage < minPercentage {
			minPercentage = percentage
		}
	}

	if info.SubscriptionWrites > 0 {
		percentage := float64(info.SubscriptionWrites) / 1200.0 * 100.0
		if percentage < minPercentage {
			minPercentage = percentage
		}
	}

	if minPercentage > 70 {
		return "ok"
	} else if minPercentage > 30 {
		return "warning"
	}
	return "critical"
}

// GetColorTag returns the tview color tag based on status level
func (info *RateLimitInfo) GetColorTag() string {
	switch info.GetStatusLevel() {
	case "ok":
		return "[green]"
	case "warning":
		return "[yellow]"
	case "critical":
		return "[red]"
	default:
		return "[white]"
	}
}

// FormatShort returns a short formatted string for display in status bar
func (info *RateLimitInfo) FormatShort() string {
	if info == nil {
		return "[gray]Quota: N/A[-]"
	}

	colorTag := info.GetColorTag()
	return fmt.Sprintf("%sQuota: R:%d W:%d[-]",
		colorTag,
		info.SubscriptionReads,
		info.SubscriptionWrites)
}

// FormatDetailed returns a detailed formatted string for display
func (info *RateLimitInfo) FormatDetailed() string {
	if info == nil {
		return "No quota information available"
	}

	return fmt.Sprintf(`Rate Limit Information:
  Subscription Reads:     %d remaining
  Subscription Writes:    %d remaining
  Resource Requests:      %d remaining
  Tenant Reads:           %d remaining
  Tenant Writes:          %d remaining
  Last Updated:           %s
  Status:                 %s`,
		info.SubscriptionReads,
		info.SubscriptionWrites,
		info.SubscriptionResourceRequests,
		info.TenantReads,
		info.TenantWrites,
		info.LastUpdated.Format("15:04:05"),
		info.GetStatusLevel())
}
