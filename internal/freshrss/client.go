package freshrss

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"MrRSS/internal/models"
)

// Client represents a FreshRSS API client
type Client struct {
	baseURL    string
	username   string
	password   string
	provider   Provider
	authToken  string
	httpClient *http.Client
}

// Provider identifies a Google Reader-compatible server implementation.
type Provider string

const (
	ProviderFreshRSS Provider = "freshrss"
	ProviderMiniflux Provider = "miniflux"
)

// NewClient creates a new FreshRSS API client
func NewClient(serverURL, username, password string) *Client {
	// Ensure URL ends with /api/greader.php
	if !strings.HasSuffix(serverURL, "/api/greader.php") {
		serverURL = strings.TrimSuffix(serverURL, "/") + "/api/greader.php"
	}

	return &Client{
		baseURL:  serverURL,
		username: username,
		password: password,
		provider: ProviderFreshRSS,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: false},
			},
		},
	}
}

// NewClientForProvider creates a Google Reader API client for the selected
// server. FreshRSS exposes the API below /api/greader.php, whereas Miniflux
// exposes it directly below its configured base URL.
func NewClientForProvider(serverURL, username, password, provider string) *Client {
	if Provider(provider) != ProviderMiniflux {
		return NewClient(serverURL, username, password)
	}

	return &Client{
		baseURL:  strings.TrimSuffix(serverURL, "/"),
		username: username,
		password: password,
		provider: ProviderMiniflux,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: false},
			},
		},
	}
}

// Login authenticates with the FreshRSS server and retrieves an auth token
func (c *Client) Login(ctx context.Context) error {
	data := url.Values{}
	data.Set("Email", c.username)
	data.Set("Passwd", c.password)

	req, err := http.NewRequestWithContext(ctx, "POST",
		c.baseURL+"/accounts/ClientLogin",
		strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("create login request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("login request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("login returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read login response: %w", err)
	}

	// Parse response: SID=token\nAuth=token
	lines := strings.Split(string(body), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "Auth=") {
			c.authToken = strings.TrimPrefix(line, "Auth=")
			return nil
		}
	}

	return fmt.Errorf("auth token not found in response")
}

// GetToken retrieves a write token for modifying operations
func (c *Client) GetToken(ctx context.Context) (string, error) {
	if c.authToken == "" {
		return "", fmt.Errorf("not authenticated")
	}

	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/reader/api/0/token", nil)
	if err != nil {
		return "", fmt.Errorf("create token request: %w", err)
	}

	req.Header.Set("Authorization", "GoogleLogin auth="+c.authToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("token request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token request failed with status %d", resp.StatusCode)
	}

	token, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read token response: %w", err)
	}

	return string(token), nil
}

// Subscription represents a feed subscription
type Subscription struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	URL        string     `json:"url"`
	Categories []Category `json:"categories"`
}

