package internal

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// --- Gemini Live API message types ---

type geminiLiveSetup struct {
	Setup struct {
		Model               string                   `json:"model"`
		GenerationConfig    *geminiLiveGenConfig     `json:"generationConfig,omitempty"`
		RealtimeInputConfig *realtimeInputConfig     `json:"realtimeInputConfig,omitempty"`
		SystemInstruction   *geminiSystemInstruction  `json:"systemInstruction,omitempty"`
	} `json:"setup"`
}

type geminiLiveGenConfig struct {
	ResponseModalities []string     `json:"responseModalities"`
	SpeechConfig       *speechConfig `json:"speechConfig,omitempty"`
}

type realtimeInputConfig struct {
	AutomaticActivityDetection *activityDetectionConfig `json:"automaticActivityDetection,omitempty"`
}

type activityDetectionConfig struct {
	Disabled                 bool   `json:"disabled,omitempty"`
	StartOfSpeechSensitivity string `json:"startOfSpeechSensitivity,omitempty"`
	EndOfSpeechSensitivity   string `json:"endOfSpeechSensitivity,omitempty"`
	PrefixPaddingMs          int    `json:"prefixPaddingMs,omitempty"`
	SilenceDurationMs        int    `json:"silenceDurationMs,omitempty"`
}

type speechConfig struct {
	VoiceConfig voiceConfig `json:"voiceConfig"`
}

type voiceConfig struct {
	PrebuiltVoiceConfig prebuiltVoiceConfig `json:"prebuiltVoiceConfig"`
}

type prebuiltVoiceConfig struct {
	VoiceName string `json:"voiceName"`
}

type geminiRealtimeInput struct {
	RealtimeInput struct {
		Audio *realtimeAudio `json:"audio,omitempty"`
	} `json:"realtimeInput"`
}

type realtimeAudio struct {
	Data     string `json:"data"`
	MimeType string `json:"mimeType"`
}

// Gemini Live server response types

type geminiLiveMessage struct {
	SetupComplete json.RawMessage `json:"setupComplete,omitempty"`
	ServerContent *serverContent  `json:"serverContent,omitempty"`
}

type serverContent struct {
	ModelTurn           *modelTurn     `json:"modelTurn,omitempty"`
	TurnComplete        bool           `json:"turnComplete,omitempty"`
	InputTranscription  *transcription `json:"inputTranscription,omitempty"`
	OutputTranscription *transcription `json:"outputTranscription,omitempty"`
}

type transcription struct {
	Text string `json:"text"`
}

type modelTurn struct {
	Parts []modelPart `json:"parts"`
}

type modelPart struct {
	Text       string      `json:"text,omitempty"`
	InlineData *inlineData `json:"inlineData,omitempty"`
}

type inlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

// Browser <-> Backend message types

type voiceBrowserMessage struct {
	Type        string           `json:"type"` // "audio", "text_action", "dice_response"
	Data        string           `json:"data,omitempty"`
	MimeType    string           `json:"mimeType,omitempty"`
	Content     string           `json:"content,omitempty"` // for text_action
	Rolls       []diceRollResult `json:"rolls,omitempty"`
	RollContext string           `json:"rollContext,omitempty"`
	RequestID   string           `json:"requestId,omitempty"`
}

type voiceServerMessage struct {
	Type     string      `json:"type"` // "audio", "transcript", "state_update", "dice_request", "dice_result", "error", "ready"
	Data     interface{} `json:"data,omitempty"`
	MimeType string      `json:"mimeType,omitempty"`
	Role     string      `json:"role,omitempty"`
	Text     string      `json:"text,omitempty"`
	Message  string      `json:"message,omitempty"`
}

type diceRollResult struct {
	DiceType string `json:"diceType"`
	Value    int    `json:"value"`
}

type diceRequestPayload struct {
	RollType  string `json:"rollType"`
	Dice      string `json:"dice"`
	Modifier  int    `json:"modifier"`
	Ability   string `json:"ability"`
	DC        *int   `json:"dc,omitempty"`
	RequestID string `json:"requestId"`
}

