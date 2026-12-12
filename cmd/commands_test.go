package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/fatih/color"
	"github.com/truck8ai/battlefaeries-cli/internal/client"
	"github.com/truck8ai/battlefaeries-cli/internal/config"
)

func init() {
	color.NoColor = true
}

func TestInventoryParsingAndFormatting(t *testing.T) {
	fixture := `{
		"success": true,
		"inventory": [
			{
				"id": "11111111-2222-3333-4444-555555555555",
				"name": "Iron Sword",
				"equipment_type": "weapon",
				"tier": 1,
				"description": "A sturdy blade",
				"attack_bonus": 6,
				"defense_bonus": 0,
				"hp_bonus": 0,
				"speed_bonus": 1,
				"crit_bonus": 2,
				"equipped_on": "Nyx"
			},
			{
				"id": "abc",
				"name": "Leather Vest",
				"equipment_type": "armor",
				"tier": 1,
				"attack_bonus": 0,
				"defense_bonus": 4,
				"hp_bonus": 15,
				"speed_bonus": 0,
				"crit_bonus": 0,
				"equipped_on": null
			}
		]
	}`

	var resp struct {
		Inventory []client.Equipment `json:"inventory"`
	}
	if err := json.Unmarshal([]byte(fixture), &resp); err != nil {
		t.Fatalf("unmarshal inventory failed: %v", err)
	}
	if len(resp.Inventory) != 2 {
		t.Fatalf("expected 2 items, got %d", len(resp.Inventory))
	}

	out := formatInventory(resp.Inventory)
	if !strings.Contains(out, "11111111-2222-3333-4444-555555555555") {
		t.Errorf("expected full UUID in inventory output, got:\n%s", out)
	}
	if !strings.Contains(out, "Nyx") {
		t.Errorf("expected short faerie name 'Nyx' without panic, got:\n%s", out)
	}
	if !strings.Contains(out, "abc") {
		t.Errorf("expected short ID 'abc' without panic, got:\n%s", out)
	}
}

func TestReplayParsingAndFormatting(t *testing.T) {
	fixture := `{
		"success": true,
		"battle": {
			"id": "bbbbbbbb-1111-2222-3333-444444444444",
			"attacker_id": "aaaa0000-0000-0000-0000-000000000001",
			"defender_id": "dddd0000-0000-0000-0000-000000000002",
			"winner_id": "aaaa0000-0000-0000-0000-000000000001",
			"attacker_name": "Alice",
			"defender_name": "Bob",
			"attacker_gold_change": 320,
			"defender_gold_change": -40,
			"attacker_trophy_change": 22,
			"defender_trophy_change": -19,
			"battle_log": "=== BATTLE START ===",
			"turns_data": [
				{
					"turn": 1,
					"attacker": "Spark",
					"defender": "Dew",
					"damage": 18,
					"isCrit": true,
					"isKO": false
				},
				{
					"turn": 1,
					"attacker": "Spark",
					"defender": "Dew",
					"damage": 35,
					"isSkill": true,
					"skillName": "Fireball",
					"skillType": "damage",
					"isKO": true
				},
				{
					"turn": 2,
					"attacker": "Dew",
					"defender": "Dew",
					"damage": 0,
					"healing": 12,
					"isHoTTick": true
				},
				{
					"turn": 2,
					"attacker": "Dew",
					"defender": "Dew",
					"damage": 8,
					"isPoisonTick": true,
					"isKO": true
				}
			],
			"created_at": "2026-12-10T10:00:00Z"
		}
	}`

	battle, err := parseReplayResponse([]byte(fixture))
	if err != nil {
		t.Fatalf("parseReplayResponse failed: %v", err)
	}
	out := formatReplay(battle)

	for _, want := range []string{
		"Alice vs Bob",
		"--- Round 1 ---",
		"Spark → Dew: 18 dmg CRIT!",
		"Fireball → 35 dmg [KO]",
		"--- Round 2 ---",
		"Dew heals +12 HP (regen)",
		"Dew takes 8 poison dmg [KO]",
		"Winner: Alice",
		"Alice: +320 gold, +22 trophies",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected replay output to contain %q, got:\n%s", want, out)
		}
	}
}