// Category represents a feed category
type Category struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// GetCategories retrieves all categories/tags from FreshRSS
func (c *Client) GetCategories(ctx context.Context) ([]Category, error) {
	if c.authToken == "" {
		return nil, fmt.Errorf("not authenticated")
	}

	req, err := http.NewRequestWithContext(ctx, "GET",
		c.baseURL+"/reader/api/0/tag/list?output=json", nil)
	if err != nil {
		return nil, fmt.Errorf("create categories request: %w", err)
	}

	req.Header.Set("Authorization", "GoogleLogin auth="+c.authToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("categories request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("categories request failed with status %d", resp.StatusCode)
	}

	var result struct {
		Tags []struct {
			ID   string `json:"id"`
			Type string `json:"type"` // "folder" or "tag"
		} `json:"tags"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode categories response: %w", err)
	}

	// Convert tags to categories
	categories := make([]Category, 0, len(result.Tags))
	for _, tag := range result.Tags {
		// FreshRSS uses user/-/label/... while Miniflux uses
		// user/<numeric-id>/label/.... The suffix is the portable part.
		if labelIndex := strings.Index(tag.ID, "/label/"); labelIndex >= 0 {
			label := tag.ID[labelIndex+len("/label/"):]
			categories = append(categories, Category{
				ID:    tag.ID,
				Label: label,
			})
		}
	}

	return categories, nil
}

// GetSubscriptions retrieves all feed subscriptions
func (c *Client) GetSubscriptions(ctx context.Context) ([]Subscription, error) {
	if c.authToken == "" {
		return nil, fmt.Errorf("not authenticated")
	}

	req, err := http.NewRequestWithContext(ctx, "GET",
		c.baseURL+"/reader/api/0/subscription/list?output=json", nil)
	if err != nil {
		return nil, fmt.Errorf("create subscriptions request: %w", err)
	}

	req.Header.Set("Authorization", "GoogleLogin auth="+c.authToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("subscriptions request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("subscriptions request failed with status %d", resp.StatusCode)
	}

	var result struct {
		Subscriptions []Subscription `json:"subscriptions"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode subscriptions response: %w", err)
	}

	if result.Subscriptions == nil {
		return nil, errors.New("missing reader subscriptions")
	}
	for _, sub := range result.Subscriptions {
		if sub.ID == "" || sub.URL == "" {
			return nil, errors.New("incomplete reader subscription")
		}
	}
	return result.Subscriptions, nil
}

// Article represents a FreshRSS article
type Article struct {
	ID             string    `json:"id"`
	Title          string    `json:"title"`
	URL            string    `json:"canonical,omitempty"`
	Content        string    `json:"summary,omitempty"`
	Published      time.Time `json:"published"`
	Updated        time.Time `json:"updated"`
	Author         string    `json:"author,omitempty"`
	Categories     []string  `json:"categories,omitempty"`
	OriginStreamID string    `json:"origin_stream_id,omitempty"` // Stream ID of the feed
}

// GetUnreadCount retrieves unread counts for all feeds
func (c *Client) GetUnreadCount(ctx context.Context) (map[string]int, error) {
	if c.authToken == "" {
		return nil, fmt.Errorf("not authenticated")
	}

	req, err := http.NewRequestWithContext(ctx, "GET",
		c.baseURL+"/reader/api/0/unread-count?output=json",
		nil)
	if err != nil {
		return nil, fmt.Errorf("create unread-count request: %w", err)
	}

	req.Header.Set("Authorization", "GoogleLogin auth="+c.authToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("unread-count request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unread-count request failed with status %d", resp.StatusCode)
	}

	var result struct {
		Max     int64 `json:"max"`
		Unreads []struct {
			ID              string `json:"id"`
			Count           int    `json:"count"`
			LatestTimestamp int64  `json:"newestItemTimestampUsec"`
		} `json:"unreadcounts"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode unread-count response: %w", err)
	}

	// Convert to map for easier lookup
	counts := make(map[string]int)
	for _, unread := range result.Unreads {
		counts[unread.ID] = unread.Count
	}

	return counts, nil
}

// StreamContentsResult represents the result of stream contents API
type StreamContentsResult struct {
	Items        []Article
	Continuation string
	Updated      int64
	pageSize     int
}

// GetStarredArticles retrieves all starred articles
func (c *Client) GetStarredArticles(ctx context.Context, maxItems int) ([]Article, error) {
	result, err := c.GetStreamContents(ctx, "user/-/state/com.google/starred", nil, maxItems, "")
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

// GetReadArticles retrieves recently read articles
func (c *Client) GetReadArticles(ctx context.Context, maxItems int) ([]Article, error) {
	result, err := c.GetStreamContents(ctx, "user/-/state/com.google/read", nil, maxItems, "")
	if err != nil {
		return nil, err
	}
	return result.Items, nil
}

// GetStreamContents retrieves articles from a specific stream with optional filtering
// streamID: e.g., "user/-/state/com.google/read", "user/-/state/com.google/starred", "feed/http://..."
// excludeTypes: list of states to exclude, e.g., ["user/-/state/com.google/read"]
// maxItems: maximum number of items to retrieve
// continuationToken: token for pagination (empty for first request)
func (c *Client) GetStreamContents(ctx context.Context, streamID string, excludeTypes []string, maxItems int, continuationToken string) (*StreamContentsResult, error) {
	if c.authToken == "" {
		return nil, fmt.Errorf("not authenticated")
	}
	if c.provider == ProviderMiniflux {
		return c.getMinifluxStreamContents(ctx, streamID, excludeTypes, maxItems, continuationToken)
	}

	// Build URL with parameters
	params := url.Values{}
	params.Set("output", "json")
	if streamID == TagRead {
		// FreshRSS exposes read articles as a filter on the reading list.
		streamID = "user/-/state/com.google/reading-list"
		params.Set("it", TagRead)
	}

	if continuationToken != "" {
		params.Set("c", continuationToken)
	}

	// Add exclude types (xt parameter)
	// Google Reader API allows filtering out specific states
	for _, exclude := range excludeTypes {
		params.Add("xt", exclude)
	}

	var lastErr error
	for _, pageSize := range []int{maxItems, min(maxItems, 100), min(maxItems, 25)} {
		params.Set("n", fmt.Sprintf("%d", pageSize))
		streamURL := fmt.Sprintf("%s/reader/api/0/stream/contents/%s?%s",
			c.baseURL, streamID, params.Encode())
		result, err := c.getFreshRSSStreamContents(ctx, streamURL)
		if err == nil {
			result.pageSize = pageSize
			return result, nil
		}
		var timeout net.Error
		if !errors.As(err, &timeout) || !timeout.Timeout() || ctx.Err() != nil {
			return nil, err
		}
		lastErr = err
	}
	return nil, lastErr
}

func (c *Client) getFreshRSSStreamContents(ctx context.Context, streamURL string) (*StreamContentsResult, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", streamURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create stream contents request: %w", err)
	}

	req.Header.Set("Authorization", "GoogleLogin auth="+c.authToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("stream contents request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("stream contents request failed with status %d", resp.StatusCode)
	}

	return decodeGoogleReaderStreamContents(resp.Body)
}

// getMinifluxStreamContents fetches entry IDs first because Miniflux exposes
// Google Reader item content through stream/items/contents rather than the
// stream/contents endpoint used by FreshRSS.
func (c *Client) getMinifluxStreamContents(ctx context.Context, streamID string, excludeTypes []string, maxItems int, continuationToken string) (*StreamContentsResult, error) {
	params := url.Values{}
	params.Set("output", "json")
	params.Set("s", streamID)
	params.Set("n", fmt.Sprintf("%d", maxItems))
	if continuationToken != "" {
		params.Set("c", continuationToken)
	}
	for _, exclude := range excludeTypes {
		params.Add("xt", exclude)
	}

	requestURL := c.baseURL + "/reader/api/0/stream/items/ids?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create Miniflux item IDs request: %w", err)
	}
	req.Header.Set("Authorization", "GoogleLogin auth="+c.authToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Miniflux item IDs request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Miniflux item IDs request failed with status %d", resp.StatusCode)
	}

	var ids struct {
		ItemRefs []struct {
			ID string `json:"id"`
		} `json:"itemRefs"`
		Continuation string `json:"continuation,omitempty"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&ids); err != nil {
		return nil, fmt.Errorf("decode Miniflux item IDs response: %w", err)
	}
	if len(ids.ItemRefs) == 0 {
		return &StreamContentsResult{Continuation: ids.Continuation}, nil
	}

	token, err := c.GetToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("get Miniflux write token: %w", err)
	}
	data := url.Values{"T": {token}, "output": {"json"}}
	for _, item := range ids.ItemRefs {
		data.Add("i", item.ID)
	}

	req, err = http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/reader/api/0/stream/items/contents", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create Miniflux item contents request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err = c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Miniflux item contents request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Miniflux item contents request failed with status %d", resp.StatusCode)
	}

	result, err := decodeGoogleReaderStreamContents(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("decode stream contents response: %w", err)
	}
	result.Continuation = ids.Continuation
	return result, nil
}

