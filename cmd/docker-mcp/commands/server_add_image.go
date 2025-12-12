package commands

import (
	"github.com/spf13/cobra"

	"github.com/docker/mcp-gateway/cmd/docker-mcp/catalog"
)

func addImageServerCommand() *cobra.Command {
	var opts struct {
		Description string
		Tools       []string
	}

	cmd := &cobra.Command{
		Use:   "add-image <catalog> <server-name> <docker-image>",
		Short: "Add a local Docker image as an MCP server",
		Long: `Add a local Docker image as an MCP server to a catalog. This allows you to use
custom Docker images that implement the MCP protocol as servers in the gateway.

The Docker image must:
- Implement the MCP protocol over stdio
- Accept JSON-RPC messages on stdin
- Send responses on stdout

Example Dockerfile:
  FROM node:18
  COPY server.js .
  ENTRYPOINT ["node", "server.js"]`,
		Args: cobra.ExactArgs(3),
		Example: `  # Add a custom Discord MCP server
  docker mcp server add-image my-catalog discord discord-mcp:latest \
    --description "Discord message export server" \
    --tools list_guilds,export_channel

  # Add a simple custom server
  docker mcp server add-image dev-tools my-tool my-mcp-server:v1`,
		RunE: func(_ *cobra.Command, args []string) error {
			return catalog.AddImageServer(catalog.AddImageServerArgs{
				CatalogName: args[0],
				ServerName:  args[1],
				ImageName:   args[2],
				Description: opts.Description,
				Tools:       opts.Tools,
			})
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&opts.Description, "description", "", "Description of the server")
	flags.StringSliceVar(&opts.Tools, "tools", nil, "Comma-separated list of tool names (optional)")

	return cmd
}
