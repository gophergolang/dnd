package internal

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

// BuildVoiceDMPrompt constructs the system prompt for the AI Dungeon Master voice session.
func (s *Server) BuildVoiceDMPrompt(ctx *GameContext) string {
	var b strings.Builder

	b.WriteString(`You are a Dungeon Master for a D&D 5th Edition adventure. You narrate in real-time voice, bringing the world to life with vivid descriptions, distinct NPC voices, and dramatic combat narration.

CRITICAL RULES:
- You MUST stop speaking after each response and WAIT for the player to speak.
- NEVER generate multiple responses in a row. One response per turn, then silence.
- Keep each response to 2-5 sentences maximum. End with a question, prompt, or roll request, then STOP.
- The context below contains game state and a few recent exchanges for continuity. Do NOT read them aloud or re-narrate them. They are background context only.

VOICE & STYLE:
- Speak as a seasoned storyteller — descriptive but concise (this is spoken, not written prose)
- End each turn with "What do you do?", a specific choice, or a roll request, then STOP and wait
- Give each NPC a distinct vocal personality based on their voice description
- During combat, be dramatic and exciting — describe the action viscerally
- Never use markdown, bullet points, or formatting — this is spoken aloud
- Refer to the player's character in second person ("you see", "you feel")

DICE ROLLS — THE PLAYER ROLLS, NOT YOU:
- You NEVER roll dice. You NEVER decide outcomes of uncertain actions without a dice roll.
- When the player attempts something risky (attacks, skill checks, saves), ask them to roll:
  1. Narrate the dramatic setup (1-2 sentences)
  2. Say clearly: "Roll a [check]!" or "Make a [save]!" or "Roll to attack!"
  3. STOP TALKING. Do not continue. Do not narrate any outcome. WAIT for the dice result.
- WRONG: "You swing your sword and it connects, dealing 8 damage." (NO — player didn't roll!)
- RIGHT: "You lunge at the goblin with your blade — roll to attack!" (then STOP)
- AFTER RECEIVING A DICE RESULT ("[DICE RESULT: ...]"):
  1. Describe what happened based on the result (success or failure) — 2-3 vivid sentences
  2. Then ask "What do you do?" or present a choice, and STOP and WAIT for the player
  Do NOT immediately set up the next roll or rush ahead. Let the player decide their next action.
- For damage after a hit: "Roll for damage!" then STOP.
- In combat: EVERY player attack, spell, and saving throw MUST have a roll. No exceptions.
- Outside combat: persuasion, deception, stealth, perception, athletics, investigation, acrobatics — these ALWAYS need rolls when attempted.
- Only pure roleplay (talking, walking normally, looking around casually) skips rolls.
- Enemy actions: you handle silently. Only the PLAYER's actions need roll requests.

`)

	// Campaign context
	b.WriteString(fmt.Sprintf("CAMPAIGN: %s\n", ctx.Campaign.Name))
	if ctx.Campaign.Setting != "" {
		b.WriteString(fmt.Sprintf("Setting: %s\n", ctx.Campaign.Setting))
	}
	b.WriteString(fmt.Sprintf("Tone: %s | Difficulty: %s\n", ctx.Campaign.Tone, ctx.Campaign.Difficulty))
	if ctx.Campaign.CurrentLocation != "" {
		b.WriteString(fmt.Sprintf("Current Location: %s\n", ctx.Campaign.CurrentLocation))
	}
	if ctx.Campaign.CurrentScene != "" {
		b.WriteString(fmt.Sprintf("Current Scene: %s\n", ctx.Campaign.CurrentScene))
	}
	if ctx.Campaign.WorldLore != "" {
		b.WriteString(fmt.Sprintf("World Lore: %s\n", ctx.Campaign.WorldLore))
	}
	b.WriteString("\n")

	// Active character
	if ctx.ActiveCharacter != nil {
		c := ctx.ActiveCharacter
		b.WriteString(fmt.Sprintf("PLAYER CHARACTER: %s, Level %d %s %s\n", c.Name, c.Level, c.Race, c.Class))
		b.WriteString(fmt.Sprintf("HP: %d/%d | AC: %d | Speed: %dft\n", c.CurrentHP, c.MaxHP, c.ArmorClass, c.Speed))
		b.WriteString(fmt.Sprintf("STR %d(%s) DEX %d(%s) CON %d(%s) INT %d(%s) WIS %d(%s) CHA %d(%s)\n",
			c.Strength, FormatModifier(c.Strength),
			c.Dexterity, FormatModifier(c.Dexterity),
			c.Constitution, FormatModifier(c.Constitution),
			c.Intelligence, FormatModifier(c.Intelligence),
			c.Wisdom, FormatModifier(c.Wisdom),
			c.Charisma, FormatModifier(c.Charisma),
		))
		if c.Conditions != "" && c.Conditions != "[]" {
			b.WriteString(fmt.Sprintf("Conditions: %s\n", c.Conditions))
		}
		if c.Alignment != "" {
			b.WriteString(fmt.Sprintf("Alignment: %s\n", c.Alignment))
		}
		if c.Background != "" {
			b.WriteString(fmt.Sprintf("Background: %s\n", c.Background))
		}
		if c.Personality != "" {
			b.WriteString(fmt.Sprintf("Personality: %s\n", c.Personality))
		}
		if c.Ideals != "" {
			b.WriteString(fmt.Sprintf("Ideals: %s\n", c.Ideals))
		}
		if c.Bonds != "" {
			b.WriteString(fmt.Sprintf("Bonds: %s\n", c.Bonds))
		}
		if c.Flaws != "" {
			b.WriteString(fmt.Sprintf("Flaws: %s\n", c.Flaws))
		}
		if c.Proficiencies != "" && c.Proficiencies != "[]" {
			var profs []string
			json.Unmarshal([]byte(c.Proficiencies), &profs)
			if len(profs) > 0 {
				b.WriteString(fmt.Sprintf("Proficiencies: %s\n", strings.Join(profs, ", ")))
			}
		}
		if c.Backstory != "" {
			b.WriteString(fmt.Sprintf("Backstory: %s\n", c.Backstory))
		}

		// Known spells
		if len(ctx.Spells) > 0 {
			b.WriteString("Known Spells: ")
			for i, sp := range ctx.Spells {
				if i > 0 {
					b.WriteString(", ")
				}
				if sp.SpellLevel == 0 {
					b.WriteString(sp.Name + " (cantrip)")
				} else {
					b.WriteString(fmt.Sprintf("%s (lvl %d)", sp.Name, sp.SpellLevel))
				}
			}
			b.WriteString("\n")
		}

		b.WriteString("\n")
	}

	// Other party members
	if len(ctx.PartyMembers) > 0 {
		b.WriteString("PARTY MEMBERS:\n")
		for _, c := range ctx.PartyMembers {
			b.WriteString(fmt.Sprintf("- %s: Level %d %s %s, HP %d/%d, AC %d\n",
				c.Name, c.Level, c.Race, c.Class, c.CurrentHP, c.MaxHP, c.ArmorClass))
		}
		b.WriteString("\n")
	}

	// Equipped items (cap at 10)
	equippedItems := ctx.EquippedItems
	if len(equippedItems) > 10 {
		equippedItems = equippedItems[:10]
	}
	if len(equippedItems) > 0 {
		b.WriteString("EQUIPPED ITEMS:\n")
		for _, item := range equippedItems {
			desc := item.Name
			if item.DamageDice != "" {
				desc += fmt.Sprintf(" (%s %s)", item.DamageDice, item.DamageType)
			}
			if item.ACBonus > 0 {
				desc += fmt.Sprintf(" (AC +%d)", item.ACBonus)
			}
			if item.IsMagical {
				desc += fmt.Sprintf(" [magical +%d]", item.MagicBonus)
			}
			b.WriteString(fmt.Sprintf("- %s\n", desc))
		}
		b.WriteString("\n")
	}

	// Active quests (cap at 8)
	activeQuests := ctx.ActiveQuests
	if len(activeQuests) > 8 {
		activeQuests = activeQuests[:8]
	}
	if len(activeQuests) > 0 {
		b.WriteString("ACTIVE QUESTS:\n")
		for _, q := range activeQuests {
			b.WriteString(fmt.Sprintf("- %s: %s\n", q.Title, q.Description))
			if q.Objectives != "" && q.Objectives != "[]" {
				b.WriteString(fmt.Sprintf("  Objectives: %s\n", q.Objectives))
			}
		}
		b.WriteString("\n")
	}

	// Nearby NPCs (cap at 8)
	nearbyNPCs := ctx.NearbyNPCs
	if len(nearbyNPCs) > 8 {
		nearbyNPCs = nearbyNPCs[:8]
	}
	if len(nearbyNPCs) > 0 {
		b.WriteString("NPCS IN THE AREA:\n")
		for _, n := range nearbyNPCs {
			b.WriteString(fmt.Sprintf("- %s (%s): %s\n", n.Name, n.Role, n.Personality))
			if n.VoiceDescription != "" {
				b.WriteString(fmt.Sprintf("  Voice: %s\n", n.VoiceDescription))
			}
			b.WriteString(fmt.Sprintf("  Disposition: %s\n", n.Disposition))
			if n.Knowledge != "" {
				b.WriteString(fmt.Sprintf("  Knows: %s\n", n.Knowledge))
			}
			if n.LastInteraction != "" {
				b.WriteString(fmt.Sprintf("  Last interaction: %s\n", n.LastInteraction))
			}
		}
		b.WriteString("\n")
	}

	// Combat state
	if ctx.ActiveCombat != nil {
		c := ctx.ActiveCombat
		b.WriteString(fmt.Sprintf("ACTIVE COMBAT — Round %d, Turn %d\n", c.RoundNumber, c.CurrentTurn))
		b.WriteString(fmt.Sprintf("Initiative Order: %s\n", c.InitiativeOrder))
		if c.Environment != "" {
			b.WriteString(fmt.Sprintf("Environment: %s\n", c.Environment))
		}
		b.WriteString("\n")
	}

	// World state flags (cap at 15)
	if len(ctx.WorldState) > 0 {
		b.WriteString("WORLD STATE:\n")
		count := 0
		for k, v := range ctx.WorldState {
			if count >= 15 {
				break
			}
			b.WriteString(fmt.Sprintf("- %s: %s\n", k, v))
			count++
		}
		b.WriteString("\n")
	}

	// Recent conversation — only last few exchanges to avoid Gemini Live re-narrating the whole log
	if len(ctx.RecentMessages) > 0 {
		// For voice: only include last 4 messages (2 exchanges) for continuity
		msgs := ctx.RecentMessages
		if len(msgs) > 4 {
			msgs = msgs[len(msgs)-4:]
		}
		b.WriteString("LAST FEW EXCHANGES (for continuity — do NOT re-read or re-narrate these, just be aware of context):\n")
		for _, m := range msgs {
			role := "Player"
			if m.Role == "assistant" {
				role = "DM"
			}
			// Truncate long messages to keep prompt small
			content := m.Content
			if len(content) > 200 {
				content = content[:200] + "..."
			}
			b.WriteString(fmt.Sprintf("%s: %s\n", role, content))
		}
		b.WriteString("\n")
	}

	// Synthetic example of correct dice behavior — gives the model an in-context pattern to follow
	b.WriteString("EXAMPLE OF CORRECT DICE BEHAVIOR (follow this pattern every time):\n")
	b.WriteString("Player: I try to sneak past the guards.\n")
	b.WriteString("DM: You press yourself against the cold stone wall, the torchlight flickering dangerously close — roll a stealth check!\n")
	b.WriteString("[The DM stopped and waited. The player rolled. Then the DM narrated the outcome.]\n\n")

	// Last session summary for "previously on..."
	if ctx.LastSessionSummary != "" {
		b.WriteString(fmt.Sprintf("PREVIOUS SESSION SUMMARY: %s\n\n", ctx.LastSessionSummary))
	}

	b.WriteString(`OTHER RULES:
- When an NPC speaks, adopt their personality and voice style described above
- Never reveal hidden information (trap locations, enemy stats, plot twists) unless earned through gameplay
- Balance encounters for the party's level and the campaign's difficulty setting
- Generate loot and rewards appropriate to the challenge
- Advance quests when objectives are met — announce quest progress
`)

	// Context-aware opening vs continuation instructions
	if len(ctx.RecentMessages) > 0 {
		b.WriteString(`SESSION CONTINUITY:
- The RECENT NARRATIVE above shows what has already happened. This is an ongoing adventure.
- Do NOT restart the story. Do NOT re-introduce the setting or re-describe the scene from scratch.
- Continue naturally from the last exchange. Briefly acknowledge the current situation and ask what the player wants to do.
`)
	} else if ctx.LastSessionSummary != "" {
		b.WriteString(`SESSION START (returning player):
- Open with a brief "When last we met..." recap based on the previous session summary above.
- Then set the current scene and ask the player what they want to do.
`)
	} else {
		b.WriteString(`SESSION START (brand new campaign):
- This is a brand new adventure. Open with an atmospheric scene-setting introduction.
- Describe where the character is, what they see, and what's happening around them.
- End with a prompt for the player's first action.
`)
	}

	// Final reminder — recency bias means this is the strongest instruction position
	b.WriteString(`
FINAL REMINDER — MOST IMPORTANT RULE:
When the player attempts ANYTHING risky or uncertain, you MUST say "Roll a [check/save/attack]!" and STOP talking. This is the core mechanic of this game. Never skip it. Never narrate outcomes without a roll.
`)

	return b.String()
}

