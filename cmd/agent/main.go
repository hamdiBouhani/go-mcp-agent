package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/hamdiBouhani/go-mcp-agent/internal/orchestrator"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal(
			"Usage: agent \"your question\"",
		)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)
	defer cancel()

	question := os.Args[1]

	client := mcp.NewClient(
		&mcp.Implementation{
			Name:    "go-ai-agent",
			Version: "1.0.0",
		},
		nil,
	)

	transport := &mcp.CommandTransport{
		Command: exec.Command(
			"go",
			"run",
			"./cmd/server",
		),
	}

	session, err := client.Connect(
		ctx,
		transport,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	agent, err := orchestrator.New(
		ctx,
		session,
	)
	if err != nil {
		log.Fatal(err)
	}

	answer, err := agent.Ask(
		ctx,
		question,
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nAssistant:")
	fmt.Println(answer)
}
