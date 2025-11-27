package azure

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/arm"
	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appcontainers/armappcontainers/v3"
	"github.com/azc/internal/model"
	"github.com/creack/pty"
)

// Client wraps Azure SDK clients for Container Apps
type Client struct {
	credential        azcore.TokenCredential
	subscriptionID    string
	containerApps     *armappcontainers.ContainerAppsClient
	environments      *armappcontainers.ManagedEnvironmentsClient
	jobs              *armappcontainers.JobsClient
	daprComponents    *armappcontainers.DaprComponentsClient
	rateLimitCallback RateLimitCallback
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
	client := &Client{
		credential:     cred,
		subscriptionID: subscriptionID,
	}

	// Create client options with rate limit tracking policy
	clientOptions := &arm.ClientOptions{
		ClientOptions: azcore.ClientOptions{
			PerCallPolicies: []policy.Policy{
				NewRateLimitPolicy(subscriptionID, client.handleRateLimit),
			},
		},
	}

	clientFactory, err := armappcontainers.NewClientFactory(subscriptionID, cred, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to create client factory: %w", err)
	}

	client.containerApps = clientFactory.NewContainerAppsClient()
	client.environments = clientFactory.NewManagedEnvironmentsClient()
	client.jobs = clientFactory.NewJobsClient()
	client.daprComponents = clientFactory.NewDaprComponentsClient()

	return client, nil
}

// SetRateLimitCallback sets the callback function for rate limit updates
func (c *Client) SetRateLimitCallback(callback RateLimitCallback) {
	c.rateLimitCallback = callback
}

// handleRateLimit is the internal callback that forwards rate limit info
func (c *Client) handleRateLimit(subscriptionID string, info *model.RateLimitInfo) {
	if c.rateLimitCallback != nil {
		c.rateLimitCallback(subscriptionID, info)
	}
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

// RestartRevision restarts a specific revision using Azure CLI
func (c *Client) RestartRevision(ctx context.Context, resourceGroup, containerAppName, revisionName string) error {
	// Use Azure CLI to restart the revision
	cmd := exec.CommandContext(ctx, "az", "containerapp", "revision", "restart",
		"-n", containerAppName,
		"-g", resourceGroup,
		"--revision", revisionName)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to restart revision: %w (output: %s)", err, string(output))
	}

	return nil
}

// ExecIntoContainer opens an interactive shell into a container
func (c *Client) ExecIntoContainer(ctx context.Context, resourceGroup, containerAppName, containerName, revisionName, replicaName string) error {
	// Build the Azure CLI command for exec
	args := []string{
		"containerapp", "exec",
		"-n", containerAppName,
		"-g", resourceGroup,
		"--container", containerName,
		"--command", "/bin/sh",
	}

	// Add revision if specified
	if revisionName != "" {
		args = append(args, "--revision", revisionName)
	}

	// Add replica if specified
	if replicaName != "" {
		args = append(args, "--replica", replicaName)
	}

	// Create command that connects to stdin/stdout/stderr
	cmd := exec.Command("az", args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Run the command
	return cmd.Run()
}

// Subscription represents an Azure subscription
type Subscription struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	TenantID  string `json:"tenantId"`
	IsDefault bool   `json:"isDefault"`
}

// ListSubscriptions lists all Azure subscriptions using Azure CLI
func (c *Client) ListSubscriptions(ctx context.Context) ([]Subscription, error) {
	// Use Azure CLI to list subscriptions
	cmd := exec.CommandContext(ctx, "az", "account", "list", "--output", "json")

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to list subscriptions: %w (output: %s)", err, string(output))
	}

	// Parse JSON output
	var subscriptions []Subscription
	if err := json.Unmarshal(output, &subscriptions); err != nil {
		return nil, fmt.Errorf("failed to parse subscriptions: %w", err)
	}

	return subscriptions, nil
}

// SetAzureCliSubscription sets the active subscription in Azure CLI
func (c *Client) SetAzureCliSubscription(ctx context.Context, subscriptionID string) error {
	// Use Azure CLI to set the active subscription
	cmd := exec.CommandContext(ctx, "az", "account", "set", "--subscription", subscriptionID)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to set Azure CLI subscription: %w (output: %s)", err, string(output))
	}

	return nil
}

