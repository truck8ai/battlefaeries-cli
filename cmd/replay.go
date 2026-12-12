package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(replayCmd)
}

type replayTurn struct {
	Turn             int    `json:"turn"`
	Attacker         string `json:"attacker"`
	AttackerElement  string `json:"attackerElement,omitempty"`
	Defender         string `json:"defender"`
	DefenderElement  string `json:"defenderElement,omitempty"`
	Damage           int    `json:"damage"`
	IsCrit           bool   `json:"isCrit"`
	DefenderHPBefore int    `json:"defenderHPBefore"`
	DefenderHPAfter  int    `json:"defenderHPAfter"`
	IsKO             bool   `json:"isKO"`
	ElementEffect    string `json:"elementEffect,omitempty"`
	IsSkill          bool   `json:"isSkill"`
	SkillName        string `json:"skillName"`
	SkillType        string `json:"skillType,omitempty"`
	Healing          int    `json:"healing"`
	EffectApplied    string `json:"effectApplied,omitempty"`
	IsPoisonTick     bool   `json:"isPoisonTick"`
	IsHoTTick        bool   `json:"isHoTTick"`
}

type replayBattle struct {
	ID                   string       `json:"id"`
	AttackerID           string       `json:"attacker_id"`
	DefenderID           string       `json:"defender_id"`
	WinnerID             *string      `json:"winner_id"`
	AttackerName         string       `json:"attacker_name"`
	DefenderName         string       `json:"defender_name"`
	AttackerGoldChange   int          `json:"attacker_gold_change"`
	DefenderGoldChange   int          `json:"defender_gold_change"`
	AttackerTrophyChange int          `json:"attacker_trophy_change"`
	DefenderTrophyChange int          `json:"defender_trophy_change"`
	BattleLog            string       `json:"battle_log"`
	TurnsData            []replayTurn `json:"turns_data"`
	CreatedAt            string       `json:"created_at"`
}

type replayResponse struct {
	Battle replayBattle `json:"battle"`
}

func parseReplayResponse(data []byte) (*replayBattle, error) {
	var resp replayResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unexpected response: %w", err)
	}
	return &resp.Battle, nil
}

func formatReplay(b *replayBattle) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("  %s vs %s\n\n", b.AttackerName, b.DefenderName))

	if b.TurnsData == nil {
		sb.WriteString("  Replay turns expired (outside retention window).\n")
		if strings.TrimSpace(b.BattleLog) != "" {
			sb.WriteString("\n")
			for _, line := range strings.Split(strings.TrimRight(b.BattleLog, "\n"), "\n") {
				sb.WriteString("  " + line + "\n")
			}
		}
	} else if len(b.TurnsData) == 0 {
		sb.WriteString("  No turn data recorded.\n")
	} else {
		currentRound := 0
		for _, t := range b.TurnsData {
			if t.Turn != currentRound {
				currentRound = t.Turn
				sb.WriteString(fmt.Sprintf("  --- Round %d ---\n", currentRound))
			}

			if t.IsPoisonTick {
				line := fmt.Sprintf("  %s takes %d poison dmg", t.Defender, t.Damage)
				if t.IsKO {
					line += " [KO]"
				}
				sb.WriteString(line + "\n")
				continue
			}

			if t.IsHoTTick {
				sb.WriteString(fmt.Sprintf("  %s heals +%d HP (regen)\n", t.Defender, t.Healing))
				continue
			}

			var action string
			if t.IsSkill && t.SkillName != "" {
				switch {
				case t.Damage > 0:
					action = fmt.Sprintf("%s → %d dmg", t.SkillName, t.Damage)
				case t.Healing > 0:
					action = fmt.Sprintf("%s → +%d heal", t.SkillName, t.Healing)
				case t.EffectApplied != "":
					action = fmt.Sprintf("%s → %s", t.SkillName, t.EffectApplied)
				default:
					action = t.SkillName
				}
				if t.Damage > 0 && t.Healing > 0 {
					action += fmt.Sprintf(" +%d heal", t.Healing)
				}
			} else {
				action = fmt.Sprintf("%d dmg", t.Damage)
				if t.Healing > 0 {
					action += fmt.Sprintf(" +%d heal", t.Healing)
				}
			}
			if t.IsCrit {
				action += " CRIT!"
			}
			if t.IsKO {
				action += " [KO]"
			}
			sb.WriteString(fmt.Sprintf("  %s → %s: %s\n", t.Attacker, t.Defender, action))
		}
	}

	sb.WriteString("\n")
	if b.WinnerID == nil || *b.WinnerID == "" {
		sb.WriteString(color.YellowString("  Draw") + "\n")
	} else if *b.WinnerID == b.AttackerID {
		sb.WriteString(color.GreenString("  Winner: %s", b.AttackerName) + "\n")
	} else if *b.WinnerID == b.DefenderID {
		sb.WriteString(color.RedString("  Winner: %s", b.DefenderName) + "\n")
	} else {
		sb.WriteString(fmt.Sprintf("  Winner ID: %s\n", *b.WinnerID))
	}

	sb.WriteString(fmt.Sprintf("  %s: %+d gold, %+d trophies  |  %s: %+d gold, %+d trophies\n",
		b.AttackerName, b.AttackerGoldChange, b.AttackerTrophyChange,
		b.DefenderName, b.DefenderGoldChange, b.DefenderTrophyChange,
	))

	return sb.String()
}

var replayCmd = &cobra.Command{
	Use:   "replay <battle-log-id>",
	Short: "View a battle replay",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		data, err := c.Get(fmt.Sprintf("/battle/%s", args[0]))
		if err != nil {
			return err
		}

		if jsonOutput {
			fmt.Println(string(data))
			return nil
		}

		battle, err := parseReplayResponse(data)
		if err != nil {
			return err
		}

		fmt.Print(formatReplay(battle))
		return nil
	},
}
