package freshrss

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"MrRSS/internal/database"
	"MrRSS/internal/models"
	"MrRSS/internal/utils/httputil"
)

var ErrUnsupportedSubscription = errors.New("not a shareable subscription")

func (c *Client) accountID() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(c.baseURL+"\x00"+c.username)))
}

func shareable(ctx context.Context, db *database.DB, f *models.Feed, automatic bool) bool {
	u, err := url.Parse(f.URL)
	if err != nil || !httputil.IsPublicWebURL(u) || u.Fragment != "" || f.IsFreshRSSSource ||
		f.ScriptPath != "" || f.XPathItem != "" || f.EmailAddress != "" || f.ProxyURL != "" ||
		(f.Type != "" && f.Type != "rss") {
		return false
	}
	// The default form selection follows the application proxy, even while
	// it is off. Recheck the effective setting before every queued upload.
	if f.ProxyEnabled {
		enabled, err := db.GetSettingContext(ctx, "proxy_enabled")
		if err != nil || enabled != "false" {
			return false
		}
	}
	// Query strings often include private tokens. Require an individual decision.
	return !automatic || (u.RawQuery == "" && !f.HideFromTimeline)
}

// QueueNewSubscription is called only by interactive URL addition, never
// during imports, background refreshes, or a remote subscription pull.
func QueueNewSubscription(ctx context.Context, db *database.DB, feed *models.Feed) error {
	if !shareable(ctx, db, feed, true) {
		return nil
	}
	provider, err := db.GetSettingContext(ctx, "reader_subscription_target")
	if err != nil || !database.ValidReaderProvider(provider) {
		return err
	}
	enabled, err := db.GetSettingContext(ctx, provider+"_enabled")
	if err != nil || enabled != "true" {
		return err
	}
	server, user, _, err := db.GetReaderConfig(provider)
	if err != nil || user == "" || server == "" {
		return err
	}
	account := NewClientForProvider(server, user, "", provider).accountID()
	return db.QueueReaderSubscription(ctx, feed, provider, account)
}

// ChangeSubscription handles a confirmed single-feed action. Unsubscribes
// never run later in the background after a failed confirmation or request.
func ChangeSubscription(ctx context.Context, db *database.DB, provider string, id int64, remove bool) error {
	if !database.ValidReaderProvider(provider) {
		return ErrUnsupportedSubscription
	}
	release, ok := AcquireSync(db, provider)
	if !ok {
		return ErrSyncRunning
	}
	defer release()
	enabled, err := db.GetSettingContext(ctx, provider+"_enabled")
	if err != nil || enabled != "true" {
		return ErrUnsupportedSubscription
	}
	server, user, password, err := db.GetReaderConfig(provider)
	if err != nil || server == "" || user == "" || password == "" {
		return ErrUnsupportedSubscription
	}
	s := NewBidirectionalSyncServiceForProvider(server, user, password, provider, db)
	f, err := db.GetFeedByID(id)
	if err != nil || (remove && (!f.IsFreshRSSSource || f.SyncProvider != provider || f.FreshRSSStreamID == "")) || (!remove && !shareable(ctx, db, f, false)) {
		return ErrUnsupportedSubscription
	}
	conflict, err := db.ReaderSubscriptionConflict(ctx, f, provider, !remove)
	if err != nil {
		return err
	}
	if conflict {
		return database.ErrSubscriptionConflict
	}
	if err := s.client.Login(ctx); err != nil {
		return err
	}
	subs, err := s.client.GetSubscriptions(ctx)
	if err != nil {
		return err
	}
	if !remove {
		_, err = s.upload(ctx, f, subs)
		return err
	}
	links, err := db.LocalReaderLinks(ctx, provider)
	if err != nil {
		return err
	}
	if account := links[id]; account != "" && account != s.client.accountID() {
		return database.ErrSubscriptionConflict
	}
	sub, ok := findSubscription(subs, f.URL)
	if !ok || sub.ID != f.FreshRSSStreamID {
		return database.ErrSubscriptionConflict
	}
	if err := s.client.editSubscription(ctx, "unsubscribe", sub.ID, ""); err != nil {
		return err
	}
	subs, err = s.client.GetSubscriptions(ctx)
	if err != nil {
		return err
	}
	for _, sub := range subs {
		if sub.URL == f.URL || sub.ID == f.FreshRSSStreamID {
			return database.ErrSubscriptionConflict
		}
	}
	return db.DetachReaderSubscription(ctx, f)
}

func findSubscription(subs []Subscription, raw string) (Subscription, bool) {
	for _, sub := range subs {
		if sub.URL == raw && strings.HasPrefix(sub.ID, "feed/") {
			return sub, true
		}
	}
	return Subscription{}, false
}

func (s *BidirectionalSyncService) upload(ctx context.Context, f *models.Feed, subs []Subscription) ([]Subscription, error) {
	opts, err := s.db.GetFeedContentOptions(ctx, f.ID)
	if err != nil {
		return subs, err
	}
	if opts.HasCookie {
		return subs, ErrUnsupportedSubscription
	}
	sub, exists := findSubscription(subs, f.URL)
	if !exists {
		if err := s.client.SubscribeToFeed(ctx, f.URL, f.Title); err != nil {
			return subs, err
		}
		refreshed, err := s.client.GetSubscriptions(ctx)
		if err != nil {
			return subs, err
		}
		subs = refreshed
		sub, exists = findSubscription(subs, f.URL)
		if !exists {
			return subs, database.ErrSubscriptionConflict
		}
	}
	return subs, s.db.LinkReaderSubscription(ctx, f, s.provider, s.client.accountID(), sub.ID)
}

func (s *BidirectionalSyncService) uploadPending(ctx context.Context, subs []Subscription) ([]Subscription, error) {
	target, err := s.db.GetSettingContext(ctx, "reader_subscription_target")
	if err != nil || target != s.provider {
		return subs, err
	}
	ids, err := s.db.PendingReaderSubscriptions(ctx, s.provider, s.client.accountID())
	if err != nil {
		return subs, err
	}
	var firstErr error
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return subs, err
		}
		active, err := s.db.GetSettingContext(ctx, "reader_subscription_target")
		if err != nil || active != s.provider {
			return subs, err
		}
		f, err := s.db.GetFeedByID(id)
		if err != nil || !shareable(ctx, s.db, f, true) {
			continue
		}
		conflict, err := s.db.ReaderSubscriptionConflict(ctx, f, s.provider, true)
		if err != nil {
			return subs, err
		}
		if conflict {
			continue
		}
		subs, err = s.upload(ctx, f, subs)
		if err != nil && firstErr == nil {
			firstErr = fmt.Errorf("upload subscription: %w", err)
		}
	}
	return subs, firstErr
}