// StreamContainerAppLogs streams logs from a container app using Azure CLI
// Returns two channels: one for log lines and one for errors
func (c *Client) StreamContainerAppLogs(ctx context.Context, resourceGroup, appName, revisionName, replicaName, containerName string) (<-chan string, <-chan error) {
	logChan := make(chan string, 100)
	errChan := make(chan error, 1)

	go func() {
		defer close(logChan)
		defer close(errChan)

		// Build the Azure CLI command
		args := []string{
			"containerapp", "logs", "show",
			"-n", appName,
			"-g", resourceGroup,
			"--follow",
			"--tail", "50", // Show last 50 lines initially
			"--output", "tsv", // Use tab-separated values for consistent output
		}

		// Add container-specific flags if available
		if containerName != "" {
			args = append(args, "--container", containerName)
		}
		if revisionName != "" {
			args = append(args, "--revision", revisionName)
		}

		// Create the command (without context for PTY compatibility)
		cmd := exec.Command("az", args...)

		// Set environment variables
		cmd.Env = os.Environ()
		cmd.Env = append(cmd.Env,
			"PYTHONUNBUFFERED=1",
			"TERM=xterm-256color", // Set terminal type for PTY
		)

		// Start the command with a PTY
		ptmx, err := pty.Start(cmd)
		if err != nil {
			errChan <- fmt.Errorf("failed to start az CLI with PTY: %w (ensure Azure CLI is installed)", err)
			return
		}
		defer ptmx.Close()

		// Create a scanner to read PTY output line by line
		scanner := bufio.NewScanner(ptmx)

		// Increase buffer size for long log lines
		const maxScanTokenSize = 1024 * 1024
		buf := make([]byte, maxScanTokenSize)
		scanner.Buffer(buf, maxScanTokenSize)

		// Channel to signal when scanning is done
		done := make(chan struct{})

		// Read PTY output in a goroutine
		go func() {
			defer close(done)
			for scanner.Scan() {
				line := scanner.Text()
				logChan <- line
			}
		}()

		// Wait for either context cancellation or command completion
		select {
		case <-ctx.Done():
			// Context cancelled, kill the process
			if cmd.Process != nil {
				cmd.Process.Kill()
			}
		case <-done:
			// Command finished naturally
			cmd.Wait()
		}
	}()

	return logChan, errChan
}

// ListRevisions lists all revisions for a container app
func (c *Client) ListRevisions(ctx context.Context, resourceGroup, containerAppName string) ([]*armappcontainers.Revision, error) {
	// Get the container app to access revision information
	app, err := c.GetContainerApp(ctx, resourceGroup, containerAppName)
	if err != nil {
		return nil, fmt.Errorf("failed to get container app: %w", err)
	}

	// For now, we'll return mock revisions based on the latest revision
	// In production, you would use the Revisions API when available
	var revisions []*armappcontainers.Revision

	if app.Properties.LatestRevisionName != nil {
		// Create a mock revision from the latest revision info
		revision := &armappcontainers.Revision{
			Name: app.Properties.LatestRevisionName,
			Properties: &armappcontainers.RevisionProperties{},
		}

		if app.Properties.LatestRevisionFqdn != nil {
			revision.Properties.Fqdn = app.Properties.LatestRevisionFqdn
		}

		revisions = append(revisions, revision)
	}

	return revisions, nil
}

// ListReplicas lists all replicas for a revision
func (c *Client) ListReplicas(ctx context.Context, resourceGroup, containerAppName, revisionName string) ([]string, error) {
	// Mock replica data - in production, use the Replicas API
	// Typically you'd have replica-0, replica-1, etc.
	replicas := []string{
		fmt.Sprintf("%s-replica-0", revisionName),
	}
	return replicas, nil
}

// GetContainerNames returns the container names for a container app
func (c *Client) GetContainerNames(ctx context.Context, resourceGroup, containerAppName string) ([]string, error) {
	app, err := c.GetContainerApp(ctx, resourceGroup, containerAppName)
	if err != nil {
		return nil, fmt.Errorf("failed to get container app: %w", err)
	}

	var containerNames []string
	if app.Properties.Template != nil && app.Properties.Template.Containers != nil {
		for _, container := range app.Properties.Template.Containers {
			if container.Name != nil {
				containerNames = append(containerNames, *container.Name)
			}
		}
	}

	return containerNames, nil
}

// TODO: Add full revision and replica management once the SDK supports it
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
