// Package articleevidence extracts and selects readable, numbered article blocks for AI.
package articleevidence

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"MrRSS/internal/ai"
	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

type Block struct {
	ID      int
	Heading string
	Text    string
}

func (b Block) String() string {
	if b.Heading == "" || b.Heading == b.Text {
		return fmt.Sprintf("[P%d] %s", b.ID, b.Text)
	}
	return fmt.Sprintf("[P%d] %s — %s", b.ID, b.Heading, b.Text)
}

func Format(blocks []Block) string {
	var result strings.Builder
	var heading string
	for _, block := range blocks {
		if block.Heading != heading && block.Heading != "" && block.Heading != block.Text {
			fmt.Fprintf(&result, "\n%s\n", block.Heading)
		}
		heading = block.Heading
		fmt.Fprintf(&result, "[P%d] %s\n", block.ID, block.Text)
	}
	return result.String()
}

// Extract keeps paragraph boundaries, headings, and table cell separators.
func Extract(content string) []Block {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(content))
	if err != nil {
		return nil
	}
	doc.Find("script,style,template,noscript").Remove()
	var blocks []Block
	var buffer strings.Builder
	var heading string
	add := func(text string) {
		runes := []rune(strings.Join(strings.Fields(text), " "))
		for len(runes) > 0 {
			end := min(len(runes), 1000)
			if end < len(runes) {
				for i := end - 1; i > end-120; i-- {
					if unicode.IsSpace(runes[i]) || strings.ContainsRune("。！？；", runes[i]) {
						end = i + 1
						break
					}
				}
			}
			if text := strings.TrimSpace(string(runes[:end])); text != "" {
				blocks = append(blocks, Block{ID: len(blocks) + 1, Heading: heading, Text: text})
			}
			runes = runes[end:]
		}
	}
	flush := func() {
		add(buffer.String())
		buffer.Reset()
	}
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			buffer.WriteString(node.Data)
			return
		}
		switch node.Data {
		case "h1", "h2", "h3", "h4", "h5", "h6":
			flush()
			title := []rune(strings.Join(strings.Fields(goquery.NewDocumentFromNode(node).Text()), " "))
			heading = string(title[:min(160, len(title))])
			add(string(title))
			return
		case "tr":
			flush()
			var cells []string
			for cell := node.FirstChild; cell != nil; cell = cell.NextSibling {
				if cell.Data == "td" || cell.Data == "th" {
					cells = append(cells, goquery.NewDocumentFromNode(cell).Text())
				}
			}
			add(strings.Join(cells, " | "))
			return
		case "br":
			flush()
			return
		}
		switch node.Data {
		case "p", "li", "div", "article", "section", "blockquote", "pre", "dt", "dd", "figcaption", "table":
			flush()
			defer flush()
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	if body := doc.Find("body").Get(0); body != nil {
		walk(body)
		flush()
	}
	return blocks
}

func Cost(block Block) int64 {
	return ai.EstimateTokens(block.String())
}

func TotalCost(blocks []Block) int64 {
	var total int64
	for _, block := range blocks {
		total += Cost(block)
	}
	return total
}

// Spread samples across the article when its complete text exceeds the budget.
func Spread(blocks []Block, budget int64) []Block {
	if TotalCost(blocks) <= budget {
		return blocks
	}
	const regions = 6
	selected := make([]Block, 0, len(blocks))
	var carry int64
	for i := range regions {
		start, end := len(blocks)*i/regions, len(blocks)*(i+1)/regions
		available := budget/regions + carry
		for remaining := range end - start {
			index := start + remaining
			if i == regions-1 {
				index = end - remaining - 1
			}
			cost := Cost(blocks[index])
			if cost <= available {
				selected = append(selected, blocks[index])
				available -= cost
			}
		}
		carry = available
	}
	sort.Slice(selected, func(i, j int) bool { return selected[i].ID < selected[j].ID })
	return selected
}

// Relevant prioritizes the current question and uses recent questions to
// disambiguate follow-ups. The result stays in article order.
func Relevant(blocks []Block, question, previous string, budget int64) []Block {
	if TotalCost(blocks) <= budget {
		return blocks
	}
	currentTerms, previousTerms := searchTerms(question), searchTerms(previous)
	type match struct {
		index int
		score int
	}
	var matches []match
	for i, block := range blocks {
		terms := searchTerms(block.Heading + " " + block.Text)
		score := 0
		for term := range terms {
			if currentTerms[term] {
				score += 4
			}
			if previousTerms[term] {
				score++
			}
		}
		if score > 0 {
			matches = append(matches, match{i, score})
		}
	}
	if len(matches) == 0 {
		return Spread(blocks, budget)
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	selected := make(map[int]bool)
	remaining := budget
	for _, match := range matches {
		for _, index := range []int{match.index, match.index + 1, match.index - 1} {
			if index < 0 || index >= len(blocks) || selected[index] {
				continue
			}
			cost := Cost(blocks[index])
			if cost <= remaining {
				selected[index] = true
				remaining -= cost
			}
		}
		if remaining < 30 {
			break
		}
	}
	result := make([]Block, 0, len(selected))
	for index, block := range blocks {
		if selected[index] {
			result = append(result, block)
		}
	}
	return result
}

func searchTerms(text string) map[string]bool {
	terms := make(map[string]bool)
	var word strings.Builder
	var previous rune
	flush := func() {
		if word.Len() > 0 {
			value := word.String()
			if len(value) > 2 || (len(value) == 2 && value[0] >= '0' && value[0] <= '9') {
				terms[value] = true
			}
			word.Reset()
		}
	}
	for _, r := range strings.ToLower(text) {
		switch {
		case unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r):
			flush()
			if previous != 0 {
				terms[string([]rune{previous, r})] = true
			}
			previous = r
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			previous = 0
			word.WriteRune(r)
		default:
			previous = 0
			flush()
		}
	}
	flush()
	return terms
}
