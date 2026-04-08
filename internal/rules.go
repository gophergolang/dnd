package internal

import "strconv"

// D&D 5e reference data for classes, races, and game mechanics.

type RaceInfo struct {
	Name            string         `json:"name"`
	AbilityBonuses  map[string]int `json:"abilityBonuses"`
	Speed           int            `json:"speed"`
	Languages       []string       `json:"languages"`
	Traits          []string       `json:"traits"`
}

type ClassInfo struct {
	Name           string   `json:"name"`
	HitDie         int      `json:"hitDie"`
	PrimaryAbility string   `json:"primaryAbility"`
	SavingThrows   []string `json:"savingThrows"`
	ArmorProf      []string `json:"armorProficiencies"`
	WeaponProf     []string `json:"weaponProficiencies"`
	SkillChoices   []string `json:"skillChoices"`
	NumSkills      int      `json:"numSkills"`
	StartingHP     int      `json:"startingHp"` // hit die max + CON mod added separately
}

var Races = map[string]RaceInfo{
	"human": {
		Name:           "Human",
		AbilityBonuses: map[string]int{"strength": 1, "dexterity": 1, "constitution": 1, "intelligence": 1, "wisdom": 1, "charisma": 1},
		Speed:          30,
		Languages:      []string{"Common"},
		Traits:         []string{"Versatile"},
	},
	"elf": {
		Name:           "Elf",
		AbilityBonuses: map[string]int{"dexterity": 2},
		Speed:          30,
		Languages:      []string{"Common", "Elvish"},
		Traits:         []string{"Darkvision", "Keen Senses", "Fey Ancestry", "Trance"},
	},
	"dwarf": {
		Name:           "Dwarf",
		AbilityBonuses: map[string]int{"constitution": 2},
		Speed:          25,
		Languages:      []string{"Common", "Dwarvish"},
		Traits:         []string{"Darkvision", "Dwarven Resilience", "Stonecunning"},
	},
	"halfling": {
		Name:           "Halfling",
		AbilityBonuses: map[string]int{"dexterity": 2},
		Speed:          25,
		Languages:      []string{"Common", "Halfling"},
		Traits:         []string{"Lucky", "Brave", "Halfling Nimbleness"},
	},
	"dragonborn": {
		Name:           "Dragonborn",
		AbilityBonuses: map[string]int{"strength": 2, "charisma": 1},
		Speed:          30,
		Languages:      []string{"Common", "Draconic"},
		Traits:         []string{"Draconic Ancestry", "Breath Weapon", "Damage Resistance"},
	},
	"gnome": {
		Name:           "Gnome",
		AbilityBonuses: map[string]int{"intelligence": 2},
		Speed:          25,
		Languages:      []string{"Common", "Gnomish"},
		Traits:         []string{"Darkvision", "Gnome Cunning"},
	},
	"half-elf": {
		Name:           "Half-Elf",
		AbilityBonuses: map[string]int{"charisma": 2},
		Speed:          30,
		Languages:      []string{"Common", "Elvish"},
		Traits:         []string{"Darkvision", "Fey Ancestry", "Skill Versatility"},
	},
	"half-orc": {
		Name:           "Half-Orc",
		AbilityBonuses: map[string]int{"strength": 2, "constitution": 1},
		Speed:          30,
		Languages:      []string{"Common", "Orc"},
		Traits:         []string{"Darkvision", "Menacing", "Relentless Endurance", "Savage Attacks"},
	},
	"tiefling": {
		Name:           "Tiefling",
		AbilityBonuses: map[string]int{"intelligence": 1, "charisma": 2},
		Speed:          30,
		Languages:      []string{"Common", "Infernal"},
		Traits:         []string{"Darkvision", "Hellish Resistance", "Infernal Legacy"},
	},
}

