package model

import (
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appcontainers/armappcontainers/v3"
)

// ContainerApp represents a simplified view of an Azure Container App
type ContainerApp struct {
	Name              string
	ResourceGroup     string
	Location          string
	Status            string
	FQDN              string
	IngressEnabled    bool
	IngressExternal   bool
	RevisionMode      string
	ActiveRevisions   int
	Replicas          int
	Image             string
	CPU               string
	Memory            string
	EnvironmentName   string
	CreatedAt         time.Time
	Raw               *armappcontainers.ContainerApp
}

// FromAzure converts an Azure SDK ContainerApp to our model
func ContainerAppFromAzure(app *armappcontainers.ContainerApp) *ContainerApp {
	if app == nil {
		return nil
	}

	model := &ContainerApp{
		Name:          derefString(app.Name),
		Location:      derefString(app.Location),
		ResourceGroup: extractResourceGroup(derefString(app.ID)),
		Raw:           app,
	}

	if app.Properties != nil {
		props := app.Properties
		model.Status = string(derefProvisioningState(props.ProvisioningState))

		if props.Configuration != nil {
			if props.Configuration.Ingress != nil {
				model.IngressEnabled = true
				model.FQDN = derefString(props.Configuration.Ingress.Fqdn)
				if props.Configuration.Ingress.External != nil {
					model.IngressExternal = *props.Configuration.Ingress.External
				}
			}

			if props.Configuration.ActiveRevisionsMode != nil {
				model.RevisionMode = string(*props.Configuration.ActiveRevisionsMode)
			}
		}

		if props.ManagedEnvironmentID != nil {
			model.EnvironmentName = extractResourceName(*props.ManagedEnvironmentID)
		}

		if props.Template != nil && len(props.Template.Containers) > 0 {
			container := props.Template.Containers[0]
			model.Image = derefString(container.Image)

			if container.Resources != nil {
				model.CPU = derefFloat64ToString(container.Resources.CPU)
				model.Memory = derefString(container.Resources.Memory)
			}
		}

		if props.LatestRevisionFqdn != nil {
			model.FQDN = *props.LatestRevisionFqdn
		}
	}

	if app.SystemData != nil && app.SystemData.CreatedAt != nil {
		model.CreatedAt = *app.SystemData.CreatedAt
	}

	return model
}

// Revision represents a simplified view of a Container App Revision
type Revision struct {
	Name            string
	ContainerApp    string
	ResourceGroup   string
	Active          bool
	TrafficWeight   int
	Replicas        int
	CreatedAt       time.Time
	Status          string
	Image           string
	Raw             *armappcontainers.Revision
}

// RevisionFromAzure converts an Azure SDK Revision to our model
func RevisionFromAzure(rev *armappcontainers.Revision) *Revision {
	if rev == nil {
		return nil
	}

	model := &Revision{
		Name:          derefString(rev.Name),
		ResourceGroup: extractResourceGroup(derefString(rev.ID)),
		Raw:           rev,
	}

	if rev.Properties != nil {
		props := rev.Properties
		model.Status = string(derefRevisionProvisioningState(props.ProvisioningState))

		if props.Active != nil {
			model.Active = *props.Active
		}

		if props.TrafficWeight != nil {
			model.TrafficWeight = int(*props.TrafficWeight)
		}

		if props.Replicas != nil {
			model.Replicas = int(*props.Replicas)
		}

		if props.Template != nil && len(props.Template.Containers) > 0 {
			model.Image = derefString(props.Template.Containers[0].Image)
		}
	}

	if rev.SystemData != nil && rev.SystemData.CreatedAt != nil {
		model.CreatedAt = *rev.SystemData.CreatedAt
	}

	return model
}

// Replica represents a simplified view of a Container App Replica
type Replica struct {
	Name          string
	Revision      string
	ContainerApp  string
	ResourceGroup string
	Status        string
	CreatedAt     time.Time
	Containers    []Container
	Raw           *armappcontainers.Replica
}

// Container represents a container within a replica
type Container struct {
	Name   string
	Image  string
	Ready  bool
	Status string
}

// ReplicaFromAzure converts an Azure SDK Replica to our model
func ReplicaFromAzure(replica *armappcontainers.Replica) *Replica {
	if replica == nil {
		return nil
	}

	model := &Replica{
		Name:          derefString(replica.Name),
		ResourceGroup: extractResourceGroup(derefString(replica.ID)),
		Raw:           replica,
	}

	if replica.Properties != nil {
		props := replica.Properties

		if props.RunningState != nil {
			model.Status = string(*props.RunningState)
		}

		if props.Containers != nil {
			for _, c := range props.Containers {
				container := Container{
					Name:  derefString(c.Name),
					Image: derefString(c.ContainerID),
				}

				if c.Ready != nil {
					container.Ready = *c.Ready
				}

				if c.RunningState != nil {
					container.Status = string(*c.RunningState)
				}

				model.Containers = append(model.Containers, container)
			}
		}
	}

	if replica.SystemData != nil && replica.SystemData.CreatedAt != nil {
		model.CreatedAt = *replica.SystemData.CreatedAt
	}

	return model
}

// Environment represents a simplified view of a Managed Environment
type Environment struct {
	Name              string
	ResourceGroup     string
	Location          string
	Status            string
	VNetID            string
	StaticIP          string
	DefaultDomain     string
	DaprEnabled       bool
	Raw               *armappcontainers.ManagedEnvironment
}

// EnvironmentFromAzure converts an Azure SDK ManagedEnvironment to our model
func EnvironmentFromAzure(env *armappcontainers.ManagedEnvironment) *Environment {
	if env == nil {
		return nil
	}

	model := &Environment{
		Name:          derefString(env.Name),
		Location:      derefString(env.Location),
		ResourceGroup: extractResourceGroup(derefString(env.ID)),
		Raw:           env,
	}

	if env.Properties != nil {
		props := env.Properties
		model.Status = string(derefEnvironmentProvisioningState(props.ProvisioningState))

		if props.VnetConfiguration != nil && props.VnetConfiguration.InfrastructureSubnetID != nil {
			model.VNetID = *props.VnetConfiguration.InfrastructureSubnetID
		}

		if props.StaticIP != nil {
			model.StaticIP = *props.StaticIP
		}

		if props.DefaultDomain != nil {
			model.DefaultDomain = *props.DefaultDomain
		}

		if props.DaprAIConnectionString != nil && *props.DaprAIConnectionString != "" {
			model.DaprEnabled = true
		}
	}

	return model
}
