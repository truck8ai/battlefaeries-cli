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

var (
	marketType string
	marketTier int
)

func init() {
	marketCmd.Flags().StringVarP(&marketType, "type", "t", "", "Filter equipment by type: weapon, armor, accessory")
	marketCmd.Flags().IntVar(&marketTier, "tier", 0, "Filter equipment by tier (1-5)")
	rootCmd.AddCommand(marketCmd)
}

type marketResponse struct {
	Gold      int                  `json:"gold"`
	Equipment []client.ShopItem    `json:"equipment"`
	Skills    []client.MarketSkill `json:"skills"`
}

func formatMarket(resp *marketResponse) string {
	var sb strings.Builder
	bold := color.New(color.Bold)

	sb.WriteString(fmt.Sprintf("  Your gold: %d\n\n", resp.Gold))

	bold.Fprintf(&sb, "  Equipment (%d)\n\n", len(resp.Equipment))
	if len(resp.Equipment) == 0 {
		sb.WriteString("  No matching equipment.\n")
	} else {
		headers := []string{"ID", "Name", "Type", "Tier", "Price", "ATK", "DEF", "HP", "SPD", "CRIT"}
		var rows [][]string
		for _, item := range resp.Equipment {
			rows = append(rows, []string{
				item.ID, item.Name, item.EquipmentType,
				fmt.Sprintf("T%d", item.Tier), fmt.Sprintf("%d", item.Price),
				fmt.Sprintf("%d", item.AttackBonus), fmt.Sprintf("%d", item.DefenseBonus),
				fmt.Sprintf("%d", item.HPBonus), fmt.Sprintf("%d", item.SpeedBonus),
				fmt.Sprintf("%d", item.CritBonus),
			})
		}
		sb.WriteString(format.Table(headers, rows))
	}

	sb.WriteString("\n")
	bold.Fprintf(&sb, "  Skills (%d)\n\n", len(resp.Skills))
	if len(resp.Skills) == 0 {
		sb.WriteString("  No skills available.\n")
	} else {
		headers := []string{"ID", "Name", "Type", "Element", "Power", "CD", "Price", "Owned"}
		var rows [][]string
		for _, s := range resp.Skills {
			owned := ""
			if s.Owned {
				if len(s.OwnedCopies) > 0 {
					assignedCount := 0
					for _, cp := range s.OwnedCopies {
						if cp.IsAssigned {
							assignedCount++
						}
					}
					if assignedCount > 0 {
						owned = fmt.Sprintf("yes (%d assigned)", assignedCount)
					} else {
						owned = "yes"
					}
				} else {
					owned = "yes"
				}
			}
			rows = append(rows, []string{
				s.ID, s.Name, s.SkillType, s.Element,
				fmt.Sprintf("%d", s.BaseValue), fmt.Sprintf("%d", s.Cooldown),
				fmt.Sprintf("%d", s.EffectivePrice()), owned,
			})
		}
		sb.WriteString(format.Table(headers, rows))
	}

	return sb.String()
}

var marketCmd = &cobra.Command{
	Use:   "market",
	Short: "Browse all equipment and skills for sale",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		data, err := c.Get(buildShopEndpoint("/market", marketType, marketTier))
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp marketResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}

		fmt.Print(formatMarket(&resp))
		return nil
	},
}
