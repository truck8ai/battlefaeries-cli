package client

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// FlexInt unmarshals a JSON integer encoded as either a number (1) or a string ("1"),
// treating null or empty string as 0.
type FlexInt int

func (f *FlexInt) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" || trimmed == `""` {
		*f = 0
		return nil
	}
	var n int
	if err := json.Unmarshal(data, &n); err == nil {
		*f = FlexInt(n)
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("invalid integer value %s: %w", trimmed, err)
	}
	if s == "" {
		*f = 0
		return nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return fmt.Errorf("invalid integer string %q: %w", s, err)
	}
	*f = FlexInt(n)
	return nil
}

type DailyRewards struct {
	BattlesToday    int     `json:"battlesToday"`
	GoldMultiplier  float64 `json:"goldMultiplier"`
	XPMultiplier    float64 `json:"xpMultiplier"`
	NextReductionAt *int    `json:"nextReductionAt"`
	ResetsAt        string  `json:"resetsAt"`
}

type PlayerStatus struct {
	ID                   string  `json:"id"`
	DisplayName          string  `json:"display_name"`
	Gold                 int     `json:"gold"`
	Trophies             int     `json:"trophies"`
	BasePower            int     `json:"base_power"`
	CombatPower          int     `json:"combat_power"`
	WinStreak            int     `json:"win_streak"`
	BestWinStreak        int     `json:"best_win_streak"`
	FaerieCount          int     `json:"faerie_count"`
	IsAgentControlled    bool    `json:"is_agent_controlled"`
	IsPremium            bool    `json:"is_premium"`
	PremiumExpiresAt     *string `json:"premium_expires_at"`
	AgentInstructions    *string `json:"agent_instructions"`
}

type Faerie struct {
	ID                string      `json:"id"`
	Name              string      `json:"name"`
	Element           string      `json:"element"`
	Level             int         `json:"level"`
	TotalXP           int         `json:"total_xp"`
	HP                int         `json:"hp"`
	Strength          int         `json:"strength"`
	Agility           int         `json:"agility"`
	Magic             int         `json:"magic"`
	UnallocatedPoints int         `json:"unallocated_points"`
	WeaponName        *string     `json:"weapon_name"`
	ArmorName         *string     `json:"armor_name"`
	AccessoryName     *string     `json:"accessory_name"`
	Skills            []FaerieSkill `json:"skills"`
}

type FaerieSkill struct {
	PlayerSkillID string `json:"player_skill_id"`
	SkillID       string `json:"skill_id,omitempty"`
	Name          string `json:"name"`
	Description   string `json:"description,omitempty"`
	SkillType     string `json:"skill_type"`
	Element       string `json:"element"`
	BaseValue     int    `json:"base_value"`
	Power         int    `json:"power"`
	Cooldown      int    `json:"cooldown"`
	MaxUses       *int   `json:"max_uses,omitempty"`
	SkillSlot     int    `json:"skill_slot"`
}

// EffectivePower returns BaseValue if non-zero, falling back to legacy Power.
func (s FaerieSkill) EffectivePower() int {
	if s.BaseValue != 0 {
		return s.BaseValue
	}
	return s.Power
}

// State endpoint types (consolidated view)
type EquipmentSlot struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	AttackBonus  int    `json:"attack_bonus"`
	DefenseBonus int    `json:"defense_bonus"`
	HPBonus      int    `json:"hp_bonus"`
	SpeedBonus   int    `json:"speed_bonus"`
	CritBonus    int    `json:"crit_bonus"`
}

type StateFaerieEquipment struct {
	Weapon    *EquipmentSlot `json:"weapon"`
	Armor     *EquipmentSlot `json:"armor"`
	Accessory *EquipmentSlot `json:"accessory"`
}

type StateFaerie struct {
	ID                string                `json:"id"`
	Name              string                `json:"name"`
	Element           string                `json:"element"`
	Level             int                   `json:"level"`
	TotalXP           int                   `json:"total_xp"`
	HP                int                   `json:"hp"`
	Strength          int                   `json:"strength"`
	Agility           int                   `json:"agility"`
	Magic             int                   `json:"magic"`
	UnallocatedPoints int                   `json:"unallocated_points"`
	Equipment         StateFaerieEquipment  `json:"equipment"`
	Skills            []FaerieSkill         `json:"skills"`
}

type UnequippedItem struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	EquipmentType string `json:"equipment_type"`
	Tier          int    `json:"tier"`
	Description   string `json:"description"`
	AttackBonus   int    `json:"attack_bonus"`
	DefenseBonus  int    `json:"defense_bonus"`
	HPBonus       int    `json:"hp_bonus"`
	SpeedBonus    int    `json:"speed_bonus"`
	CritBonus     int    `json:"crit_bonus"`
}

type UnassignedSkill struct {
	PlayerSkillID string `json:"player_skill_id"`
	Name          string `json:"name"`
	SkillType     string `json:"skill_type"`
	Element       string `json:"element"`
	BaseValue     int    `json:"base_value"`
	Cooldown      int    `json:"cooldown"`
	Cost          int    `json:"cost"`
}

type OpponentFaerie struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Level   int    `json:"level"`
	Element string `json:"element"`
	Power   int    `json:"power"`
}