func TestReplayExpiredAndDraw(t *testing.T) {
	fixture := `{
		"success": true,
		"battle": {
			"id": "bbbbbbbb-1111-2222-3333-444444444445",
			"attacker_id": "p1",
			"defender_id": "p2",
			"winner_id": null,
			"attacker_name": "Alice",
			"defender_name": "Bob",
			"attacker_gold_change": 50,
			"defender_gold_change": 50,
			"attacker_trophy_change": 0,
			"defender_trophy_change": 0,
			"battle_log": "Turn 200: Draw reached",
			"turns_data": null,
			"created_at": "2026-01-01T00:00:00Z"
		}
	}`

	battle, err := parseReplayResponse([]byte(fixture))
	if err != nil {
		t.Fatalf("parseReplayResponse failed: %v", err)
	}
	out := formatReplay(battle)
	for _, want := range []string{
		"Alice vs Bob",
		"Replay turns expired",
		"Turn 200: Draw reached",
		"Draw",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected expired draw replay to contain %q, got:\n%s", want, out)
		}
	}
}

func TestLeaderboardParsingNumericAndString(t *testing.T) {
	numericFixture := `{
		"success": true,
		"type": "combined",
		"leaderboard": [
			{"id":"p1","rank":1,"display_name":"Aikido","trophies":400,"base_power":200,"combat_power":300,"is_agent_controlled":true},
			{"id":"p2","rank":2,"display_name":"Me","trophies":300,"base_power":150,"combat_power":200,"is_agent_controlled":false}
		],
		"yourRank": 2
	}`
	resp, err := parseLeaderboardResponse([]byte(numericFixture))
	if err != nil {
		t.Fatalf("numeric leaderboard parse failed: %v", err)
	}
	if int(resp.Leaderboard[0].Rank) != 1 || int(resp.YourRank) != 2 {
		t.Fatalf("unexpected numeric ranks: %+v, yourRank=%d", resp.Leaderboard, resp.YourRank)
	}
	out := formatLeaderboard(resp)
	if !strings.Contains(out, "Your rank: #2 (combined)") {
		t.Errorf("expected 'Your rank: #2 (combined)', got:\n%s", out)
	}

	stringFixture := `{
		"success": true,
		"type": "trophies",
		"leaderboard": [
			{"id":"p1","rank":"1","display_name":"Aikido","trophies":400,"base_power":200,"combat_power":300,"is_agent_controlled":false}
		],
		"yourRank": "7"
	}`
	respStr, err := parseLeaderboardResponse([]byte(stringFixture))
	if err != nil {
		t.Fatalf("string-rank leaderboard parse failed: %v", err)
	}
	if int(respStr.Leaderboard[0].Rank) != 1 || int(respStr.YourRank) != 7 {
		t.Fatalf("unexpected string ranks: %+v, yourRank=%d", respStr.Leaderboard, respStr.YourRank)
	}

	if _, err := parseLeaderboardResponse([]byte(`{"leaderboard":[{"rank":"not-a-number"}]}`)); err == nil {
		t.Fatalf("expected error on invalid rank value")
	}
}

func TestLogStatsNestedAndLegacy(t *testing.T) {
	jsonl := strings.Join([]string{
		`{"ts":"2026-12-10T10:00:00Z","method":"POST","path":"/battle","status":200,"duration_ms":100,"success":true,"response":{"success":true,"battleResult":{"winner":"attacker","goldChange":250},"player":{"gold":500}}}`,
		`{"ts":"2026-12-10T10:01:00Z","method":"POST","path":"/battle","status":200,"duration_ms":120,"success":true,"response":{"success":true,"battleResult":{"winner":"defender","goldChange":-20},"player":{"gold":480}}}`,
		`{"ts":"2026-12-10T10:02:00Z","method":"POST","path":"/battle","status":200,"duration_ms":80,"success":true,"response":{"success":true,"winner":"attacker"}}`,
		`{"ts":"2026-12-10T10:03:00Z","method":"POST","path":"/shop/purchase","status":200,"duration_ms":60,"success":true,"response":{"success":true}}`,
		`{"ts":"2026-12-10T10:04:00Z","method":"POST","path":"/battle","status":429,"duration_ms":40,"success":false,"error":"rate limited","response":{"success":false}}`,
	}, "\n")

	stats := computeLogStats(strings.NewReader(jsonl))
	if stats.Total != 5 || stats.Successes != 4 || stats.Failures != 1 {
		t.Fatalf("unexpected request counts: %+v", stats)
	}
	if stats.Battles != 3 || stats.Wins != 2 {
		t.Fatalf("expected 3 battles and 2 wins (1 nested + 1 legacy), got battles=%d wins=%d", stats.Battles, stats.Wins)
	}
	if stats.Purchases != 1 {
		t.Fatalf("expected 1 purchase, got %d", stats.Purchases)
	}
}

