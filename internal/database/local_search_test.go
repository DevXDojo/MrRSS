package database

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"MrRSS/internal/localtext"
)

func TestLocalArticleSearchBilingualAndRelated(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "reader.db")
	db := openLocalSearchTestDB(t, path)
	now := time.Now().UTC()
	tech := addLocalSearchFeed(t, db, "Developer Bench", "Tech/Programming", "Software development and profiling")
	lifestyle := addLocalSearchFeed(t, db, "Everyday Life", "生活", "Trips and recipes")
	add := func(feedID int64, title, summary string) int64 {
		t.Helper()
		return addLocalSearchArticle(t, db, feedID, title, summary, now)
	}
	browser := add(tech, "Diagnosing main-thread bottlenecks", "Find long tasks and reduce jank in Chrome DevTools.")
	zhBrowser := add(tech, "定位网页滑动掉帧的原因", "通过开发者工具识别阻塞主线程的长任务，改善页面响应速度。")
	sqlite := add(tech, "如何让 SQLite 查询更快", "用索引与执行计划优化数据库查询。")
	sourdough := add(lifestyle, "Baking a sourdough loaf at home", "Mix flour, water and starter. Let the dough rise before baking.")
	add(lifestyle, "日本冬季铁路旅行", "白雪覆盖的村庄，沿线观光列车和温泉。")
	add(lifestyle, "Choosing a tripod for night photography", "Take sharp photos after sunset with a stable tripod.")
	solar := add(lifestyle, "太阳能发电的运维成本", "光伏面板与逆变器维护支出。")
	hidden := add(tech, "Diagnosing browser lag", "Slow pages and slow scripts")
	if _, err := db.Exec("UPDATE articles SET is_hidden = 1 WHERE id = ?", hidden); err != nil {
		t.Fatal(err)
	}
	for i, title := range []string{"Rust lifetime elision", "Pan-seared salmon", "低成本租房经验", "A hiking gear checklist", "读懂房地产利率", "Solid-state battery developments", "极简产品视觉设计手册"} {
		add([]int64{tech, lifestyle}[i%2], title, "")
	}
	old := addLocalSearchArticle(t, db, tech, "浏览器性能排查", "", now.AddDate(0, 0, -20))
	if _, err := db.Exec("UPDATE articles SET is_read = 1 WHERE id = ?", browser); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		query   string
		want    int64
		exclude []int64
	}{
		{"Diagnosing main-thread bottlenecks", browser, []int64{hidden}},
		{"最近一周未读的浏览器性能分析文章", zhBrowser, []int64{old, browser, hidden}},
		{"unread articles about browser performance from the last week", zhBrowser, []int64{old, browser, hidden}},
		{"加快 SQL 读写", sqlite, []int64{hidden}},
		{"用天然酵母做面包", sourdough, []int64{hidden}},
		{"solar power maintenance", solar, []int64{hidden}},
	}
	for _, tt := range cases {
		t.Run(tt.query, func(t *testing.T) {
			results, err := db.SearchLocalArticles(ctx, localtext.ParseQuery(tt.query, now))
			if err != nil {
				t.Fatal(err)
			}
			ids := localSearchIDs(t, results)
			if len(ids) == 0 || ids[0] != tt.want {
				t.Errorf("first result for %q = %v, want article %d", tt.query, ids, tt.want)
			}
			for _, excluded := range tt.exclude {
				if slices.Contains(ids, excluded) {
					t.Errorf("article %d should be filtered out", excluded)
				}
			}
		})
	}
	noise, err := db.SearchLocalArticles(ctx, localtext.Query{Text: "霓虹灯失而复得自由落体"})
	if err != nil || len(noise) != 0 {
		t.Fatalf("unrelated query returned %v, error %v", localSearchIDs(t, noise), err)
	}
	var lexicalMatches int
	err = db.QueryRow(`SELECT count(*) FROM local_search_fts WHERE rowid = ? AND local_search_fts MATCH ?`,
		solar, localtext.MatchExpression(localtext.Terms("solar power maintenance"))).Scan(&lexicalMatches)
	if err != nil || lexicalMatches != 0 {
		t.Fatalf("expected the solar result to require vector recall, lexical matches %d, error %v", lexicalMatches, err)
	}

	related, err := db.RelatedLocalArticles(ctx, browser)
	if err != nil {
		t.Fatal(err)
	}
	relatedIDs := localSearchIDs(t, related)
	if !slices.Contains(relatedIDs, zhBrowser) {
		t.Errorf("missing cross-language related article: %v", relatedIDs)
	}
	for _, excluded := range []int64{browser, hidden, sourdough, sqlite} {
		if slices.Contains(relatedIDs, excluded) {
			t.Errorf("unrelated, hidden or current article %d was recommended", excluded)
		}
	}
}

