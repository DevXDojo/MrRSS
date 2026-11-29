package localtext

import (
	"context"
	"math"
	"strings"
)

type FeedSample struct {
	Title, Description, RecentTitles string
}

type ClassifiedFeed struct {
	Category string
	FeedSample
}

func SuggestCategory(ctx context.Context, source FeedSample, feeds []ClassifiedFeed) (string, error) {
	if len(feeds) == 0 {
		return "", nil
	}
	queryTerms, queryVector, err := feedFeatures(source)
	if err != nil || len(queryTerms) == 0 {
		return "", err
	}
	categoryScores := make(map[string]float32)
	for _, feed := range feeds {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		sample := feed.FeedSample
		sample.Description += " " + strings.ReplaceAll(feed.Category, "/", " ")
		terms, vector, err := feedFeatures(sample)
		if err != nil {
			return "", err
		}
		var overlap float32
		sharedTopic := false
		for term := range queryTerms {
			if terms[term] {
				overlap++
				sharedTopic = sharedTopic || strings.HasPrefix(term, topicPrefix)
			}
		}
		lexical := overlap / float32(math.Sqrt(float64(len(queryTerms)*max(len(terms), 1))))
		semantic := queryVector.Dot(vector)
		if !sharedTopic && ((overlap == 0 && semantic < 0.74) || (lexical < 0.12 && semantic < 0.57)) {
			continue
		}
		score := semantic*0.68 + min(lexical*2, 1)*0.32
		if sharedTopic && (semantic >= 0.18 || lexical >= 0.2) {
			score = max(score, 0.56+semantic*0.18+lexical*0.13)
		}
		categoryScores[feed.Category] = max(categoryScores[feed.Category], score)
	}
	var best string
	var first, second float32
	for category, score := range categoryScores {
		if score > first {
			best, first, second = category, score, first
		} else {
			second = max(second, score)
		}
	}
	if first < 0.55 || first-second < 0.075 {
		return "", nil
	}
	return best, nil
}

func feedFeatures(sample FeedSample) (map[string]bool, Vector, error) {
	title := Limit(sample.Title, 300)
	body := Limit(sample.Description, 700) + " " + Limit(sample.RecentTitles, 1200)
	terms := make(map[string]bool)
	for _, term := range Terms(title + " " + body) {
		terms[term] = true
	}
	vector, err := embedFeed(title, body)
	return terms, vector, err
}

// EmbedFeed represents a feed using its title and recent text.
func EmbedFeed(sample FeedSample) (Vector, error) {
	return embedFeed(Limit(sample.Title, 300), Limit(sample.Description, 700)+" "+Limit(sample.RecentTitles, 1200))
}

func embedFeed(title, body string) (Vector, error) {
	titleVector, err := Embed(title)
	if err != nil {
		return Vector{}, err
	}
	bodyVector, err := Embed(body)
	return Blend(titleVector, bodyVector), err
}
