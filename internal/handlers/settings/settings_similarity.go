package settings

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"MrRSS/internal/handlers/response"
	"MrRSS/internal/localtext"
)

const (
	maxSettingCandidates = 8
	maxSettingPhrases    = 24
	maxSettingTextLength = 240
	// Keep the 64-dimensional model's fallback conservative on short questions.
	minSettingSimilarity = 0.54
	minSettingMargin     = 0.10
)

type settingSimilarityCandidate struct {
	ID      string   `json:"id"`
	Phrases []string `json:"phrases"`
	Context []string `json:"context"`
}

type settingSimilarityRequest struct {
	Query      string                       `json:"query"`
	Candidates []settingSimilarityCandidate `json:"candidates"`
}

func (input settingSimilarityRequest) valid() bool {
	if !validSettingText(input.Query) || len(input.Candidates) == 0 || len(input.Candidates) > maxSettingCandidates {
		return false
	}
	ids := make(map[string]struct{}, len(input.Candidates))
	for _, candidate := range input.Candidates {
		if len(candidate.ID) == 0 || len(candidate.ID) > maxSettingTextLength ||
			len(candidate.Phrases) == 0 || len(candidate.Phrases)+len(candidate.Context) > maxSettingPhrases {
			return false
		}
		if _, duplicate := ids[candidate.ID]; duplicate {
			return false
		}
		ids[candidate.ID] = struct{}{}
		for _, fields := range [][]string{candidate.Phrases, candidate.Context} {
			for _, text := range fields {
				if !validSettingText(text) {
					return false
				}
			}
		}
	}
	return true
}

func validSettingText(text string) bool {
	return strings.TrimSpace(text) != "" && utf8.RuneCountInString(text) <= maxSettingTextLength
}

// HandleSettingSimilarity compares the query with the candidates selected by the
// settings UI. It runs against the embedded model without saving either input.
func HandleSettingSimilarity(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var input settingSimilarityRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&input); err != nil || !input.valid() {
		http.Error(w, "invalid settings search request", http.StatusBadRequest)
		return
	}

	query, err := localtext.Embed(input.Query)
	if err != nil {
		http.Error(w, "local settings search unavailable", http.StatusServiceUnavailable)
		return
	}
	var bestID string
	var best, runnerUp float32
	for _, candidate := range input.Candidates {
		if r.Context().Err() != nil {
			return
		}
		score := settingCandidateScore(query, candidate)
		if score > best {
			bestID, best, runnerUp = candidate.ID, score, best
		} else {
			runnerUp = max(runnerUp, score)
		}
	}
	result := struct {
		Match *string `json:"match"`
	}{}
	if best >= minSettingSimilarity && best-runnerUp >= minSettingMargin {
		result.Match = &bestID
	}
	response.JSON(w, result)
}

func settingCandidateScore(query localtext.Vector, candidate settingSimilarityCandidate) float32 {
	var score float32
	for _, phrase := range candidate.Phrases {
		vector, _ := localtext.Embed(phrase) // The model was already loaded for the query.
		score = max(score, query.Dot(vector))
	}
	for _, text := range candidate.Context {
		vector, _ := localtext.Embed(text)
		score = max(score, query.Dot(vector)-0.05)
	}
	return score
}
