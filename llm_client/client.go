package llm_client

import (
	"context"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
	"github.com/openai/openai-go/v3/shared"
)

type LLMClient interface {
	SendStructured(ctx context.Context, model shared.ResponsesModel, prompt, instruction, schemaName string, schema map[string]any) (res *responses.Response, err error)
}

type openAIClientImpl struct {
	client openai.Client
}

func NewOpenAIClient() LLMClient {
	return &openAIClientImpl{
		client: openai.NewClient(),
	}
}

func (c *openAIClientImpl) SendStructured(ctx context.Context, model shared.ResponsesModel, prompt, instruction, schemaName string, schema map[string]any) (res *responses.Response, err error) {
	return c.client.Responses.New(ctx, responses.ResponseNewParams{
		Model:        model,
		Input:        responses.ResponseNewParamsInputUnion{OfString: openai.String(prompt)},
		Instructions: openai.String(instruction),
		Text: responses.ResponseTextConfigParam{
			Format: responses.ResponseFormatTextConfigParamOfJSONSchema(
				schemaName,
				schema,
			),
		},
	})
}
