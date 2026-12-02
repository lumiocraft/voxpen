// Package style turns a raw speech transcript into text that fits the
// app it is dictated into: an email reads like an email, a chat message
// stays casual, a code comment stays lowercase. Everything here is
// deterministic and offline - no model, no network, no logs.
package style

import (
	"regexp"
	"strings"
)

// Profile is a named set of rewriting rules.
type Profile struct {
	Name           string   `json:"name"`
	Capitalize     bool     `json:"capitalize"`      // sentence-case the output
	FixPronounI    bool     `json:"fix_pronoun_i"`   // lone "i" becomes "I"
	DropFillers    bool     `json:"drop_fillers"`    // remove um/uh/er/ah
	Fillers        []string `json:"fillers"`         // overrides the default filler list
	TrimEndPunct   bool     `json:"trim_end_punct"`  // drop the trailing period (code, chat)
	ForceLowercase bool     `json:"force_lowercase"` // never capitalize (code)
	SignOff        string   `json:"sign_off"`        // appended on its own line when set (email)
}

// Profiles are the built-in profiles, keyed by name.
var Profiles = map[string]Profile{
	"email": {
		Name:        "email",
		Capitalize:  true,
		FixPronounI: true,
		DropFillers: true,
	},
	"chat": {
		Name:         "chat",
		FixPronounI:  true,
		DropFillers:  true,
		TrimEndPunct: true,
	},
	"code": {
		Name:           "code",
		DropFillers:    true,
		TrimEndPunct:   true,
		ForceLowercase: true,
	},
	"raw": {Name: "raw"},
}

// DefaultFillers are removed when a profile drops fillers.
var DefaultFillers = []string{"um", "uh", "er", "erm", "ah", "hmm", "mm"}

// spokenPunct maps spoken punctuation words to their marks. Longer
// phrases come first so "question mark" wins over "mark".
var spokenPunct = []struct{ spoken, mark string }{
	{"question mark", "?"},
	{"exclamation mark", "!"},
	{"exclamation point", "!"},
	{"new paragraph", "\n\n"},
	{"new line", "\n"},
	{"semicolon", ";"},
	{"semi colon", ";"},
	{"full stop", "."},
	{"period", "."},
	{"comma", ","},
	{"colon", ":"},
	{"open quote", "\""},
	{"close quote", "\""},
	{"open parenthesis", "("},
	{"close parenthesis", ")"},
	{"dash", " - "},
}

var wordRe = regexp.MustCompile(`[A-Za-z0-9']+`)

// ApplySpokenPunct rewrites spoken punctuation words into real marks.
// Matching is whole-phrase and case-insensitive with word boundaries on
// both sides, so "the period table" keeps its word while trailing
// "period" becomes "."
func ApplySpokenPunct(s string) string {
	for _, sp := range spokenPunct {
		s = replacePhrase(s, sp.spoken, sp.mark)
	}
	// Pull the marks tight: "hey Sam , thanks ." -> "hey Sam, thanks."
	s = spaceBeforePunct.ReplaceAllString(s, "$1")
	s = spaceAfterOpen.ReplaceAllString(s, "(")
	s = spaceBeforeClose.ReplaceAllString(s, ")")
	s = spaceBeforeNL.ReplaceAllString(s, "\n")
	s = nlAfterNL.ReplaceAllString(s, "\n")
	return s
}

// replacePhrase replaces whole-phrase, case-insensitive matches of
// phrase in s with mark. A match must not be flanked by word characters.
func replacePhrase(s, phrase, mark string) string {
	pl := strings.ToLower(phrase)
	for {
		i := indexPhrase(s, pl)
		if i < 0 {
			return s
		}
		s = s[:i] + mark + s[i+len(phrase):]
	}
}

// indexPhrase finds the first case-insensitive whole-phrase match.
func indexPhrase(s, lowerPhrase string) int {
	ls := strings.ToLower(s)
	start := 0
	for {
		i := strings.Index(ls[start:], lowerPhrase)
		if i < 0 {
			return -1
		}
		i += start
		before := i == 0 || !isWordChar(ls[i-1])
		after := i+len(lowerPhrase) >= len(ls) || !isWordChar(ls[i+len(lowerPhrase)])
		if before && after {
			return i
		}
		start = i + 1
	}
}

