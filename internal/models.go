package internal

import "time"

type Campaign struct {
	ID              int64     `json:"id"`
	Name            string    `json:"name"`
	Setting         string    `json:"setting"`
	Tone            string    `json:"tone"`
	Difficulty      string    `json:"difficulty"`
	WorldLore       string    `json:"worldLore"`
	CurrentLocation string    `json:"currentLocation"`
	CurrentScene    string    `json:"currentScene"`
	SessionCount    int       `json:"sessionCount"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type Character struct {
	ID        int64  `json:"id"`
	CampaignID int64 `json:"campaignId"`
	Name      string `json:"name"`
	Race      string `json:"race"`
	Class     string `json:"class"`
	Subclass  string `json:"subclass"`
	Level     int    `json:"level"`
	Experience int   `json:"experience"`
	Background string `json:"background"`
	Alignment string `json:"alignment"`
	// Ability scores
	Strength     int `json:"strength"`
	Dexterity    int `json:"dexterity"`
	Constitution int `json:"constitution"`
	Intelligence int `json:"intelligence"`
	Wisdom       int `json:"wisdom"`
	Charisma     int `json:"charisma"`
	// Combat
	MaxHP            int    `json:"maxHp"`
	CurrentHP        int    `json:"currentHp"`
	TempHP           int    `json:"tempHp"`
	ArmorClass       int    `json:"armorClass"`
	Speed            int    `json:"speed"`
	InitiativeBonus  int    `json:"initiativeBonus"`
	HitDice          string `json:"hitDice"`
	HitDiceRemaining int    `json:"hitDiceRemaining"`
	DeathSaveSuccess int    `json:"deathSaveSuccess"`
	DeathSaveFailure int    `json:"deathSaveFailure"`
	// Spell slots (JSON)
	SpellSlotsMax     string `json:"spellSlotsMax"`
	SpellSlotsCurrent string `json:"spellSlotsCurrent"`
	// Currency
	Copper   int `json:"copper"`
	Silver   int `json:"silver"`
	Gold     int `json:"gold"`
	Platinum int `json:"platinum"`
	// Proficiencies (JSON arrays)
	Proficiencies string `json:"proficiencies"`
	SavingThrows  string `json:"savingThrows"`
	Languages     string `json:"languages"`
	// Flavor
	Personality string `json:"personality"`
	Ideals      string `json:"ideals"`
	Bonds       string `json:"bonds"`
	Flaws       string `json:"flaws"`
	Backstory   string `json:"backstory"`
	Appearance  string `json:"appearance"`
	// Status
	Conditions string `json:"conditions"`
	IsActive   bool   `json:"isActive"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type InventoryItem struct {
	ID               int64   `json:"id"`
	CharacterID      int64   `json:"characterId"`
	Name             string  `json:"name"`
	ItemType         string  `json:"itemType"`
	Description      string  `json:"description"`
	Quantity         int     `json:"quantity"`
	Weight           float64 `json:"weight"`
	IsEquipped       bool    `json:"isEquipped"`
	EquipSlot        string  `json:"equipSlot"`
	DamageDice       string  `json:"damageDice"`
	DamageType       string  `json:"damageType"`
	WeaponProperties string  `json:"weaponProperties"`
	WeaponRange      string  `json:"weaponRange"`
	ACBonus          int     `json:"acBonus"`
	IsMagical        bool    `json:"isMagical"`
	MagicBonus       int     `json:"magicBonus"`
	SpecialProperties string `json:"specialProperties"`
	ValueCopper      int     `json:"valueCopper"`
	CreatedAt        time.Time `json:"createdAt"`
}

type Spell struct {
	ID          int64     `json:"id"`
	CharacterID int64     `json:"characterId"`
	Name        string    `json:"name"`
	SpellLevel  int       `json:"spellLevel"`
	School      string    `json:"school"`
	CastingTime string    `json:"castingTime"`
	SpellRange  string    `json:"spellRange"`
	Components  string    `json:"components"`
	Duration    string    `json:"duration"`
	Description string    `json:"description"`
	DamageDice  string    `json:"damageDice"`
	IsPrepared  bool      `json:"isPrepared"`
	IsRitual    bool      `json:"isRitual"`
	CreatedAt   time.Time `json:"createdAt"`
}

type NPC struct {
	ID               int64     `json:"id"`
	CampaignID       int64     `json:"campaignId"`
	Name             string    `json:"name"`
	Race             string    `json:"race"`
	Role             string    `json:"role"`
	Location         string    `json:"location"`
	Personality      string    `json:"personality"`
	VoiceDescription string    `json:"voiceDescription"`
	Appearance       string    `json:"appearance"`
	Backstory        string    `json:"backstory"`
	Disposition      string    `json:"disposition"`
	Knowledge        string    `json:"knowledge"`
	IsAlive          bool      `json:"isAlive"`
	LastInteraction  string    `json:"lastInteraction"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type Quest struct {
	ID          int64     `json:"id"`
	CampaignID  int64     `json:"campaignId"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	QuestGiver  string    `json:"questGiver"`
	Status      string    `json:"status"`
	Objectives  string    `json:"objectives"` // JSON array
	Rewards     string    `json:"rewards"`
	Notes       string    `json:"notes"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Location struct {
	ID              int64     `json:"id"`
	CampaignID      int64     `json:"campaignId"`
	Name            string    `json:"name"`
	LocationType    string    `json:"locationType"`
	Region          string    `json:"region"`
	Description     string    `json:"description"`
	IsDiscovered    bool      `json:"isDiscovered"`
	NotableFeatures string    `json:"notableFeatures"`
	Connections     string    `json:"connections"` // JSON array
	CreatedAt       time.Time `json:"createdAt"`
}

type Combat struct {
	ID              int64     `json:"id"`
	CampaignID      int64     `json:"campaignId"`
	Status          string    `json:"status"`
	RoundNumber     int       `json:"roundNumber"`
	CurrentTurn     int       `json:"currentTurn"`
	InitiativeOrder string    `json:"initiativeOrder"` // JSON array
	Environment     string    `json:"environment"`
	Notes           string    `json:"notes"`
	CreatedAt       time.Time `json:"createdAt"`
}

type PlaySession struct {
	ID              int64     `json:"id"`
	CampaignID      int64     `json:"campaignId"`
	StartedAt       time.Time `json:"startedAt"`
	EndedAt         *time.Time `json:"endedAt"`
	Summary         string    `json:"summary"`
	Mode            string    `json:"mode"`
	DurationSeconds int       `json:"durationSeconds"`
}

type Message struct {
	ID            int64     `json:"id"`
	CampaignID    int64     `json:"campaignId"`
	PlaySessionID *int64    `json:"playSessionId"`
	Role          string    `json:"role"`
	Content       string    `json:"content"`
	Metadata      string    `json:"metadata"` // JSON
	CreatedAt     time.Time `json:"createdAt"`
}

type DiceRoll struct {
	ID              int64     `json:"id"`
	CampaignID      int64     `json:"campaignId"`
	CharacterID     *int64    `json:"characterId"`
	RollType        string    `json:"rollType"`
	DiceExpression  string    `json:"diceExpression"`
	IndividualRolls string    `json:"individualRolls"` // JSON array
	Modifier        int       `json:"modifier"`
	Total           int       `json:"total"`
	Advantage       int       `json:"advantage"` // -1, 0, 1
	DC              *int      `json:"dc"`
	Success         *bool     `json:"success"`
	Context         string    `json:"context"`
	CreatedAt       time.Time `json:"createdAt"`
}