// WebSocket upgrader

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  16384,
	WriteBufferSize: 16384,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

// handleVoiceSession upgrades to WebSocket and mediates between the browser and Gemini Live API.
func (s *Server) handleVoiceSession(w http.ResponseWriter, r *http.Request) {
	campaignID, err := pathID(r, "id")
	if err != nil {
		writeError(w, 400, "invalid campaign ID")
		return
	}

	// Create play session
	sessionID, err := s.DB.CreatePlaySession(campaignID, "voice")
	if err != nil {
		log.Printf("Failed to create play session: %v", err)
	}

	// Upgrade browser connection to WebSocket
	browserConn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer browserConn.Close()

	model := s.VoiceModel
	if model == "" {
		model = "gemini-3.1-flash-live-preview"
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		apiKey = s.LLM.APIKey
	}
	if apiKey == "" {
		sendVoiceError(browserConn, "Voice service not configured — set GEMINI_API_KEY")
		return
	}

	geminiURL := fmt.Sprintf(
		"wss://generativelanguage.googleapis.com/ws/google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContent?key=%s",
		apiKey,
	)

	// connectGemini establishes a fresh Gemini Live connection with current game state.
	// Called on initial connect and every N turns to refresh context.
	connectGemini := func(isReconnect bool) (*websocket.Conn, error) {
		gameCtx, err := s.LoadGameContext(campaignID)
		if err != nil {
			return nil, fmt.Errorf("load game context: %w", err)
		}

		conn, _, err := websocket.DefaultDialer.Dial(geminiURL, nil)
		if err != nil {
			return nil, fmt.Errorf("dial gemini: %w", err)
		}

		voicePrompt := s.BuildVoiceDMPrompt(gameCtx)

		setup := geminiLiveSetup{}
		setup.Setup.Model = "models/" + model
		setup.Setup.GenerationConfig = &geminiLiveGenConfig{
			ResponseModalities: []string{"AUDIO"},
			SpeechConfig: &speechConfig{
				VoiceConfig: voiceConfig{
					PrebuiltVoiceConfig: prebuiltVoiceConfig{
						VoiceName: "Aoede",
					},
				},
			},
		}
		setup.Setup.RealtimeInputConfig = &realtimeInputConfig{
			AutomaticActivityDetection: &activityDetectionConfig{
				EndOfSpeechSensitivity: "END_SENSITIVITY_LOW",
				SilenceDurationMs:      2000,
			},
		}
		setup.Setup.SystemInstruction = &geminiSystemInstruction{
			Parts: []geminiPart{{Text: voicePrompt}},
		}

		if err := conn.WriteJSON(setup); err != nil {
			conn.Close()
			return nil, fmt.Errorf("send setup: %w", err)
		}

		var setupResp geminiLiveMessage
		if err := conn.ReadJSON(&setupResp); err != nil {
			conn.Close()
			return nil, fmt.Errorf("read setup response: %w", err)
		}
		if setupResp.SetupComplete == nil {
			conn.Close()
			return nil, fmt.Errorf("no setupComplete in response")
		}

		// Kick message — only for initial connection, NOT for reconnects
		// Reconnects should be silent — the AI waits for the next user input
		if !isReconnect {
			kickText := "Please begin the adventure. Set the scene."
			if len(gameCtx.RecentMessages) > 0 {
				kickText = "The player has returned to the adventure. Continue from where we left off. Briefly acknowledge the current situation and ask what they want to do next. Do NOT restart the story."
			} else if gameCtx.LastSessionSummary != "" {
				kickText = "The player is returning from a previous session. Open with a brief recap based on the previous session summary, then ask what they want to do."
			}
			conn.WriteJSON(map[string]interface{}{
				"realtimeInput": map[string]interface{}{"text": kickText},
			})
		}

		return conn, nil
	}

	// Initial connection
	geminiConn, err := connectGemini(false)
	if err != nil {
		log.Printf("Failed to connect to Gemini Live: %v", err)
		sendVoiceError(browserConn, "Failed to connect to voice service")
		return
	}

	// Notify browser that voice is ready
	sendVoiceMessage(browserConn, voiceServerMessage{Type: "ready"})

	log.Printf("Voice session started for campaign %d (model: %s)", campaignID, model)
	sessionStart := time.Now()

	// --- Relay loop ---
	// geminiConn is protected by geminiMu — relay goroutines use getGemini()/swapGemini()
	var (
		done        = make(chan struct{})
		closeOnce   sync.Once
		closeDone   = func() { closeOnce.Do(func() { close(done) }) }
		browserMu   sync.Mutex
		geminiMu    sync.RWMutex
		userText    strings.Builder
		modelText   strings.Builder
		userFlushed bool
		turnCount   int
	)

	const refreshInterval = 3

	getGemini := func() *websocket.Conn {
		geminiMu.RLock()
		defer geminiMu.RUnlock()
		return geminiConn
	}

	diceRequestCh := make(chan *diceRequestPayload, 1)

	// Goroutine: Browser -> Gemini (forward audio)
	go func() {
		defer closeDone()
		for {
			_, rawMsg, err := browserConn.ReadMessage()
			if err != nil {
				if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					log.Printf("Browser WebSocket read error: %v", err)
				}
				return
			}

			var msg voiceBrowserMessage
			if err := json.Unmarshal(rawMsg, &msg); err != nil {
				continue
			}

			gc := getGemini()

			switch msg.Type {
			case "audio":
				input := geminiRealtimeInput{}
				input.RealtimeInput.Audio = &realtimeAudio{
					Data:     msg.Data,
					MimeType: msg.MimeType,
				}
				if err := gc.WriteJSON(input); err != nil {
					log.Printf("Gemini write error: %v", err)
					return
				}
			case "text_action":
				if msg.Content != "" {
					gc.WriteJSON(map[string]interface{}{
						"realtimeInput": map[string]interface{}{"text": msg.Content},
					})
				}
			case "dice_response":
				total := 0
				rollParts := []string{}
				for _, r := range msg.Rolls {
					total += r.Value
					rollParts = append(rollParts, fmt.Sprintf("%s=%d", r.DiceType, r.Value))
				}
				resultText := fmt.Sprintf("[DICE RESULT: %s — %s = %d. Describe what happened vividly (2-3 sentences), then ask the player what they want to do next. Do not repeat the numbers and do not immediately set up another roll.]",
					msg.RollContext, strings.Join(rollParts, " + "), total)
				gc.WriteJSON(map[string]interface{}{
					"realtimeInput": map[string]interface{}{"text": resultText},
				})
			}
		}
	}()

	// Goroutine: Gemini -> Browser (forward audio + intercept transcripts)
	// readGemini reads from a Gemini connection until it closes or errors.
	// Returns true if we should reconnect (turn limit hit), false if session is done.
	readGemini := func(gc *websocket.Conn) bool {
		for {
			_, rawMsg, err := gc.ReadMessage()
			if err != nil {
				if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					log.Printf("Gemini WebSocket read error: %v", err)
				}
				return false
			}

			var msg geminiLiveMessage
			if err := json.Unmarshal(rawMsg, &msg); err != nil {
				continue
			}

			if msg.ServerContent == nil {
				continue
			}

			sc := msg.ServerContent

			if sc.ModelTurn != nil {
				if !userFlushed {
					userTranscript := strings.TrimSpace(userText.String())
					if userTranscript != "" {
						userFlushed = true
						browserMu.Lock()
						sendVoiceMessage(browserConn, voiceServerMessage{
							Type: "transcript", Role: "user", Text: userTranscript,
						})
						browserMu.Unlock()
					}
				}
				for _, part := range sc.ModelTurn.Parts {
					if part.InlineData != nil {
						browserMu.Lock()
						sendVoiceMessage(browserConn, voiceServerMessage{
							Type: "audio", Data: part.InlineData.Data, MimeType: part.InlineData.MimeType,
						})
						browserMu.Unlock()
					}
				}
			}

			if sc.InputTranscription != nil && sc.InputTranscription.Text != "" {
				userText.WriteString(sc.InputTranscription.Text)
			}
			if sc.OutputTranscription != nil && sc.OutputTranscription.Text != "" {
				modelText.WriteString(sc.OutputTranscription.Text)
			}

			if sc.TurnComplete {
				modelTranscript := strings.TrimSpace(modelText.String())
				userTranscript := strings.TrimSpace(userText.String())

				if !userFlushed && userTranscript != "" {
					browserMu.Lock()
					sendVoiceMessage(browserConn, voiceServerMessage{
						Type: "transcript", Role: "user", Text: userTranscript,
					})
					browserMu.Unlock()
				}
				if modelTranscript != "" {
					browserMu.Lock()
					sendVoiceMessage(browserConn, voiceServerMessage{
						Type: "transcript", Role: "assistant", Text: modelTranscript,
					})
					browserMu.Unlock()
				}

				// Load fresh character for state extraction
				chars, _ := s.DB.ListCharacters(campaignID)
				var activeChar *Character
				for i := range chars {
					if chars[i].IsActive {
						activeChar = &chars[i]
						break
					}
				}

				if userTranscript != "" || modelTranscript != "" {
					go s.processVoiceTurn(campaignID, &sessionID, userTranscript, modelTranscript, &browserMu, browserConn, diceRequestCh, activeChar)
				}

				turnCount++
				userText.Reset()
				modelText.Reset()
				userFlushed = false

				// Check if we need to refresh context
				if turnCount > 0 && turnCount%refreshInterval == 0 {
					log.Printf("Context refresh at turn %d for campaign %d", turnCount, campaignID)
					return true // signal reconnect
				}
			}
		}
	}

	// Goroutine: Gemini -> Browser (with periodic reconnection)
	go func() {
		defer closeDone()
		for {
			shouldReconnect := readGemini(getGemini())
			if !shouldReconnect {
				return // session ended normally
			}

			// Reconnect with fresh context
			oldConn := getGemini()
			newConn, err := connectGemini(true)
			if err != nil {
				log.Printf("Context refresh reconnect failed: %v", err)
				return // fall back to old connection dying
			}

			geminiMu.Lock()
			geminiConn = newConn
			geminiMu.Unlock()
			oldConn.Close()

			log.Printf("Context refreshed at turn %d for campaign %d", turnCount, campaignID)
		}
	}()

	// Goroutine: dice request relay
	go func() {
		for {
			select {
			case req := <-diceRequestCh:
				if req == nil {
					return
				}
				browserMu.Lock()
				sendVoiceMessage(browserConn, voiceServerMessage{
					Type: "dice_request",
					Data: req,
				})
				browserMu.Unlock()
			case <-done:
				return
			}
		}
	}()

	// Block until one side disconnects
	<-done
	time.Sleep(100 * time.Millisecond)

	// Close the final Gemini connection
	if gc := getGemini(); gc != nil {
		gc.Close()
	}

	duration := int(time.Since(sessionStart).Seconds())
	log.Printf("Voice session ended for campaign %d (duration: %ds)", campaignID, duration)

	if sessionID > 0 {
		go func() {
			s.DB.EndPlaySession(sessionID, "", duration)
			// Generate narrative session summary for "previously on..."
			if duration > 10 {
				s.GenerateSessionSummary(campaignID, sessionID)
			}
		}()
	}
}

