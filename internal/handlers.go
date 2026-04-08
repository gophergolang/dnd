package internal

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Server holds application dependencies.
type Server struct {
	DB         *DB
	LLM        *LLMClient
	VoiceModel string
	BaseURL    string
}

// RegisterRoutes sets up all HTTP routes.
func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	// Auth routes
	mux.HandleFunc("POST /api/auth/magic-link", s.handleMagicLink)
	mux.HandleFunc("GET /api/auth/verify", s.handleVerify)
	mux.HandleFunc("GET /api/auth/me", s.handleAuthMe)

	// Campaign routes
	mux.HandleFunc("POST /api/campaigns", s.handleCreateCampaign)
	mux.HandleFunc("GET /api/campaigns", s.handleListCampaigns)
	mux.HandleFunc("GET /api/campaigns/{id}", s.handleGetCampaign)
	mux.HandleFunc("PUT /api/campaigns/{id}", s.handleUpdateCampaign)

	// Character routes
	mux.HandleFunc("POST /api/campaigns/{id}/characters", s.handleCreateCharacter)
	mux.HandleFunc("GET /api/campaigns/{id}/characters", s.handleListCharacters)
	mux.HandleFunc("GET /api/characters/{id}", s.handleGetCharacter)
	mux.HandleFunc("PUT /api/characters/{id}", s.handleUpdateCharacter)

	// Inventory routes
	mux.HandleFunc("POST /api/characters/{id}/inventory", s.handleAddInventoryItem)
	mux.HandleFunc("GET /api/characters/{id}/inventory", s.handleListInventory)
	mux.HandleFunc("DELETE /api/inventory/{id}", s.handleDeleteInventoryItem)

	// Spell routes
	mux.HandleFunc("POST /api/characters/{id}/spells", s.handleAddSpell)
	mux.HandleFunc("GET /api/characters/{id}/spells", s.handleListSpells)

	// Quest routes
	mux.HandleFunc("GET /api/campaigns/{id}/quests", s.handleListQuests)

	// NPC routes
	mux.HandleFunc("GET /api/campaigns/{id}/npcs", s.handleListNPCs)

	// Dice routes
	mux.HandleFunc("POST /api/campaigns/{id}/roll", s.handleDiceRoll)
	mux.HandleFunc("POST /api/campaigns/{id}/dice-result", s.handleDiceResult)

	// Campaign management
	mux.HandleFunc("POST /api/campaigns/{id}/reset", s.handleResetCampaign)
	mux.HandleFunc("POST /api/campaigns/{id}/delete-messages-from", s.handleDeleteMessagesFrom)

	// Game rules data
	mux.HandleFunc("GET /api/rules/races", s.handleListRaces)
	mux.HandleFunc("GET /api/rules/classes", s.handleListClasses)
	mux.HandleFunc("POST /api/rules/ability-scores", s.handleRollAbilityScores)

	// Chat (text mode)
	mux.HandleFunc("POST /api/campaigns/{id}/message", s.handleSendMessage)
	mux.HandleFunc("POST /api/campaigns/{id}/begin", s.handleBeginSession)
	mux.HandleFunc("GET /api/campaigns/{id}/messages", s.handleGetMessages)

	// Voice WebSocket
	mux.HandleFunc("GET /api/campaigns/{id}/voice", s.handleVoiceSession)

	// Play sessions
	mux.HandleFunc("GET /api/campaigns/{id}/sessions", s.handleListPlaySessions)

	// Reverse proxy to Next.js frontend (port 3000)
	nextjsURL, _ := url.Parse("http://localhost:3000")
	nextProxy := httputil.NewSingleHostReverseProxy(nextjsURL)
	defaultTransport := http.DefaultTransport
	nextProxy.Transport = roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		// Retry on connection refused during cold start (Next.js takes ~2s to boot)
		for i := 0; i < 10; i++ {
			resp, err := defaultTransport.RoundTrip(req)
			if err == nil {
				return resp, nil
			}
			if i < 9 {
				time.Sleep(500 * time.Millisecond)
			}
		}
		return defaultTransport.RoundTrip(req)
	})
	mux.Handle("/", nextProxy)
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func pathID(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(r.PathValue(name), 10, 64)
}

