package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/mark3labs/mcp-go/server"
	"github.com/ottermq/ottermq-mcp/internal/ottermq"
)

func main() {
	baseURL := getEnv("OTTERMQ_URL", "http://localhost:3000")
	username := getEnv("OTTERMQ_USERNAME", "guest")
	password := getEnv("OTTERMQ_PASSWORD", "guest")

	c, err := ottermq.NewClient(baseURL, username, password)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ottermq-mcp: failed to authenticate: %v\n", err)
		os.Exit(1)
	}

	s := server.NewMCPServer("ottermq-mcp", "0.1.0",
		server.WithToolCapabilities(false),
	)

	h := ottermq.NewHandler(c)
	h.Register(s)

	if err := server.ServeStdio(s); err != nil {
		if err != context.Canceled {
			log.Fatal(err)
		}
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
