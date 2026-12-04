package database

import (
	"cmp"
	"context"
	"database/sql"
	"math"
	"slices"
	"strings"

	"MrRSS/internal/localtext"
	"MrRSS/internal/models"
	"MrRSS/internal/utils/textutil"
)

type LocalSearchResult struct {
	models.Article
	Excerpt string `json:"excerpt,omitempty"`
}

const localArticleSearchLimit = 100

type localSearchCandidate struct {
	id       int64
	lexical  float32
	semantic float32
	topics   int
}

func (c localSearchCandidate) isRelated() bool {
	return c.semantic >= 0.65 ||
		c.topics >= 2 ||
		(c.topics == 1 && c.semantic >= 0.20) ||
		(c.lexical >= 0.55 && c.semantic >= 0.30)
}

func (db *DB) SearchLocalArticles(ctx context.Context, query localtext.Query) ([]LocalSearchResult, error) {
	if query.Text == "" {
		return db.recentLocalArticles(ctx, query)
	}

	queryVector, err := localtext.Embed(query.Text)
	if err != nil {
		return nil, err
	}
	terms := localtext.Terms(query.Text)
	var ids []int64
	if len(terms) > 0 || queryVector != (localtext.Vector{}) {
		if err := db.ensureLocalSearchIndex(ctx); err != nil {
			return nil, err
		}
		ids, err = db.rankLocalArticleIDs(ctx, query, queryVector, terms, 0)
		if err != nil {
			return nil, err
		}
	}
	if len(ids) < localArticleSearchLimit {
		ids, err = db.appendLiteralArticleMatches(ctx, query, ids)
		if err != nil {
			return nil, err
		}
	}
	return db.loadLocalSearchResults(ctx, ids)
}

func (db *DB) RelatedLocalArticles(ctx context.Context, articleID int64) ([]LocalSearchResult, error) {
	article, err := db.GetArticleByIDContext(ctx, articleID)
	if err != nil {
		return nil, err
	}
	if article.IsHidden {
		return []LocalSearchResult{}, nil
	}
	title := textutil.ArticlePlainText(localtext.Limit(article.Title, 1000))
	body := textutil.ArticlePlainText(localtext.Limit(article.OriginalSummary, 900))
	titleVector, err := localtext.Embed(title)
	if err != nil {
		return nil, err
	}
	bodyVector, err := localtext.Embed(body)
	if err != nil {
		return nil, err
	}
	if titleVector == (localtext.Vector{}) && bodyVector == (localtext.Vector{}) {
		return []LocalSearchResult{}, nil
	}
	if err := db.ensureLocalSearchIndex(ctx); err != nil {
		return nil, err
	}
	ids, err := db.rankLocalArticleIDs(ctx, localtext.Query{}, localtext.Blend(titleVector, bodyVector), localtext.Terms(title+" "+body), articleID)
	if err != nil {
		return nil, err
	}
	return db.loadLocalSearchResults(ctx, ids)
}

func localArticleScope(query localtext.Query, relatedTo int64) (string, []any) {
	where := "COALESCE(a.is_hidden, 0) = 0"
	var args []any
	if query.Unread {
		where += " AND COALESCE(a.is_read, 0) = 0"
	}
	if !query.Since.IsZero() {
		where += " AND COALESCE(julianday(a.published_at), julianday(substr(a.published_at, 1, 19))) >= julianday(?)"
		args = append(args, query.Since.UTC().Format("2006-01-02 15:04:05"))
	}
	if relatedTo > 0 {
		where += " AND a.id <> ? AND COALESCE(f.hide_from_timeline, 0) = 0"
		args = append(args, relatedTo)
	}
	return where, args
}

