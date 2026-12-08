package aoc

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/brotherlogic/adventofcode-agentic/internal/puzzle"
	"golang.org/x/net/html"
)

var (
	reWaitMinSec    = regexp.MustCompile(`(?i)you have\s+(\d+)\s*m\s+(\d+)\s*s\s+left to wait`)
	reWaitSec       = regexp.MustCompile(`(?i)you have\s+(\d+)\s*s\s+left to wait`)
	reWaitMin       = regexp.MustCompile(`(?i)you have\s+(\d+)\s*m\s+left to wait`)
	reWaitOneMinute = regexp.MustCompile(`(?i)(?:please\s+)?wait\s+one\s+minute\b`)
	reWaitNMinutes  = regexp.MustCompile(`(?i)\bwait\s+(\d+)\s+minutes?\b`)
	reWaitNSeconds  = regexp.MustCompile(`(?i)\bwait\s+(\d+)\s+seconds?\b`)
)

// IsAuthenticatedHTML reports whether a parsed AoC HTML document represents an
// authenticated session (<div class="user"> present and no [Log In] / /auth/login link).
func IsAuthenticatedHTML(doc *html.Node) bool {
	if doc == nil {
		return false
	}
	var hasUserDiv, hasLoginLink bool
	walkDOM(doc, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		if n.Data == "div" && hasClass(n, "user") {
			hasUserDiv = true
		}
		if n.Data == "a" {
			if href, ok := getAttr(n, "href"); ok && strings.Contains(strings.ToLower(href), "/auth/login") {
				hasLoginLink = true
				return false
			}
			if strings.EqualFold(strings.TrimSpace(textContent(n)), "[Log In]") {
				hasLoginLink = true
				return false
			}
		}
		return true
	})
	return hasUserDiv && !hasLoginLink
}

// ParseEventsHTML parses AoC's /events page into per-year earned star counts.
func ParseEventsHTML(raw []byte) (*EventSummary, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("%w: empty events HTML", ErrParseFailed)
	}
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrParseFailed, err)
	}
	if !IsAuthenticatedHTML(doc) {
		return nil, ErrAuthExpired
	}

	yearStars := make(map[int32]int32)
	var parseErr error
	walkDOM(doc, func(n *html.Node) bool {
		if n.Type != html.ElementNode || !hasClass(n, "eventlist-event") {
			return true
		}
		year, ok := extractEventYear(n)
		if !ok || year < puzzle.FirstAoCYear {
			return true
		}
		stars, err := extractEventStars(n)
		if err != nil {
			parseErr = err
			return false
		}
		yearStars[year] = stars
		return false
	})
	if parseErr != nil {
		return nil, parseErr
	}
	if len(yearStars) == 0 {
		return nil, fmt.Errorf("%w: no event entries found", ErrParseFailed)
	}
	return &EventSummary{YearStars: yearStars}, nil
}

// ParseCalendarHTML parses AoC's /{year} calendar page into per-day star counts
// initialized across 1..puzzle.DaysInYear(year).
func ParseCalendarHTML(year int32, raw []byte) (*StarCalendar, error) {
	days := puzzle.DaysInYear(year)
	if days <= 0 {
		return nil, fmt.Errorf("%w: invalid AoC year %d", ErrParseFailed, year)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("%w: empty calendar HTML", ErrParseFailed)
	}
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrParseFailed, err)
	}
	if !IsAuthenticatedHTML(doc) {
		return nil, ErrAuthExpired
	}

	calNode := findFirstElement(doc, func(n *html.Node) bool {
		return n.Data == "pre" && hasClass(n, "calendar")
	})
	if calNode == nil {
		return nil, fmt.Errorf("%w: missing calendar element", ErrParseFailed)
	}

	stars := make(map[int32]int32, days)
	for d := int32(1); d <= days; d++ {
		stars[d] = 0
	}

	seenDays := 0
	walkDOM(calNode, func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return true
		}
		day, ok := parseCalendarDayClass(n)
		if !ok || day < 1 || day > days {
			return true
		}
		seenDays++
		switch {
		case hasClass(n, "calendar-verycomplete"):
			stars[day] = 2
		case hasClass(n, "calendar-complete"):
			stars[day] = 1
		default:
			stars[day] = 0
		}
		return true
	})

	if seenDays == 0 {
		return nil, fmt.Errorf("%w: calendar contains no day entries", ErrParseFailed)
	}
	return &StarCalendar{Year: year, Stars: stars}, nil
}