// Regex patterns to detect roll requests from natural speech transcripts.
var rollRequestPatterns = []*regexp.Regexp{
	// "roll a stealth check" / "roll a dexterity check" / "roll for stealth"
	regexp.MustCompile(`(?i)roll\s+(?:a\s+|for\s+)?(\w+)\s+(check|save|saving\s+throw)`),
	// "make a stealth check" / "make a dexterity saving throw"
	regexp.MustCompile(`(?i)make\s+a\s+(\w+)\s+(check|save|saving\s+throw)`),
	// "roll to attack" / "roll your attack"
	regexp.MustCompile(`(?i)roll\s+(?:to\s+|your\s+)?attack`),
	// "roll for damage"
	regexp.MustCompile(`(?i)roll\s+(?:for\s+)?damage`),
	// "roll for initiative" / "roll initiative"
	regexp.MustCompile(`(?i)roll\s+(?:for\s+)?initiative`),
	// "time to roll" / "let's see that roll"
	regexp.MustCompile(`(?i)(?:time\s+to|let'?s?\s+see\s+(?:that|your))\s+roll`),
	// "dexterity saving throw" (standalone)
	regexp.MustCompile(`(?i)(\w+)\s+saving\s+throw`),
	// "perception check" / "athletics check" (standalone at end of sentence)
	regexp.MustCompile(`(?i)(\w+)\s+check[!?.\s]*$`),
}

