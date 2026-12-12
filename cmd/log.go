package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/truck8ai/battlefaeries-cli/internal/client"
	"github.com/truck8ai/battlefaeries-cli/internal/config"
)

func init() {
	rootCmd.AddCommand(logCmd)
	logCmd.AddCommand(logEnableCmd)
	logCmd.AddCommand(logDisableCmd)
	logCmd.AddCommand(logClearCmd)
	logCmd.AddCommand(logPathCmd)
	logCmd.AddCommand(logStatsCmd)

	logCmd.Flags().IntVarP(&logTailN, "tail", "n", 20, "Number of recent entries to show")
	logCmd.Flags().StringVar(&logFilterMethod, "method", "", "Filter by HTTP method (GET, POST, DELETE)")
	logCmd.Flags().StringVar(&logFilterPath, "path", "", "Filter by path substring")
	logCmd.Flags().BoolVar(&logFilterErrors, "errors", false, "Show only errors")
}

var (
	logTailN       int
	logFilterMethod string
	logFilterPath  string
	logFilterErrors bool
)

var logCmd = &cobra.Command{
	Use:   "log",
	Short: "View local activity log",
	Long: `View, manage, and analyze local API activity logs.

Logs are stored at ~/.battlefaeries/logs/activity.jsonl when enabled.
Enable with 'bf log enable' or use the --log flag on any command.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		logPath := config.LogPath()

		f, err := os.Open(logPath)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Println("No log file found. Enable logging with: bf log enable")
				return nil
			}
			return err
		}
		defer f.Close()

		var entries []client.LogEntry
		scanner := bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 1MB line buffer
		for scanner.Scan() {
			var entry client.LogEntry
			if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
				continue
			}

			// Apply filters
			if logFilterMethod != "" && !strings.EqualFold(entry.Method, logFilterMethod) {
				continue
			}
			if logFilterPath != "" && !strings.Contains(entry.Path, logFilterPath) {
				continue
			}
			if logFilterErrors && entry.Success {
				continue
			}

			entries = append(entries, entry)
		}

		if len(entries) == 0 {
			fmt.Println("No matching log entries.")
			return nil
		}

		// Show last N entries
		start := 0
		if len(entries) > logTailN {
			start = len(entries) - logTailN
		}

		methodColor := map[string]*color.Color{
			"GET":    color.New(color.FgCyan),
			"POST":   color.New(color.FgGreen),
			"DELETE": color.New(color.FgRed),
		}

		for _, entry := range entries[start:] {
			ts := entry.Timestamp
			if len(ts) > 19 {
				ts = ts[:19] // trim to seconds
			}

			mc := methodColor[entry.Method]
			if mc == nil {
				mc = color.New(color.FgWhite)
			}

			status := color.GreenString("OK")
			if !entry.Success {
				status = color.RedString("FAIL")
			}

			fmt.Printf("%s  %s  %-6s %-40s  %4dms  %s",
				color.HiBlackString(ts),
				status,
				mc.Sprint(entry.Method),
				entry.Path,
				entry.DurationMs,
				"",
			)
			if entry.Error != "" {
				fmt.Printf(" %s", color.RedString(entry.Error))
			}
			fmt.Println()
		}

		fmt.Printf("\n%s Showing %d of %d entries. Log: %s\n",
			color.HiBlackString("—"),
			min(logTailN, len(entries)),
			len(entries),
			logPath,
		)

		return nil
	},
}

var logEnableCmd = &cobra.Command{
	Use:   "enable",
	Short: "Enable persistent activity logging",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		cfg.LogEnabled = true
		if err := config.Save(cfg); err != nil {
			return err
		}
		fmt.Printf("Logging enabled. Logs will be written to:\n  %s\n", config.LogPath())
		return nil
	},
}

var logDisableCmd = &cobra.Command{
	Use:   "disable",
	Short: "Disable persistent activity logging",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		cfg.LogEnabled = false
		if err := config.Save(cfg); err != nil {
			return err
		}
		fmt.Println("Logging disabled. Existing logs are preserved.")
		return nil
	},
}

var logClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Delete all local logs",
	RunE: func(cmd *cobra.Command, args []string) error {
		logPath := config.LogPath()
		if err := os.Remove(logPath); err != nil {
			if os.IsNotExist(err) {
				fmt.Println("No log file to clear.")
				return nil
			}
			return err
		}
		fmt.Println("Logs cleared.")
		return nil
	},
}

var logPathCmd = &cobra.Command{
	Use:   "path",
	Short: "Print the log file path",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(config.LogPath())
	},
}

type logStats struct {
	Total     int
	Successes int
	Failures  int
	Battles   int
	Wins      int
	Purchases int
	TotalMs   int64
}

func battleEntryWon(respData json.RawMessage) bool {
	var resp struct {
		BattleResult *struct {
			Winner string `json:"winner"`
		} `json:"battleResult"`
		Winner string `json:"winner"`
	}
	if err := json.Unmarshal(respData, &resp); err != nil {
		return false
	}
	if resp.BattleResult != nil && resp.BattleResult.Winner != "" {
		return resp.BattleResult.Winner == "attacker"
	}
	return resp.Winner == "attacker"
}

func computeLogStats(r io.Reader) logStats {
	var stats logStats
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		var entry client.LogEntry
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			continue
		}

		stats.Total++
		stats.TotalMs += entry.DurationMs
		if entry.Success {
			stats.Successes++
		} else {
			stats.Failures++
		}

		// Count battles
		if entry.Method == "POST" && entry.Path == "/battle" && entry.Success {
			stats.Battles++
			if battleEntryWon(entry.Response) {
				stats.Wins++
			}
		}

		// Count purchases
		if entry.Method == "POST" && (strings.Contains(entry.Path, "/purchase") || strings.Contains(entry.Path, "/shop/purchase")) && entry.Success {
			stats.Purchases++
		}
	}
	return stats
}

var logStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show aggregate statistics from local logs",
	RunE: func(cmd *cobra.Command, args []string) error {
		logPath := config.LogPath()

		f, err := os.Open(logPath)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Println("No log file found. Enable logging with: bf log enable")
				return nil
			}
			return err
		}
		defer f.Close()

		stats := computeLogStats(f)

		if stats.Total == 0 {
			fmt.Println("No log entries.")
			return nil
		}

		avgMs := stats.TotalMs / int64(stats.Total)

		bold := color.New(color.Bold)

		bold.Println("Activity Statistics")
		fmt.Println(strings.Repeat("─", 40))
		fmt.Printf("  Total requests:    %d\n", stats.Total)
		fmt.Printf("  Successes:         %s\n", color.GreenString("%d", stats.Successes))
		fmt.Printf("  Failures:          %s\n", color.RedString("%d", stats.Failures))
		fmt.Printf("  Success rate:      %.1f%%\n", float64(stats.Successes)/float64(stats.Total)*100)
		fmt.Printf("  Avg latency:       %dms\n", avgMs)
		fmt.Println()
		if stats.Battles > 0 {
			fmt.Printf("  Battles fought:    %d\n", stats.Battles)
			fmt.Printf("  Battles won:       %d\n", stats.Wins)
			fmt.Printf("  Win rate:          %.1f%%\n", float64(stats.Wins)/float64(stats.Battles)*100)
		}
		if stats.Purchases > 0 {
			fmt.Printf("  Purchases:         %d\n", stats.Purchases)
		}
		fmt.Printf("\n  Log file: %s\n", config.LogPath())

		return nil
	},
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