// ParseSpecHTML extracts clean Markdown prose for a single (year, day, part)
// from AoC's /{year}/day/{day} HTML page.
func ParseSpecHTML(year, day, part int32, raw []byte) (*Spec, error) {
	if part != 1 && part != 2 {
		return nil, fmt.Errorf("%w: invalid part %d", ErrParseFailed, part)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("%w: empty day HTML", ErrParseFailed)
	}
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrParseFailed, err)
	}
	if !IsAuthenticatedHTML(doc) {
		return nil, ErrAuthExpired
	}

	var articles []*html.Node
	walkDOM(doc, func(n *html.Node) bool {
		if n.Type == html.ElementNode && n.Data == "article" && hasClass(n, "day-desc") {
			articles = append(articles, n)
			return false
		}
		return true
	})
	if len(articles) == 0 {
		return nil, fmt.Errorf("%w: no day-desc article found", ErrParseFailed)
	}
	if int(part) > len(articles) {
		return nil, ErrPart2Locked
	}

	prose := renderArticleMarkdown(articles[part-1])
	if strings.TrimSpace(prose) == "" {
		return nil, fmt.Errorf("%w: rendered empty spec prose", ErrParseFailed)
	}
	return &Spec{
		Year:  year,
		Day:   day,
		Part:  part,
		Prose: prose,
	}, nil
}

// ParseSubmitHTML parses an Advent of Code POST /{year}/day/{day}/answer HTML response
// into a typed SubmitResult and optional cooldown WaitDuration.
func ParseSubmitHTML(raw []byte) (*SubmitResult, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("%w: empty submit HTML", ErrParseFailed)
	}
	doc, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrParseFailed, err)
	}

	var articleNode *html.Node
	if mainNode := findFirstElement(doc, func(n *html.Node) bool {
		return n.Data == "main"
	}); mainNode != nil {
		articleNode = findFirstElement(mainNode, func(n *html.Node) bool {
			return n.Data == "article"
		})
	}
	var rawMessage string
	if articleNode != nil {
		rawMessage = extractSubmitArticleText(articleNode)
	}

	if !IsAuthenticatedHTML(doc) {
		return &SubmitResult{
			Outcome:    OutcomeAuthExpired,
			RawMessage: rawMessage,
		}, nil
	}
	if articleNode == nil || rawMessage == "" {
		return nil, fmt.Errorf("%w: missing main article in submit HTML", ErrParseFailed)
	}

	lower := strings.ToLower(rawMessage)
	switch {
	case strings.Contains(lower, "that's the right answer!"),
		strings.Contains(lower, "you've finished every puzzle in advent of code"):
		return &SubmitResult{
			Outcome:    OutcomeCorrect,
			RawMessage: rawMessage,
		}, nil
	case strings.Contains(lower, "you don't seem to be solving the right level"),
		strings.Contains(lower, "did you already complete it"):
		return &SubmitResult{
			Outcome:    OutcomeAlreadySolved,
			RawMessage: rawMessage,
		}, nil
	case strings.Contains(lower, "you gave an answer too recently"):
		wait := DefaultSubmitCooldown
		if parsed, ok := parseWaitDuration(rawMessage); ok {
			wait = parsed
		}
		return &SubmitResult{
			Outcome:      OutcomeRateLimited,
			WaitDuration: wait,
			RawMessage:   rawMessage,
		}, nil
	case strings.Contains(lower, "that's not the right answer"):
		outcome := OutcomeWrong
		switch {
		case strings.Contains(lower, "your answer is too high"):
			outcome = OutcomeTooHigh
		case strings.Contains(lower, "your answer is too low"):
			outcome = OutcomeTooLow
		}
		wait := DefaultSubmitCooldown
		if parsed, ok := parseWaitDuration(rawMessage); ok {
			wait = parsed
		}
		return &SubmitResult{
			Outcome:      outcome,
			WaitDuration: wait,
			RawMessage:   rawMessage,
		}, nil
	default:
		return nil, fmt.Errorf("%w: unrecognized submit response", ErrParseFailed)
	}
}