func TestTeamParsingAndFormatting(t *testing.T) {
	fixture := `{
		"success": true,
		"team": [
			{
				"id": "f1111111-2222-3333-4444-555555555555",
				"name": "Pyra",
				"element": "fire",
				"level": 5,
				"total_xp": 620,
				"hp": 230,
				"strength": 11,
				"agility": 8,
				"magic": 9,
				"unallocated_points": 2,
				"weapon_name": "Ember Blade",
				"armor_name": null,
				"accessory_name": null,
				"skills": [
					{
						"player_skill_id": "ps111111-2222-3333-4444-555555555555",
						"skill_id": "ms111111-2222-3333-4444-555555555555",
						"name": "Fireball",
						"skill_type": "damage",
						"element": "fire",
						"base_value": 45,
						"cooldown": 3,
						"skill_slot": 1
					}
				]
			}
		]
	}`

	var resp struct {
		Team []client.Faerie `json:"team"`
	}
	if err := json.Unmarshal([]byte(fixture), &resp); err != nil {
		t.Fatalf("unmarshal team failed: %v", err)
	}
	if resp.Team[0].Skills[0].EffectivePower() != 45 {
		t.Fatalf("expected skill power 45 from base_value, got %d", resp.Team[0].Skills[0].EffectivePower())
	}

	table := formatTeamTable(resp.Team)
	if !strings.Contains(table, "f1111111-2222-3333-4444-555555555555") {
		t.Errorf("expected full faerie ID in team table, got:\n%s", table)
	}

	detail := formatFaerieDetail(resp.Team[0])
	if !strings.Contains(detail, "Power:45") {
		t.Errorf("expected Power:45 in faerie detail, got:\n%s", detail)
	}
	if !strings.Contains(detail, "f1111111-2222-3333-4444-555555555555") {
		t.Errorf("expected full faerie ID in faerie detail, got:\n%s", detail)
	}
}

