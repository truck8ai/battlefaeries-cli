package cmd

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(equipCmd)
	rootCmd.AddCommand(unequipCmd)
}

func buildEquipBody(faerieID, equipmentID, slotType, reasoning string) map[string]interface{} {
	var eq interface{} = equipmentID
	lower := strings.ToLower(strings.TrimSpace(equipmentID))
	if lower == "" || lower == "none" || lower == "null" {
		eq = nil
	}
	body := map[string]interface{}{
		"faerieId":    faerieID,
		"equipmentId": eq,
		"slotType":    slotType,
	}
	if reasoning != "" {
		body["reasoning"] = reasoning
	}
	return body
}

var equipCmd = &cobra.Command{
	Use:   "equip <faerie-id> <equipment-id|none> <slot>",
	Short: "Equip an item (slot: weapon, armor, accessory; pass 'none' to unequip)",
	Args:  cobra.ExactArgs(3),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		body := buildEquipBody(args[0], args[1], args[2], reason)

		data, err := c.Post("/equip", body)
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		if body["equipmentId"] == nil {
			color.Green("  Equipment unequipped!")
		} else {
			color.Green("  Equipment equipped!")
		}
		return nil
	},
}

var unequipCmd = &cobra.Command{
	Use:   "unequip <faerie-id> <slot>",
	Short: "Unequip an item from a faerie (slot: weapon, armor, accessory)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		body := buildEquipBody(args[0], "", args[1], reason)

		data, err := c.Post("/equip", body)
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		color.Green("  Equipment unequipped!")
		return nil
	},
}
