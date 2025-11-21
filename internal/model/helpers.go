package model

import (
	"fmt"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appcontainers/armappcontainers/v3"
)

// derefString safely dereferences a string pointer
func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// derefFloat64ToString safely dereferences a float64 pointer and converts to string
func derefFloat64ToString(f *float64) string {
	if f == nil {
		return ""
	}
	return fmt.Sprintf("%.2f", *f)
}

// derefProvisioningState safely dereferences a provisioning state pointer
func derefProvisioningState(s *armappcontainers.ContainerAppProvisioningState) armappcontainers.ContainerAppProvisioningState {
	if s == nil {
		return ""
	}
	return *s
}

// derefRevisionProvisioningState safely dereferences a revision provisioning state pointer
func derefRevisionProvisioningState(s *armappcontainers.RevisionProvisioningState) armappcontainers.RevisionProvisioningState {
	if s == nil {
		return ""
	}
	return *s
}

// derefEnvironmentProvisioningState safely dereferences an environment provisioning state pointer
func derefEnvironmentProvisioningState(s *armappcontainers.EnvironmentProvisioningState) armappcontainers.EnvironmentProvisioningState {
	if s == nil {
		return ""
	}
	return *s
}

// extractResourceGroup extracts the resource group from an Azure resource ID
// Format: /subscriptions/{subscriptionId}/resourceGroups/{resourceGroupName}/providers/{resourceProviderNamespace}/...
func extractResourceGroup(resourceID string) string {
	parts := strings.Split(resourceID, "/")
	for i, part := range parts {
		if strings.EqualFold(part, "resourceGroups") && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}

// extractResourceName extracts the resource name from an Azure resource ID
func extractResourceName(resourceID string) string {
	parts := strings.Split(resourceID, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return ""
}

// extractSubscriptionID extracts the subscription ID from an Azure resource ID
func extractSubscriptionID(resourceID string) string {
	parts := strings.Split(resourceID, "/")
	for i, part := range parts {
		if strings.EqualFold(part, "subscriptions") && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}
