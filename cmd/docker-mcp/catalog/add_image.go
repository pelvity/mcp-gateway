package catalog

import (
	"encoding/json"
	"fmt"

	"github.com/docker/mcp-gateway/pkg/yq"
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

	// Create server definition in the registry format
	server := map[string]interface{}{
		"type":        "image",
		"image":       args.ImageName,
		"description": args.Description,
	}

	// Add tools if provided
	if len(args.Tools) > 0 {
		toolsList := make([]map[string]string, len(args.Tools))
		for i, toolName := range args.Tools {
			toolsList[i] = map[string]string{"name": toolName}
		}
		server["tools"] = toolsList
	}

	// Convert to JSON
	serverJSON, err := json.Marshal(server)
	if err != nil {
		return fmt.Errorf("failed to marshal server definition: %w", err)
	}

	// Read current catalog
	catalogContent, err := ReadCatalogFile(args.CatalogName)
	if err != nil {
		return fmt.Errorf("failed to read catalog file: %w", err)
	}

	// Check if server already exists
	existingServer, _ := extractServerJSON(catalogContent, args.ServerName)
	if len(existingServer) > 4 {
		return fmt.Errorf("server '%s' already exists in catalog '%s' (remove it first or use a different name)", args.ServerName, args.CatalogName)
	}

	// Inject server into catalog
	updatedContent, err := injectServerJSON(catalogContent, args.ServerName, serverJSON)
	if err != nil {
		return fmt.Errorf("failed to inject server into catalog: %w", err)
	}

	// Write updated catalog
	if err := WriteCatalogFile(args.CatalogName, updatedContent); err != nil {
		return fmt.Errorf("failed to write catalog file: %w", err)
	}

	fmt.Printf("✓ Added Docker image server '%s' (image: %s) to catalog '%s'\n", args.ServerName, args.ImageName, args.CatalogName)
	fmt.Printf("  Enable it with: docker mcp server enable %s\n", args.ServerName)
	return nil
}
