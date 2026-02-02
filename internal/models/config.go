package models

// Config represents the entire mcpctl.yaml file structure
type Config struct {
	Gateway GatewayConfig `yaml:"gateway"`
	Servers []Server      `yaml:"servers"`
}

// GatewayConfig holds gateway-specific settings
type GatewayConfig struct {
	Port int `yaml:"port"`
}

// Server represents a single MCP server configuration
type Server struct {
	Name        string `yaml:"name"`
	Service     string `yaml:"service"`
	Route       string `yaml:"route"`
	Description string `yaml:"description"`
}