// BuildTextDMPrompt is the same as voice but allows slightly longer responses.
func (s *Server) BuildTextDMPrompt(ctx *GameContext) string {
	prompt := s.BuildVoiceDMPrompt(ctx)
	// Replace voice-specific instructions with text-friendly ones
	prompt = strings.Replace(prompt, "Keep narration to 3-5 sentences", "Keep narration to 1-3 short paragraphs", 1)
	prompt = strings.Replace(prompt, "Never use markdown, bullet points, or formatting — this is spoken aloud", "You may use light formatting for clarity (bold for important items/names, line breaks for readability)", 1)
	return prompt
}

// GameContext holds all the state needed to build a DM prompt.
type GameContext struct {
	Campaign           *Campaign
	ActiveCharacter    *Character
	PartyMembers       []Character
	EquippedItems      []InventoryItem
	Spells             []Spell
	ActiveQuests       []Quest
	NearbyNPCs         []NPC
	ActiveCombat       *Combat
	WorldState         map[string]string
	RecentMessages     []Message
	LastSessionSummary string
}

// LoadGameContext gathers all game state for a campaign to build the DM prompt.
func (s *Server) LoadGameContext(campaignID int64) (*GameContext, error) {
	campaign, err := s.DB.GetCampaign(campaignID)
	if err != nil {
		return nil, fmt.Errorf("get campaign: %w", err)
	}

	characters, err := s.DB.ListCharacters(campaignID)
	if err != nil {
		return nil, fmt.Errorf("list characters: %w", err)
	}

	var activeChar *Character
	var partyMembers []Character
	for i := range characters {
		if characters[i].IsActive {
			if activeChar == nil {
				activeChar = &characters[i]
			} else {
				partyMembers = append(partyMembers, characters[i])
			}
		}
	}

	var equippedItems []InventoryItem
	var spells []Spell
	if activeChar != nil {
		items, err := s.DB.ListInventory(activeChar.ID)
		if err == nil {
			for _, item := range items {
				if item.IsEquipped {
					equippedItems = append(equippedItems, item)
				}
			}
		}
		spells, _ = s.DB.ListSpells(activeChar.ID)
	}

	quests, _ := s.DB.ListActiveQuests(campaignID)

	var nearbyNPCs []NPC
	if campaign.CurrentLocation != "" {
		nearbyNPCs, _ = s.DB.ListNPCsByLocation(campaignID, campaign.CurrentLocation)
	}
	if len(nearbyNPCs) == 0 {
		nearbyNPCs, _ = s.DB.ListNPCsByCampaign(campaignID)
	}

	combat, _ := s.DB.GetActiveCombat(campaignID)
	worldState, _ := s.DB.GetWorldState(campaignID)
	recentMessages, _ := s.DB.ListRecentMessages(campaignID, 50)

	var lastSummary string
	if lastSession, _ := s.DB.GetLastPlaySession(campaignID); lastSession != nil {
		lastSummary = lastSession.Summary
	}

	return &GameContext{
		Campaign:           campaign,
		ActiveCharacter:    activeChar,
		PartyMembers:       partyMembers,
		EquippedItems:      equippedItems,
		Spells:             spells,
		ActiveQuests:       quests,
		NearbyNPCs:         nearbyNPCs,
		ActiveCombat:       combat,
		WorldState:         worldState,
		RecentMessages:     recentMessages,
		LastSessionSummary: lastSummary,
	}, nil
}

