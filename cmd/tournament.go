package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/truck8ai/battlefaeries-cli/internal/client"
	"github.com/truck8ai/battlefaeries-cli/internal/format"
)

func init() {
	rootCmd.AddCommand(tournamentsCmd)
	tournamentsCmd.AddCommand(tournamentJoinCmd)
	tournamentsCmd.AddCommand(tournamentLeaveCmd)
	tournamentsCmd.AddCommand(tournamentInfoCmd)
}

type tournamentInfoResponse struct {
	Tournament   client.TournamentDetail        `json:"tournament"`
	Participants []client.TournamentParticipant `json:"participants"`
}

func formatTournamentsList(tournaments []client.Tournament) string {
	if len(tournaments) == 0 {
		return "  No tournaments available.\n"
	}

	headers := []string{"ID", "Name", "Status", "Max", "Prize", "Type", "Players", "Joined"}
	var rows [][]string
	for _, t := range tournaments {
		joined := ""
		if t.IsRegistered {
			joined = "✓"
		}
		rows = append(rows, []string{
			t.ID, t.Name, t.Status,
			fmt.Sprintf("%d", t.MaxPlayers),
			fmt.Sprintf("%d", t.PrizeTrophies),
			t.ParticipantType,
			fmt.Sprintf("%d", t.ParticipantCount),
			joined,
		})
	}
	return format.Table(headers, rows)
}

func formatTournamentInfo(resp *tournamentInfoResponse) string {
	var sb strings.Builder
	t := resp.Tournament
	bold := color.New(color.Bold)

	bold.Fprintf(&sb, "  %s\n", t.Name)
	sb.WriteString(fmt.Sprintf("  ID: %s\n\n", t.ID))
	sb.WriteString(fmt.Sprintf("  Status:     %s\n", t.Status))
	sb.WriteString(fmt.Sprintf("  Players:    %d/%d\n", len(resp.Participants), t.MaxPlayers))
	sb.WriteString(fmt.Sprintf("  Prize:      %d trophies\n", t.PrizeTrophies))
	if t.TotalRounds > 0 {
		sb.WriteString(fmt.Sprintf("  Rounds:     %d/%d\n", t.CurrentRound, t.TotalRounds))
	}
	registered := "no"
	if t.IsRegistered {
		registered = "yes"
	}
	sb.WriteString(fmt.Sprintf("  Registered: %s\n", registered))
	if t.RegistrationDeadline != nil && *t.RegistrationDeadline != "" {
		sb.WriteString(fmt.Sprintf("  Deadline:   %s\n", *t.RegistrationDeadline))
	}
	if t.WinnerID != nil && *t.WinnerID != "" {
		sb.WriteString(fmt.Sprintf("  Winner ID:  %s\n", *t.WinnerID))
	}
	if t.Description != nil && *t.Description != "" {
		sb.WriteString(fmt.Sprintf("\n  %s\n", *t.Description))
	}

	sb.WriteString("\n")
	bold.Fprintf(&sb, "  Participants (%d)\n\n", len(resp.Participants))
	if len(resp.Participants) == 0 {
		sb.WriteString("  No participants yet.\n")
	} else {
		headers := []string{"Player ID", "Name", "Trophies", "Power"}
		var rows [][]string
		for _, p := range resp.Participants {
			rows = append(rows, []string{
				p.PlayerID, p.DisplayName,
				fmt.Sprintf("%d", p.Trophies),
				fmt.Sprintf("%d", p.CombatPower),
			})
		}
		sb.WriteString(format.Table(headers, rows))
	}
	return sb.String()
}

var tournamentsCmd = &cobra.Command{
	Use:   "tournaments",
	Short: "List available tournaments",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		data, err := c.Get("/tournaments")
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp struct {
			Tournaments []client.Tournament `json:"tournaments"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}

		fmt.Print(formatTournamentsList(resp.Tournaments))
		return nil
	},
}

var tournamentJoinCmd = &cobra.Command{
	Use:   "join <tournament-id>",
	Short: "Register for a tournament",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		body := map[string]interface{}{}
		if reason != "" {
			body["reasoning"] = reason
		}

		data, err := c.Post(fmt.Sprintf("/tournaments/%s/register", args[0]), body)
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		color.Green("  Registered for tournament!")
		return nil
	},
}

var tournamentLeaveCmd = &cobra.Command{
	Use:   "leave <tournament-id>",
	Short: "Withdraw from a tournament",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		body := map[string]interface{}{}
		if reason != "" {
			body["reasoning"] = reason
		}

		data, err := c.Delete(fmt.Sprintf("/tournaments/%s/register", args[0]), body)
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		color.Green("  Withdrew from tournament!")
		return nil
	},
}

var tournamentInfoCmd = &cobra.Command{
	Use:   "info <tournament-id>",
	Short: "View tournament details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		data, err := c.Get(fmt.Sprintf("/tournaments/%s", args[0]))
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp tournamentInfoResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}

		fmt.Print(formatTournamentInfo(&resp))
		return nil
	},
}