func TestHistoryParsingCallerSideDeltas(t *testing.T) {
	fixture := `{
		"success": true,
		"history": [
			{
				"id": "h1",
				"attacker_id": "me-uuid",
				"defender_id": "opp-uuid",
				"winner_id": "me-uuid",
				"result": "win",
				"attacker_name": "Me",
				"defender_name": "Rival",
				"attacker_gold_change": 300,
				"defender_gold_change": -50,
				"attacker_trophy_change": 20,
				"defender_trophy_change": -18,
				"battle_log_id": "log11111-2222-3333-4444-555555555555",
				"created_at": "2026-12-10T10:00:00Z"
			},
			{
				"id": "h2",
				"attacker_id": "opp-uuid",
				"defender_id": "me-uuid",
				"winner_id": "opp-uuid",
				"result": "loss",
				"attacker_name": "Rival",
				"defender_name": "Me",
				"attacker_gold_change": 400,
				"defender_gold_change": -80,
				"attacker_trophy_change": 25,
				"defender_trophy_change": -22,
				"battle_log_id": "log22222-2222-3333-4444-555555555555",
				"created_at": "2026-12-10T09:00:00Z"
			},
			{
				"id": "h3",
				"attacker_id": "opp-uuid",
				"defender_id": "me-uuid",
				"winner_id": null,
				"result": "draw",
				"attacker_name": "Rival",
				"defender_name": "Me",
				"attacker_gold_change": 10,
				"defender_gold_change": 25,
				"attacker_trophy_change": 0,
				"defender_trophy_change": 0,
				"battle_log_id": "log33333-2222-3333-4444-555555555555",
				"created_at": "2026-12-10T08:00:00Z"
			}
		]
	}`

	var resp struct {
		Battles []client.BattleHistory `json:"history"`
	}
	if err := json.Unmarshal([]byte(fixture), &resp); err != nil {
		t.Fatalf("unmarshal history failed: %v", err)
	}

	out := formatHistory(resp.Battles)
	lines := strings.Split(out, "\n")

	// Row 1 (attacking win): +300, +20, full log ID
	if !strings.Contains(lines[2], "log11111-2222-3333-4444-555555555555") || !strings.Contains(lines[2], "+300") || !strings.Contains(lines[2], "+20") {
		t.Errorf("row 1 mismatch: %s", lines[2])
	}
	// Row 2 (defensive loss): must show defender deltas (-80, -22), NOT attacker's (+400, +25)
	if !strings.Contains(lines[3], "log22222-2222-3333-4444-555555555555") || !strings.Contains(lines[3], "-80") || !strings.Contains(lines[3], "-22") {
		t.Errorf("row 2 should show defender deltas (-80, -22): %s", lines[3])
	}
	// Row 3 (defensive draw): inferred caller is me-uuid (defender), so +25 gold
	if !strings.Contains(lines[4], "log33333-2222-3333-4444-555555555555") || !strings.Contains(lines[4], "+25") {
		t.Errorf("row 3 should show defender draw gold (+25): %s", lines[4])
	}
}

func TestBattleListFormattingFullID(t *testing.T) {
	fixture := `{
		"success": true,
		"opponents": [
			{
				"id": "opp11111-2222-3333-4444-555555555555",
				"display_name": "Gloamthorn",
				"trophies": 450,
				"base_power": 250,
				"combat_power": 350,
				"faerie_count": 5,
				"is_agent_controlled": false,
				"isHouseBot": true,
				"trophyGapMultiplier": 0.75,
				"decisiveToday": 3,
				"limitReached": false,
				"drawStreak": 0,
				"team": [
					{"id":"f1","name":"Thorn","level":4,"element":"nature","power":70}
				]
			}
		],
		"page": 1,
		"total": 25,
		"totalPages": 2
	}`

	var resp opponentsListResponse
	if err := json.Unmarshal([]byte(fixture), &resp); err != nil {
		t.Fatalf("unmarshal opponents failed: %v", err)
	}
	out := formatOpponentsList(&resp)
	if !strings.Contains(out, "opp11111-2222-3333-4444-555555555555") {
		t.Errorf("expected full opponent UUID, got:\n%s", out)
	}
	if !strings.Contains(out, "Gloamthorn [bot]") || !strings.Contains(out, "75% (3/10)") || !strings.Contains(out, "Page 1/2 (25 opponents)") {
		t.Errorf("unexpected battle list formatting:\n%s", out)
	}
}

func TestGuideRendersActualAPIResponse(t *testing.T) {
	fixture := `{
		"success": true,
		"guide": {
			"overview": {
				"description": "Custom dynamic guide description 999",
				"goal": "Climb the ladder"
			},
			"houseBots": {
				"description": "64 house bots defend every trophy range."
			},
			"rewardLimits": {
				"goldGap": "Your 5 closest opponents at or below your trophies always pay full gold.",
				"modifierOrder": [
					"1. Battle result",
					"2. Same-opponent limit"
				]
			},
			"leaderboard": {
				"types": {
					"power": {
						"formula": "combat_power DESC"
					}
				}
			}
		}
	}`

	out, err := renderGuideResponse([]byte(fixture))
	if err != nil {
		t.Fatalf("renderGuideResponse failed: %v", err)
	}
	for _, want := range []string{
		"Custom dynamic guide description 999",
		"House Bots",
		"64 house bots defend every trophy range.",
		"5 closest opponents",
		"combat_power DESC",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected rendered guide to contain %q, got:\n%s", want, out)
		}
	}
}

