package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/truck8ai/battlefaeries-cli/internal/client"
	"github.com/truck8ai/battlefaeries-cli/internal/format"
)

var (
	historyOutcome string
	historyLimit   int
)

func init() {
	rootCmd.AddCommand(historyCmd)
	historyCmd.Flags().StringVar(&historyOutcome, "outcome", "", "Filter by outcome: win, loss, draw")
	historyCmd.Flags().IntVar(&historyLimit, "limit", 20, "Maximum number of battles to show (1-100)")
}

// inferCallerID determines the calling player's ID from battle history rows.
// Any decisive row directly identifies the caller via result + winner_id; if all
// rows are draws, the player ID present in every row is inferred when unique.
func inferCallerID(battles []client.BattleHistory) string {
	for _, b := range battles {
		if b.WinnerID == nil || *b.WinnerID == "" {
			continue
		}
		switch b.Result {
		case "win":
			return *b.WinnerID
		case "loss":
			if *b.WinnerID == b.AttackerID {
				return b.DefenderID
			}
			if *b.WinnerID == b.DefenderID {
				return b.AttackerID
			}
		}
	}

	if len(battles) < 2 {
		return ""
	}
	candidates := map[string]bool{
		battles[0].AttackerID: true,
		battles[0].DefenderID: true,
	}
	for _, b := range battles[1:] {
		next := make(map[string]bool)
		if candidates[b.AttackerID] {
			next[b.AttackerID] = true
		}
		if candidates[b.DefenderID] {
			next[b.DefenderID] = true
		}
		candidates = next
	}
	if len(candidates) == 1 {
		for id := range candidates {
			return id
		}
	}
	return ""
}

// historyRowDeltas returns the caller's gold and trophy change strings for a history row.
func historyRowDeltas(b client.BattleHistory, callerID string) (string, string) {
	// Determine whether caller is defender.
	isDefender := false
	resolved := false
	if callerID != "" {
		if callerID == b.DefenderID {
			isDefender = true
			resolved = true
		} else if callerID == b.AttackerID {
			isDefender = false
			resolved = true
		}
	}
	if !resolved && b.WinnerID != nil && *b.WinnerID != "" {
		if b.Result == "win" {
			isDefender = *b.WinnerID == b.DefenderID
			resolved = true
		} else if b.Result == "loss" {
			isDefender = *b.WinnerID == b.AttackerID
			resolved = true
		}
	}

	if resolved {
		if isDefender {
			return fmt.Sprintf("%+d", b.DefenderGoldChange), fmt.Sprintf("%+d", b.DefenderTrophyChange)
		}
		return fmt.Sprintf("%+d", b.AttackerGoldChange), fmt.Sprintf("%+d", b.AttackerTrophyChange)
	}

	// Unresolvable single-pair draw: show both sides if they differ.
	goldStr := fmt.Sprintf("%+d", b.AttackerGoldChange)
	if b.AttackerGoldChange != b.DefenderGoldChange {
		goldStr = fmt.Sprintf("%+d/%+d", b.AttackerGoldChange, b.DefenderGoldChange)
	}
	trophyStr := fmt.Sprintf("%+d", b.AttackerTrophyChange)
	if b.AttackerTrophyChange != b.DefenderTrophyChange {
		trophyStr = fmt.Sprintf("%+d/%+d", b.AttackerTrophyChange, b.DefenderTrophyChange)
	}
	return goldStr, trophyStr
}

func formatHistory(battles []client.BattleHistory) string {
	if len(battles) == 0 {
		return "  No battles found.\n"
	}

	callerID := inferCallerID(battles)
	headers := []string{"Log ID", "Attacker", "Defender", "Result", "Gold", "Trophies", "Date"}
	var rows [][]string
	for _, b := range battles {
		goldStr, trophyStr := historyRowDeltas(b, callerID)
		rows = append(rows, []string{
			b.BattleLogID,
			b.AttackerName, b.DefenderName,
			b.Result,
			goldStr,
			trophyStr,
			shortDate(b.CreatedAt),
		})
	}
	return format.Table(headers, rows)
}

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "View battle history",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		params := url.Values{}
		if historyOutcome != "" {
			params.Set("outcome", historyOutcome)
		}
		if historyLimit > 0 && historyLimit != 20 {
			params.Set("limit", strconv.Itoa(historyLimit))
		}

		path := "/history"
		if encoded := params.Encode(); encoded != "" {
			path += "?" + encoded
		}

		data, err := c.Get(path)
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp struct {
			Battles []client.BattleHistory `json:"history"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}

		fmt.Print(formatHistory(resp.Battles))
		return nil
	},
}

func shortDate(ts string) string {
	if len(ts) > 10 {
		return ts[:10]
	}
	return ts
}