var Classes = map[string]ClassInfo{
	"barbarian": {
		Name: "Barbarian", HitDie: 12, PrimaryAbility: "strength",
		SavingThrows: []string{"strength", "constitution"},
		ArmorProf:    []string{"light", "medium", "shields"},
		WeaponProf:   []string{"simple", "martial"},
		SkillChoices: []string{"animal handling", "athletics", "intimidation", "nature", "perception", "survival"},
		NumSkills:    2, StartingHP: 12,
	},
	"bard": {
		Name: "Bard", HitDie: 8, PrimaryAbility: "charisma",
		SavingThrows: []string{"dexterity", "charisma"},
		ArmorProf:    []string{"light"},
		WeaponProf:   []string{"simple", "hand crossbows", "longswords", "rapiers", "shortswords"},
		SkillChoices: []string{"any"}, // Bards can choose any 3
		NumSkills:    3, StartingHP: 8,
	},
	"cleric": {
		Name: "Cleric", HitDie: 8, PrimaryAbility: "wisdom",
		SavingThrows: []string{"wisdom", "charisma"},
		ArmorProf:    []string{"light", "medium", "shields"},
		WeaponProf:   []string{"simple"},
		SkillChoices: []string{"history", "insight", "medicine", "persuasion", "religion"},
		NumSkills:    2, StartingHP: 8,
	},
	"druid": {
		Name: "Druid", HitDie: 8, PrimaryAbility: "wisdom",
		SavingThrows: []string{"intelligence", "wisdom"},
		ArmorProf:    []string{"light", "medium", "shields"},
		WeaponProf:   []string{"clubs", "daggers", "darts", "javelins", "maces", "quarterstaffs", "scimitars", "sickles", "slings", "spears"},
		SkillChoices: []string{"arcana", "animal handling", "insight", "medicine", "nature", "perception", "religion", "survival"},
		NumSkills:    2, StartingHP: 8,
	},
	"fighter": {
		Name: "Fighter", HitDie: 10, PrimaryAbility: "strength",
		SavingThrows: []string{"strength", "constitution"},
		ArmorProf:    []string{"all", "shields"},
		WeaponProf:   []string{"simple", "martial"},
		SkillChoices: []string{"acrobatics", "animal handling", "athletics", "history", "insight", "intimidation", "perception", "survival"},
		NumSkills:    2, StartingHP: 10,
	},
	"monk": {
		Name: "Monk", HitDie: 8, PrimaryAbility: "dexterity",
		SavingThrows: []string{"strength", "dexterity"},
		ArmorProf:    []string{},
		WeaponProf:   []string{"simple", "shortswords"},
		SkillChoices: []string{"acrobatics", "athletics", "history", "insight", "religion", "stealth"},
		NumSkills:    2, StartingHP: 8,
	},
	"paladin": {
		Name: "Paladin", HitDie: 10, PrimaryAbility: "strength",
		SavingThrows: []string{"wisdom", "charisma"},
		ArmorProf:    []string{"all", "shields"},
		WeaponProf:   []string{"simple", "martial"},
		SkillChoices: []string{"athletics", "insight", "intimidation", "medicine", "persuasion", "religion"},
		NumSkills:    2, StartingHP: 10,
	},
	"ranger": {
		Name: "Ranger", HitDie: 10, PrimaryAbility: "dexterity",
		SavingThrows: []string{"strength", "dexterity"},
		ArmorProf:    []string{"light", "medium", "shields"},
		WeaponProf:   []string{"simple", "martial"},
		SkillChoices: []string{"animal handling", "athletics", "insight", "investigation", "nature", "perception", "stealth", "survival"},
		NumSkills:    3, StartingHP: 10,
	},
	"rogue": {
		Name: "Rogue", HitDie: 8, PrimaryAbility: "dexterity",
		SavingThrows: []string{"dexterity", "intelligence"},
		ArmorProf:    []string{"light"},
		WeaponProf:   []string{"simple", "hand crossbows", "longswords", "rapiers", "shortswords"},
		SkillChoices: []string{"acrobatics", "athletics", "deception", "insight", "intimidation", "investigation", "perception", "performance", "persuasion", "sleight of hand", "stealth"},
		NumSkills:    4, StartingHP: 8,
	},
	"sorcerer": {
		Name: "Sorcerer", HitDie: 6, PrimaryAbility: "charisma",
		SavingThrows: []string{"constitution", "charisma"},
		ArmorProf:    []string{},
		WeaponProf:   []string{"daggers", "darts", "slings", "quarterstaffs", "light crossbows"},
		SkillChoices: []string{"arcana", "deception", "insight", "intimidation", "persuasion", "religion"},
		NumSkills:    2, StartingHP: 6,
	},
	"warlock": {
		Name: "Warlock", HitDie: 8, PrimaryAbility: "charisma",
		SavingThrows: []string{"wisdom", "charisma"},
		ArmorProf:    []string{"light"},
		WeaponProf:   []string{"simple"},
		SkillChoices: []string{"arcana", "deception", "history", "intimidation", "investigation", "nature", "religion"},
		NumSkills:    2, StartingHP: 8,
	},
	"wizard": {
		Name: "Wizard", HitDie: 6, PrimaryAbility: "intelligence",
		SavingThrows: []string{"intelligence", "wisdom"},
		ArmorProf:    []string{},
		WeaponProf:   []string{"daggers", "darts", "slings", "quarterstaffs", "light crossbows"},
		SkillChoices: []string{"arcana", "history", "insight", "investigation", "medicine", "religion"},
		NumSkills:    2, StartingHP: 6,
	},
}