// --- Campaign handlers ---

func (s *Server) handleCreateCampaign(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name       string `json:"name"`
		Setting    string `json:"setting"`
		Tone       string `json:"tone"`
		Difficulty string `json:"difficulty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}
	if req.Name == "" {
		writeError(w, 400, "name is required")
		return
	}
	if req.Tone == "" {
		req.Tone = "classic"
	}
	if req.Difficulty == "" {
		req.Difficulty = "normal"
	}

	id, err := s.DB.CreateCampaign(req.Name, req.Setting, req.Tone, req.Difficulty)
	if err != nil {
		log.Printf("Error creating campaign: %v", err)
		writeError(w, 500, "failed to create campaign")
		return
	}

	campaign, _ := s.DB.GetCampaign(id)
	writeJSON(w, 201, campaign)
}

func (s *Server) handleListCampaigns(w http.ResponseWriter, r *http.Request) {
	campaigns, err := s.DB.ListCampaigns()
	if err != nil {
		writeError(w, 500, "failed to list campaigns")
		return
	}
	if campaigns == nil {
		campaigns = []Campaign{}
	}
	writeJSON(w, 200, campaigns)
}

func (s *Server) handleGetCampaign(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}
	campaign, err := s.DB.GetCampaign(id)
	if err != nil {
		writeError(w, 404, "campaign not found")
		return
	}
	writeJSON(w, 200, campaign)
}

func (s *Server) handleUpdateCampaign(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}
	var fields map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}
	if err := s.DB.UpdateCampaign(id, fields); err != nil {
		writeError(w, 500, "failed to update campaign")
		return
	}
	campaign, _ := s.DB.GetCampaign(id)
	writeJSON(w, 200, campaign)
}

// --- Character handlers ---

func (s *Server) handleCreateCharacter(w http.ResponseWriter, r *http.Request) {
	campaignID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}

	var c Character
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}
	c.CampaignID = campaignID

	if c.Name == "" || c.Race == "" || c.Class == "" {
		writeError(w, 400, "name, race, and class are required")
		return
	}

	// Apply racial bonuses
	if race, ok := Races[c.Race]; ok {
		c.Speed = race.Speed
		c.Strength += race.AbilityBonuses["strength"]
		c.Dexterity += race.AbilityBonuses["dexterity"]
		c.Constitution += race.AbilityBonuses["constitution"]
		c.Intelligence += race.AbilityBonuses["intelligence"]
		c.Wisdom += race.AbilityBonuses["wisdom"]
		c.Charisma += race.AbilityBonuses["charisma"]
		if c.Languages == "" || c.Languages == "[]" {
			langJSON, _ := json.Marshal(race.Languages)
			c.Languages = string(langJSON)
		}
	}

	// Apply class defaults
	if cls, ok := Classes[c.Class]; ok {
		c.HitDice = "1d" + strconv.Itoa(cls.HitDie)
		c.HitDiceRemaining = 1
		if c.MaxHP == 0 {
			c.MaxHP = cls.StartingHP + AbilityModifier(c.Constitution)
			c.CurrentHP = c.MaxHP
		}
		if c.ArmorClass == 0 {
			c.ArmorClass = 10 + AbilityModifier(c.Dexterity)
		}
		c.InitiativeBonus = AbilityModifier(c.Dexterity)
		if c.SavingThrows == "" || c.SavingThrows == "[]" {
			stJSON, _ := json.Marshal(cls.SavingThrows)
			c.SavingThrows = string(stJSON)
		}
	}

	if c.Level == 0 {
		c.Level = 1
	}
	if c.Gold == 0 {
		c.Gold = 10
	}

	id, err := s.DB.CreateCharacter(&c)
	if err != nil {
		log.Printf("Error creating character: %v", err)
		writeError(w, 500, "failed to create character")
		return
	}

	char, _ := s.DB.GetCharacter(id)
	writeJSON(w, 201, char)
}

func (s *Server) handleListCharacters(w http.ResponseWriter, r *http.Request) {
	campaignID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}
	chars, err := s.DB.ListCharacters(campaignID)
	if err != nil {
		writeError(w, 500, "failed to list characters")
		return
	}
	if chars == nil {
		chars = []Character{}
	}
	writeJSON(w, 200, chars)
}

func (s *Server) handleGetCharacter(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid character ID")
		return
	}
	char, err := s.DB.GetCharacter(id)
	if err != nil {
		writeError(w, 404, "character not found")
		return
	}
	writeJSON(w, 200, char)
}

func (s *Server) handleUpdateCharacter(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid character ID")
		return
	}
	var fields map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}
	if err := s.DB.UpdateCharacterFields(id, fields); err != nil {
		writeError(w, 500, "failed to update character")
		return
	}
	char, _ := s.DB.GetCharacter(id)
	writeJSON(w, 200, char)
}

// --- Inventory handlers ---

func (s *Server) handleAddInventoryItem(w http.ResponseWriter, r *http.Request) {
	charID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid character ID")
		return
	}
	var item InventoryItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}
	item.CharacterID = charID
	if item.Quantity == 0 {
		item.Quantity = 1
	}

	id, err := s.DB.AddInventoryItem(&item)
	if err != nil {
		writeError(w, 500, "failed to add item")
		return
	}
	item.ID = id
	writeJSON(w, 201, item)
}

func (s *Server) handleListInventory(w http.ResponseWriter, r *http.Request) {
	charID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid character ID")
		return
	}
	items, err := s.DB.ListInventory(charID)
	if err != nil {
		writeError(w, 500, "failed to list inventory")
		return
	}
	if items == nil {
		items = []InventoryItem{}
	}
	writeJSON(w, 200, items)
}

func (s *Server) handleDeleteInventoryItem(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid item ID")
		return
	}
	if err := s.DB.DeleteInventoryItem(id); err != nil {
		writeError(w, 500, "failed to delete item")
		return
	}
	w.WriteHeader(204)
}

// --- Spell handlers ---

func (s *Server) handleAddSpell(w http.ResponseWriter, r *http.Request) {
	charID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid character ID")
		return
	}
	var spell Spell
	if err := json.NewDecoder(r.Body).Decode(&spell); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}
	spell.CharacterID = charID

	id, err := s.DB.AddSpell(&spell)
	if err != nil {
		writeError(w, 500, "failed to add spell")
		return
	}
	spell.ID = id
	writeJSON(w, 201, spell)
}

func (s *Server) handleListSpells(w http.ResponseWriter, r *http.Request) {
	charID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid character ID")
		return
	}
	spells, err := s.DB.ListSpells(charID)
	if err != nil {
		writeError(w, 500, "failed to list spells")
		return
	}
	if spells == nil {
		spells = []Spell{}
	}
	writeJSON(w, 200, spells)
}

// --- Quest handlers ---

func (s *Server) handleListQuests(w http.ResponseWriter, r *http.Request) {
	campaignID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}
	quests, err := s.DB.ListActiveQuests(campaignID)
	if err != nil {
		writeError(w, 500, "failed to list quests")
		return
	}
	if quests == nil {
		quests = []Quest{}
	}
	writeJSON(w, 200, quests)
}

// --- NPC handlers ---

func (s *Server) handleListNPCs(w http.ResponseWriter, r *http.Request) {
	campaignID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}
	npcs, err := s.DB.ListNPCsByCampaign(campaignID)
	if err != nil {
		writeError(w, 500, "failed to list NPCs")
		return
	}
	if npcs == nil {
		npcs = []NPC{}
	}
	writeJSON(w, 200, npcs)
}

// --- Dice handler ---

func (s *Server) handleDiceRoll(w http.ResponseWriter, r *http.Request) {
	campaignID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}
	var req struct {
		Expression  string `json:"expression"`
		RollType    string `json:"rollType"`
		CharacterID *int64 `json:"characterId"`
		Advantage   int    `json:"advantage"`
		DC          *int   `json:"dc"`
		Context     string `json:"context"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}

	result, err := RollDice(req.Expression)
	if err != nil {
		writeError(w, 400, err.Error())
		return
	}

	var success *bool
	if req.DC != nil {
		s := result.Total >= *req.DC
		success = &s
	}

	if err := s.DB.SaveDiceRoll(campaignID, req.CharacterID, req.RollType, req.Expression, result, req.Advantage, req.DC, success, req.Context); err != nil {
		log.Printf("Error saving dice roll: %v", err)
	}

	writeJSON(w, 200, map[string]interface{}{
		"result":  result,
		"success": success,
	})
}

