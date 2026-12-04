package model

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
)

/*

field Name string `json:"name" api:"required"`
field Arguments string `json:"arguments" api:"required"`

*/

type AI struct {
	Client openai.Client
	Tools  []responses.ToolUnionParam
}

type AIResponse struct {
	FunctionName string         `json:"name" api:"required"`
	Arguments    map[string]any `json:"arguments" api:"required"`
}

type AIReslut struct {
	Actions []AIResponse
	Text    string
}

func NewAI(inputName []string) (*AI, error) {
	open_ai_key := os.Getenv("OPENAI_API_KEY")
	if open_ai_key == "" {
		fmt.Println("OPENAI_API_KEY environment variable is not set")
		return nil, fmt.Errorf("OPENAI_API_KEY environment variable is not set")
	}
	client := openai.NewClient()

	// Define the parameters for the tools that the AI can use.
	readParameters := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"target": map[string]any{
				"type":        "string",
				"description": "The target to read from the current observation.",
			},
		},
		"required":             []string{"target"},
		"additionalProperties": false,
	}

	// Define the parameters for the click tool.
	clickParameters := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"target": map[string]any{
				"type":        "string",
				"description": "The target to click on the current observation.",
			},
			"x": map[string]any{
				"type":        "number",
				"description": "The x coordinate to click on the target.",
			},
			"y": map[string]any{
				"type":        "number",
				"description": "The y coordinate to click on the target.",
			},
		},
		"required":             []string{"target", "x", "y"},
		"additionalProperties": false,
	}

	// Define the parameters for the type tool.
	typeParameters := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"target": map[string]any{
				"type":        "string",
				"enum":        inputName,
				"description": "The name of the supplied input to type into the currently focused field.",
			},
		},
		"required":             []string{"target"},
		"additionalProperties": false,
	}

	// Create the tools for the AI to use.
	readTool := responses.ToolParamOfFunction("read", readParameters, true)
	clickTool := responses.ToolParamOfFunction("click", clickParameters, true)
	typeTool := responses.ToolParamOfFunction("type", typeParameters, true)

	// Set descriptions for the tools to provide context to the AI.
	readTool.OfFunction.Description = openai.String(
		"Request a read of a field in the current observation.",
	)
	// Set descriptions for the tools to provide context to the AI.
	clickTool.OfFunction.Description = openai.String(
		"Request a click on a target in the current observation.",
	)
	// Set descriptions for the tools to provide context to the AI.
	typeTool.OfFunction.Description = openai.String(
		"Enter text into the current focused input",
	)
	
	// Combine the tools into a single slice to be used by the AI.
	tools := []responses.ToolUnionParam{readTool, clickTool, typeTool}
	return &AI{
		Client: client,
		Tools:  tools,
	}, nil
}

// func Read(target string) {
// 	fmt.Println("Reading:", target)
// }

// func TypeText(target, value string) {
// 	fmt.Printf("Target: %s, Value: %s\n", target, value)
// }

func (ai *AI) GetActions(ctx context.Context,
	imageURL string, goal string, previousResult string) (AIReslut, error) {

	prompt := fmt.Sprintf(`
		Goal: %s

		Previous execution report: %s

		Examine the current screenshot.
		When another action is needed, request exactly one action through a provided tool.
		Do not describe an action for the user to perform.
		If the goal is already achieved, report that.
		The backend supplies values for the input names listed in the type tool.
		To enter a value, call the type tool with target set to the appropriate input name.
	`, goal, previousResult)

	resp, err := ai.Client.Responses.New(ctx, responses.ResponseNewParams{
		Model: "gpt-6-astra",
		Input: responses.ResponseNewParamsInputUnion{
			OfInputItemList: responses.ResponseInputParam{
				responses.ResponseInputItemParamOfMessage(
					responses.ResponseInputMessageContentListParam{
						responses.ResponseInputContentParamOfInputText(prompt),
						{
							OfInputImage: &responses.ResponseInputImageParam{
								Detail:   responses.ResponseInputImageDetailAuto,
								ImageURL: openai.String(imageURL),
							},
						},
					},
					responses.EasyInputMessageRoleUser,
				),
			},
		},
		Tools: ai.Tools,
	})
	if err != nil {
		return AIReslut{}, err
	}

	// Initialize the result with the text output from the AI response.
	result := AIReslut{
		Text: resp.OutputText(),
	}

	// var actions []AIResponse
	for _, item := range resp.Output {
		if item.Type != "function_call" {
			continue
		}

		call := item.AsFunctionCall()

		action := AIResponse{
			FunctionName: call.Name,
		}

		err := json.Unmarshal([]byte(call.Arguments), &action.Arguments)
		if err != nil {
			return AIReslut{}, fmt.Errorf("decode arguments for %s: %w", call.Name, err)
		}

		result.Actions = append(result.Actions, action)
	}

	return result, nil

}
