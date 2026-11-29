package localtext

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var nonWords = regexp.MustCompile(`[^\p{L}\p{N}]+`)
var wordRuns = regexp.MustCompile(`\p{Han}+|[\p{Latin}\p{N}]+|\p{L}`)
var stopWords = strings.Fields("a an and are as be by can could do does for from how i in is it me my of on or that the this to want was were what when where why with you 关于 如何 什么 怎么 以及 一个 一些 这个 那个 相关 文章 一篇")

const topicPrefix = "mrrsstopic"

// Topic IDs let common bilingual terms match even when their writing differs.
var topics = [][]string{
	{"人工智能", "artificial intelligence", "ai"},
	{"机器学习", "machine learning"},
	{"大语言模型", "大模型", "large language model", "llm"},
	{"开源", "open source", "opensource"},
	{"编程", "软件开发", "programming", "software development"},
	{"数据库", "database", "databases", "sql", "sqlite"},
	{"浏览器性能", "网页性能", "浏览器卡顿", "网页滑动掉帧", "页面响应速度", "browser performance", "web performance", "chrome devtools"},
	{"主线程", "main thread"},
	{"程序性能", "性能分析", "performance profiling", "profiling"},
	{"容器", "containers", "containerization", "docker"},
	{"信息安全", "网络安全", "cybersecurity", "information security"},
	{"隐私", "privacy"},
	{"投资", "investment", "investing"},
	{"金融", "财经", "finance", "financial markets"},
	{"经济", "economics", "economy"},
	{"利率", "interest rate", "interest rates"},
	{"产品设计", "product design"},
	{"视觉设计", "visual design", "graphic design"},
	{"用户体验", "user experience", "ux"},
	{"摄影", "photography"},
	{"电动车", "电动汽车", "electric vehicle", "electric vehicles"},
	{"可再生能源", "renewable energy"},
	{"食谱", "烹饪", "recipe", "recipes", "cooking"},
	{"旅行", "旅游", "travel", "tourism"},
	{"气候变化", "climate change", "global warming", "全球变暖"},
	{"酸种面包", "天然酵母", "sourdough"},
}

func Limit(value string, size int) string {
	if len(value) <= size {
		return value
	}
	for size > 0 && value[size]&0xc0 == 0x80 {
		size--
	}
	return value[:size]
}

func Normalize(text string) string {
	return strings.TrimSpace(nonWords.ReplaceAllString(strings.ToLower(norm.NFKC.String(text)), " "))
}

func Terms(text string) []string {
	normalized := Normalize(text)
	var tokens []string
	for _, part := range wordRuns.FindAllString(normalized, -1) {
		characters := []rune(part)
		if unicode.Is(unicode.Han, characters[0]) {
			for i := 0; i+1 < len(characters); i++ {
				if token := string(characters[i : i+2]); !slices.Contains(stopWords, token) {
					tokens = append(tokens, token)
				}
			}
			if len(characters) == 1 {
				tokens = append(tokens, part)
			}
		} else if !slices.Contains(stopWords, part) {
			tokens = append(tokens, part)
		}
	}
	phrase := " " + normalized + " "
	var concepts []string
	for i, aliases := range topics {
		for _, alias := range aliases {
			match := strings.Contains(phrase, " "+alias+" ")
			if unicode.Is(unicode.Han, []rune(alias)[0]) {
				match = strings.Contains(normalized, alias)
			}
			if match {
				concepts = append(concepts, topicPrefix+string(rune('a'+i)))
				break
			}
		}
	}
	return append(concepts, tokens...)
}

func MatchExpression(terms []string) string {
	seen := make(map[string]bool)
	var quoted []string
	for _, term := range terms {
		if !seen[term] {
			quoted = append(quoted, `"`+strings.ReplaceAll(term, `"`, `""`)+`"`)
			seen[term] = true
			if len(quoted) == 48 {
				break
			}
		}
	}
	return strings.Join(quoted, " OR ")
}

func SharedTopics(terms []string, indexedText string) int {
	var count int
	for _, term := range terms {
		if !strings.HasPrefix(term, topicPrefix) {
			// Terms puts the topic IDs before regular search tokens.
			break
		}
		if strings.Contains(indexedText, term) {
			count++
		}
	}
	return count
}

type Query struct {
	Text   string
	Since  time.Time
	Unread bool
}

var weekPrefix = regexp.MustCompile(`(?i)^(?:(?:最近|过去)\s*(?:[一1]\s*周|[七7]\s*天)(?:内)?(?:的)?|(?:in the )?(?:past|last) (?:week|7 days)\b)\s*`)
var weekSuffix = regexp.MustCompile(`(?i)\s+(?:from|in|over) the (?:past|last) (?:week|7 days)$`)
var unreadPrefix = regexp.MustCompile(`(?i)^(?:未读(?:的)?|unread\b)\s*`)
var englishArticles = regexp.MustCompile(`(?i)^(?:articles|posts)\s+(?:about|on)\s+`)

func ParseQuery(input string, now time.Time) Query {
	query := Query{Text: strings.TrimSpace(input)}
	for range 2 {
		if weekPrefix.MatchString(query.Text) || weekSuffix.MatchString(query.Text) {
			query.Since = now.AddDate(0, 0, -7)
			query.Text = weekSuffix.ReplaceAllString(weekPrefix.ReplaceAllString(query.Text, ""), "")
		}
		if unreadPrefix.MatchString(query.Text) {
			query.Unread = true
			query.Text = unreadPrefix.ReplaceAllString(query.Text, "")
		}
	}
	query.Text = strings.TrimSpace(englishArticles.ReplaceAllString(query.Text, ""))
	query.Text = strings.TrimSuffix(strings.TrimSuffix(query.Text, "的文章"), "文章")
	return query
}
