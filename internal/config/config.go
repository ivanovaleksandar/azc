package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	CurrentContext string             `yaml:"currentContext"`
	Contexts       []Context          `yaml:"contexts"`
	Settings       Settings           `yaml:"settings"`
	KeyBindings    map[string]string  `yaml:"keyBindings,omitempty"`
}

// Context represents an Azure context (subscription + resource group)
type Context struct {
	Name           string `yaml:"name"`
	SubscriptionID string `yaml:"subscriptionId"`
	ResourceGroup  string `yaml:"resourceGroup,omitempty"`
	TenantID       string `yaml:"tenantId,omitempty"`
}

// Settings represents application settings
type Settings struct {
	RefreshInterval int    `yaml:"refreshInterval"` // in seconds
	Theme           string `yaml:"theme"`
	LogLevel        string `yaml:"logLevel"`
	EnableMouse     bool   `yaml:"enableMouse"`
	ShowNamespace   bool   `yaml:"showNamespace"`
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	return &Config{
		CurrentContext: "",
		Contexts:       []Context{},
		Settings: Settings{
			RefreshInterval: 30,
			Theme:           "default",
			LogLevel:        "info",
			EnableMouse:     true,
			ShowNamespace:   true,
		},
		KeyBindings: defaultKeyBindings(),
	}
}

// defaultKeyBindings returns the default key bindings
func defaultKeyBindings() map[string]string {
	return map[string]string{
		"quit":          "q",
		"help":          "?",
		"refresh":       "r",
		"delete":        "d",
		"edit":          "e",
		"logs":          "l",
		"describe":      "enter",
		"back":          "esc",
		"namespace":     "n",
		"context":       "c",
		"search":        "/",
		"filterMode":    "f",
		"shellIn":       "s",
		"portForward":   "p",
		"restart":       "ctrl+r",
		"stop":          "ctrl+s",
		"start":         "ctrl+t",
	}
}

// ConfigPath returns the path to the config file
func ConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ".config", "azc")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	return filepath.Join(configDir, "config.yaml"), nil
}

// Load loads the configuration from disk
func Load() (*Config, error) {
	configPath, err := ConfigPath()
	if err != nil {
		return nil, err
	}

	// If config doesn't exist, return default config
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return DefaultConfig(), nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Merge with default key bindings for any missing keys
	defaultBindings := defaultKeyBindings()
	if config.KeyBindings == nil {
		config.KeyBindings = defaultBindings
	} else {
		for key, value := range defaultBindings {
			if _, exists := config.KeyBindings[key]; !exists {
				config.KeyBindings[key] = value
			}
		}
	}

	return &config, nil
}

// Save saves the configuration to disk
func (c *Config) Save() error {
	configPath, err := ConfigPath()
	if err != nil {
		return err
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// GetCurrentContext returns the current context
func (c *Config) GetCurrentContext() *Context {
	for _, ctx := range c.Contexts {
		if ctx.Name == c.CurrentContext {
			return &ctx
		}
	}
	return nil
}

// SetCurrentContext sets the current context
func (c *Config) SetCurrentContext(name string) error {
	for _, ctx := range c.Contexts {
		if ctx.Name == name {
			c.CurrentContext = name
			return c.Save()
		}
	}
	return fmt.Errorf("context %s not found", name)
}

// AddContext adds or updates a context
func (c *Config) AddContext(ctx Context) error {
	// Check if context already exists
	for i, existingCtx := range c.Contexts {
		if existingCtx.Name == ctx.Name {
			c.Contexts[i] = ctx
			return c.Save()
		}
	}

	// Add new context
	c.Contexts = append(c.Contexts, ctx)

	// Set as current if it's the first context
	if len(c.Contexts) == 1 {
		c.CurrentContext = ctx.Name
	}

	return c.Save()
}

// DeleteContext removes a context
func (c *Config) DeleteContext(name string) error {
	for i, ctx := range c.Contexts {
		if ctx.Name == name {
			c.Contexts = append(c.Contexts[:i], c.Contexts[i+1:]...)

			// If we deleted the current context, switch to the first available
			if c.CurrentContext == name {
				if len(c.Contexts) > 0 {
					c.CurrentContext = c.Contexts[0].Name
				} else {
					c.CurrentContext = ""
				}
			}

			return c.Save()
		}
	}
	return fmt.Errorf("context %s not found", name)
}

// GetKeyBinding returns the key binding for an action
func (c *Config) GetKeyBinding(action string) string {
	if binding, exists := c.KeyBindings[action]; exists {
		return binding
	}
	return ""
}
