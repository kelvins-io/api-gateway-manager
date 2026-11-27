package main

import (
	"fmt"
	"os"
	"strings"

	agmmcp "github.com/kelvins-io/api-gateway-manager/internal/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	baseURL := strings.TrimSpace(os.Getenv("AGM_BASE_URL"))
	if baseURL == "" {
		baseURL = "http://127.0.0.1:10000"
	}
	token := strings.TrimSpace(os.Getenv("AGM_TOKEN"))

	exec := agmmcp.NewRemoteExecutor(baseURL, token)
	mcpServer := agmmcp.NewServer(exec)

	fmt.Fprintf(os.Stderr, "api-gateway-manager mcp stdio: base_url=%s tools=%d token_set=%v\n",
		baseURL, len(agmmcp.ToolNames()), token != "")

	if err := server.ServeStdio(mcpServer); err != nil {
		fmt.Fprintf(os.Stderr, "mcp stdio error: %v\n", err)
		os.Exit(1)
	}
}