func isWordChar(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '\'' || c == '_'
}

// collapseSpaceBeforePunct fixes "word , next" into "word, next" and
// drops stray spaces at line starts.
var (
	spaceBeforePunct = regexp.MustCompile(` +([,.;:!?])`)
	spaceAfterOpen   = regexp.MustCompile(`\( +`)
	spaceBeforeClose = regexp.MustCompile(` +\)`)
	multiSpace       = regexp.MustCompile(`[^\S\n]+`)
	multiNewline     = regexp.MustCompile(`\n{3,}`)
	spaceBeforeNL    = regexp.MustCompile(` +\n`)
	nlAfterNL        = regexp.MustCompile(`\n `)
)

func tidy(s string) string {
	// A removed filler can leave punctuation stranded at the start
	// ("um, hey" -> ", hey"); drop it.
	s = strings.TrimLeft(s, " \t\n,.;:")
	s = spaceBeforePunct.ReplaceAllString(s, "$1")
	s = spaceAfterOpen.ReplaceAllString(s, "$1")
	s = spaceBeforeClose.ReplaceAllString(s, "$1")
	s = spaceBeforeNL.ReplaceAllString(s, "\n")
	s = nlAfterNL.ReplaceAllString(s, "\n")
	s = multiSpace.ReplaceAllString(s, " ")
	s = multiNewline.ReplaceAllString(s, "\n\n")
	return strings.Trim(s, " \t\n")
}

// dropFillers removes filler words used as whole words.
func dropFillers(s string, fillers []string) string {
	if len(fillers) == 0 {
		fillers = DefaultFillers
	}
	for _, f := range fillers {
		s = replacePhrase(s, strings.ToLower(f), "")
	}
	return s
}

// capitalize sentence-cases the first word of the text and the first
// word after ., ?, ! or a newline. It never lowercases anything.
// chatKeepCase documents that the chat profile deliberately leaves
// casing casual; only the pronoun "I" is fixed.
func capitalize(s string) string {
	rs := []rune(s)
	next := true
	for i, r := range rs {
		if next && (r >= 'a' && r <= 'z') {
			rs[i] = r - ('a' - 'A')
			next = false
			continue
		}
		switch r {
		case '.', '?', '!', '\n':
			next = true
		case ' ', '\t':
			// keep waiting for a letter
		default:
			if r != '"' && r != '(' {
				next = false
			}
		}
	}
	return string(rs)
}

var loneI = regexp.MustCompile(`\bi\b`)

// Rewrite applies the full pipeline: spoken punctuation, dictionary
// replacements (already expanded text arrives via dictFn), filler
// removal, whitespace tidy, then profile casing rules. dictFn may be nil.
func (p Profile) Rewrite(raw string, dictFn func(string) string) string {
	s := ApplySpokenPunct(raw)
	if dictFn != nil {
		s = dictFn(s)
	}
	if p.DropFillers {
		s = dropFillers(s, p.Fillers)
	}
	s = tidy(s)
	if p.ForceLowercase {
		s = strings.ToLower(s)
	}
	if p.FixPronounI {
		s = loneI.ReplaceAllStringFunc(s, func(m string) string {
			if p.ForceLowercase {
				return m
			}
			return "I"
		})
	}
	if p.Capitalize && !p.ForceLowercase {
		s = capitalize(s)
	}
	if p.TrimEndPunct {
		s = strings.TrimRight(s, ".")
	}
	if p.SignOff != "" && s != "" {
		s = s + "\n\n" + p.SignOff
	}
	return s
}

// LooksLikeWord reports whether s is a single token; used by callers to
// decide if a dictionary key can carry a spoken-punctuation alias.
func LooksLikeWord(s string) bool {
	return wordRe.MatchString(s) && !strings.ContainsAny(s, " \t\n")
}
