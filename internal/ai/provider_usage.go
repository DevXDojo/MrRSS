package ai

import (
	"context"
	"encoding/json"
	"log"
)

type usageContextKey struct{}

// WithUsageTracking accounts for upstream requests made in this operation.
// Cached translations and fallbacks that don't call an AI client consume no AI tokens.
func WithUsageTracking(ctx context.Context, tracker *UsageTracker) context.Context {
	if tracker == nil {
		return ctx
	}
	return context.WithValue(ctx, usageContextKey{}, tracker)
}

func recordProviderUsage(ctx context.Context, body []byte, config RequestConfig, result ResponseResult, parsed bool) {
	tracker, ok := ctx.Value(usageContextKey{}).(*UsageTracker)
	if !ok {
		return
	}

	count, reported := providerTokenCount(body)
	if !reported {
		if !parsed {
			return
		}
		count = EstimateTokens(result.Content) + EstimateTokens(result.Thinking)
		for _, message := range config.Messages {
			count += EstimateTokens(message["content"])
		}
		if len(config.Messages) == 0 {
			count += EstimateTokens(config.SystemPrompt) + EstimateTokens(config.UserPrompt)
		}
	}
	if count > 0 {
		if err := tracker.AddUsage(count); err != nil {
			log.Printf("Could not record AI token usage: %v", err)
		}
	}
}

func providerTokenCount(body []byte) (int64, bool) {
	var response struct {
		Usage struct {
			Total      *int64 `json:"total_tokens"`
			Prompt     *int64 `json:"prompt_tokens"`
			Completion *int64 `json:"completion_tokens"`
			Input      *int64 `json:"input_tokens"`
			Output     *int64 `json:"output_tokens"`
			CacheRead  *int64 `json:"cache_read_input_tokens"`
			CacheWrite *int64 `json:"cache_creation_input_tokens"`
		} `json:"usage"`
		Gemini struct {
			Total      *int64 `json:"totalTokenCount"`
			Prompt     *int64 `json:"promptTokenCount"`
			Candidates *int64 `json:"candidatesTokenCount"`
			Thoughts   *int64 `json:"thoughtsTokenCount"`
			Tools      *int64 `json:"toolUsePromptTokenCount"`
		} `json:"usageMetadata"`
		OllamaPrompt *int64 `json:"prompt_eval_count"`
		OllamaOutput *int64 `json:"eval_count"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return 0, false
	}
	switch {
	case response.Usage.Total != nil:
		return sumTokenCounts(response.Usage.Total)
	case response.Gemini.Total != nil:
		return sumTokenCounts(response.Gemini.Total)
	case response.Usage.Prompt != nil || response.Usage.Completion != nil:
		return sumTokenCounts(response.Usage.Prompt, response.Usage.Completion)
	case response.Usage.Input != nil || response.Usage.Output != nil:
		return sumTokenCounts(response.Usage.Input, response.Usage.Output, response.Usage.CacheRead, response.Usage.CacheWrite)
	case response.Gemini.Prompt != nil || response.Gemini.Candidates != nil || response.Gemini.Thoughts != nil:
		return sumTokenCounts(response.Gemini.Prompt, response.Gemini.Candidates, response.Gemini.Thoughts, response.Gemini.Tools)
	default:
		return sumTokenCounts(response.OllamaPrompt, response.OllamaOutput)
	}
}

func sumTokenCounts(fields ...*int64) (count int64, present bool) {
	for _, field := range fields {
		if field == nil {
			continue
		}
		if *field < 0 || *field > 1_000_000_000_000 {
			return 0, false
		}
		present = true
		count += *field
	}
	return count, present
}
