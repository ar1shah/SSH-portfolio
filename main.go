package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/ar1shah/ssh-portfolio/server"
)

func main() {
	hostKey := os.Getenv("SSH_PORTFOLIO_HOST_KEY")
	if hostKey == "" {
		hostKey = ".ssh/ssh_portfolio_host_key"
	}

	// Ensure the directory exists
	if err := os.MkdirAll(filepath.Dir(hostKey), 0700); err != nil {
		fmt.Fprintf(os.Stderr, "error creating key dir: %v\n", err)
		os.Exit(1)
	}

	if err := server.Run(hostKey); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