func TestLocalArticleSearchAppendsLiteralMatchesAfterRankedResults(t *testing.T) {
	ctx := context.Background()
	db := openLocalSearchTestDB(t, filepath.Join(t.TempDir(), "reader.db"))
	feed := addLocalSearchFeed(t, db, "Feed", "", "")
	now := time.Now().UTC()
	semantic := addLocalSearchArticle(t, db, feed, "太阳能发电的运维成本", "光伏面板与逆变器维护支出。", now.Add(-time.Hour))
	overlap := addLocalSearchArticle(t, db, feed, "Solar power maintenance checklist", "", now.Add(-time.Hour))
	longSummary := strings.Repeat("Weekend notes. ", 150) + "SOLAR POWER MAINTENANCE"
	literal := addLocalSearchArticle(t, db, feed, "Weekend journal", longSummary, now)
	older := addLocalSearchArticle(t, db, feed, "Older journal", longSummary, now.Add(-8*24*time.Hour))
	read := addLocalSearchArticle(t, db, feed, "Finished journal", longSummary, now)
	hidden := addLocalSearchArticle(t, db, feed, "Hidden journal", longSummary, now)
	if _, err := db.Exec("UPDATE articles SET is_read = 1 WHERE id = ?", read); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE articles SET is_hidden = 1 WHERE id = ?", hidden); err != nil {
		t.Fatal(err)
	}

	query := localtext.Query{Text: "solar power maintenance", Since: now.Add(-7 * 24 * time.Hour), Unread: true}
	results, err := db.SearchLocalArticles(ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	ids := localSearchIDs(t, results)
	if len(ids) != 3 || ids[2] != literal ||
		!slices.Contains(ids[:2], semantic) || !slices.Contains(ids[:2], overlap) {
		t.Fatalf("results = %v, want ranked articles %d and %d followed by literal match %d", ids, semantic, overlap, literal)
	}
	for _, excluded := range []int64{older, read, hidden} {
		if slices.Contains(ids, excluded) {
			t.Errorf("matched out-of-scope article %d", excluded)
		}
	}
}

func TestLocalArticleSearchFindsLiteralSubstringWithoutIndexedMatch(t *testing.T) {
	db := openLocalSearchTestDB(t, filepath.Join(t.TempDir(), "reader.db"))
	feed := addLocalSearchFeed(t, db, "Feed", "", "")
	id := addLocalSearchArticle(t, db, feed, "我的数据", "", time.Now())

	results, err := db.SearchLocalArticles(context.Background(), localtext.Query{Text: "我"})
	if err != nil {
		t.Fatal(err)
	}
	if ids := localSearchIDs(t, results); !slices.Equal(ids, []int64{id}) {
		t.Fatalf("results = %v, want article %d", ids, id)
	}
}

