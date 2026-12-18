package cmd

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strings"

	"github.com/marcell-k/journal-tui/internal/config"
	"github.com/marcell-k/journal-tui/internal/db"
	"github.com/marcell-k/journal-tui/internal/store"
	"github.com/marcell-k/journal-tui/internal/util"

	"github.com/spf13/cobra"
)

// conn is shared across subcommands, opened once in PersistentPreRunE.
var conn *sql.DB

// st is the shared data-access layer for commands.
var st *store.Store

// appCfg is the loaded configuration for the current command invocation.
var appCfg config.Config

var rootCmd = &cobra.Command{
	Use:           "journal",
	Short:         "Personal 1.5hr block journal",
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if err := util.SetDisplayLocation(cfg.Timezone); err != nil {
			return fmt.Errorf("invalid timezone %q: %w", cfg.Timezone, err)
		}
		appCfg = cfg
		conn, err = db.Open(cfg.DBPath)
		if err == nil {
			st = store.New(conn)
		}
		return err
	},
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		if conn != nil {
			conn.Close()
		}
	},
}

// Execute runs the root command; call from main.go.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// readLine reads one line from reader, exiting on EOF instead of looping on
// empty input forever.
func readLine(reader *bufio.Reader) string {
	text, err := reader.ReadString('\n')
	if err != nil && text == "" {
		fmt.Fprintln(os.Stderr, "\ninput closed")
		os.Exit(1)
	}
	return strings.TrimSpace(text)
}

func askRequired(reader *bufio.Reader, prompt string) string {
	for {
		fmt.Print(prompt + ": ")
		text := readLine(reader)
		if text != "" {
			return text
		}
		fmt.Println("This can't be blank, try again.")
	}
}

func askOptional(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt + " (leave blank to skip): ")
	return readLine(reader)
}
