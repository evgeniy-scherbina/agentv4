package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"charm.land/fantasy"
	"charm.land/fantasy/providers/anthropic"
	"github.com/evgeniy-scherbina/agentv4/db"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

var (
	anthropicAPIKey = os.Getenv("ANTHROPIC_API_KEY")
)

const (
	modelName = "claude-sonnet-4-5"
)

type Server struct {
	db        *sql.DB
	dbQuerier *db.Queries
	agent     fantasy.Agent
}

func NewServer() (*Server, error) {
	// Open database connection
	database, queries, err := db.Open("agent.db")
	if err != nil {
		return nil, err
	}

	provider, err := anthropic.New(anthropic.WithAPIKey(anthropicAPIKey))
	if err != nil {
		return nil, err
	}

	ctx := context.Background()

	// Pick your fave model.
	model, err := provider.LanguageModel(ctx, modelName)
	if err != nil {
		return nil, err
	}

	// Equip your agent.
	agent := fantasy.NewAgent(
		model,
		fantasy.WithSystemPrompt("You are coding agent"),
		// TODO(yevhenii): add bash tool
	)

	return &Server{
		db:        database,
		dbQuerier: queries,
		agent:     agent,
	}, nil
}

func (s *Server) Stop() error {
	s.db.Close()
	return nil
}

func main() {
	server, err := NewServer()
	if err != nil {
		log.Fatal(err)
	}

	// Setup router
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// API Routes
	r.Route("/api", func(r chi.Router) {
		//r.Post("/chat", server.handleSendMessage)
		//r.Post("/chat/stream", server.handleSendMessageStream)
		//r.Get("/conversations/{id}", server.handleGetConversation)
		//r.Get("/conversations", server.handleListConversations)
		//r.Get("/processes", server.handleListProcesses)
		//r.Post("/processes/{pid}/kill", server.handleKillProcess)
	})

	fmt.Println("Server starting on :8080")
	fmt.Println("Serving frontend from: ui/dist")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}

	const prompt = "could you develop a simple golang reverse function and put it in x.go"
	maxOutputTokens := int64(10_000)
	result, err := agent.Stream(ctx, fantasy.AgentStreamCall{
		Prompt: prompt,
		// TODO(yevhenii): add Messages
		MaxOutputTokens: &maxOutputTokens,
		PrepareStep: func(callContext context.Context, options fantasy.PrepareStepFunctionOptions) (_ context.Context, prepared fantasy.PrepareStepResult, err error) {
			return callContext, prepared, nil
		},
		OnReasoningStart: func(id string, reasoning fantasy.ReasoningContent) error {
			return nil
		},
		OnReasoningDelta: func(id string, text string) error {
			return nil
		},
		OnReasoningEnd: func(id string, reasoning fantasy.ReasoningContent) error {
			return nil
		},
		OnTextDelta: func(id string, text string) error {
			return nil
		},
		OnToolInputStart: func(id string, toolName string) error {
			return nil
		},
		OnToolCall: func(tc fantasy.ToolCallContent) error {
			return nil
		},
		OnToolResult: func(result fantasy.ToolResultContent) error {
			return nil
		},
		OnStepFinish: func(stepResult fantasy.StepResult) error {
			return nil
		},
		StopWhen: []fantasy.StopCondition{},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Response text:", result.Response.Content.Text())
}
