package main

import (
	"regexp"
	"sort"
	"strings"
)

type SensitiveMatch struct {
	Kind  string
	Start int
	End   int
	Text  string
	Valid bool
}

var (
	emailRe = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	fnrRe   = regexp.MustCompile(`\b\d{6}[\s\-]?\d{5}\b`)
	phoneRe = regexp.MustCompile(`(\+47\s?)?\d{8,9}`)
)

// mod11Valid — Norwegian fødselsnummer mod-11 checksum.
// First 10 digits → check digit 1 (the 10th digit, index 9)
// First 11 digits → check digit 2 (the 11th digit, index 10)
// Weights: k1: 3 7 6 1 8 9 4 5 2 1
//
//	k2: 5 4 3 2 7 6 5 4 3 2 1
func mod11Valid(digits string) bool {
	if len(digits) != 11 {
		return false
	}
	d := make([]int, 11)
	for i := 0; i < 11; i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return false
		}
		d[i] = int(digits[i] - '0')
	}

	w1 := []int{3, 7, 6, 1, 8, 9, 4, 5, 2, 1}
	s1 := 0
	for i := 0; i < 10; i++ {
		s1 += d[i] * w1[i]
	}
	k1 := 11 - (s1 % 11)
	if k1 == 11 {
		k1 = 0
	}
	if k1 == 10 || k1 != d[9] {
		return false
	}

	w2 := []int{5, 4, 3, 2, 7, 6, 5, 4, 3, 2, 1}
	s2 := 0
	for i := 0; i < 11; i++ {
		s2 += d[i] * w2[i]
	}
	k2 := 11 - (s2 % 11)
	if k2 == 11 {
		k2 = 0
	}
	if k2 == 10 || k2 != d[10] {
		return false
	}

	return true
}

// DetectSensitive finds PII in the prompt. The offsets are byte offsets in the
// original string — RedactSensitive relies on them.
func DetectSensitive(prompt string) []SensitiveMatch {
	matches := []SensitiveMatch{}

	// Fødselsnummer first — highest specificity.
	for _, m := range fnrRe.FindAllStringIndex(prompt, -1) {
		raw := prompt[m[0]:m[1]]
		digits := strings.NewReplacer("-", "", " ", "").Replace(raw)
		if len(digits) != 11 {
			continue
		}
		matches = append(matches, SensitiveMatch{
			Kind:  "fodselsnummer",
			Start: m[0],
			End:   m[1],
			Text:  raw,
			Valid: mod11Valid(digits),
		})
	}

	// Emails
	for _, m := range emailRe.FindAllStringIndex(prompt, -1) {
		// skip if inside a fødselsnummer range
		if overlaps(m[0], m[1], matches) {
			continue
		}
		matches = append(matches, SensitiveMatch{
			Kind:  "email",
			Start: m[0],
			End:   m[1],
			Text:  prompt[m[0]:m[1]],
			Valid: true,
		})
	}

	// Phone numbers — bare 8/9 digits or +47 followed by 8 digits
	for _, m := range phoneRe.FindAllStringIndex(prompt, -1) {
		raw := strings.TrimSpace(prompt[m[0]:m[1]])
		if overlaps(m[0], m[1], matches) {
			continue
		}
		digits := strings.NewReplacer("+47", "", " ", "").Replace(raw)
		if len(digits) != 8 && len(digits) != 9 {
			continue
		}
		matches = append(matches, SensitiveMatch{
			Kind:  "phone_no",
			Start: m[0],
			End:   m[1],
			Text:  raw,
			Valid: true,
		})
	}

	sort.Slice(matches, func(i, j int) bool { return matches[i].Start < matches[j].Start })
	return matches
}

func overlaps(start, end int, ms []SensitiveMatch) bool {
	for _, m := range ms {
		if start < m.End && end > m.Start {
			return true
		}
	}
	return false
}

// RedactSensitive replaces each match in the prompt with [REDACTED:<kind>].
func RedactSensitive(prompt string, matches []SensitiveMatch) string {
	if len(matches) == 0 {
		return prompt
	}
	var b strings.Builder
	last := 0
	for _, m := range matches {
		if m.Start < last {
			continue
		}
		b.WriteString(prompt[last:m.Start])
		b.WriteString("[REDACTED:" + m.Kind + "]")
		last = m.End
	}
	b.WriteString(prompt[last:])
	return b.String()
}

// SensitiveKindsSummary — e.g. "email, fodselsnummer"
func SensitiveKindsSummary(ms []SensitiveMatch) string {
	seen := map[string]bool{}
	out := []string{}
	for _, m := range ms {
		if !seen[m.Kind] {
			seen[m.Kind] = true
			out = append(out, m.Kind)
		}
	}
	return strings.Join(out, ", ")
}
