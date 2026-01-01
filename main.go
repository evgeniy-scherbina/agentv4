package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"charm.land/fantasy"
	"charm.land/fantasy/providers/anthropic"
	"github.com/evgeniy-scherbina/agentv4/db"
)

var (
	anthropicAPIKey = os.Getenv("ANTHROPIC_API_KEY")
)

const (
	modelName = "claude-sonnet-4-5"
)

func main() {
	// Open database connection
	database, queries, err := db.Open("agent.db")
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	provider, err := anthropic.New(anthropic.WithAPIKey(anthropicAPIKey))
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	// Pick your fave model.
	model, err := provider.LanguageModel(ctx, modelName)
	if err != nil {
		log.Fatal(err)
	}

	// Equip your agent.
	agent := fantasy.NewAgent(
		model,
		fantasy.WithSystemPrompt("You are code agent"),
		// TODO(yevhenii): add bash tool
	)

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
