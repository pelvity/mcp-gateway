package catalog

import (
	"fmt"
)

// AddImageServerArgs contains the arguments for adding a local Docker image server  
type AddImageServerArgs struct {
	CatalogName string
	ServerName  string
	ImageName   string
	Description string
	Tools       []string
}

// AddImageServer adds a local Docker image as an MCP server to a catalog
func AddImageServer(args AddImageServerArgs) error {
	// Validate catalog exists
	cfg, err := ReadConfig()
	if err != nil {
		return fmt.Errorf("failed to read catalog config: %w", err)
	}

	if _, exists := cfg.Catalogs[args.CatalogName]; !exists {
		return fmt.Errorf("catalog '%s' does not exist", args.CatalogName)
	}

	// Prevent modifying Docker catalog
	if args.CatalogName == DockerCatalogName {
		return fmt.Errorf("cannot add servers to catalog '%s' as it is managed by Docker", args.CatalogName)
	}

	// Read current catalog
	catalogContent, err := ReadCatalogFile(args.CatalogName)
	if err != nil {
		return fmt.Errorf("failed to read catalog file: %w", err)
	}

	// Build server definition in registry format with docker run command
	// This uses type: registry which the Gateway DOES support for custom catalogs
	serverDef := fmt.Sprintf(`{
  "type": "registry",
  "command": ["docker", "run", "--rm", "-i", "%s"],
  "description": "%s"`, args.ImageName, args.Description)

	// Add tools if provided
	if len(args.Tools) > 0 {
		serverDef += `,
  "tools": [`
		for i, toolName := range args.Tools {
			if i > 0 {
				serverDef += ","
			}
			serverDef += fmt.Sprintf(`
    {"name": "%s"}`, toolName)
		}
		serverDef += `
  ]`
	}

	serverDef += `
}`

	// Check if server already exists
	existingServer, _ := ExtractServerJSON(catalogContent, args.ServerName)
	if len(existingServer) > 4 {
		return fmt.Errorf("server '%s' already exists in catalog '%s'", args.ServerName, args.CatalogName)
	}

	// Inject server using registry format
	updatedContent, err := InjectServerJSON(catalogContent, args.ServerName, []byte(serverDef))
	if err != nil {
		return fmt.Errorf("failed to add server to catalog: %w", err)
	}

	// Write updated catalog
	if err := WriteCatalogFile(args.CatalogName, updatedContent); err != nil {
		return fmt.Errorf("failed to write catalog file: %w", err)
	}

	fmt.Printf("✓ Added Docker image server '%s' (image: %s) to catalog '%s'\n", args.ServerName, args.ImageName, args.CatalogName)
	fmt.Printf("  Enable it with: docker mcp server enable %s\n", args.ServerName)
	return nil
}
