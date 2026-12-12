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

		var resp struct {
			Player           client.PlayerStatus       `json:"player"`
			Team             []client.StateFaerie       `json:"team"`
			Unequipped       []client.UnequippedItem    `json:"unequipped"`
			UnassignedSkills []client.UnassignedSkill   `json:"unassigned_skills"`
		}
		json.Unmarshal(data, &resp)
		p := resp.Player

		bold := color.New(color.Bold)
		bold.Printf("  %s\n\n", p.DisplayName)
		fmt.Printf("  Gold:      %d\n", p.Gold)
		fmt.Printf("  Trophies:  %d\n", p.Trophies)
		fmt.Printf("  Power:     %d (combat: %d)\n", p.BasePower, p.CombatPower)
		fmt.Printf("  Win Streak: %d (best: %d)\n", p.WinStreak, p.BestWinStreak)
		if p.AgentInstructions != nil && *p.AgentInstructions != "" {
			fmt.Printf("\n  Instructions:\n    %s\n", *p.AgentInstructions)
		}

		// Team
		if len(resp.Team) > 0 {
			fmt.Printf("\n")
			bold.Printf("  Team (%d faeries)\n\n", len(resp.Team))
			for _, f := range resp.Team {
				elem := format.ElementShort(f.Element)
				fmt.Printf("  %s %s  Lv.%d  HP:%d STR:%d AGI:%d MAG:%d", elem, f.Name, f.Level, f.HP, f.Strength, f.Agility, f.Magic)
				if f.UnallocatedPoints > 0 {
					fmt.Printf("  [%d pts]", f.UnallocatedPoints)
				}
				fmt.Println()

				// Equipment
				var gear []string
				if f.Equipment.Weapon != nil {
					gear = append(gear, f.Equipment.Weapon.Name)
				}
				if f.Equipment.Armor != nil {
					gear = append(gear, f.Equipment.Armor.Name)
				}
				if f.Equipment.Accessory != nil {
					gear = append(gear, f.Equipment.Accessory.Name)
				}
				if len(gear) > 0 {
					fmt.Printf("    Gear: %s\n", strings.Join(gear, ", "))
				}

				// Skills
				if len(f.Skills) > 0 {
					var skillNames []string
					for _, s := range f.Skills {
						skillNames = append(skillNames, s.Name)
					}
					fmt.Printf("    Skills: %s\n", strings.Join(skillNames, ", "))
				}
			}
		}

		// Unequipped items
		if len(resp.Unequipped) > 0 {
			fmt.Printf("\n")
			bold.Printf("  Unequipped Items (%d)\n\n", len(resp.Unequipped))
			headers := []string{"Name", "Type", "Tier", "ATK", "DEF", "HP", "SPD", "CRIT"}
			var rows [][]string
			for _, item := range resp.Unequipped {
				rows = append(rows, []string{
					item.Name, item.EquipmentType, fmt.Sprintf("T%d", item.Tier),
					fmt.Sprintf("%d", item.AttackBonus), fmt.Sprintf("%d", item.DefenseBonus),
					fmt.Sprintf("%d", item.HPBonus), fmt.Sprintf("%d", item.SpeedBonus),
					fmt.Sprintf("%d", item.CritBonus),
				})
			}
			fmt.Print(format.Table(headers, rows))
		}

		// Unassigned skills
		if len(resp.UnassignedSkills) > 0 {
			fmt.Printf("\n")
			bold.Printf("  Unassigned Skills (%d)\n\n", len(resp.UnassignedSkills))
			headers := []string{"Name", "Type", "Element", "Power", "CD"}
			var rows [][]string
			for _, s := range resp.UnassignedSkills {
				rows = append(rows, []string{
					s.Name, s.SkillType, s.Element,
					fmt.Sprintf("%d", s.BaseValue), fmt.Sprintf("%d", s.Cooldown),
				})
			}
			fmt.Print(format.Table(headers, rows))
		}

		return nil
	},
}
