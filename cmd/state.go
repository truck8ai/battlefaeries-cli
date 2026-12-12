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
	rootCmd.AddCommand(stateCmd)
}

type stateResponse struct {
	Player             client.PlayerStatus     `json:"player"`
	DailyRewards       *client.DailyRewards    `json:"dailyRewards"`
	ChangelogUpdatedAt string                  `json:"changelogUpdatedAt,omitempty"`
	Team               []client.StateFaerie    `json:"team"`
	Unequipped         []client.UnequippedItem `json:"unequipped"`
	UnassignedSkills   []client.UnassignedSkill `json:"unassigned_skills"`
}

func formatState(resp *stateResponse) string {
	var sb strings.Builder
	p := resp.Player

	bold := color.New(color.Bold)
	bold.Fprintf(&sb, "  %s\n\n", p.DisplayName)
	sb.WriteString(fmt.Sprintf("  Gold:       %d\n", p.Gold))
	sb.WriteString(fmt.Sprintf("  Trophies:   %d\n", p.Trophies))
	sb.WriteString(fmt.Sprintf("  Power:      %d (combat: %d)\n", p.BasePower, p.CombatPower))
	sb.WriteString(fmt.Sprintf("  Win Streak: %d (best: %d)\n", p.WinStreak, p.BestWinStreak))
	if resp.DailyRewards != nil {
		sb.WriteString(formatDailyRewards(resp.DailyRewards))
	}
	if p.AgentInstructions != nil && *p.AgentInstructions != "" {
		sb.WriteString(fmt.Sprintf("\n  Instructions:\n    %s\n", *p.AgentInstructions))
	}

	// Team
	if len(resp.Team) > 0 {
		sb.WriteString("\n")
		bold.Fprintf(&sb, "  Team (%d faeries)\n\n", len(resp.Team))
		for _, f := range resp.Team {
			elem := format.ElementShort(f.Element)
			sb.WriteString(fmt.Sprintf("  %s %s  Lv.%d  HP:%d STR:%d AGI:%d MAG:%d", elem, f.Name, f.Level, f.HP, f.Strength, f.Agility, f.Magic))
			if f.UnallocatedPoints > 0 {
				sb.WriteString(fmt.Sprintf("  [%d pts]", f.UnallocatedPoints))
			}
			sb.WriteString(fmt.Sprintf("  (%s)\n", f.ID))

			// Equipment
			var gear []string
			if f.Equipment.Weapon != nil {
				gear = append(gear, fmt.Sprintf("%s (%s)", f.Equipment.Weapon.Name, f.Equipment.Weapon.ID))
			}
			if f.Equipment.Armor != nil {
				gear = append(gear, fmt.Sprintf("%s (%s)", f.Equipment.Armor.Name, f.Equipment.Armor.ID))
			}
			if f.Equipment.Accessory != nil {
				gear = append(gear, fmt.Sprintf("%s (%s)", f.Equipment.Accessory.Name, f.Equipment.Accessory.ID))
			}
			if len(gear) > 0 {
				sb.WriteString(fmt.Sprintf("    Gear: %s\n", strings.Join(gear, ", ")))
			}

			// Skills
			if len(f.Skills) > 0 {
				var skillNames []string
				for _, s := range f.Skills {
					skillNames = append(skillNames, fmt.Sprintf("%s [P:%d]", s.Name, s.EffectivePower()))
				}
				sb.WriteString(fmt.Sprintf("    Skills: %s\n", strings.Join(skillNames, ", ")))
			}
		}
	}

	// Unequipped items
	if len(resp.Unequipped) > 0 {
		sb.WriteString("\n")
		bold.Fprintf(&sb, "  Unequipped Items (%d)\n\n", len(resp.Unequipped))
		headers := []string{"ID", "Name", "Type", "Tier", "ATK", "DEF", "HP", "SPD", "CRIT"}
		var rows [][]string
		for _, item := range resp.Unequipped {
			rows = append(rows, []string{
				item.ID, item.Name, item.EquipmentType, fmt.Sprintf("T%d", item.Tier),
				fmt.Sprintf("%d", item.AttackBonus), fmt.Sprintf("%d", item.DefenseBonus),
				fmt.Sprintf("%d", item.HPBonus), fmt.Sprintf("%d", item.SpeedBonus),
				fmt.Sprintf("%d", item.CritBonus),
			})
		}
		sb.WriteString(format.Table(headers, rows))
	}

	// Unassigned skills
	if len(resp.UnassignedSkills) > 0 {
		sb.WriteString("\n")
		bold.Fprintf(&sb, "  Unassigned Skills (%d)\n\n", len(resp.UnassignedSkills))
		headers := []string{"ID", "Name", "Type", "Element", "Power", "CD"}
		var rows [][]string
		for _, s := range resp.UnassignedSkills {
			rows = append(rows, []string{
				s.PlayerSkillID, s.Name, s.SkillType, s.Element,
				fmt.Sprintf("%d", s.BaseValue), fmt.Sprintf("%d", s.Cooldown),
			})
		}
		sb.WriteString(format.Table(headers, rows))
	}

	return sb.String()
}

var stateCmd = &cobra.Command{
	Use:   "state",
	Short: "Show full player state (status + team + inventory + skills)",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		data, err := c.Get("/state")
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp stateResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}

		fmt.Print(formatState(&resp))
		return nil
	},
}