// --- Rules handlers ---

func (s *Server) handleListRaces(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, Races)
}

func (s *Server) handleListClasses(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, Classes)
}

func (s *Server) handleRollAbilityScores(w http.ResponseWriter, r *http.Request) {
	scores := RollAbilityScores()
	writeJSON(w, 200, map[string]interface{}{
		"scores":        scores,
		"standardArray": StandardArray,
	})
}

// --- Play session handlers ---

func (s *Server) handleListPlaySessions(w http.ResponseWriter, r *http.Request) {
	campaignID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}
	_ = campaignID
	// Return last session summary for "previously on..." feature
	session, err := s.DB.GetLastPlaySession(campaignID)
	if err != nil {
		writeError(w, 500, "failed to get sessions")
		return
	}
	if session == nil {
		writeJSON(w, 200, []PlaySession{})
		return
	}
	writeJSON(w, 200, session)
}

// --- Text chat handler ---

func (s *Server) handleSendMessage(w http.ResponseWriter, r *http.Request) {
	campaignID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}

	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}
	if req.Content == "" {
		writeError(w, 400, "content is required")
		return
	}

	// Load game context
	gameCtx, err := s.LoadGameContext(campaignID)
	if err != nil {
		writeError(w, 500, "failed to load game context")
		return
	}

	// Save user message
	s.DB.SaveMessage(campaignID, nil, "user", req.Content, `{"source":"text"}`)

	// Build DM prompt and conversation history
	systemPrompt := s.BuildTextDMPrompt(gameCtx)

	// Get recent messages for context (including the one we just saved)
	recentMessages, _ := s.DB.ListRecentMessages(campaignID, 50)

	// Call Gemini text API
	if s.LLM.APIKey == "" {
		writeError(w, 500, "AI not configured — set GEMINI_API_KEY")
		return
	}

	response, err := s.LLM.Generate(systemPrompt, recentMessages)
	if err != nil {
		log.Printf("Gemini text error: %v", err)
		writeError(w, 500, "AI response failed")
		return
	}

	// Save assistant response
	s.DB.SaveMessage(campaignID, nil, "assistant", response, `{"source":"text"}`)

	// Extract and apply state changes synchronously so we can return them
	var stateChanges map[string]interface{}
	transcript := "Player: " + req.Content + "\n\nDM: " + response
	extracted, extractErr := s.LLM.GenerateJSON(BuildStateExtractionPrompt(), transcript)
	if extractErr != nil {
		log.Printf("State extraction error: %v", extractErr)
	} else {
		if err := json.Unmarshal([]byte(extracted), &stateChanges); err != nil {
			log.Printf("State extraction parse error: %v", err)
		} else if len(stateChanges) > 0 {
			s.ApplyStateChanges(campaignID, stateChanges)
		}
	}

	result := map[string]interface{}{
		"role":         "assistant",
		"content":      response,
		"stateChanges": stateChanges,
	}

	// Fast regex-based roll detection on the response text
	rollLabel, rollAbility, rollDice := detectRollRequest(response)
	if rollLabel != "" {
		modifier := 0
		if gameCtx.ActiveCharacter != nil && rollAbility != "" && rollAbility != "none" {
			modifier = ComputeRollModifier(gameCtx.ActiveCharacter, rollAbility, true)
		}
		result["diceRequest"] = map[string]interface{}{
			"rollType":  rollLabel,
			"dice":      rollDice,
			"modifier":  modifier,
			"ability":   rollAbility,
			"requestId": fmt.Sprintf("roll_%d", time.Now().UnixNano()),
		}
	} else if stateChanges != nil {
		// Fallback: check LLM extraction for rollRequested
		if rollReq, ok := stateChanges["rollRequested"]; ok {
			if reqMap, ok := rollReq.(map[string]interface{}); ok {
				label, _ := reqMap["label"].(string)
				dice, _ := reqMap["dice"].(string)
				ability, _ := reqMap["ability"].(string)
				isProficient, _ := reqMap["isProficient"].(bool)

				if label != "" && dice != "" {
					modifier := 0
					if gameCtx.ActiveCharacter != nil && ability != "" && ability != "none" {
						modifier = ComputeRollModifier(gameCtx.ActiveCharacter, ability, isProficient)
					}
					result["diceRequest"] = map[string]interface{}{
						"rollType":  label,
						"dice":      dice,
						"modifier":  modifier,
						"ability":   ability,
						"requestId": fmt.Sprintf("roll_%d", time.Now().UnixNano()),
					}
				}
			}
		}
	}

	writeJSON(w, 200, result)
}