func parseWaitDuration(text string) (time.Duration, bool) {
	if m := reWaitMinSec.FindStringSubmatch(text); len(m) == 3 {
		mins, err1 := strconv.Atoi(m[1])
		secs, err2 := strconv.Atoi(m[2])
		if err1 == nil && err2 == nil {
			d := time.Duration(mins)*time.Minute + time.Duration(secs)*time.Second
			if d > 0 {
				return d, true
			}
		}
	}
	if m := reWaitSec.FindStringSubmatch(text); len(m) == 2 {
		if secs, err := strconv.Atoi(m[1]); err == nil {
			d := time.Duration(secs) * time.Second
			if d > 0 {
				return d, true
			}
		}
	}
	if m := reWaitMin.FindStringSubmatch(text); len(m) == 2 {
		if mins, err := strconv.Atoi(m[1]); err == nil {
			d := time.Duration(mins) * time.Minute
			if d > 0 {
				return d, true
			}
		}
	}
	if reWaitOneMinute.MatchString(text) {
		return time.Minute, true
	}
	if m := reWaitNMinutes.FindStringSubmatch(text); len(m) == 2 {
		if mins, err := strconv.Atoi(m[1]); err == nil {
			d := time.Duration(mins) * time.Minute
			if d > 0 {
				return d, true
			}
		}
	}
	if m := reWaitNSeconds.FindStringSubmatch(text); len(m) == 2 {
		if secs, err := strconv.Atoi(m[1]); err == nil {
			d := time.Duration(secs) * time.Second
			if d > 0 {
				return d, true
			}
		}
	}
	return 0, false
}

func extractSubmitArticleText(article *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n == nil {
			return
		}
		if n.Type == html.ElementNode {
			if isIgnoredElement(n.Data) {
				return
			}
			switch n.Data {
			case "p", "div", "li", "h2", "h3", "pre", "blockquote", "br":
				b.WriteByte(' ')
			}
		} else if n.Type == html.TextNode {
			b.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(article)
	return strings.TrimSpace(collapseInlineWhitespace(b.String()))
}

func walkDOM(n *html.Node, fn func(*html.Node) bool) {
	if n == nil {
		return
	}
	if !fn(n) {
		return
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walkDOM(c, fn)
	}
}

func findFirstElement(n *html.Node, match func(*html.Node) bool) *html.Node {
	var found *html.Node
	walkDOM(n, func(cur *html.Node) bool {
		if cur.Type == html.ElementNode && match(cur) {
			found = cur
			return false
		}
		return true
	})
	return found
}

func hasClass(n *html.Node, target string) bool {
	val, ok := getAttr(n, "class")
	if !ok {
		return false
	}
	for _, tok := range strings.Fields(val) {
		if tok == target {
			return true
		}
	}
	return false
}

func getAttr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val, true
		}
	}
	return "", false
}

func textContent(n *html.Node) string {
	var b strings.Builder
	walkDOM(n, func(cur *html.Node) bool {
		if cur.Type == html.TextNode {
			b.WriteString(cur.Data)
		}
		return true
	})
	return b.String()
}

func extractEventYear(eventNode *html.Node) (int32, bool) {
	link := findFirstElement(eventNode, func(n *html.Node) bool {
		return n.Data == "a"
	})
	if link == nil {
		return 0, false
	}
	if href, ok := getAttr(link, "href"); ok {
		trimmed := strings.Trim(strings.TrimSpace(href), "/")
		if y, err := strconv.ParseInt(trimmed, 10, 32); err == nil {
			return int32(y), true
		}
	}
	text := strings.TrimSpace(textContent(link))
	text = strings.TrimPrefix(text, "[")
	text = strings.TrimSuffix(text, "]")
	if y, err := strconv.ParseInt(strings.TrimSpace(text), 10, 32); err == nil {
		return int32(y), true
	}
	return 0, false
}

func extractEventStars(eventNode *html.Node) (int32, error) {
	span := findFirstElement(eventNode, func(n *html.Node) bool {
		return n.Data == "span" && hasClass(n, "star-count")
	})
	if span == nil {
		return 0, nil
	}
	raw := strings.TrimSpace(textContent(span))
	raw = strings.TrimSuffix(raw, "*")
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	stars, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || stars < 0 {
		return 0, fmt.Errorf("%w: invalid star count %q", ErrParseFailed, textContent(span))
	}
	return int32(stars), nil
}

func parseCalendarDayClass(n *html.Node) (int32, bool) {
	val, ok := getAttr(n, "class")
	if !ok {
		return 0, false
	}
	for _, tok := range strings.Fields(val) {
		if !strings.HasPrefix(tok, "calendar-day") || len(tok) <= len("calendar-day") {
			continue
		}
		suffix := tok[len("calendar-day"):]
		day, err := strconv.ParseInt(suffix, 10, 32)
		if err == nil {
			return int32(day), true
		}
	}
	return 0, false
}

