package main

import (
	"context"
	"fmt"
	"log"

	"github.com/openai/openai-go"
)

func ask(ctx context.Context, client openai.Client, prompt string) (string, error) {
	response, err := client.Chat.Completions.New(
		ctx,
		openai.ChatCompletionNewParams{
			Model: openai.ChatModelGPT4oMini,
			Messages: []openai.ChatCompletionMessageParamUnion{
				openai.UserMessage(prompt),
			},
		},
	)
	if err != nil {
		return "", fmt.Errorf("create chat completion: %w", err)
	}
	if len(response.Choices) == 0 {
		return "", fmt.Errorf("chat completion returned no choices")
	}

	return response.Choices[0].Message.Content, nil
}

func main() {
	client := openai.NewClient()
	answer, err := ask(context.Background(), client, "Explain goroutines in simple terms")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(answer)
}