type Opponent struct {
	ID                  string           `json:"id"`
	DisplayName         string           `json:"display_name"`
	Trophies            int              `json:"trophies"`
	BasePower           int              `json:"base_power"`
	CombatPower         int              `json:"combat_power"`
	FaerieCount         int              `json:"faerie_count"`
	IsAgentControlled   bool             `json:"is_agent_controlled"`
	IsHouseBot          bool             `json:"isHouseBot"`
	TrophyGapMultiplier float64          `json:"trophyGapMultiplier"`
	DecisiveToday       int              `json:"decisiveToday"`
	LimitReached        bool             `json:"limitReached"`
	DrawStreak          int              `json:"drawStreak"`
	Team                []OpponentFaerie `json:"team"`
}

type ShopItem struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	EquipmentType string `json:"equipment_type"`
	Tier          int    `json:"tier"`
	Price         int    `json:"price"`
	AttackBonus   int    `json:"attack_bonus"`
	DefenseBonus  int    `json:"defense_bonus"`
	HPBonus       int    `json:"hp_bonus"`
	SpeedBonus    int    `json:"speed_bonus"`
	CritBonus     int    `json:"crit_bonus"`
}

type Equipment struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	EquipmentType string  `json:"equipment_type"`
	Tier          int     `json:"tier"`
	Description   string  `json:"description,omitempty"`
	AttackBonus   int     `json:"attack_bonus"`
	DefenseBonus  int     `json:"defense_bonus"`
	HPBonus       int     `json:"hp_bonus"`
	SpeedBonus    int     `json:"speed_bonus"`
	CritBonus     int     `json:"crit_bonus"`
	EquippedOn    *string `json:"equipped_on"`
}

type BattleHistory struct {
	ID                   string  `json:"id"`
	AttackerID           string  `json:"attacker_id"`
	DefenderID           string  `json:"defender_id"`
	WinnerID             *string `json:"winner_id"`
	Result               string  `json:"result"`
	AttackerName         string  `json:"attacker_name"`
	DefenderName         string  `json:"defender_name"`
	AttackerGoldChange   int     `json:"attacker_gold_change"`
	DefenderGoldChange   int     `json:"defender_gold_change"`
	AttackerXPGained     int     `json:"attacker_xp_gained"`
	DefenderXPGained     int     `json:"defender_xp_gained"`
	AttackerTrophyChange int     `json:"attacker_trophy_change"`
	DefenderTrophyChange int     `json:"defender_trophy_change"`
	BattleLogID          string  `json:"battle_log_id"`
	CreatedAt            string  `json:"created_at"`
}

type SkillCatalogItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SkillType   string `json:"skill_type"`
	Element     string `json:"element"`
	BaseValue   int    `json:"base_value"`
	Cooldown    int    `json:"cooldown"`
	MaxUses     *int   `json:"max_uses"`
	Cost        int    `json:"cost"`
	Price       int    `json:"price"`
}

// EffectivePrice returns Price if non-zero, falling back to Cost.
func (s SkillCatalogItem) EffectivePrice() int {
	if s.Price != 0 {
		return s.Price
	}
	return s.Cost
}

type OwnedSkill struct {
	PlayerSkillID string  `json:"player_skill_id"`
	MasterSkillID string  `json:"master_skill_id"`
	IsAssigned    bool    `json:"is_assigned"`
	FaerieID      *string `json:"faerie_id"`
	SkillSlot     *int    `json:"skill_slot"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	SkillType     string  `json:"skill_type"`
	Element       string  `json:"element"`
	BaseValue     int     `json:"base_value"`
	Cooldown      int     `json:"cooldown"`
	MaxUses       *int    `json:"max_uses"`
	Cost          int     `json:"cost"`
	Price         int     `json:"price"`
}

type OwnedSkillCopy struct {
	PlayerSkillID string  `json:"player_skill_id"`
	IsAssigned    bool    `json:"is_assigned"`
	FaerieID      *string `json:"faerie_id"`
	SkillSlot     *int    `json:"skill_slot"`
}

type MarketSkill struct {
	SkillCatalogItem
	Owned       bool             `json:"owned"`
	OwnedCopies []OwnedSkillCopy `json:"owned_copies"`
}

type Tournament struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Status           string `json:"status"`
	MaxPlayers       int    `json:"max_players"`
	PrizeTrophies    int    `json:"prize_trophies"`
	ParticipantType  string `json:"participant_type"`
	ParticipantCount int    `json:"participant_count"`
	IsRegistered     bool   `json:"is_registered"`
}

type TournamentDetail struct {
	ID                    string  `json:"id"`
	Name                  string  `json:"name"`
	Description           *string `json:"description"`
	MaxPlayers            int     `json:"max_players"`
	AllowSelfRegistration bool    `json:"allow_self_registration"`
	RegistrationDeadline  *string `json:"registration_deadline"`
	Status                string  `json:"status"`
	CurrentRound          int     `json:"current_round"`
	TotalRounds           int     `json:"total_rounds"`
	WinnerID              *string `json:"winner_id"`
	PrizeTrophies         int     `json:"prize_trophies"`
	StartedAt             *string `json:"started_at"`
	CompletedAt           *string `json:"completed_at"`
	CreatedAt             string  `json:"created_at"`
	IsRegistered          bool    `json:"is_registered"`
}

type TournamentParticipant struct {
	PlayerID    string `json:"player_id"`
	DisplayName string `json:"display_name"`
	Trophies    int    `json:"trophies"`
	CombatPower int    `json:"combat_power"`
}
