package cmd

/*
Copyright © 2020 Peter Howe <pnhowe@gmail.com>

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

/*
TODO: watch https://github.com/c-bata/go-prompt/issues/94 for updates on simplifying history load

*/

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/c-bata/go-prompt"
	"github.com/spf13/cobra"
	cobraprompt "github.com/stromland/cobra-prompt"
	"golang.org/x/term"
)

var shellExiting bool

// historyPath returns the shell history file, override with CONTRACTOR_HISTORY
func historyPath() string {
	if p := os.Getenv("CONTRACTOR_HISTORY"); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".contractor_history")
}

// historySize returns the max number of history entries to keep, override with CONTRACTOR_HISTORY_SIZE
func historySize() int {
	if v := os.Getenv("CONTRACTOR_HISTORY_SIZE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			return n
		}
	}
	return 1000
}

// loadHistory reads the history file, keeping only the newest max entries
func loadHistory(path string, max int) []string {
	history := []string{}
	if path == "" {
		return history
	}
	f, err := os.Open(path)
	if err != nil {
		return history
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if line := scanner.Text(); line != "" {
			history = append(history, line)
		}
	}
	if len(history) > max {
		history = history[len(history)-max:]
	}
	return history
}

func saveHistory(path string, history []string, max int) {
	if path == "" {
		return
	}
	if len(history) > max {
		history = history[len(history)-max:]
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	for _, line := range history {
		fmt.Fprintln(f, line)
	}
}

var shellCmd = &cobra.Command{
	Use:   "shell",
	Short: "Start Interactive Shell",
	Run: func(cmd *cobra.Command, args []string) {
		rootCmd.RemoveCommand(cmd)

		fd := int(os.Stdin.Fd())
		savedState, err := term.GetState(fd)
		if err != nil {
			savedState = nil
		}

		histFile := historyPath()
		histMax := historySize()
		history := loadHistory(histFile, histMax)

		shell := &cobraprompt.CobraPrompt{
			RootCmd: rootCmd,
			// called with each entered line, used to record history
			InArgsParser: func(in string) []string {
				if line := strings.TrimSpace(in); line != "" {
					if len(history) == 0 || history[len(history)-1] != line {
						history = append(history, line)
					}
				}
				return strings.Fields(in)
			},
			// default behavior is print and exit, make sure history is saved first
			OnErrorFunc: func(err error) {
				rootCmd.PrintErrln(err)
				saveHistory(histFile, history, histMax)
				os.Exit(1)
			},
			GoPromptOptions: []prompt.Option{
				prompt.OptionTitle("contractor"),
				prompt.OptionPrefix("contractor> "),
				prompt.OptionMaxSuggestion(10),
				prompt.OptionHistory(history),
				prompt.OptionSetExitCheckerOnInput(func(in string, breakline bool) bool {
					return shellExiting
				}),
			},
		}
		shell.Run()
		saveHistory(histFile, history, histMax)

		// Restore terminal state that go-prompt left in raw mode when
		// exiting via ExitChecker (its teardown skips input restoration).
		if savedState != nil {
			term.Restore(fd, savedState)
		}
		fmt.Println()
	},
}

var exitCmd = &cobra.Command{
	Use:                "exit",
	Short:              "Exit the shell",
	PersistentPreRunE:  func(cmd *cobra.Command, args []string) error { return nil },
	PersistentPostRunE: func(cmd *cobra.Command, args []string) error { return nil },
	Run: func(cmd *cobra.Command, args []string) {
		shellExiting = true
	},
}

func init() {
	rootCmd.AddCommand(shellCmd)
	rootCmd.AddCommand(exitCmd)
}