// abilityFromSkill maps D&D skill names to their governing ability.
var abilityFromSkill = map[string]string{
	"acrobatics": "dex", "animal handling": "wis", "arcana": "int",
	"athletics": "str", "deception": "cha", "history": "int",
	"insight": "wis", "intimidation": "cha", "investigation": "int",
	"medicine": "wis", "nature": "int", "perception": "wis",
	"performance": "cha", "persuasion": "cha", "religion": "int",
	"sleight of hand": "dex", "stealth": "dex", "survival": "wis",
	"strength": "str", "dexterity": "dex", "constitution": "con",
	"intelligence": "int", "wisdom": "wis", "charisma": "cha",
}

// Regex to strip narrated roll results from transcripts before saving to DB
var rollResultStripper = regexp.MustCompile(`(?i)(rolled?\s+(?:a\s+)?\d+|that'?s\s+(?:a\s+)?\d+|gets?\s+(?:a\s+)?\d+|total\s+(?:of\s+)?\d+)`)

// detectRollRequest scans the transcript for any combination of roll-related words
// and known D&D skill/ability names. This is intentionally broad — false positives
// are better than missed rolls.
func detectRollRequest(transcript string) (label string, ability string, dice string) {
	lower := strings.ToLower(transcript)

	hasRoll := strings.Contains(lower, "roll")
	hasCheck := strings.Contains(lower, "check")
	hasSave := strings.Contains(lower, "save") || strings.Contains(lower, "saving throw")
	hasTrigger := hasRoll || hasCheck || hasSave

	// Special cases first
	if hasRoll && (strings.Contains(lower, "attack") || strings.Contains(lower, "strike") || strings.Contains(lower, "hit")) {
		return "Attack roll", "str", "1d20"
	}
	if hasRoll && strings.Contains(lower, "damage") {
		return "Damage roll", "none", "1d8"
	}
	if hasRoll && strings.Contains(lower, "initiative") {
		return "Initiative", "dex", "1d20"
	}

	// Scan for any known skill/ability word + a trigger word (roll/check/save)
	if hasTrigger {
		for skill, abil := range abilityFromSkill {
			if strings.Contains(lower, skill) {
				if hasSave {
					return skill + " saving throw", abil, "1d20"
				}
				return skill + " check", abil, "1d20"
			}
		}
	}

	// Catch-all: "roll" appears but no specific skill detected
	// — probably something like "go ahead and roll" or "time to roll"
	if hasRoll && !strings.Contains(lower, "roll with it") && !strings.Contains(lower, "roll of") {
		return "Ability check", "str", "1d20"
	}

	return "", "", ""
}

