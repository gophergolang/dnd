package internal

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func NewDB(path string) (*DB, error) {
	dsn := path + "?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)&_txlock=immediate"
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	conn.SetMaxOpenConns(2)

	db := &DB{conn: conn}
	if err := db.migrate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}
	return db, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

func (db *DB) migrate() error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT UNIQUE NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS magic_tokens (
			token TEXT PRIMARY KEY,
			email TEXT NOT NULL,
			expires_at DATETIME NOT NULL,
			used INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS campaigns (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			setting TEXT DEFAULT '',
			tone TEXT DEFAULT 'classic',
			difficulty TEXT DEFAULT 'normal',
			world_lore TEXT DEFAULT '',
			current_location TEXT DEFAULT '',
			current_scene TEXT DEFAULT '',
			session_count INTEGER DEFAULT 0,
			status TEXT DEFAULT 'active',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS characters (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			campaign_id INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			race TEXT NOT NULL,
			class TEXT NOT NULL,
			subclass TEXT DEFAULT '',
			level INTEGER DEFAULT 1,
			experience INTEGER DEFAULT 0,
			background TEXT DEFAULT '',
			alignment TEXT DEFAULT '',
			strength INTEGER DEFAULT 10,
			dexterity INTEGER DEFAULT 10,
			constitution INTEGER DEFAULT 10,
			intelligence INTEGER DEFAULT 10,
			wisdom INTEGER DEFAULT 10,
			charisma INTEGER DEFAULT 10,
			max_hp INTEGER DEFAULT 10,
			current_hp INTEGER DEFAULT 10,
			temp_hp INTEGER DEFAULT 0,
			armor_class INTEGER DEFAULT 10,
			speed INTEGER DEFAULT 30,
			initiative_bonus INTEGER DEFAULT 0,
			hit_dice TEXT DEFAULT '1d10',
			hit_dice_remaining INTEGER DEFAULT 1,
			death_saves_success INTEGER DEFAULT 0,
			death_saves_failure INTEGER DEFAULT 0,
			spell_slots_max TEXT DEFAULT '{}',
			spell_slots_current TEXT DEFAULT '{}',
			copper INTEGER DEFAULT 0,
			silver INTEGER DEFAULT 0,
			gold INTEGER DEFAULT 10,
			platinum INTEGER DEFAULT 0,
			proficiencies TEXT DEFAULT '[]',
			saving_throws TEXT DEFAULT '[]',
			languages TEXT DEFAULT '[]',
			personality TEXT DEFAULT '',
			ideals TEXT DEFAULT '',
			bonds TEXT DEFAULT '',
			flaws TEXT DEFAULT '',
			backstory TEXT DEFAULT '',
			appearance TEXT DEFAULT '',
			conditions TEXT DEFAULT '[]',
			is_active INTEGER DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS inventory (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			item_type TEXT NOT NULL,
			description TEXT DEFAULT '',
			quantity INTEGER DEFAULT 1,
			weight REAL DEFAULT 0,
			is_equipped INTEGER DEFAULT 0,
			equip_slot TEXT DEFAULT '',
			damage_dice TEXT DEFAULT '',
			damage_type TEXT DEFAULT '',
			weapon_properties TEXT DEFAULT '',
			weapon_range TEXT DEFAULT '',
			ac_bonus INTEGER DEFAULT 0,
			is_magical INTEGER DEFAULT 0,
			magic_bonus INTEGER DEFAULT 0,
			special_properties TEXT DEFAULT '',
			value_copper INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS spells (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			character_id INTEGER NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			spell_level INTEGER NOT NULL,
			school TEXT DEFAULT '',
			casting_time TEXT DEFAULT '',
			spell_range TEXT DEFAULT '',
			components TEXT DEFAULT '',
			duration TEXT DEFAULT '',
			description TEXT DEFAULT '',
			damage_dice TEXT DEFAULT '',
			is_prepared INTEGER DEFAULT 0,
			is_ritual INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(character_id, name)
		)`,
		`CREATE TABLE IF NOT EXISTS npcs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			campaign_id INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			race TEXT DEFAULT '',
			role TEXT DEFAULT '',
			location TEXT DEFAULT '',
			personality TEXT DEFAULT '',
			voice_description TEXT DEFAULT '',
			appearance TEXT DEFAULT '',
			backstory TEXT DEFAULT '',
			disposition TEXT DEFAULT 'neutral',
			knowledge TEXT DEFAULT '',
			is_alive INTEGER DEFAULT 1,
			last_interaction TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS quests (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			campaign_id INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
			title TEXT NOT NULL,
			description TEXT DEFAULT '',
			quest_giver TEXT DEFAULT '',
			status TEXT DEFAULT 'active',
			objectives TEXT DEFAULT '[]',
			rewards TEXT DEFAULT '',
			notes TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS locations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			campaign_id INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			location_type TEXT DEFAULT '',
			region TEXT DEFAULT '',
			description TEXT DEFAULT '',
			is_discovered INTEGER DEFAULT 0,
			notable_features TEXT DEFAULT '',
			connections TEXT DEFAULT '[]',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS combat (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			campaign_id INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
			status TEXT DEFAULT 'active',
			round_number INTEGER DEFAULT 1,
			current_turn INTEGER DEFAULT 0,
			initiative_order TEXT DEFAULT '[]',
			environment TEXT DEFAULT '',
			notes TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS play_sessions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			campaign_id INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
			started_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			ended_at DATETIME,
			summary TEXT DEFAULT '',
			mode TEXT DEFAULT 'text',
			duration_seconds INTEGER DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			campaign_id INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
			play_session_id INTEGER REFERENCES play_sessions(id),
			role TEXT NOT NULL,
			content TEXT NOT NULL,
			metadata TEXT DEFAULT '{}',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS world_state (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			campaign_id INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
			key TEXT NOT NULL,
			value TEXT NOT NULL,
			UNIQUE(campaign_id, key)
		)`,
		`CREATE TABLE IF NOT EXISTS dice_rolls (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			campaign_id INTEGER NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
			character_id INTEGER REFERENCES characters(id),
			roll_type TEXT NOT NULL,
			dice_expression TEXT NOT NULL,
			individual_rolls TEXT DEFAULT '[]',
			modifier INTEGER DEFAULT 0,
			total INTEGER NOT NULL,
			advantage INTEGER DEFAULT 0,
			dc INTEGER,
			success INTEGER,
			context TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		// Indexes
		`CREATE INDEX IF NOT EXISTS idx_characters_campaign ON characters(campaign_id)`,
		`CREATE INDEX IF NOT EXISTS idx_inventory_character ON inventory(character_id)`,
		`CREATE INDEX IF NOT EXISTS idx_spells_character ON spells(character_id)`,
		`CREATE INDEX IF NOT EXISTS idx_npcs_campaign ON npcs(campaign_id)`,
		`CREATE INDEX IF NOT EXISTS idx_quests_campaign ON quests(campaign_id)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_campaign ON messages(campaign_id)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_session ON messages(play_session_id)`,
		`CREATE INDEX IF NOT EXISTS idx_world_state_campaign ON world_state(campaign_id)`,
		`CREATE INDEX IF NOT EXISTS idx_dice_rolls_campaign ON dice_rolls(campaign_id)`,
	}

	for _, m := range migrations {
		if _, err := db.conn.Exec(m); err != nil {
			return fmt.Errorf("migration failed: %w\nSQL: %s", err, m)
		}
	}
	return nil
}

// --- Campaign CRUD ---

func (db *DB) CreateCampaign(name, setting, tone, difficulty string) (int64, error) {
	result, err := db.conn.Exec(
		`INSERT INTO campaigns (name, setting, tone, difficulty) VALUES (?, ?, ?, ?)`,
		name, setting, tone, difficulty,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) GetCampaign(id int64) (*Campaign, error) {
	c := &Campaign{}
	err := db.conn.QueryRow(
		`SELECT id, name, setting, tone, difficulty, world_lore, current_location, current_scene, session_count, status, created_at, updated_at FROM campaigns WHERE id = ?`, id,
	).Scan(&c.ID, &c.Name, &c.Setting, &c.Tone, &c.Difficulty, &c.WorldLore, &c.CurrentLocation, &c.CurrentScene, &c.SessionCount, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (db *DB) ListCampaigns() ([]Campaign, error) {
	rows, err := db.conn.Query(`SELECT id, name, setting, tone, difficulty, world_lore, current_location, current_scene, session_count, status, created_at, updated_at FROM campaigns ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var campaigns []Campaign
	for rows.Next() {
		var c Campaign
		if err := rows.Scan(&c.ID, &c.Name, &c.Setting, &c.Tone, &c.Difficulty, &c.WorldLore, &c.CurrentLocation, &c.CurrentScene, &c.SessionCount, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		campaigns = append(campaigns, c)
	}
	return campaigns, nil
}

func (db *DB) UpdateCampaign(id int64, fields map[string]interface{}) error {
	if len(fields) == 0 {
		return nil
	}
	setClauses := []string{}
	args := []interface{}{}
	for k, v := range fields {
		setClauses = append(setClauses, k+" = ?")
		args = append(args, v)
	}
	args = append(args, time.Now(), id)
	query := fmt.Sprintf("UPDATE campaigns SET %s, updated_at = ? WHERE id = ?", joinStrings(setClauses, ", "))
	_, err := db.conn.Exec(query, args...)
	return err
}

// --- Character CRUD ---

func (db *DB) CreateCharacter(c *Character) (int64, error) {
	result, err := db.conn.Exec(
		`INSERT INTO characters (campaign_id, name, race, class, subclass, level, experience, background, alignment,
		 strength, dexterity, constitution, intelligence, wisdom, charisma,
		 max_hp, current_hp, armor_class, speed, initiative_bonus, hit_dice, hit_dice_remaining,
		 spell_slots_max, spell_slots_current, gold, proficiencies, saving_throws, languages,
		 personality, ideals, bonds, flaws, backstory, appearance)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.CampaignID, c.Name, c.Race, c.Class, c.Subclass, c.Level, c.Experience, c.Background, c.Alignment,
		c.Strength, c.Dexterity, c.Constitution, c.Intelligence, c.Wisdom, c.Charisma,
		c.MaxHP, c.CurrentHP, c.ArmorClass, c.Speed, c.InitiativeBonus, c.HitDice, c.HitDiceRemaining,
		c.SpellSlotsMax, c.SpellSlotsCurrent, c.Gold, c.Proficiencies, c.SavingThrows, c.Languages,
		c.Personality, c.Ideals, c.Bonds, c.Flaws, c.Backstory, c.Appearance,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) GetCharacter(id int64) (*Character, error) {
	c := &Character{}
	err := db.conn.QueryRow(
		`SELECT id, campaign_id, name, race, class, subclass, level, experience, background, alignment,
		 strength, dexterity, constitution, intelligence, wisdom, charisma,
		 max_hp, current_hp, temp_hp, armor_class, speed, initiative_bonus, hit_dice, hit_dice_remaining,
		 death_saves_success, death_saves_failure, spell_slots_max, spell_slots_current,
		 copper, silver, gold, platinum, proficiencies, saving_throws, languages,
		 personality, ideals, bonds, flaws, backstory, appearance, conditions, is_active, created_at, updated_at
		 FROM characters WHERE id = ?`, id,
	).Scan(&c.ID, &c.CampaignID, &c.Name, &c.Race, &c.Class, &c.Subclass, &c.Level, &c.Experience, &c.Background, &c.Alignment,
		&c.Strength, &c.Dexterity, &c.Constitution, &c.Intelligence, &c.Wisdom, &c.Charisma,
		&c.MaxHP, &c.CurrentHP, &c.TempHP, &c.ArmorClass, &c.Speed, &c.InitiativeBonus, &c.HitDice, &c.HitDiceRemaining,
		&c.DeathSaveSuccess, &c.DeathSaveFailure, &c.SpellSlotsMax, &c.SpellSlotsCurrent,
		&c.Copper, &c.Silver, &c.Gold, &c.Platinum, &c.Proficiencies, &c.SavingThrows, &c.Languages,
		&c.Personality, &c.Ideals, &c.Bonds, &c.Flaws, &c.Backstory, &c.Appearance, &c.Conditions, &c.IsActive, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (db *DB) ListCharacters(campaignID int64) ([]Character, error) {
	rows, err := db.conn.Query(
		`SELECT id, campaign_id, name, race, class, subclass, level, experience, background, alignment,
		 strength, dexterity, constitution, intelligence, wisdom, charisma,
		 max_hp, current_hp, temp_hp, armor_class, speed, initiative_bonus, hit_dice, hit_dice_remaining,
		 death_saves_success, death_saves_failure, spell_slots_max, spell_slots_current,
		 copper, silver, gold, platinum, proficiencies, saving_throws, languages,
		 personality, ideals, bonds, flaws, backstory, appearance, conditions, is_active, created_at, updated_at
		 FROM characters WHERE campaign_id = ? ORDER BY id`, campaignID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chars []Character
	for rows.Next() {
		var c Character
		if err := rows.Scan(&c.ID, &c.CampaignID, &c.Name, &c.Race, &c.Class, &c.Subclass, &c.Level, &c.Experience, &c.Background, &c.Alignment,
			&c.Strength, &c.Dexterity, &c.Constitution, &c.Intelligence, &c.Wisdom, &c.Charisma,
			&c.MaxHP, &c.CurrentHP, &c.TempHP, &c.ArmorClass, &c.Speed, &c.InitiativeBonus, &c.HitDice, &c.HitDiceRemaining,
			&c.DeathSaveSuccess, &c.DeathSaveFailure, &c.SpellSlotsMax, &c.SpellSlotsCurrent,
			&c.Copper, &c.Silver, &c.Gold, &c.Platinum, &c.Proficiencies, &c.SavingThrows, &c.Languages,
			&c.Personality, &c.Ideals, &c.Bonds, &c.Flaws, &c.Backstory, &c.Appearance, &c.Conditions, &c.IsActive, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		chars = append(chars, c)
	}
	return chars, nil
}

func (db *DB) UpdateCharacterFields(id int64, fields map[string]interface{}) error {
	if len(fields) == 0 {
		return nil
	}
	setClauses := []string{}
	args := []interface{}{}
	for k, v := range fields {
		setClauses = append(setClauses, k+" = ?")
		args = append(args, v)
	}
	args = append(args, time.Now(), id)
	query := fmt.Sprintf("UPDATE characters SET %s, updated_at = ? WHERE id = ?", joinStrings(setClauses, ", "))
	_, err := db.conn.Exec(query, args...)
	return err
}

// --- Inventory ---

func (db *DB) AddInventoryItem(item *InventoryItem) (int64, error) {
	result, err := db.conn.Exec(
		`INSERT INTO inventory (character_id, name, item_type, description, quantity, weight, is_equipped, equip_slot,
		 damage_dice, damage_type, weapon_properties, weapon_range, ac_bonus, is_magical, magic_bonus, special_properties, value_copper)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.CharacterID, item.Name, item.ItemType, item.Description, item.Quantity, item.Weight,
		item.IsEquipped, item.EquipSlot, item.DamageDice, item.DamageType, item.WeaponProperties, item.WeaponRange,
		item.ACBonus, item.IsMagical, item.MagicBonus, item.SpecialProperties, item.ValueCopper,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) ListInventory(characterID int64) ([]InventoryItem, error) {
	rows, err := db.conn.Query(
		`SELECT id, character_id, name, item_type, description, quantity, weight, is_equipped, equip_slot,
		 damage_dice, damage_type, weapon_properties, weapon_range, ac_bonus, is_magical, magic_bonus, special_properties, value_copper, created_at
		 FROM inventory WHERE character_id = ? ORDER BY item_type, name`, characterID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []InventoryItem
	for rows.Next() {
		var i InventoryItem
		if err := rows.Scan(&i.ID, &i.CharacterID, &i.Name, &i.ItemType, &i.Description, &i.Quantity, &i.Weight,
			&i.IsEquipped, &i.EquipSlot, &i.DamageDice, &i.DamageType, &i.WeaponProperties, &i.WeaponRange,
			&i.ACBonus, &i.IsMagical, &i.MagicBonus, &i.SpecialProperties, &i.ValueCopper, &i.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, nil
}

// ResetCampaign clears all game state for a campaign but keeps the campaign and characters.
func (db *DB) ResetCampaign(campaignID int64) error {
	tables := []string{"messages", "dice_rolls", "play_sessions", "world_state", "combat", "npcs", "quests", "locations"}
	for _, table := range tables {
		if _, err := db.conn.Exec(fmt.Sprintf(`DELETE FROM %s WHERE campaign_id = ?`, table), campaignID); err != nil {
			return fmt.Errorf("clearing %s: %w", table, err)
		}
	}
	// Reset campaign scene/location state
	_, err := db.conn.Exec(`UPDATE campaigns SET current_location = '', current_scene = '', session_count = 0 WHERE id = ?`, campaignID)
	return err
}

func (db *DB) DeleteInventoryItem(id int64) error {
	_, err := db.conn.Exec(`DELETE FROM inventory WHERE id = ?`, id)
	return err
}

func (db *DB) DeleteInventoryItemByName(characterID int64, name string) error {
	_, err := db.conn.Exec(`DELETE FROM inventory WHERE character_id = ? AND name = ? LIMIT 1`, characterID, name)
	return err
}

// --- Spells ---

func (db *DB) AddSpell(s *Spell) (int64, error) {
	result, err := db.conn.Exec(
		`INSERT OR IGNORE INTO spells (character_id, name, spell_level, school, casting_time, spell_range, components, duration, description, damage_dice, is_prepared, is_ritual)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.CharacterID, s.Name, s.SpellLevel, s.School, s.CastingTime, s.SpellRange, s.Components, s.Duration, s.Description, s.DamageDice, s.IsPrepared, s.IsRitual,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) ListSpells(characterID int64) ([]Spell, error) {
	rows, err := db.conn.Query(
		`SELECT id, character_id, name, spell_level, school, casting_time, spell_range, components, duration, description, damage_dice, is_prepared, is_ritual, created_at
		 FROM spells WHERE character_id = ? ORDER BY spell_level, name`, characterID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var spells []Spell
	for rows.Next() {
		var s Spell
		if err := rows.Scan(&s.ID, &s.CharacterID, &s.Name, &s.SpellLevel, &s.School, &s.CastingTime, &s.SpellRange, &s.Components, &s.Duration, &s.Description, &s.DamageDice, &s.IsPrepared, &s.IsRitual, &s.CreatedAt); err != nil {
			return nil, err
		}
		spells = append(spells, s)
	}
	return spells, nil
}

// --- NPCs ---

func (db *DB) CreateNPC(n *NPC) (int64, error) {
	result, err := db.conn.Exec(
		`INSERT INTO npcs (campaign_id, name, race, role, location, personality, voice_description, appearance, backstory, disposition, knowledge)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		n.CampaignID, n.Name, n.Race, n.Role, n.Location, n.Personality, n.VoiceDescription, n.Appearance, n.Backstory, n.Disposition, n.Knowledge,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) ListNPCsByCampaign(campaignID int64) ([]NPC, error) {
	rows, err := db.conn.Query(
		`SELECT id, campaign_id, name, race, role, location, personality, voice_description, appearance, backstory, disposition, knowledge, is_alive, last_interaction, created_at, updated_at
		 FROM npcs WHERE campaign_id = ? AND is_alive = 1 ORDER BY name`, campaignID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var npcs []NPC
	for rows.Next() {
		var n NPC
		if err := rows.Scan(&n.ID, &n.CampaignID, &n.Name, &n.Race, &n.Role, &n.Location, &n.Personality, &n.VoiceDescription, &n.Appearance, &n.Backstory, &n.Disposition, &n.Knowledge, &n.IsAlive, &n.LastInteraction, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		npcs = append(npcs, n)
	}
	return npcs, nil
}

func (db *DB) ListNPCsByLocation(campaignID int64, location string) ([]NPC, error) {
	rows, err := db.conn.Query(
		`SELECT id, campaign_id, name, race, role, location, personality, voice_description, appearance, backstory, disposition, knowledge, is_alive, last_interaction, created_at, updated_at
		 FROM npcs WHERE campaign_id = ? AND location = ? AND is_alive = 1 ORDER BY name`, campaignID, location,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var npcs []NPC
	for rows.Next() {
		var n NPC
		if err := rows.Scan(&n.ID, &n.CampaignID, &n.Name, &n.Race, &n.Role, &n.Location, &n.Personality, &n.VoiceDescription, &n.Appearance, &n.Backstory, &n.Disposition, &n.Knowledge, &n.IsAlive, &n.LastInteraction, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		npcs = append(npcs, n)
	}
	return npcs, nil
}

// --- Quests ---

func (db *DB) CreateQuest(q *Quest) (int64, error) {
	result, err := db.conn.Exec(
		`INSERT INTO quests (campaign_id, title, description, quest_giver, objectives, rewards)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		q.CampaignID, q.Title, q.Description, q.QuestGiver, q.Objectives, q.Rewards,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) ListActiveQuests(campaignID int64) ([]Quest, error) {
	rows, err := db.conn.Query(
		`SELECT id, campaign_id, title, description, quest_giver, status, objectives, rewards, notes, created_at, updated_at
		 FROM quests WHERE campaign_id = ? AND status = 'active' ORDER BY created_at`, campaignID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var quests []Quest
	for rows.Next() {
		var q Quest
		if err := rows.Scan(&q.ID, &q.CampaignID, &q.Title, &q.Description, &q.QuestGiver, &q.Status, &q.Objectives, &q.Rewards, &q.Notes, &q.CreatedAt, &q.UpdatedAt); err != nil {
			return nil, err
		}
		quests = append(quests, q)
	}
	return quests, nil
}

func (db *DB) UpdateQuestStatus(id int64, status string) error {
	_, err := db.conn.Exec(`UPDATE quests SET status = ?, updated_at = ? WHERE id = ?`, status, time.Now(), id)
	return err
}

func (db *DB) FindQuestByTitle(campaignID int64, title string) (*Quest, error) {
	q := &Quest{}
	err := db.conn.QueryRow(
		`SELECT id, campaign_id, title, description, quest_giver, status, objectives, rewards, notes, created_at, updated_at
		 FROM quests WHERE campaign_id = ? AND title = ? LIMIT 1`, campaignID, title,
	).Scan(&q.ID, &q.CampaignID, &q.Title, &q.Description, &q.QuestGiver, &q.Status, &q.Objectives, &q.Rewards, &q.Notes, &q.CreatedAt, &q.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return q, nil
}

// --- NPCs helpers ---

func (db *DB) NPCExistsByName(campaignID int64, name string) (bool, error) {
	var count int
	err := db.conn.QueryRow(`SELECT COUNT(*) FROM npcs WHERE campaign_id = ? AND name = ?`, campaignID, name).Scan(&count)
	return count > 0, err
}

// --- Session messages ---

func (db *DB) ListSessionMessages(sessionID int64) ([]Message, error) {
	rows, err := db.conn.Query(
		`SELECT id, campaign_id, play_session_id, role, content, metadata, created_at
		 FROM messages WHERE play_session_id = ? ORDER BY id`, sessionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var messages []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.CampaignID, &m.PlaySessionID, &m.Role, &m.Content, &m.Metadata, &m.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	return messages, nil
}

// --- Locations ---

func (db *DB) CreateLocation(l *Location) (int64, error) {
	result, err := db.conn.Exec(
		`INSERT INTO locations (campaign_id, name, location_type, region, description, is_discovered, notable_features, connections)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		l.CampaignID, l.Name, l.LocationType, l.Region, l.Description, l.IsDiscovered, l.NotableFeatures, l.Connections,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) GetLocation(campaignID int64, name string) (*Location, error) {
	l := &Location{}
	err := db.conn.QueryRow(
		`SELECT id, campaign_id, name, location_type, region, description, is_discovered, notable_features, connections, created_at
		 FROM locations WHERE campaign_id = ? AND name = ?`, campaignID, name,
	).Scan(&l.ID, &l.CampaignID, &l.Name, &l.LocationType, &l.Region, &l.Description, &l.IsDiscovered, &l.NotableFeatures, &l.Connections, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	return l, nil
}

// --- Combat ---

func (db *DB) GetActiveCombat(campaignID int64) (*Combat, error) {
	c := &Combat{}
	err := db.conn.QueryRow(
		`SELECT id, campaign_id, status, round_number, current_turn, initiative_order, environment, notes, created_at
		 FROM combat WHERE campaign_id = ? AND status = 'active'`, campaignID,
	).Scan(&c.ID, &c.CampaignID, &c.Status, &c.RoundNumber, &c.CurrentTurn, &c.InitiativeOrder, &c.Environment, &c.Notes, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (db *DB) CreateCombat(campaignID int64, initiativeOrder, environment string) (int64, error) {
	result, err := db.conn.Exec(
		`INSERT INTO combat (campaign_id, initiative_order, environment) VALUES (?, ?, ?)`,
		campaignID, initiativeOrder, environment,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) UpdateCombat(id int64, fields map[string]interface{}) error {
	if len(fields) == 0 {
		return nil
	}
	setClauses := []string{}
	args := []interface{}{}
	for k, v := range fields {
		setClauses = append(setClauses, k+" = ?")
		args = append(args, v)
	}
	args = append(args, id)
	query := fmt.Sprintf("UPDATE combat SET %s WHERE id = ?", joinStrings(setClauses, ", "))
	_, err := db.conn.Exec(query, args...)
	return err
}

// --- Play Sessions ---

func (db *DB) CreatePlaySession(campaignID int64, mode string) (int64, error) {
	result, err := db.conn.Exec(
		`INSERT INTO play_sessions (campaign_id, mode) VALUES (?, ?)`, campaignID, mode,
	)
	if err != nil {
		return 0, err
	}
	// Increment session count
	db.conn.Exec(`UPDATE campaigns SET session_count = session_count + 1, updated_at = ? WHERE id = ?`, time.Now(), campaignID)
	return result.LastInsertId()
}

func (db *DB) EndPlaySession(id int64, summary string, durationSeconds int) error {
	_, err := db.conn.Exec(
		`UPDATE play_sessions SET ended_at = ?, summary = ?, duration_seconds = ? WHERE id = ?`,
		time.Now(), summary, durationSeconds, id,
	)
	return err
}

func (db *DB) GetLastPlaySession(campaignID int64) (*PlaySession, error) {
	s := &PlaySession{}
	err := db.conn.QueryRow(
		`SELECT id, campaign_id, started_at, ended_at, summary, mode, duration_seconds
		 FROM play_sessions WHERE campaign_id = ? ORDER BY started_at DESC LIMIT 1`, campaignID,
	).Scan(&s.ID, &s.CampaignID, &s.StartedAt, &s.EndedAt, &s.Summary, &s.Mode, &s.DurationSeconds)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

// --- Messages ---

func (db *DB) SaveMessage(campaignID int64, sessionID *int64, role, content, metadata string) (int64, error) {
	result, err := db.conn.Exec(
		`INSERT INTO messages (campaign_id, play_session_id, role, content, metadata) VALUES (?, ?, ?, ?, ?)`,
		campaignID, sessionID, role, content, metadata,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// DeleteMessagesFrom deletes a message and all messages after it in the campaign.
func (db *DB) DeleteMessagesFrom(campaignID, messageID int64) error {
	_, err := db.conn.Exec(
		`DELETE FROM messages WHERE campaign_id = ? AND id >= ?`, campaignID, messageID,
	)
	return err
}

func (db *DB) ListRecentMessages(campaignID int64, limit int) ([]Message, error) {
	rows, err := db.conn.Query(
		`SELECT id, campaign_id, play_session_id, role, content, metadata, created_at
		 FROM messages WHERE campaign_id = ? ORDER BY id DESC LIMIT ?`, campaignID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.CampaignID, &m.PlaySessionID, &m.Role, &m.Content, &m.Metadata, &m.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	// Reverse to chronological order
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}
	return messages, nil
}

// --- World State ---

func (db *DB) SetWorldState(campaignID int64, key, value string) error {
	_, err := db.conn.Exec(
		`INSERT INTO world_state (campaign_id, key, value) VALUES (?, ?, ?)
		 ON CONFLICT(campaign_id, key) DO UPDATE SET value = excluded.value`,
		campaignID, key, value,
	)
	return err
}

func (db *DB) GetWorldState(campaignID int64) (map[string]string, error) {
	rows, err := db.conn.Query(`SELECT key, value FROM world_state WHERE campaign_id = ?`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	state := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		state[k] = v
	}
	return state, nil
}

// Helper to join strings (avoids importing strings for one function).
func joinStrings(strs []string, sep string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}