func TestLocalArticleSearchRefreshesLegacyRowsAndCachedContent(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "reader.db")
	db := openLocalSearchTestDB(t, path)
	feed := addLocalSearchFeed(t, db, "Feed", "", "")
	article := addLocalSearchArticle(t, db, feed, "Local notes", "", time.Now())
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openLocalSearchTestDB(t, path)
	find := func(query string, want bool) {
		t.Helper()
		results, err := db.SearchLocalArticles(ctx, localtext.Query{Text: query})
		if err != nil {
			t.Fatal(err)
		}
		if found := slices.Contains(localSearchIDs(t, results), article); found != want {
			t.Errorf("search %q found article = %v, want %v", query, found, want)
		}
	}
	find("Local notes", true)
	newArticle := addLocalSearchArticle(t, db, feed, "Building a rubidium clock", "", time.Now())
	results, err := db.SearchLocalArticles(ctx, localtext.Query{Text: "rubidium clock"})
	if err != nil || !slices.Contains(localSearchIDs(t, results), newArticle) {
		t.Fatalf("newly refreshed article was missed, error %v", err)
	}
	if err := db.SetArticleContent(article, "<article>Ferrofluids in acoustic actuators</article>"); err != nil {
		t.Fatal(err)
	}
	find("ferrofluids", true)
	if _, err := db.Exec("DELETE FROM article_contents WHERE article_id = ?", article); err != nil {
		t.Fatal(err)
	}
	find("ferrofluids", false)
	if _, err := db.Exec("UPDATE articles SET title = ? WHERE id = ?", "Hydroponic orchids", article); err != nil {
		t.Fatal(err)
	}
	find("Hydroponic orchids", true)
	find("Local notes", false)
	if _, err := db.Exec("DELETE FROM articles WHERE id = ?", article); err != nil {
		t.Fatal(err)
	}
	find("Hydroponic orchids", false)
}

func TestSuggestFeedCategoryBilingualAndUncertain(t *testing.T) {
	db := openLocalSearchTestDB(t, filepath.Join(t.TempDir(), "reader.db"))
	tech := addLocalSearchFeed(t, db, "软件开发与 Rust", "技术/编程", "Rust 系统编程，内存安全和代码实践")
	cooking := addLocalSearchFeed(t, db, "Home Cooking", "Cooking", "Recipes and home kitchens")
	_ = addLocalSearchArticle(t, db, tech, "Rust 所有权与生命周期", "", time.Now())
	_ = addLocalSearchArticle(t, db, cooking, "Homemade tomato soup", "", time.Now())
	for _, tt := range []struct{ title, description, recent, want string }{
		{"Rust Programming Weekly", "Software development with Rust", "Understanding ownership and borrowing", "技术/编程"},
		{"家常菜食谱", "简单烹饪技巧", "自制番茄汤", "Cooking"},
		{"Untitled", "", "", ""},
		{"Ancient Egyptian ceramics", "Museum exhibitions and archaeology", "", ""},
	} {
		t.Run(tt.title, func(t *testing.T) {
			suggestion, err := db.SuggestFeedCategory(context.Background(), localtext.FeedSample{
				Title: tt.title, Description: tt.description, RecentTitles: tt.recent,
			})
			if err != nil || suggestion != tt.want {
				t.Errorf("suggestion = %q, error %v; want %q", suggestion, err, tt.want)
			}
		})
	}
}

func openLocalSearchTestDB(t *testing.T, path string) *DB {
	t.Helper()
	db, err := NewDB(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	return db
}

func addLocalSearchFeed(t *testing.T, db *DB, title, category, description string) int64 {
	t.Helper()
	row, err := db.Exec("INSERT INTO feeds (url, title, category, description) VALUES (?, ?, ?, ?)",
		"https://example.com/"+title, title, category, description)
	if err != nil {
		t.Fatal(err)
	}
	id, err := row.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func addLocalSearchArticle(t *testing.T, db *DB, feedID int64, title, summary string, published time.Time) int64 {
	t.Helper()
	row, err := db.Exec("INSERT INTO articles (feed_id, title, url, published_at, original_summary) VALUES (?, ?, ?, ?, ?)",
		feedID, title, "https://example.com/"+title, published, summary)
	if err != nil {
		t.Fatal(err)
	}
	id, err := row.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func localSearchIDs(t *testing.T, results []LocalSearchResult) []int64 {
	t.Helper()
	var ids []int64
	for _, result := range results {
		t.Logf("%d %s", result.ID, result.Title)
		ids = append(ids, result.ID)
	}
	return ids
}
