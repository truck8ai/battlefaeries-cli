package cmd

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/truck8ai/battlefaeries-cli/internal/client"
	"github.com/truck8ai/battlefaeries-cli/internal/format"
)

var (
	leaderboardType  string
	leaderboardLimit int
)

func init() {
	leaderboardCmd.Flags().StringVarP(&leaderboardType, "type", "t", "combined", "Leaderboard type: combined, power, trophies")
	leaderboardCmd.Flags().IntVar(&leaderboardLimit, "limit", 50, "Maximum number of players to show (1-100)")
	rootCmd.AddCommand(leaderboardCmd)
}

type leaderboardEntry struct {
	ID                string         `json:"id"`
	Rank              client.FlexInt `json:"rank"`
	DisplayName       string         `json:"display_name"`
	Trophies          int            `json:"trophies"`
	BasePower         int            `json:"base_power"`
	CombatPower       int            `json:"combat_power"`
	IsAgentControlled bool           `json:"is_agent_controlled"`
}

type leaderboardResponse struct {
	Type        string             `json:"type"`
	Leaderboard []leaderboardEntry `json:"leaderboard"`
	YourRank    client.FlexInt     `json:"yourRank"`
}

func parseLeaderboardResponse(data []byte) (*leaderboardResponse, error) {
	var resp leaderboardResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unexpected response: %w", err)
	}
	return &resp, nil
}

func formatLeaderboard(resp *leaderboardResponse) string {
	var sb strings.Builder
	headers := []string{"#", "Name", "Trophies", "Power", "Agent"}

	var rows [][]string
	for _, p := range resp.Leaderboard {
		agent := ""
		if p.IsAgentControlled {
			agent = "🤖"
		}
		rows = append(rows, []string{
			fmt.Sprintf("%d", int(p.Rank)), p.DisplayName,
			fmt.Sprintf("%d", p.Trophies), fmt.Sprintf("%d", p.CombatPower),
			agent,
		})
	}
	sb.WriteString(format.Table(headers, rows))

	if int(resp.YourRank) > 0 {
		sb.WriteString(fmt.Sprintf("\n  Your rank: #%d (%s)\n", int(resp.YourRank), resp.Type))
	}
	return sb.String()
}

var leaderboardCmd = &cobra.Command{
	Use:   "leaderboard",
	Short: "View the leaderboard",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		params := url.Values{}
		if leaderboardType != "" && leaderboardType != "combined" {
			params.Set("type", leaderboardType)
		}
		if leaderboardLimit > 0 && leaderboardLimit != 50 {
			params.Set("limit", strconv.Itoa(leaderboardLimit))
		}

		endpoint := "/leaderboard"
		if encoded := params.Encode(); encoded != "" {
			endpoint += "?" + encoded
		}

		data, err := c.Get(endpoint)
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		resp, err := parseLeaderboardResponse(data)
		if err != nil {
			return err
		}

		fmt.Print(formatLeaderboard(resp))
		return nil
	},
}
