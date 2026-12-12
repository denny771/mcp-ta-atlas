// Command mcp-ta-atlas is an MCP server for multi-timeframe technical analysis of
// US and Indian stocks and ETFs. It speaks MCP on stdin and stdout.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/denny771/mcp-ta-atlas/internal/provider/yahoo"
	"github.com/denny771/mcp-ta-atlas/internal/service"
	"github.com/denny771/mcp-ta-atlas/internal/tools"
)

var version = "0.1.0-dev"

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	// Stdout carries the protocol, so everything else goes to stderr.
	log.SetOutput(os.Stderr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	provider := yahoo.New(yahoo.WithUserAgent(os.Getenv("MCP_TA_USER_AGENT")))
	server := tools.New(service.New(provider, nil), version)
	err := server.Run(ctx, &mcp.StdioTransport{})
	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, io.EOF) {
		log.Fatal(err)
	}
}