func (db *DB) recentLocalArticles(ctx context.Context, query localtext.Query) ([]LocalSearchResult, error) {
	where, args := localArticleScope(query, 0)
	rows, err := db.QueryContext(ctx, "SELECT a.id FROM articles a WHERE "+where+" ORDER BY a.published_at DESC, a.id DESC LIMIT ?", append(args, localArticleSearchLimit)...)
	if err != nil {
		return nil, err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	return db.loadLocalSearchResults(ctx, ids)
}

func (db *DB) rankLocalArticleIDs(ctx context.Context, query localtext.Query, vector localtext.Vector, terms []string, relatedTo int64) ([]int64, error) {
	where, args := localArticleScope(query, relatedTo)
	where += " AND p.article_id IS NULL"
	candidates := make(map[int64]localSearchCandidate)
	if expression := localtext.MatchExpression(terms); expression != "" {
		rows, err := db.QueryContext(ctx, `
			SELECT a.id, bm25(local_search_fts, 5, 1) AS rank,
				CASE WHEN ? THEN local_search_fts.title || ' ' || local_search_fts.body ELSE '' END
			FROM local_search_fts
			JOIN articles a ON a.id = local_search_fts.rowid
			JOIN feeds f ON f.id = a.feed_id
			LEFT JOIN local_search_pending p ON p.article_id = a.id
			WHERE local_search_fts MATCH ? AND `+where+` ORDER BY rank, a.id DESC LIMIT 180`, append([]any{relatedTo > 0, expression}, args...)...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id int64
			var bm25 float64
			var indexedText string
			if err := rows.Scan(&id, &bm25, &indexedText); err != nil {
				rows.Close()
				return nil, err
			}
			candidates[id] = localSearchCandidate{
				id: id, lexical: float32(math.Log1p(-bm25)), topics: localtext.SharedTopics(terms, indexedText),
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
	}
	if vector != (localtext.Vector{}) {
		if err := db.scoreLocalVectors(ctx, where, args, vector, candidates); err != nil {
			return nil, err
		}
	}
	ranked := make([]localSearchCandidate, 0, len(candidates))
	for _, candidate := range candidates {
		if relatedTo > 0 && !candidate.isRelated() {
			continue
		}
		ranked = append(ranked, candidate)
	}
	slices.SortFunc(ranked, func(a, b localSearchCandidate) int {
		score := func(c localSearchCandidate) float32 {
			return min(c.lexical, 3)*0.25 + c.semantic
		}
		if difference := cmp.Compare(score(b), score(a)); difference != 0 {
			return difference
		}
		return cmp.Compare(b.id, a.id)
	})
	limit := localArticleSearchLimit
	if relatedTo > 0 {
		limit = 6
	}
	ids := make([]int64, 0, min(limit, len(ranked)))
	for _, candidate := range ranked[:min(limit, len(ranked))] {
		ids = append(ids, candidate.id)
	}
	return ids, nil
}

func (db *DB) appendLiteralArticleMatches(ctx context.Context, query localtext.Query, ids []int64) ([]int64, error) {
	where, scopeArgs := localArticleScope(query, 0)
	args := append([]any{query.Text}, scopeArgs...)
	args = append(args, localArticleSearchLimit)
	rows, err := db.QueryContext(ctx, `
		WITH search(needle) AS (VALUES (lower(?)))
		SELECT a.id
		FROM articles a
		CROSS JOIN search
		LEFT JOIN article_contents c ON c.article_id = a.id
		WHERE `+where+` AND (
			instr(lower(a.title), needle) > 0 OR instr(lower(a.translated_title), needle) > 0
			OR instr(lower(a.original_summary), needle) > 0 OR instr(lower(c.content), needle) > 0
		)
		ORDER BY a.published_at DESC, a.id DESC LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for len(ids) < localArticleSearchLimit && rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids, rows.Err()
}

func (db *DB) scoreLocalVectors(ctx context.Context, where string, args []any, vector localtext.Vector, candidates map[int64]localSearchCandidate) error {
	rows, err := db.QueryContext(ctx, `
		SELECT a.id, v.embedding FROM local_search_vectors v
		JOIN articles a ON a.id = v.article_id
		JOIN feeds f ON f.id = a.feed_id
		LEFT JOIN local_search_pending p ON p.article_id = a.id WHERE `+where, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var data sql.RawBytes
		if err := rows.Scan(&id, &data); err != nil {
			return err
		}
		candidate, found := candidates[id]
		score := vector.Score(data)
		if found || score >= 0.50 {
			candidate.id = id
			candidate.semantic = score
			candidates[id] = candidate
		}
	}
	return rows.Err()
}

func (db *DB) loadLocalSearchResults(ctx context.Context, ids []int64) ([]LocalSearchResult, error) {
	articles, err := db.getArticlesByIDs(ctx, ids, true)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]models.Article, len(articles))
	for _, article := range articles {
		if !article.IsHidden {
			byID[article.ID] = article
		}
	}
	result := make([]LocalSearchResult, 0, len(byID))
	for _, id := range ids {
		if article, ok := byID[id]; ok {
			excerpt := textutil.ArticlePlainText(localtext.Limit(article.OriginalSummary, 1400))
			result = append(result, LocalSearchResult{Article: article, Excerpt: strings.TrimSpace(localtext.Limit(excerpt, 400))})
		}
	}
	return result, nil
}
