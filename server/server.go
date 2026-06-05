package server

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ar1shah/ssh-portfolio/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	bm "github.com/charmbracelet/wish/bubbletea"
	lm "github.com/charmbracelet/wish/logging"
	"github.com/muesli/termenv"
)

const listenAddr = "0.0.0.0:2222"

// Run starts the SSH server and blocks until a signal is received
// hostKeyPath is the path to the ed25519 host key file.
func Run(hostKeyPath string) error {
	srv, err := wish.NewServer(
		wish.WithAddress(listenAddr),
		wish.WithHostKeyPath(hostKeyPath),
		wish.WithMiddleware(
			// logging first so every connection is recorded
			lm.Middleware(),
			bm.MiddlewareWithColorProfile(handler, termenv.ANSI256),
		),
	)
	if err != nil {
		return fmt.Errorf("create server: %w", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	fmt.Printf("SSH portfolio listening on %s\n", listenAddr)
	go func() {
		if err := srv.ListenAndServe(); err != nil {
			fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		}
	}()

	<-done

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

// handler returns a new App model for each incoming SSH session
func handler(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
	return tui.NewApp(), []tea.ProgramOption{tea.WithAltScreen()}
}