// SpellSlotTable returns max spell slots per spell level for a full caster at the given class level.
// Index 0 = 1st level slots, index 8 = 9th level slots.
func SpellSlotTable(level int) [9]int {
	table := [20][9]int{
		{2, 0, 0, 0, 0, 0, 0, 0, 0}, // Level 1
		{3, 0, 0, 0, 0, 0, 0, 0, 0}, // Level 2
		{4, 2, 0, 0, 0, 0, 0, 0, 0}, // Level 3
		{4, 3, 0, 0, 0, 0, 0, 0, 0}, // Level 4
		{4, 3, 2, 0, 0, 0, 0, 0, 0}, // Level 5
		{4, 3, 3, 0, 0, 0, 0, 0, 0}, // Level 6
		{4, 3, 3, 1, 0, 0, 0, 0, 0}, // Level 7
		{4, 3, 3, 2, 0, 0, 0, 0, 0}, // Level 8
		{4, 3, 3, 3, 1, 0, 0, 0, 0}, // Level 9
		{4, 3, 3, 3, 2, 0, 0, 0, 0}, // Level 10
		{4, 3, 3, 3, 2, 1, 0, 0, 0}, // Level 11
		{4, 3, 3, 3, 2, 1, 0, 0, 0}, // Level 12
		{4, 3, 3, 3, 2, 1, 1, 0, 0}, // Level 13
		{4, 3, 3, 3, 2, 1, 1, 0, 0}, // Level 14
		{4, 3, 3, 3, 2, 1, 1, 1, 0}, // Level 15
		{4, 3, 3, 3, 2, 1, 1, 1, 0}, // Level 16
		{4, 3, 3, 3, 2, 1, 1, 1, 1}, // Level 17
		{4, 3, 3, 3, 3, 1, 1, 1, 1}, // Level 18
		{4, 3, 3, 3, 3, 2, 1, 1, 1}, // Level 19
		{4, 3, 3, 3, 3, 2, 2, 1, 1}, // Level 20
	}
	if level < 1 {
		level = 1
	}
	if level > 20 {
		level = 20
	}
	return table[level-1]
}

// XPThresholds returns the XP needed to reach each level (index 0 = level 1).
var XPThresholds = [20]int{
	0, 300, 900, 2700, 6500, 14000, 23000, 34000, 48000, 64000,
	85000, 100000, 120000, 140000, 165000, 195000, 225000, 265000, 305000, 355000,
}

// StandardArray is the default ability score array.
var StandardArray = [6]int{15, 14, 13, 12, 10, 8}

// FormatModifier formats an ability modifier with sign (e.g., "+3" or "-1").
func FormatModifier(score int) string {
	mod := AbilityModifier(score)
	if mod >= 0 {
		return "+" + strconv.Itoa(mod)
	}
	return strconv.Itoa(mod)
}