// processVoiceTurn saves messages and extracts game state changes from the DM narration.
func (s *Server) processVoiceTurn(campaignID int64, sessionID *int64, userTranscript, modelTranscript string, browserMu *sync.Mutex, browserConn *websocket.Conn, diceRequestCh chan *diceRequestPayload, activeChar *Character) {
	// Save messages
	if userTranscript != "" {
		s.DB.SaveMessage(campaignID, sessionID, "user", userTranscript, `{"source":"voice"}`)
	}
	if modelTranscript != "" {
		// Strip any narrated roll results to prevent them from training future prompt examples
		cleanedTranscript := rollResultStripper.ReplaceAllString(modelTranscript, "[dice roll]")
		s.DB.SaveMessage(campaignID, sessionID, "assistant", cleanedTranscript, `{"source":"voice"}`)
	}

	if modelTranscript == "" {
		return
	}

	// --- FAST PATH: Regex-based roll detection (no LLM call needed) ---
	rollLabel, rollAbility, rollDice := detectRollRequest(modelTranscript)
	if rollLabel != "" {
		log.Printf("Detected roll request from transcript: %s (ability=%s, dice=%s)", rollLabel, rollAbility, rollDice)

		modifier := 0
		if activeChar != nil && rollAbility != "" && rollAbility != "none" {
			modifier = ComputeRollModifier(activeChar, rollAbility, true) // assume proficiency for detected checks
		}

		req := &diceRequestPayload{
			RollType:  rollLabel,
			Dice:      rollDice,
			Modifier:  modifier,
			Ability:   rollAbility,
			RequestID: fmt.Sprintf("roll_%d", time.Now().UnixNano()),
		}

		select {
		case diceRequestCh <- req:
			log.Printf("Sent dice request to frontend: %s", rollLabel)
		default:
			log.Printf("Dice request channel full, dropping: %s", rollLabel)
		}
	}

	// --- SLOW PATH: LLM-based state extraction (async, for game state changes) ---
	if s.LLM.APIKey == "" {
		return
	}

	transcript := ""
	if userTranscript != "" {
		transcript = fmt.Sprintf("Player: %s\n\nDM: %s", userTranscript, modelTranscript)
	} else {
		transcript = fmt.Sprintf("DM: %s", modelTranscript)
	}

	extracted, err := s.LLM.GenerateJSON(
		BuildStateExtractionPrompt(),
		transcript,
	)
	if err != nil {
		log.Printf("State extraction error: %v", err)
		return
	}

	// Parse and apply state changes
	var changes map[string]interface{}
	if err := json.Unmarshal([]byte(extracted), &changes); err != nil {
		log.Printf("State extraction parse error: %v", err)
		return
	}

	// Apply state changes to database
	if len(changes) > 0 {
		// Remove rollRequested from state changes before applying (already handled by regex)
		delete(changes, "rollRequested")

		s.ApplyStateChanges(campaignID, changes)

		// Notify browser of changes
		browserMu.Lock()
		sendVoiceMessage(browserConn, voiceServerMessage{
			Type: "state_update",
			Data: changes,
		})
		browserMu.Unlock()
	}

	// Fallback: If regex didn't catch it, check LLM extraction for rollRequested
	if rollLabel == "" {
		if rollReq, ok := changes["rollRequested"]; ok {
			if reqMap, ok := rollReq.(map[string]interface{}); ok {
				label, _ := reqMap["label"].(string)
				dice, _ := reqMap["dice"].(string)
				ability, _ := reqMap["ability"].(string)
				isProficient, _ := reqMap["isProficient"].(bool)

				if label != "" && dice != "" {
					modifier := 0
					if activeChar != nil && ability != "" && ability != "none" {
						modifier = computeRollModifier(activeChar, ability, isProficient)
					}

					req := &diceRequestPayload{
						RollType:  label,
						Dice:      dice,
						Modifier:  modifier,
						Ability:   ability,
						RequestID: fmt.Sprintf("roll_%d", time.Now().UnixNano()),
					}

					select {
					case diceRequestCh <- req:
						log.Printf("Sent dice request to frontend (LLM fallback): %s", label)
					default:
						log.Printf("Dice request channel full, dropping: %s", label)
					}
				}
			}
		}
	}
}

// sendVoiceMessage sends a JSON message to the browser WebSocket.
func sendVoiceMessage(conn *websocket.Conn, msg voiceServerMessage) {
	if err := conn.WriteJSON(msg); err != nil {
		log.Printf("Browser WebSocket write error: %v", err)
	}
}

// sendVoiceError sends an error message to the browser.
func sendVoiceError(conn *websocket.Conn, message string) {
	sendVoiceMessage(conn, voiceServerMessage{Type: "error", Message: message})
}

// computeRollModifier delegates to the exported ComputeRollModifier in dice.go.
func computeRollModifier(char *Character, ability string, proficient bool) int {
	return ComputeRollModifier(char, ability, proficient)
}
