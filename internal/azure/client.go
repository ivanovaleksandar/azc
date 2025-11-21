package azure

import (
	"context"
	"fmt"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appcontainers/armappcontainers/v3"
)

// Client wraps Azure SDK clients for Container Apps
type Client struct {
	credential       azcore.TokenCredential
	subscriptionID   string
	containerApps    *armappcontainers.ContainerAppsClient
	environments     *armappcontainers.ManagedEnvironmentsClient
	jobs             *armappcontainers.JobsClient
	daprComponents   *armappcontainers.DaprComponentsClient
}

// NewClient creates a new Azure client with default authentication
func NewClient(subscriptionID string) (*Client, error) {
	// Use DefaultAzureCredential which tries multiple authentication methods:
	// 1. Environment variables
	// 2. Managed Identity
	// 3. Azure CLI
	// 4. Azure PowerShell
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create credential: %w", err)
	}

	return NewClientWithCredential(subscriptionID, cred)
}

// NewClientWithCredential creates a new Azure client with a specific credential
func NewClientWithCredential(subscriptionID string, cred azcore.TokenCredential) (*Client, error) {
	clientFactory, err := armappcontainers.NewClientFactory(subscriptionID, cred, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create client factory: %w", err)
	}

	client := &Client{
		credential:       cred,
		subscriptionID:   subscriptionID,
		containerApps:    clientFactory.NewContainerAppsClient(),
		environments:     clientFactory.NewManagedEnvironmentsClient(),
		jobs:             clientFactory.NewJobsClient(),
		daprComponents:   clientFactory.NewDaprComponentsClient(),
	}

	return client, nil
}

// ListContainerApps lists all container apps in a resource group
func (c *Client) ListContainerApps(ctx context.Context, resourceGroup string) ([]*armappcontainers.ContainerApp, error) {
	pager := c.containerApps.NewListByResourceGroupPager(resourceGroup, nil)

	var apps []*armappcontainers.ContainerApp
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list container apps: %w", err)
		}
		apps = append(apps, page.Value...)
	}

	return apps, nil
}

// ListAllContainerApps lists all container apps across the subscription
func (c *Client) ListAllContainerApps(ctx context.Context) ([]*armappcontainers.ContainerApp, error) {
	pager := c.containerApps.NewListBySubscriptionPager(nil)

	var apps []*armappcontainers.ContainerApp
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list container apps: %w", err)
		}
		apps = append(apps, page.Value...)
	}

	return apps, nil
}

// GetContainerApp gets a specific container app
func (c *Client) GetContainerApp(ctx context.Context, resourceGroup, name string) (*armappcontainers.ContainerApp, error) {
	resp, err := c.containerApps.Get(ctx, resourceGroup, name, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get container app: %w", err)
	}
	return &resp.ContainerApp, nil
}

// DeleteContainerApp deletes a container app
func (c *Client) DeleteContainerApp(ctx context.Context, resourceGroup, name string) error {
	poller, err := c.containerApps.BeginDelete(ctx, resourceGroup, name, nil)
	if err != nil {
		return fmt.Errorf("failed to begin delete: %w", err)
	}

	_, err = poller.PollUntilDone(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to delete container app: %w", err)
	}

	return nil
}

// RestartContainerApp restarts a container app by updating it
func (c *Client) RestartContainerApp(ctx context.Context, resourceGroup, name string) error {
	poller, err := c.containerApps.BeginStart(ctx, resourceGroup, name, nil)
	if err != nil {
		return fmt.Errorf("failed to restart container app: %w", err)
	}

	_, err = poller.PollUntilDone(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to restart container app: %w", err)
	}

	return nil
}

// StopContainerApp stops a container app
func (c *Client) StopContainerApp(ctx context.Context, resourceGroup, name string) error {
	poller, err := c.containerApps.BeginStop(ctx, resourceGroup, name, nil)
	if err != nil {
		return fmt.Errorf("failed to stop container app: %w", err)
	}

	_, err = poller.PollUntilDone(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to stop container app: %w", err)
	}

	return nil
}

// TODO: Add revision and replica management once the SDK supports it
// The current SDK version (v3) doesn't have RevisionsClient and ReplicasClient
// These will be added in a future version

// ListEnvironments lists all managed environments in a resource group
func (c *Client) ListEnvironments(ctx context.Context, resourceGroup string) ([]*armappcontainers.ManagedEnvironment, error) {
	pager := c.environments.NewListByResourceGroupPager(resourceGroup, nil)

	var envs []*armappcontainers.ManagedEnvironment
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list environments: %w", err)
		}
		envs = append(envs, page.Value...)
	}

	return envs, nil
}

// ListDaprComponents lists all Dapr components for a managed environment
func (c *Client) ListDaprComponents(ctx context.Context, resourceGroup, environmentName string) ([]*armappcontainers.DaprComponent, error) {
	pager := c.daprComponents.NewListPager(resourceGroup, environmentName, nil)

	var components []*armappcontainers.DaprComponent
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list Dapr components: %w", err)
		}
		components = append(components, page.Value...)
	}

	return components, nil
}

// GetSubscriptionID returns the current subscription ID
func (c *Client) GetSubscriptionID() string {
	return c.subscriptionID
}

// SetSubscriptionID changes the subscription ID and recreates clients
func (c *Client) SetSubscriptionID(subscriptionID string) error {
	newClient, err := NewClientWithCredential(subscriptionID, c.credential)
	if err != nil {
		return err
	}
	*c = *newClient
	return nil
}
