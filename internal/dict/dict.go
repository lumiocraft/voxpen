// Package dict implements the custom dictionary: a line-based file of
// "phrase = replacement" pairs that fixes the words speech models
// reliably get wrong (product names, coworkers, jargon). Replacements
// apply longest-match-first so "vox pen" beats "pen". Matching is
// case-insensitive and the replacement's own spelling always wins.
package dict

import (
	"bufio"
	"os"
	"sort"
	"strings"
)

// Entry is one dictionary pair.
type Entry struct {
	Phrase string
	Repl   string
}

// Dict is an ordered set of entries, longest phrase first.
type Dict struct {
	Entries []Entry
}

// Parse reads dictionary text. Lines are "phrase = replacement";
// blank lines and lines starting with # are ignored.
func Parse(text string) Dict {
	var d Dict
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if k == "" || v == "" {
			continue
		}
		d.Entries = append(d.Entries, Entry{Phrase: k, Repl: v})
	}
	d.Sort()
	return d
}

// Load reads a dictionary file. A missing file yields an empty Dict.
func Load(path string) (Dict, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Dict{}, nil
	}
	if err != nil {
		return Dict{}, err
	}
	return Parse(string(b)), nil
}

// Sort orders entries longest phrase first (then alphabetically) so a
// specific phrase wins over a shorter one that prefixes it.
func (d *Dict) Sort() {
	sort.SliceStable(d.Entries, func(i, j int) bool {
		a, b := d.Entries[i], d.Entries[j]
		if len(a.Phrase) != len(b.Phrase) {
			return len(a.Phrase) > len(b.Phrase)
		}
		return a.Phrase < b.Phrase
	})
}

// Apply replaces every whole-phrase match in s. Replacements keep the
// spelling given in the dictionary, except that a replacement at the
// very start of the text is capitalized when the matched phrase started
// with an uppercase letter, so sentence starts still read correctly.
func (d Dict) Apply(s string) string {
	for _, e := range d.Entries {
		s = applyEntry(s, e)
	}
	return s
}

func applyEntry(s string, e Entry) string {
	lp := strings.ToLower(e.Phrase)
	ls := strings.ToLower(s)
	var out strings.Builder
	pos := 0
	for {
		i := strings.Index(ls[pos:], lp)
		if i < 0 {
			break
		}
		i += pos
		before := i == 0 || !isWordChar(ls[i-1])
		after := i+len(lp) >= len(ls) || !isWordChar(ls[i+len(lp)])
		if !before || !after {
			out.WriteString(s[pos : i+1]) // keep the text we skipped
			pos = i + 1
			continue
		}
		out.WriteString(s[pos:i])
		repl := e.Repl
		if i == 0 && len(s) > 0 && s[0] >= 'A' && s[0] <= 'Z' && len(repl) > 0 {
			repl = strings.ToUpper(repl[:1]) + repl[1:]
		}
		out.WriteString(repl)
		pos = i + len(lp)
	}
	out.WriteString(s[pos:])
	return out.String()
}

// Terms returns the distinct replacement spellings, for biasing the
// speech model's initial prompt toward dictionary vocabulary.
func (d Dict) Terms() []string {
	seen := map[string]bool{}
	var out []string
	for _, e := range d.Entries {
		if !seen[e.Repl] {
			seen[e.Repl] = true
			out = append(out, e.Repl)
		}
	}
	return out
}

func isWordChar(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '\'' || c == '_'
}
