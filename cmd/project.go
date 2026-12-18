package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/marcell-k/journal-tui/internal/store"

	"github.com/spf13/cobra"
)

func selectProject(reader *bufio.Reader) (int64, error) {
	projects, err := st.ListProjects()
	if err != nil {
		return 0, err
	}

	var ids []int64
	maxNameLen := 0
	fmt.Println("Project:")
	for _, p := range projects {
		ids = append(ids, p.ID)
		if len(p.Name) > maxNameLen {
			maxNameLen = len(p.Name)
		}
	}
	for _, p := range projects {
		if p.Hint != "" {
			fmt.Printf("  %d) %-*s  %s\n", p.ID, maxNameLen, p.Name, dim("("+p.Hint+")"))
		} else {
			fmt.Printf("  %d) %s\n", p.ID, p.Name)
		}
	}

	for {
		fmt.Print("Choose number: ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)
		choice, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			fmt.Println("Not a number, try again.")
			continue
		}
		if slices.Contains(ids, choice) {
			return choice, nil
		}
		fmt.Println("Not a valid project id, try again.")
	}
}

func dim(s string) string {
	// return "\x1b[2m" + s + "\x1b[0m"
	return "\x1b[3;2m" + s + "\x1b[0m"
}

var projectCmd = &cobra.Command{
	Use:   "project",
	Short: "Manage the list of projects/types",
}

var projectAddCmd = &cobra.Command{
	Use:   "add [name]",
	Short: "Add a new project name",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		added, err := st.AddProject(args[0])
		if err != nil {
			return err
		}
		if !added {
			fmt.Printf("Project %q already exists.\n", args[0])
		} else {
			fmt.Printf("Project %q added.\n", args[0])
		}
		return nil
	},
}

var projectListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all projects",
	RunE: func(cmd *cobra.Command, args []string) error {
		projects, err := st.ListProjects()
		if err != nil {
			return err
		}
		for _, p := range projects {
			fmt.Printf("%d) %s\n", p.ID, p.Name)
		}
		return nil
	},
}

var projectRenameCmd = &cobra.Command{
	Use:   "rename <old name> <new name>",
	Short: "Rename a project",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		oldName, newName := args[0], args[1]

		p, err := st.ProjectByName(oldName)
		if err != nil {
			return err
		}

		if err := st.RenameProject(p.ID, newName); err != nil {
			return err
		}
		fmt.Printf("Renamed project %q to %q.\n", oldName, newName)
		return nil
	},
}

var projectDeleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete a project (only if no blocks reference it)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		p, err := st.ProjectByName(name)
		if err != nil {
			return err
		}
		err = st.DeleteProject(p.ID)
		if err != nil {
			var inUse *store.ProjectInUseError
			if errors.As(err, &inUse) {
				return inUse
			}
			return err
		}
		fmt.Printf("Deleted project %q.\n", name)
		return nil
	},
}

func init() {
	projectCmd.AddCommand(projectAddCmd, projectListCmd, projectRenameCmd, projectDeleteCmd)
	rootCmd.AddCommand(projectCmd)
}