func TestSkillsAssignSlotIntValidation(t *testing.T) {
	body, err := buildSkillAssignBody("faerie-1", "skill-1", "2", "optimize")
	if err != nil {
		t.Fatalf("unexpected error for slot 2: %v", err)
	}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"slot":2`) {
		t.Fatalf("expected integer slot in JSON, got %s", string(raw))
	}

	for _, bad := range []string{"0", "4", "-1", "abc", ""} {
		if _, err := buildSkillAssignBody("f", "s", bad, ""); err == nil {
			t.Errorf("expected error for invalid slot %q, got nil", bad)
		}
	}
}

func TestEquipAndUnequipBody(t *testing.T) {
	eqBody := buildEquipBody("f1", "eq-uuid", "weapon", "")
	rawEq, _ := json.Marshal(eqBody)
	if !strings.Contains(string(rawEq), `"equipmentId":"eq-uuid"`) {
		t.Fatalf("unexpected equip body: %s", rawEq)
	}

	for _, clear := range []string{"", "none", "NULL", "None"} {
		unBody := buildEquipBody("f1", clear, "weapon", "swap")
		rawUn, _ := json.Marshal(unBody)
		if !strings.Contains(string(rawUn), `"equipmentId":null`) {
			t.Fatalf("expected null equipmentId for %q, got %s", clear, rawUn)
		}
	}
}

func TestStatusStateBriefingMarketSkillsTournamentsFormatting(t *testing.T) {
	nextDrop := 51
	statusFixture := statusResponse{
		Player: client.PlayerStatus{
			DisplayName:   "Tester",
			Gold:          1500,
			Trophies:      300,
			BasePower:     180,
			CombatPower:   240,
			FaerieCount:   5,
			WinStreak:     3,
			BestWinStreak: 7,
		},
		DailyRewards: &client.DailyRewards{
			BattlesToday:    12,
			GoldMultiplier:  1.0,
			XPMultiplier:    1.0,
			NextReductionAt: &nextDrop,
			ResetsAt:        "2026-12-13T00:00:00.000Z",
		},
	}
	statusOut := formatStatus(&statusFixture)
	if !strings.Contains(statusOut, "12 battles today (100% gold, 100% XP), next drop at #51") {
		t.Errorf("expected dailyRewards in status output, got:\n%s", statusOut)
	}

	stateFixture := stateResponse{
		Player:       statusFixture.Player,
		DailyRewards: statusFixture.DailyRewards,
		Team: []client.StateFaerie{
			{
				ID: "faerie-full-uuid-1234", Name: "Luma", Element: "light", Level: 4, HP: 210, Strength: 7, Agility: 7, Magic: 8,
				Skills: []client.FaerieSkill{{Name: "Nova", BaseValue: 40}},
			},
		},
		Unequipped: []client.UnequippedItem{
			{ID: "item-full-uuid-5678", Name: "Oak Wand", EquipmentType: "weapon", Tier: 1, AttackBonus: 5},
		},
		UnassignedSkills: []client.UnassignedSkill{
			{PlayerSkillID: "pskill-full-uuid-9012", Name: "Heal", SkillType: "heal", Element: "light", BaseValue: 35, Cooldown: 3},
		},
	}
	stateOut := formatState(&stateFixture)
	for _, want := range []string{
		"12 battles today (100% gold, 100% XP)",
		"faerie-full-uuid-1234",
		"item-full-uuid-5678",
		"pskill-full-uuid-9012",
		"Nova [P:40]",
	} {
		if !strings.Contains(stateOut, want) {
			t.Errorf("expected state output to contain %q, got:\n%s", want, stateOut)
		}
	}

	briefOut := formatBriefing(&briefingResponse{
		Player:       statusFixture.Player,
		DailyRewards: statusFixture.DailyRewards,
		LatestChanges: []changelogEntry{
			{Date: "2026-12-10", Title: "Balance patch", Items: []string{"Updated rewards"}},
		},
	})
	if !strings.Contains(briefOut, "Latest Updates") || !strings.Contains(briefOut, "Balance patch") {
		t.Errorf("unexpected briefing output:\n%s", briefOut)
	}

	if got := buildShopEndpoint("/shop", "weapon", 2); got != "/shop?tier=2&type=weapon" {
		t.Errorf("unexpected shop endpoint: %s", got)
	}

	marketOut := formatMarket(&marketResponse{
		Gold:      2500,
		Equipment: []client.ShopItem{{ID: "shop-item-uuid", Name: "Dagger", EquipmentType: "weapon", Tier: 1, Price: 1000, AttackBonus: 4}},
		Skills:    []client.MarketSkill{{SkillCatalogItem: client.SkillCatalogItem{ID: "skill-uuid", Name: "Spark", SkillType: "damage", Element: "fire", BaseValue: 30, Cooldown: 2, Price: 600}, Owned: true}},
	})
	if !strings.Contains(marketOut, "shop-item-uuid") || !strings.Contains(marketOut, "skill-uuid") || !strings.Contains(marketOut, "yes") {
		t.Errorf("unexpected market output:\n%s", marketOut)
	}

	skillsOut := formatSkills(&skillsResponse{
		Owned:     []client.OwnedSkill{{PlayerSkillID: "ps-uuid-full", Name: "Fireball", SkillType: "damage", Element: "fire", BaseValue: 45, Cooldown: 3}},
		Available: []client.SkillCatalogItem{{ID: "ms-uuid-full", Name: "Ice Bolt", SkillType: "damage", Element: "water", BaseValue: 40, Cooldown: 2, Price: 500}},
	})
	if !strings.Contains(skillsOut, "ps-uuid-full") || !strings.Contains(skillsOut, "ms-uuid-full") {
		t.Errorf("unexpected skills output:\n%s", skillsOut)
	}

	tInfoOut := formatTournamentInfo(&tournamentInfoResponse{
		Tournament: client.TournamentDetail{
			ID:            "tourney-full-uuid",
			Name:          "Spring Cup",
			Status:        "registration",
			MaxPlayers:    16,
			PrizeTrophies: 100,
			IsRegistered:  true,
		},
		Participants: []client.TournamentParticipant{
			{PlayerID: "player-full-uuid", DisplayName: "Alice", Trophies: 400, CombatPower: 300},
		},
	})
	if !strings.Contains(tInfoOut, "tourney-full-uuid") || !strings.Contains(tInfoOut, "Spring Cup") || !strings.Contains(tInfoOut, "player-full-uuid") {
		t.Errorf("unexpected tournament info output:\n%s", tInfoOut)
	}
}

func TestAPIURLOverrideAndWhoamiJSON(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)

	// Save config pointing at a DIFFERENT URL to prove --api-url overrides it.
	if err := config.Save(&config.Config{
		APIKey: "bf_live_testkey",
		APIURL: "https://should-not-be-called.invalid",
	}); err != nil {
		t.Fatal(err)
	}

	var gotAuth string
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":true,"player":{"id":"p1","display_name":"OverrideTester"}}`))
	}))
	defer srv.Close()

	prevAPIURL := apiURL
	prevJSON := jsonOutput
	t.Cleanup(func() {
		apiURL = prevAPIURL
		jsonOutput = prevJSON
	})

	apiURL = srv.URL
	c, err := newClient()
	if err != nil {
		t.Fatalf("newClient() failed: %v", err)
	}
	if c.BaseURL() != srv.URL {
		t.Fatalf("expected overridden baseURL %q, got %q", srv.URL, c.BaseURL())
	}

	// Capture stdout from whoami --json
	jsonOutput = true
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	runErr := whoamiCmd.RunE(whoamiCmd, nil)
	w.Close()
	os.Stdout = oldStdout

	var buf bytes.Buffer
	io.Copy(&buf, r)
	r.Close()

	if runErr != nil {
		t.Fatalf("whoami --json failed: %v", runErr)
	}
	if gotPath != "/api/agent/status" {
		t.Fatalf("expected /api/agent/status, got %q", gotPath)
	}
	if gotAuth != "Bearer bf_live_testkey" {
		t.Fatalf("expected Bearer auth header, got %q", gotAuth)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("whoami --json did not output valid JSON: %v (output=%q)", err, buf.String())
	}
}
