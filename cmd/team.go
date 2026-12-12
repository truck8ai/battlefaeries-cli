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
	rootCmd.AddCommand(teamCmd)
}

var teamCmd = &cobra.Command{
	Use:   "team [faerie-name]",
	Short: "Show your team",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		data, err := c.Get("/team")
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp struct {
			Team []client.Faerie `json:"team"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}

		if len(args) > 0 {
			query := strings.ToLower(args[0])
			for _, f := range resp.Team {
				if strings.ToLower(f.Name) == query || strings.ToLower(f.ID) == query {
					fmt.Print(formatFaerieDetail(f))
					return nil
				}
			}
			return fmt.Errorf("faerie '%s' not found", args[0])
		}

		fmt.Print(formatTeamTable(resp.Team))
		return nil
	},
}

func formatTeamTable(team []client.Faerie) string {
	headers := []string{"ID", "Name", "Lv", "Element", "HP", "STR", "AGI", "MAG", "Pts", "Weapon", "Armor", "Accessory"}
	var rows [][]string
	for _, f := range team {
		rows = append(rows, []string{
			f.ID, f.Name, fmt.Sprintf("%d", f.Level), f.Element,
			fmt.Sprintf("%d", f.HP), fmt.Sprintf("%d", f.Strength),
			fmt.Sprintf("%d", f.Agility), fmt.Sprintf("%d", f.Magic),
			fmt.Sprintf("%d", f.UnallocatedPoints),
			strOrDash(f.WeaponName), strOrDash(f.ArmorName), strOrDash(f.AccessoryName),
		})
	}
	return format.Table(headers, rows)
}

func formatFaerieDetail(f client.Faerie) string {
	var sb strings.Builder
	bold := color.New(color.Bold)
	bold.Fprintf(&sb, "  %s", f.Name)
	sb.WriteString(fmt.Sprintf("  [%s]  Lv.%d\n", f.Element, f.Level))
	sb.WriteString(fmt.Sprintf("  ID: %s\n\n", f.ID))
	sb.WriteString(fmt.Sprintf("  HP: %d  STR: %d  AGI: %d  MAG: %d\n", f.HP, f.Strength, f.Agility, f.Magic))
	sb.WriteString(fmt.Sprintf("  XP: %d  Unallocated: %d\n", f.TotalXP, f.UnallocatedPoints))
	sb.WriteString(fmt.Sprintf("  Weapon: %s  |  Armor: %s  |  Accessory: %s\n",
		strOrDash(f.WeaponName), strOrDash(f.ArmorName), strOrDash(f.AccessoryName)))

	if len(f.Skills) > 0 {
		sb.WriteString("\n  Skills:\n")
		for _, s := range f.Skills {
			sb.WriteString(fmt.Sprintf("    [%d] %s (%s/%s) Power:%d CD:%d  (%s)\n",
				s.SkillSlot, s.Name, s.SkillType, s.Element, s.EffectivePower(), s.Cooldown, s.PlayerSkillID))
		}
	}
	return sb.String()
}

func strOrDash(s *string) string {
	if s == nil {
		return "-"
	}
	return *s
}
