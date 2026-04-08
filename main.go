package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gophergolang/dnd/internal"
)

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	port := flag.Int("port", 8090, "server port")
	dbPath := flag.String("db", "", "database path")
	flag.Parse()

	if *dbPath == "" {
		dataDir := envOrDefault("DATA_DIR", ".")
		*dbPath = dataDir + "/dnd.db"
	}
	if p := os.Getenv("PORT"); p != "" && *port == 8090 {
		fmt.Sscanf(p, "%d", port)
	}

	geminiAPIKey := os.Getenv("GEMINI_API_KEY")
	if geminiAPIKey == "" {
		log.Println("WARNING: GEMINI_API_KEY not set — AI features will fail")
	}
	geminiModel := envOrDefault("GEMINI_MODEL", "gemini-3.1-flash-lite-preview")
	voiceModel := envOrDefault("GEMINI_VOICE_MODEL", "gemini-3.1-flash-live-preview")

	db, err := internal.NewDB(*dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	llm := internal.NewLLMClient(geminiAPIKey, geminiModel)
	baseURL := envOrDefault("BASE_URL", fmt.Sprintf("http://localhost:%d", *port))

	srv := &internal.Server{
		DB:         db,
		LLM:        llm,
		VoiceModel: voiceModel,
		BaseURL:    baseURL,
	}

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)
	handler := srv.AuthMiddleware(mux)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("D&D Voice DM starting on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, handler))
}