func renderArticleMarkdown(article *html.Node) string {
	var blocks []string
	appendBlocksFromChildren(article, &blocks)
	return strings.Join(blocks, "\n\n")
}

func appendBlocksFromChildren(parent *html.Node, blocks *[]string) {
	var inlineBuf strings.Builder
	flushInline := func() {
		if s := strings.TrimSpace(inlineBuf.String()); s != "" {
			*blocks = append(*blocks, s)
		}
		inlineBuf.Reset()
	}

	for c := parent.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			inlineBuf.WriteString(collapseInlineWhitespace(c.Data))
			continue
		}
		if c.Type != html.ElementNode || isIgnoredElement(c.Data) {
			continue
		}
		switch c.Data {
		case "h2":
			flushInline()
			if s := strings.TrimSpace(renderInlineChildren(c)); s != "" {
				*blocks = append(*blocks, "## "+s)
			}
		case "h3":
			flushInline()
			if s := strings.TrimSpace(renderInlineChildren(c)); s != "" {
				*blocks = append(*blocks, "### "+s)
			}
		case "p":
			flushInline()
			if s := strings.TrimSpace(renderInlineChildren(c)); s != "" {
				*blocks = append(*blocks, s)
			}
		case "pre":
			flushInline()
			rawPre := strings.TrimSuffix(textContent(c), "\n")
			*blocks = append(*blocks, "```\n"+rawPre+"\n```")
		case "ul":
			flushInline()
			if list := renderList(c, false); list != "" {
				*blocks = append(*blocks, list)
			}
		case "ol":
			flushInline()
			if list := renderList(c, true); list != "" {
				*blocks = append(*blocks, list)
			}
		case "div", "section", "blockquote":
			flushInline()
			appendBlocksFromChildren(c, blocks)
		default:
			inlineBuf.WriteString(renderInlineNode(c))
		}
	}
	flushInline()
}

func renderList(listNode *html.Node, ordered bool) string {
	var lines []string
	idx := 1
	for c := listNode.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || c.Data != "li" {
			continue
		}
		item := strings.TrimSpace(renderInlineChildren(c))
		if item == "" {
			continue
		}
		if ordered {
			lines = append(lines, fmt.Sprintf("%d. %s", idx, item))
			idx++
		} else {
			lines = append(lines, "- "+item)
		}
	}
	return strings.Join(lines, "\n")
}

func renderInlineChildren(n *html.Node) string {
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(renderInlineNode(c))
	}
	return b.String()
}

func renderInlineNode(n *html.Node) string {
	switch n.Type {
	case html.TextNode:
		return collapseInlineWhitespace(n.Data)
	case html.ElementNode:
		if isIgnoredElement(n.Data) {
			return ""
		}
		switch n.Data {
		case "code":
			return formatInlineCode(textContent(n))
		case "em", "strong", "b":
			inner := strings.TrimSpace(renderInlineChildren(n))
			if inner == "" {
				return ""
			}
			return "**" + inner + "**"
		case "i":
			inner := strings.TrimSpace(renderInlineChildren(n))
			if inner == "" {
				return ""
			}
			return "*" + inner + "*"
		case "a":
			text := strings.TrimSpace(renderInlineChildren(n))
			href, _ := getAttr(n, "href")
			href = strings.TrimSpace(href)
			if href == "" {
				return text
			}
			if text == "" {
				text = href
			}
			return "[" + text + "](" + href + ")"
		case "br":
			return "\n"
		default:
			return renderInlineChildren(n)
		}
	default:
		return ""
	}
}

func formatInlineCode(s string) string {
	if strings.Contains(s, "`") {
		if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
			return "`` " + s + " ``"
		}
		return "``" + s + "``"
	}
	return "`" + s + "`"
}

func collapseInlineWhitespace(s string) string {
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	inSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !inSpace {
				b.WriteByte(' ')
				inSpace = true
			}
			continue
		}
		inSpace = false
		b.WriteRune(r)
	}
	return b.String()
}

func isIgnoredElement(tag string) bool {
	switch tag {
	case "script", "style", "form", "input", "button", "noscript", "template":
		return true
	default:
		return false
	}
}