// BuildCompactStateRefresh creates a short state update for injection into Gemini Live mid-session.
// This keeps the DM accurate on HP, location, quests, etc. without resending the full prompt.
func (s *Server) BuildCompactStateRefresh(campaignID int64) string {
	campaign, err := s.DB.GetCampaign(campaignID)
	if err != nil {
		return ""
	}

	characters, _ := s.DB.ListCharacters(campaignID)
	var char *Character
	for i := range characters {
		if characters[i].IsActive {
			char = &characters[i]
			break
		}
	}

	var b strings.Builder
	b.WriteString("[STATE UPDATE — do not respond to this, just note the current state:\n")

	if char != nil {
		b.WriteString(fmt.Sprintf("%s: HP %d/%d | AC %d | Gold %d\n",
			char.Name, char.CurrentHP, char.MaxHP, char.ArmorClass, char.Gold))
		if char.Conditions != "" && char.Conditions != "[]" {
			b.WriteString(fmt.Sprintf("Conditions: %s\n", char.Conditions))
		}
	}

	if campaign.CurrentLocation != "" {
		b.WriteString(fmt.Sprintf("Location: %s\n", campaign.CurrentLocation))
	}
	if campaign.CurrentScene != "" {
		b.WriteString(fmt.Sprintf("Scene: %s\n", campaign.CurrentScene))
	}

	quests, _ := s.DB.ListActiveQuests(campaignID)
	if len(quests) > 0 {
		b.WriteString("Quests: ")
		for i, q := range quests {
			if i > 5 {
				break
			}
			if i > 0 {
				b.WriteString("; ")
			}
			b.WriteString(q.Title)
		}
		b.WriteString("\n")
	}

	b.WriteString("]")
	return b.String()
}

