package cmd

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"github.com/truck8ai/battlefaeries-cli/internal/client"
	"github.com/truck8ai/battlefaeries-cli/internal/format"
)

func init() {
	rootCmd.AddCommand(skillsCmd)
	skillsCmd.AddCommand(skillsBuyCmd)
	skillsCmd.AddCommand(skillsAssignCmd)
	skillsCmd.AddCommand(skillsUnassignCmd)
}

type skillsResponse struct {
	Available []client.SkillCatalogItem `json:"available"`
	Owned     []client.OwnedSkill       `json:"owned"`
}

func formatSkills(resp *skillsResponse) string {
	var sb strings.Builder
	bold := color.New(color.Bold)

	bold.Fprintf(&sb, "  Owned Skills (%d)\n\n", len(resp.Owned))
	if len(resp.Owned) == 0 {
		sb.WriteString("  No skills owned.\n")
	} else {
		headers := []string{"Player Skill ID", "Name", "Type", "Element", "Power", "CD", "Assigned"}
		var rows [][]string
		for _, s := range resp.Owned {
			assigned := ""
			if s.IsAssigned && s.FaerieID != nil {
				if s.SkillSlot != nil {
					assigned = fmt.Sprintf("slot %d (%s)", *s.SkillSlot, *s.FaerieID)
				} else {
					assigned = *s.FaerieID
				}
			}
			rows = append(rows, []string{
				s.PlayerSkillID, s.Name, s.SkillType, s.Element,
				fmt.Sprintf("%d", s.BaseValue), fmt.Sprintf("%d", s.Cooldown),
				assigned,
			})
		}
		sb.WriteString(format.Table(headers, rows))
	}

	sb.WriteString("\n")
	bold.Fprintf(&sb, "  Available Skills (%d)\n\n", len(resp.Available))
	if len(resp.Available) == 0 {
		sb.WriteString("  No skills available.\n")
	} else {
		headers := []string{"ID", "Name", "Type", "Element", "Power", "CD", "Price"}
		var rows [][]string
		for _, s := range resp.Available {
			rows = append(rows, []string{
				s.ID, s.Name, s.SkillType, s.Element,
				fmt.Sprintf("%d", s.BaseValue), fmt.Sprintf("%d", s.Cooldown),
				fmt.Sprintf("%d", s.EffectivePrice()),
			})
		}
		sb.WriteString(format.Table(headers, rows))
	}

	return sb.String()
}

func buildSkillAssignBody(faerieID, playerSkillID, slotStr, reasoning string) (map[string]interface{}, error) {
	slot, err := strconv.Atoi(slotStr)
	if err != nil || slot < 1 || slot > 3 {
		return nil, fmt.Errorf("invalid slot %q: must be an integer between 1 and 3", slotStr)
	}
	body := map[string]interface{}{
		"faerieId":      faerieID,
		"playerSkillId": playerSkillID,
		"slot":          slot,
		"action":        "assign",
	}
	if reasoning != "" {
		body["reasoning"] = reasoning
	}
	return body, nil
}

var skillsCmd = &cobra.Command{
	Use:   "skills",
	Short: "View skills",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		data, err := c.Get("/skills")
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp skillsResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}

		fmt.Print(formatSkills(&resp))
		return nil
	},
}

var skillsBuyCmd = &cobra.Command{
	Use:   "buy <skill-id>",
	Short: "Purchase a skill",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		body := map[string]interface{}{"skillId": args[0]}
		if reason != "" {
			body["reasoning"] = reason
		}

		data, err := c.Post("/skills/purchase", body)
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		var resp struct {
			Skill   map[string]interface{} `json:"skill"`
			NewGold int                    `json:"newGold"`
		}
		if err := json.Unmarshal(data, &resp); err != nil {
			return fmt.Errorf("unexpected response: %w", err)
		}
		color.Green("  Purchased %s!", resp.Skill["name"])
		fmt.Printf("  Remaining gold: %d\n", resp.NewGold)
		return nil
	},
}

var skillsAssignCmd = &cobra.Command{
	Use:   "assign <faerie-id> <skill-id> <slot>",
	Short: "Assign a skill to a faerie (slot: 1-3)",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		body, err := buildSkillAssignBody(args[0], args[1], args[2], reason)
		if err != nil {
			return err
		}

		c, err := newClient()
		if err != nil {
			return err
		}

		data, err := c.Post("/skills/assign", body)
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		color.Green("  Skill assigned!")
		return nil
	},
}

var skillsUnassignCmd = &cobra.Command{
	Use:   "unassign <skill-id>",
	Short: "Unassign a skill",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		body := map[string]interface{}{
			"playerSkillId": args[0],
			"action":        "unassign",
		}
		if reason != "" {
			body["reasoning"] = reason
		}

		data, err := c.Post("/skills/assign", body)
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		color.Green("  Skill unassigned!")
		return nil
	},
}