type googleReaderStreamContents struct {
	Updated      int64  `json:"updated"`
	Continuation string `json:"continuation,omitempty"`
	Items        []struct {
		ID        string `json:"id"`
		Title     string `json:"title"`
		Canonical []struct {
			Href string `json:"href"`
		} `json:"canonical"`
		Summary struct {
			Content string `json:"content"`
		} `json:"summary"`
		Published  int64    `json:"published"`
		Updated    int64    `json:"updated"`
		Author     string   `json:"author,omitempty"`
		Categories []string `json:"categories"`
		Origin     struct {
			StreamID string `json:"streamId"`
		} `json:"origin,omitempty"`
	} `json:"items"`
}

func decodeGoogleReaderStreamContents(body io.Reader) (*StreamContentsResult, error) {
	var result googleReaderStreamContents
	if err := json.NewDecoder(body).Decode(&result); err != nil {
		return nil, err
	}

	articles := make([]Article, 0, len(result.Items))
	for _, item := range result.Items {
		var articleURL string
		if len(item.Canonical) > 0 {
			articleURL = item.Canonical[0].Href
		}

		articles = append(articles, Article{
			ID:             item.ID,
			Title:          item.Title,
			URL:            articleURL,
			Content:        item.Summary.Content,
			Published:      time.Unix(item.Published, 0),
			Updated:        googleReaderUpdatedTime(item.Updated),
			Author:         item.Author,
			Categories:     item.Categories,
			OriginStreamID: item.Origin.StreamID,
		})
	}

	return &StreamContentsResult{
		Items:        articles,
		Continuation: result.Continuation,
		Updated:      result.Updated,
	}, nil
}