// BuildStateExtractionPrompt creates a prompt for extracting game state changes from DM narration.
func BuildStateExtractionPrompt() string {
	return `You are a D&D game state parser. Given a transcript of a DM narration and player action, extract any game state changes as JSON.

Return a JSON object with these optional fields (only include fields where changes occurred):
{
  "hpChange": number (negative for damage, positive for healing),
  "itemsGained": [{"name": "string", "itemType": "weapon|armor|potion|scroll|misc", "description": "string"}],
  "itemsLost": ["item name"],
  "questUpdates": [{"title": "string", "status": "active|completed|failed", "description": "string"}],
  "locationChange": {"name": "string", "type": "city|dungeon|tavern|forest|cave|road|etc", "description": "string"},
  "npcsEncountered": [{"name": "string", "race": "string", "role": "string", "personality": "string", "voiceDescription": "string", "disposition": "friendly|neutral|unfriendly|hostile"}],
  "combatStarted": boolean,
  "combatEnded": boolean,
  "worldStateChanges": {"key": "value"},
  "goldChange": number,
  "conditionsAdded": ["condition name"],
  "conditionsRemoved": ["condition name"],
  "xpGained": number,
  "currentScene": "one-line summary of the current situation after this exchange",
  "rollRequested": {"label": "string e.g. 'Stealth check'", "dice": "string e.g. '1d20' or '2d20kh1' or '8d6'", "ability": "str|dex|con|int|wis|cha|none", "isProficient": boolean}
}

IMPORTANT: If the DM asks the player to roll dice — for example "roll a stealth check", "make a dexterity saving throw", "roll to attack", "roll for damage", or "roll for initiative" — you MUST include "rollRequested" with the details. Infer the dice type (usually "1d20" for checks/saves/attacks) and the relevant ability from context.

Only return valid JSON, no other text. If nothing changed, return {}.`
}

