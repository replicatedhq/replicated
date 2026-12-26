package tools

// Default tool versions - kept for backward compatibility in tests
// In production, "latest" is used to fetch the most recent stable version from GitHub
const (
	DefaultHelmVersion          = "3.14.4" // Deprecated: Use "latest" instead
	DefaultPreflightVersion     = "latest"
	DefaultSupportBundleVersion = "latest"
)

// Supported tool names
const (
	ToolHelm            = "helm"
	ToolPreflight       = "preflight"
	ToolSupportBundle   = "support-bundle"
	ToolEmbeddedCluster = "embedded-cluster"
)