func googleReaderUpdatedTime(value int64) time.Time {
	// FreshRSS reports crawlTimeMsec, while Miniflux reports Unix seconds.
	if value > 100_000_000_000 {
		value /= 1000
	}
	return time.Unix(value, 0)
}

// System tags for Google Reader API
const (
	TagRead    = "user/-/state/com.google/read"
	TagStarred = "user/-/state/com.google/starred"
)

// editTag is a helper function to add or remove tags from items
func (c *Client) editTag(ctx context.Context, itemIDs []string, addTag string, removeTag string) error {
	if c.authToken == "" {
		return fmt.Errorf("not authenticated")
	}

	if len(itemIDs) == 0 {
		return nil
	}

	token, err := c.GetToken(ctx)
	if err != nil {
		return fmt.Errorf("get token: %w", err)
	}

	data := url.Values{}
	data.Set("T", token)

	// Add all item IDs - Google Reader API supports multiple i parameters
	for _, id := range itemIDs {
		data.Add("i", id)
	}

	// Add tag if specified
	if addTag != "" {
		data.Set("a", addTag)
	}

	// Remove tag if specified
	if removeTag != "" {
		data.Set("r", removeTag)
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		c.baseURL+"/reader/api/0/edit-tag",
		strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("create edit-tag request: %w", err)
	}

	req.Header.Set("Authorization", "GoogleLogin auth="+c.authToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("edit-tag request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("edit-tag returned HTTP %d", resp.StatusCode)
	}
	_, _ = io.Copy(io.Discard, resp.Body)

	return nil
}

// MarkAsRead marks articles as read
func (c *Client) MarkAsRead(ctx context.Context, articleIDs []string) error {
	return c.editTag(ctx, articleIDs, TagRead, "")
}

// MarkAsReadBatch is an alias for MarkAsRead for batch operations
func (c *Client) MarkAsReadBatch(ctx context.Context, itemIDs []string) error {
	return c.MarkAsRead(ctx, itemIDs)
}

// MarkAsUnread marks articles as unread
func (c *Client) MarkAsUnread(ctx context.Context, articleIDs []string) error {
	return c.editTag(ctx, articleIDs, "", TagRead)
}

// MarkAsUnreadBatch marks multiple articles as unread
func (c *Client) MarkAsUnreadBatch(ctx context.Context, itemIDs []string) error {
	return c.MarkAsUnread(ctx, itemIDs)
}

// StarBatch adds star to articles
func (c *Client) StarBatch(ctx context.Context, itemIDs []string) error {
	return c.editTag(ctx, itemIDs, TagStarred, "")
}

// UnstarBatch removes star from articles
func (c *Client) UnstarBatch(ctx context.Context, itemIDs []string) error {
	return c.editTag(ctx, itemIDs, "", TagStarred)
}

// SubscribeToFeed creates a Google Reader subscription on either provider.
func (c *Client) SubscribeToFeed(ctx context.Context, feedURL, title string) error {
	return c.editSubscription(ctx, "subscribe", "feed/"+feedURL, title)
}

func (c *Client) editSubscription(ctx context.Context, action, stream, title string) error {
	if !strings.HasPrefix(stream, "feed/") || len(stream) <= 5 || (action != "subscribe" && action != "unsubscribe") {
		return errors.New("invalid subscription change")
	}
	token, err := c.GetToken(ctx)
	if err != nil {
		return fmt.Errorf("get subscription write token: %w", err)
	}
	data := url.Values{"T": {strings.TrimSpace(token)}, "ac": {action}, "s": {stream}}
	if title != "" {
		data.Set("t", title)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/reader/api/0/subscription/edit", strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "GoogleLogin auth="+c.authToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := *c.httpClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send subscription change: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("subscription change returned HTTP %d", resp.StatusCode)
	}
	return nil
}

// SyncService handles synchronization between MrRSS and FreshRSS
type SyncService struct {
	client *Client
	db     Database
}

// Database interface for FreshRSS sync operations
type Database interface {
	GetFeeds() ([]models.Feed, error)
	AddFeed(feed *models.Feed) (int64, error)
	SaveArticles(ctx context.Context, articles []*models.Article) error
	GetArticles(filter string, feedID int64, category string, showHidden bool, limit, offset int) ([]models.Article, error)
}

// NewSyncService creates a new sync service
func NewSyncService(serverURL, username, password string, db Database) *SyncService {
	return &SyncService{
		client: NewClient(serverURL, username, password),
		db:     db,
	}
}

// Sync performs a bidirectional sync
func (s *SyncService) Sync(ctx context.Context) error {
	// Login to FreshRSS
	if err := s.client.Login(ctx); err != nil {
		return fmt.Errorf("login to FreshRSS: %w", err)
	}

	// Get categories from FreshRSS to build category hierarchy
	categories, err := s.client.GetCategories(ctx)
	if err != nil {
		log.Printf("Failed to get categories, continuing without category sync: %v", err)
		categories = []Category{} // Continue without categories
	}

	// Create category map for quick lookup
	categoryMap := make(map[string]Category)
	for _, cat := range categories {
		categoryMap[cat.ID] = cat
	}

	// Get subscriptions from FreshRSS
	subscriptions, err := s.client.GetSubscriptions(ctx)
	if err != nil {
		return fmt.Errorf("get subscriptions: %w", err)
	}

	// Sync feeds: Add missing feeds to local database
	localFeeds, err := s.db.GetFeeds()
	if err != nil {
		return fmt.Errorf("get local feeds: %w", err)
	}

	// Create a map of local feed URLs for quick lookup
	localFeedMap := make(map[string]int64)
	for _, feed := range localFeeds {
		localFeedMap[feed.URL] = feed.ID
	}

	// Add missing feeds
	for _, sub := range subscriptions {
		if _, exists := localFeedMap[sub.URL]; !exists {
			// Build category path from FreshRSS categories (support nested folders)
			category := s.buildCategoryPath(sub.Categories, categoryMap)

			feed := &models.Feed{
				Title:       sub.Title,
				URL:         sub.URL,
				Category:    category,
				LastUpdated: time.Now(),
			}

			_, err := s.db.AddFeed(feed)
			if err != nil {
				log.Printf("Failed to add feed %s: %v", sub.URL, err)
				continue
			}
			log.Printf("Added feed: %s (category: %s)", sub.Title, category)
		}
	}

	// Get unread articles from FreshRSS
	result, err := s.client.GetStreamContents(ctx, "user/-/state/com.google/reading-list",
		[]string{TagRead}, 100, "") // Get up to 100 unread articles
	if err != nil {
		return fmt.Errorf("get unread articles: %w", err)
	}
	freshArticles := result.Items

	// Create or get FreshRSS feed for synced articles
	freshRSSFeedID, err := s.getOrCreateFreshRSSFeed()
	if err != nil {
		return fmt.Errorf("create FreshRSS feed: %w", err)
	}

	// Get existing FreshRSS articles to avoid duplicates
	existingArticles, err := s.db.GetArticles("unread", freshRSSFeedID, "", false, 1000, 0) // Get unread articles only
	if err != nil {
		return fmt.Errorf("get existing articles: %w", err)
	}

	// Create a map of existing article URLs for quick lookup
	existingArticleMap := make(map[string]bool)
	for _, article := range existingArticles {
		existingArticleMap[article.URL] = true
	}

	// Convert FreshRSS articles to MrRSS articles (only new ones)
	mrssArticles := make([]*models.Article, 0, len(freshArticles))
	for _, freshArt := range freshArticles {
		// Skip if article already exists
		if existingArticleMap[freshArt.URL] {
			continue
		}

		article := &models.Article{
			FeedID:         freshRSSFeedID,
			FreshRSSItemID: freshArt.ID,
			Title:          freshArt.Title,
			URL:            freshArt.URL,
			Summary:        freshArt.Content, // Store FreshRSS content as summary
			PublishedAt:    freshArt.Published,
			IsRead:         false, // FreshRSS unread articles
			IsFavorite:     false,
			IsHidden:       false,
		}
		mrssArticles = append(mrssArticles, article)
	}

	// Save new articles to database
	if len(mrssArticles) > 0 {
		if err := s.db.SaveArticles(ctx, mrssArticles); err != nil {
			return fmt.Errorf("save articles: %w", err)
		}
		log.Printf("Synced %d new articles from FreshRSS", len(mrssArticles))
	}

	log.Printf("FreshRSS sync completed successfully")
	return nil
}
func (s *SyncService) getOrCreateFreshRSSFeed() (int64, error) {
	// Check if FreshRSS feed already exists
	feeds, err := s.db.GetFeeds()
	if err != nil {
		return 0, err
	}

	for _, feed := range feeds {
		if feed.URL == "freshrss://synced" {
			return feed.ID, nil
		}
	}

	// Create new FreshRSS feed
	freshRSSFeed := &models.Feed{
		Title:       "FreshRSS Synced Articles",
		URL:         "freshrss://synced",
		Description: "Articles synced from FreshRSS server",
		Category:    "FreshRSS",
		LastUpdated: time.Now(),
	}

	return s.db.AddFeed(freshRSSFeed)
}

// buildCategoryPath builds a category path from FreshRSS categories
// Supports nested folder structure by parsing category labels that contain "/"
func (s *SyncService) buildCategoryPath(categories []Category, categoryMap map[string]Category) string {
	if len(categories) == 0 {
		return ""
	}

	// Use the first category from the subscription
	categoryID := categories[0].ID

	// Look up the category in our map to get the full label
	if cat, exists := categoryMap[categoryID]; exists {
		label := cat.Label
		// FreshRSS supports nested categories with "/" separator
		// The label itself may contain "/" for hierarchy (e.g., "Tech/News")
		// MrRSS already uses "/" as category separator, so we can use it directly
		return label
	}

	// Fallback: try to extract label from category ID
	if strings.HasPrefix(categoryID, "user/-/label/") {
		label := strings.TrimPrefix(categoryID, "user/-/label/")
		// Check if this label exists in our category map (in case of different ID formats)
		for _, cat := range categoryMap {
			if cat.Label == label {
				return label
			}
		}
		return label
	}

	// Last resort: use the ID as-is if it looks like a label
	if !strings.HasPrefix(categoryID, "user/-/") {
		return categoryID
	}

	return ""
}