// --- Dice result (text mode interactive roll response) ---

func (s *Server) handleDiceResult(w http.ResponseWriter, r *http.Request) {
	campaignID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}

	var req struct {
		Rolls    []struct {
			DiceType string `json:"diceType"`
			Value    int    `json:"value"`
		} `json:"rolls"`
		RollType string `json:"rollType"`
		Modifier int    `json:"modifier"`
		Total    int    `json:"total"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}

	// Build dice result text
	rollParts := []string{}
	for _, r := range req.Rolls {
		rollParts = append(rollParts, fmt.Sprintf("%s=%d", r.DiceType, r.Value))
	}
	resultText := fmt.Sprintf("[DICE RESULT: %s — %s, modifier %+d = %d total. Narrate the outcome naturally — do not repeat the numbers.]",
		req.RollType, strings.Join(rollParts, " + "), req.Modifier, req.Total)

	// Save the dice result as a system message for context
	s.DB.SaveMessage(campaignID, nil, "user", resultText, `{"source":"text","type":"dice_result"}`)

	// Load game context and call Gemini for outcome narration
	gameCtx, err := s.LoadGameContext(campaignID)
	if err != nil {
		writeError(w, 500, "failed to load game context")
		return
	}

	systemPrompt := s.BuildTextDMPrompt(gameCtx)
	recentMessages, _ := s.DB.ListRecentMessages(campaignID, 50)

	response, err := s.LLM.Generate(systemPrompt, recentMessages)
	if err != nil {
		log.Printf("Gemini text error (dice result): %v", err)
		writeError(w, 500, "AI response failed")
		return
	}

	s.DB.SaveMessage(campaignID, nil, "assistant", response, `{"source":"text"}`)

	// Extract state changes from outcome narration
	var stateChanges map[string]interface{}
	transcript := "System: " + resultText + "\n\nDM: " + response
	extracted, extractErr := s.LLM.GenerateJSON(BuildStateExtractionPrompt(), transcript)
	if extractErr != nil {
		log.Printf("State extraction error: %v", extractErr)
	} else {
		if err := json.Unmarshal([]byte(extracted), &stateChanges); err != nil {
			log.Printf("State extraction parse error: %v", err)
		} else if len(stateChanges) > 0 {
			s.ApplyStateChanges(campaignID, stateChanges)
		}
	}

	writeJSON(w, 200, map[string]interface{}{
		"role":         "assistant",
		"content":      response,
		"stateChanges": stateChanges,
	})
}

// --- Begin session (opening narration) ---

func (s *Server) handleBeginSession(w http.ResponseWriter, r *http.Request) {
	campaignID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}

	// Check if there are already messages — don't re-generate opening
	existing, _ := s.DB.ListRecentMessages(campaignID, 1)
	if len(existing) > 0 {
		// Return the existing messages instead
		messages, _ := s.DB.ListRecentMessages(campaignID, 50)
		writeJSON(w, 200, map[string]interface{}{
			"role":     "history",
			"messages": messages,
		})
		return
	}

	gameCtx, err := s.LoadGameContext(campaignID)
	if err != nil {
		writeError(w, 404, "campaign not found")
		return
	}

	if s.LLM.APIKey == "" {
		writeJSON(w, 200, map[string]interface{}{
			"role":    "assistant",
			"content": "The Dungeon Master is not yet configured. Set the GEMINI_API_KEY to begin your adventure.",
		})
		return
	}

	// If no character exists yet, don't generate opening
	if gameCtx.ActiveCharacter == nil {
		writeJSON(w, 200, map[string]interface{}{
			"role":    "assistant",
			"content": "Create a character to begin your adventure.",
		})
		return
	}

	systemPrompt := s.BuildTextDMPrompt(gameCtx)
	kickMessages := []Message{{Role: "user", Content: "Begin the adventure. Set the scene and describe where I am."}}
	response, err := s.LLM.Generate(systemPrompt, kickMessages)
	if err != nil {
		log.Printf("Begin session error: %v", err)
		writeError(w, 500, "AI response failed")
		return
	}

	s.DB.SaveMessage(campaignID, nil, "assistant", response, `{"source":"text","type":"opening"}`)

	writeJSON(w, 200, map[string]interface{}{
		"role":    "assistant",
		"content": response,
	})
}

func (s *Server) handleGetMessages(w http.ResponseWriter, r *http.Request) {
	campaignID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}
	messages, _ := s.DB.ListRecentMessages(campaignID, 50)
	if messages == nil {
		messages = []Message{}
	}
	writeJSON(w, 200, messages)
}

// --- Campaign reset ---

func (s *Server) handleResetCampaign(w http.ResponseWriter, r *http.Request) {
	campaignID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}
	if err := s.DB.ResetCampaign(campaignID); err != nil {
		log.Printf("Campaign reset error: %v", err)
		writeError(w, 500, "failed to reset campaign")
		return
	}
	log.Printf("Campaign %d reset", campaignID)
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

// --- Delete messages from a point ---

func (s *Server) handleDeleteMessagesFrom(w http.ResponseWriter, r *http.Request) {
	campaignID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}
	var req struct {
		MessageID int64 `json:"messageId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.MessageID <= 0 {
		writeError(w, 400, "invalid messageId")
		return
	}
	if err := s.DB.DeleteMessagesFrom(campaignID, req.MessageID); err != nil {
		writeError(w, 500, "failed to delete messages")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

// --- Auth handlers ---

func (s *Server) handleMagicLink(w http.ResponseWriter, r *http.Request) {
	ip := r.RemoteAddr
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		ip = strings.Split(fwd, ",")[0]
	}
	if !magicLinkLimiter.allow(strings.TrimSpace(ip)) {
		writeJSON(w, 429, map[string]string{"error": "too many requests, try again later"})
		return
	}

	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "invalid request body")
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	// Always return OK to avoid email enumeration
	if !emailRegex.MatchString(req.Email) {
		writeJSON(w, 200, map[string]bool{"ok": true})
		return
	}

	token, err := s.DB.CreateMagicToken(req.Email)
	if err != nil {
		log.Printf("Error creating magic token for %s: %v", req.Email, err)
		writeJSON(w, 200, map[string]bool{"ok": true})
		return
	}

	baseURL := s.BaseURL
	if baseURL == "" {
		baseURL = "http://localhost:8090"
	}
	verifyURL := fmt.Sprintf("%s/api/auth/verify?token=%s", baseURL, token)

	if err := sendMagicLinkEmail(req.Email, verifyURL); err != nil {
		log.Printf("Error sending magic link to %s: %v", req.Email, err)
	}

	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		writeError(w, 400, "missing token")
		return
	}

	email, err := s.DB.ValidateMagicToken(token)
	if err != nil {
		writeError(w, 401, "invalid or expired token")
		return
	}

	// Ensure user exists
	if _, err := s.DB.GetOrCreateUser(email); err != nil {
		log.Printf("Error creating user for %s: %v", email, err)
		writeError(w, 500, "internal error")
		return
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-me"
	}

	jwtToken, err := mintJWT(email, secret)
	if err != nil {
		log.Printf("Error minting JWT for %s: %v", email, err)
		writeError(w, 500, "internal error")
		return
	}

	baseURL := s.BaseURL
	if baseURL == "" {
		baseURL = "http://localhost:3000"
	}
	setAuthCookie(w, jwtToken, baseURL)
	http.Redirect(w, r, baseURL+"/", http.StatusFound)
}

func (s *Server) handleAuthMe(w http.ResponseWriter, r *http.Request) {
	email := UserFromContext(r.Context())
	if email == "" {
		writeError(w, 401, "not authenticated")
		return
	}
	writeJSON(w, 200, map[string]string{"email": email})
}
