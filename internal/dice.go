package internal

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
)

// DiceResult holds the result of a dice roll.
type DiceResult struct {
	Expression string `json:"expression"`
	Rolls      []int  `json:"rolls"`
	Modifier   int    `json:"modifier"`
	Total      int    `json:"total"`
}

var diceRegex = regexp.MustCompile(`^(\d+)?d(\d+)([+-]\d+)?$`)

// RollDice parses and rolls a dice expression like "2d6+3", "1d20-1", "d8".
func RollDice(expression string) (*DiceResult, error) {
	expr := strings.TrimSpace(strings.ToLower(expression))
	matches := diceRegex.FindStringSubmatch(expr)
	if matches == nil {
		return nil, fmt.Errorf("invalid dice expression: %s", expression)
	}

	numDice := 1
	if matches[1] != "" {
		numDice, _ = strconv.Atoi(matches[1])
	}
	sides, _ := strconv.Atoi(matches[2])
	modifier := 0
	if matches[3] != "" {
		modifier, _ = strconv.Atoi(matches[3])
	}

	if numDice < 1 || numDice > 100 || sides < 2 || sides > 100 {
		return nil, fmt.Errorf("dice out of range: %dd%d", numDice, sides)
	}

	rolls := make([]int, numDice)
	total := modifier
	for i := 0; i < numDice; i++ {
		rolls[i] = rand.Intn(sides) + 1
		total += rolls[i]
	}

	return &DiceResult{
		Expression: expression,
		Rolls:      rolls,
		Modifier:   modifier,
		Total:      total,
	}, nil
}

// RollWithAdvantage rolls 1d20+modifier with advantage or disadvantage.
// advantage: 1 = advantage, -1 = disadvantage, 0 = normal
func RollWithAdvantage(modifier, advantage int) *DiceResult {
	roll1 := rand.Intn(20) + 1
	if advantage == 0 {
		total := roll1 + modifier
		return &DiceResult{
			Expression: fmt.Sprintf("1d20%+d", modifier),
			Rolls:      []int{roll1},
			Modifier:   modifier,
			Total:      total,
		}
	}

	roll2 := rand.Intn(20) + 1
	chosen := roll1
	if advantage > 0 {
		if roll2 > roll1 {
			chosen = roll2
		}
	} else {
		if roll2 < roll1 {
			chosen = roll2
		}
	}

	return &DiceResult{
		Expression: fmt.Sprintf("2d20kh1%+d", modifier),
		Rolls:      []int{roll1, roll2},
		Modifier:   modifier,
		Total:      chosen + modifier,
	}
}

// AbilityModifier calculates the D&D ability score modifier.
func AbilityModifier(score int) int {
	return (score - 10) / 2
}

// ProficiencyBonus returns the proficiency bonus for a given character level.
func ProficiencyBonus(level int) int {
	if level < 1 {
		return 2
	}
	return (level-1)/4 + 2
}

// RollAbilityScores rolls 4d6 drop lowest for each of 6 abilities.
func RollAbilityScores() [6]int {
	var scores [6]int
	for i := 0; i < 6; i++ {
		rolls := make([]int, 4)
		for j := 0; j < 4; j++ {
			rolls[j] = rand.Intn(6) + 1
		}
		// Find and drop lowest
		min := rolls[0]
		minIdx := 0
		for j := 1; j < 4; j++ {
			if rolls[j] < min {
				min = rolls[j]
				minIdx = j
			}
		}
		total := 0
		for j := 0; j < 4; j++ {
			if j != minIdx {
				total += rolls[j]
			}
		}
		scores[i] = total
	}
	return scores
}

// GenerateBulkPreRolls generates a large batch of dice results for an entire session.
func GenerateBulkPreRolls() []int {
	rolls := make([]int, 50)
	for i := range rolls {
		rolls[i] = rand.Intn(20) + 1
	}
	return rolls
}

// FormatBulkPreRollsForPrompt formats a batch of pre-rolled d20 results for the system prompt.
func FormatBulkPreRollsForPrompt(d20s []int, char *Character) string {
	if char == nil {
		return ""
	}
	rollStrs := make([]string, len(d20s))
	for i, r := range d20s {
		rollStrs[i] = strconv.Itoa(r)
	}
	return fmt.Sprintf(`PRE-ROLLED DICE (use these in order, one per check/attack/save):
d20 results: %s
Character modifiers: STR%s DEX%s CON%s INT%s WIS%s CHA%s | Proficiency %s
For each check: take the next unused d20, add ability modifier + proficiency (if proficient).
For damage: describe a reasonable amount based on the weapon/spell.
Use these rolls in sequence — do NOT skip or reuse. Cross off each one mentally as you use it.
The player does NOT see these numbers — narrate outcomes dramatically.`,
		strings.Join(rollStrs, ", "),
		FormatModifier(char.Strength), FormatModifier(char.Dexterity),
		FormatModifier(char.Constitution), FormatModifier(char.Intelligence),
		FormatModifier(char.Wisdom), FormatModifier(char.Charisma),
		fmt.Sprintf("+%d", ProficiencyBonus(char.Level)),
	)
}

// ComputeRollModifier calculates the total modifier for a roll based on the character's ability scores.
func ComputeRollModifier(char *Character, ability string, proficient bool) int {
	var score int
	switch strings.ToLower(ability) {
	case "str", "strength":
		score = char.Strength
	case "dex", "dexterity":
		score = char.Dexterity
	case "con", "constitution":
		score = char.Constitution
	case "int", "intelligence":
		score = char.Intelligence
	case "wis", "wisdom":
		score = char.Wisdom
	case "cha", "charisma":
		score = char.Charisma
	default:
		return 0
	}
	mod := AbilityModifier(score)
	if proficient {
		mod += ProficiencyBonus(char.Level)
	}
	return mod
}

// SaveDiceRoll persists a dice roll to the database.
func (db *DB) SaveDiceRoll(campaignID int64, characterID *int64, rollType, expression string, result *DiceResult, advantage int, dc *int, success *bool, context string) error {
	rollsJSON, _ := json.Marshal(result.Rolls)
	_, err := db.conn.Exec(
		`INSERT INTO dice_rolls (campaign_id, character_id, roll_type, dice_expression, individual_rolls, modifier, total, advantage, dc, success, context)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		campaignID, characterID, rollType, expression, string(rollsJSON), result.Modifier, result.Total, advantage, dc, success, context,
	)
	return err
}