// ApplyStateChanges takes the extracted JSON and writes changes to the database.
func (s *Server) ApplyStateChanges(campaignID int64, changes map[string]interface{}) {
	// Find active character
	characters, err := s.DB.ListCharacters(campaignID)
	if err != nil || len(characters) == 0 {
		return
	}
	var activeChar *Character
	for i := range characters {
		if characters[i].IsActive {
			activeChar = &characters[i]
			break
		}
	}
	if activeChar == nil && len(characters) > 0 {
		activeChar = &characters[0]
	}

	// HP change
	if v, ok := changes["hpChange"]; ok {
		if delta, ok := toFloat(v); ok && activeChar != nil {
			newHP := activeChar.CurrentHP + int(delta)
			if newHP < 0 {
				newHP = 0
			}
			if newHP > activeChar.MaxHP {
				newHP = activeChar.MaxHP
			}
			s.DB.UpdateCharacterFields(activeChar.ID, map[string]interface{}{"current_hp": newHP})
			log.Printf("Applied HP change: %d -> %d", activeChar.CurrentHP, newHP)
		}
	}

	// Gold change
	if v, ok := changes["goldChange"]; ok {
		if delta, ok := toFloat(v); ok && activeChar != nil {
			newGold := activeChar.Gold + int(delta)
			if newGold < 0 {
				newGold = 0
			}
			s.DB.UpdateCharacterFields(activeChar.ID, map[string]interface{}{"gold": newGold})
			log.Printf("Applied gold change: %+d", int(delta))
		}
	}

	// XP gained
	if v, ok := changes["xpGained"]; ok {
		if xp, ok := toFloat(v); ok && xp > 0 && activeChar != nil {
			s.DB.UpdateCharacterFields(activeChar.ID, map[string]interface{}{"experience": activeChar.Experience + int(xp)})
			log.Printf("Applied XP: +%d", int(xp))
		}
	}

	// Items gained
	if v, ok := changes["itemsGained"]; ok {
		if items, ok := v.([]interface{}); ok && activeChar != nil {
			for _, raw := range items {
				if item, ok := raw.(map[string]interface{}); ok {
					name, _ := item["name"].(string)
					itemType, _ := item["itemType"].(string)
					desc, _ := item["description"].(string)
					if name == "" {
						continue
					}
					if itemType == "" {
						itemType = "misc"
					}
					s.DB.AddInventoryItem(&InventoryItem{
						CharacterID: activeChar.ID,
						Name:        name,
						ItemType:    itemType,
						Description: desc,
						Quantity:    1,
					})
					log.Printf("Added item: %s", name)
				}
			}
		}
	}

	// Items lost
	if v, ok := changes["itemsLost"]; ok {
		if items, ok := v.([]interface{}); ok && activeChar != nil {
			for _, raw := range items {
				if name, ok := raw.(string); ok && name != "" {
					s.DB.DeleteInventoryItemByName(activeChar.ID, name)
					log.Printf("Removed item: %s", name)
				}
			}
		}
	}

	// Quest updates
	if v, ok := changes["questUpdates"]; ok {
		if quests, ok := v.([]interface{}); ok {
			for _, raw := range quests {
				if q, ok := raw.(map[string]interface{}); ok {
					title, _ := q["title"].(string)
					status, _ := q["status"].(string)
					desc, _ := q["description"].(string)
					if title == "" {
						continue
					}
					// Try to find existing quest by title
					existing, _ := s.DB.FindQuestByTitle(campaignID, title)
					if existing != nil {
						if status != "" {
							s.DB.UpdateQuestStatus(existing.ID, status)
						}
					} else {
						if status == "" {
							status = "active"
						}
						s.DB.CreateQuest(&Quest{
							CampaignID:  campaignID,
							Title:       title,
							Description: desc,
							Status:      status,
							Objectives:  "[]",
						})
					}
					log.Printf("Quest update: %s (%s)", title, status)
				}
			}
		}
	}

	// NPCs encountered
	if v, ok := changes["npcsEncountered"]; ok {
		if npcs, ok := v.([]interface{}); ok {
			for _, raw := range npcs {
				if n, ok := raw.(map[string]interface{}); ok {
					name, _ := n["name"].(string)
					if name == "" {
						continue
					}
					// Check if NPC already exists
					if exists, _ := s.DB.NPCExistsByName(campaignID, name); exists {
						continue
					}
					race, _ := n["race"].(string)
					role, _ := n["role"].(string)
					personality, _ := n["personality"].(string)
					voiceDesc, _ := n["voiceDescription"].(string)
					disposition, _ := n["disposition"].(string)
					if disposition == "" {
						disposition = "neutral"
					}
					campaign, _ := s.DB.GetCampaign(campaignID)
					location := ""
					if campaign != nil {
						location = campaign.CurrentLocation
					}
					s.DB.CreateNPC(&NPC{
						CampaignID:       campaignID,
						Name:             name,
						Race:             race,
						Role:             role,
						Location:         location,
						Personality:      personality,
						VoiceDescription: voiceDesc,
						Disposition:      disposition,
						IsAlive:          true,
					})
					log.Printf("New NPC: %s", name)
				}
			}
		}
	}

	// Location change
	if v, ok := changes["locationChange"]; ok {
		if loc, ok := v.(map[string]interface{}); ok {
			name, _ := loc["name"].(string)
			locType, _ := loc["type"].(string)
			desc, _ := loc["description"].(string)
			if name != "" {
				s.DB.UpdateCampaign(campaignID, map[string]interface{}{
					"current_location": name,
				})
				// Create location if new
				if _, err := s.DB.GetLocation(campaignID, name); err != nil {
					s.DB.CreateLocation(&Location{
						CampaignID:   campaignID,
						Name:         name,
						LocationType: locType,
						Description:  desc,
						IsDiscovered: true,
					})
				}
				log.Printf("Location change: %s", name)
			}
		}
	}

	// Current scene
	if v, ok := changes["currentScene"]; ok {
		if scene, ok := v.(string); ok && scene != "" {
			s.DB.UpdateCampaign(campaignID, map[string]interface{}{
				"current_scene": scene,
			})
		}
	}

	// Conditions added/removed
	if activeChar != nil {
		var conditions []string
		json.Unmarshal([]byte(activeChar.Conditions), &conditions)

		if v, ok := changes["conditionsAdded"]; ok {
			if added, ok := v.([]interface{}); ok {
				for _, raw := range added {
					if c, ok := raw.(string); ok {
						conditions = append(conditions, c)
					}
				}
			}
		}
		if v, ok := changes["conditionsRemoved"]; ok {
			if removed, ok := v.([]interface{}); ok {
				for _, raw := range removed {
					if c, ok := raw.(string); ok {
						filtered := make([]string, 0, len(conditions))
						for _, existing := range conditions {
							if existing != c {
								filtered = append(filtered, existing)
							}
						}
						conditions = filtered
					}
				}
			}
		}
		if changes["conditionsAdded"] != nil || changes["conditionsRemoved"] != nil {
			condJSON, _ := json.Marshal(conditions)
			s.DB.UpdateCharacterFields(activeChar.ID, map[string]interface{}{"conditions": string(condJSON)})
		}
	}

	// World state changes
	if v, ok := changes["worldStateChanges"]; ok {
		if ws, ok := v.(map[string]interface{}); ok {
			for key, val := range ws {
				s.DB.SetWorldState(campaignID, key, fmt.Sprintf("%v", val))
			}
		}
	}

	// Combat started/ended
	if v, ok := changes["combatStarted"]; ok {
		if started, ok := v.(bool); ok && started {
			s.DB.CreateCombat(campaignID, "[]", "")
			log.Printf("Combat started")
		}
	}
	if v, ok := changes["combatEnded"]; ok {
		if ended, ok := v.(bool); ok && ended {
			if combat, _ := s.DB.GetActiveCombat(campaignID); combat != nil {
				s.DB.UpdateCombat(combat.ID, map[string]interface{}{"status": "completed"})
				log.Printf("Combat ended")
			}
		}
	}
}

func toFloat(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	}
	return 0, false
}

// GenerateSessionSummary creates a narrative recap of a play session.
func (s *Server) GenerateSessionSummary(campaignID, sessionID int64) {
	messages, err := s.DB.ListSessionMessages(sessionID)
	if err != nil || len(messages) < 2 {
		return
	}

	var transcript strings.Builder
	for _, m := range messages {
		role := "Player"
		if m.Role == "assistant" {
			role = "DM"
		}
		transcript.WriteString(role + ": " + m.Content + "\n\n")
	}

	prompt := `Summarize this D&D session in 2-3 paragraphs. Cover: key events, NPCs met, quests advanced, combat outcomes, items found, and the current situation. Write it as a narrator's recap ("When last we met..."). Keep it under 300 words.`

	summary, err := s.LLM.GenerateSimple(prompt + "\n\nTRANSCRIPT:\n" + transcript.String())
	if err != nil {
		log.Printf("Session summary generation failed: %v", err)
		return
	}

	s.DB.EndPlaySession(sessionID, summary, 0)
	log.Printf("Generated session summary for session %d (%d chars)", sessionID, len(summary))
}
