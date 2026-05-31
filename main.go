package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
)

type CmdExplanation struct {
	Command          string            `json:"command" jsonschema_description:"A single-line shell command that answers the question. Must be one line only, no explanation or additional text."`
	FlagExplanations []FlagExplanation `json:"flagExplanations" jsonschema_description:"Brief explanations of important flags and options used in the command"`
	Notes            string            `json:"notes" jsonschema_description:"Additional context, examples, or warnings about using this command"`
}

type FlagExplanation struct {
	Flag        string `json:"flag" jsonschema_description:"Flag or option used in the command, e.g., '-z' or '--gzip'"`
	Description string `json:"description" jsonschema_description:"A concise explanation of what this flag does and when to use it"`
}

var cmdExplanationSchema map[string]any

func init() {
	cmdExplanationSchema = GenerateSchema[CmdExplanation]()
}

func sendCommandRequest(ctx context.Context, client openai.Client, question string) (*CmdExplanation, error) {
	resp, err := client.Responses.New(ctx, responses.ResponseNewParams{
		Model: openai.ChatModelGPT5Nano,
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(question)},
		Instructions: openai.String(
			"You are a CLI expert assistant. Return a single-line shell command that directly answers the user's question. " +
				"The 'command' field must contain only the command itself, nothing else—no explanations, no multiple lines, no markdown. " +
				"Keep flag explanations concise and practical. Provide helpful notes about usage or caveats.",
		),
		Text: responses.ResponseTextConfigParam{
			Format: responses.ResponseFormatTextConfigParamOfJSONSchema(
				"command_explanation",
				cmdExplanationSchema,
			),
		},
	})

	if err != nil {
		return nil, err
	}

	var cmd CmdExplanation
	if err := json.Unmarshal([]byte(resp.OutputText()), &cmd); err != nil {
		return nil, err
	}

	return &cmd, nil
}

func main() {
	client := openai.NewClient()
	ctx := context.Background()

	question := "How to compress a folder using tar?"

	fmt.Println("Question:", question)
	fmt.Println("Sending request...")
	now := time.Now()

	cmd, err := sendCommandRequest(ctx, client, question)
	elapsed := time.Since(now)
	fmt.Printf("Received response in %s\n\n", elapsed)

	if err != nil {
		panic(err)
	}

	fmt.Printf("Command:\n%s\n\n", cmd.Command)
	fmt.Println("Flag explanations:")
	for _, f := range cmd.FlagExplanations {
		fmt.Printf("◉ %s: %s\n", f.Flag, f.Description)
	}

	fmt.Printf("\nNotes:\n%s\n", cmd.Notes)
}
