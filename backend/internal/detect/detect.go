// Package detect finds sensitive data inside a prompt.
// It is plain Go: no database, no network, no AI. That makes it easy to test.
package detect

import (
    "regexp"
    "sort"
    "strings"
    "time"
)

// The kinds of things we look for.
const (
    Fodselsnummer         = "fodselsnummer"          // 11 digits that pass every check
    PossibleFodselsnummer = "possible_fodselsnummer" // 11 digits that look like one but fail a check
    Email                 = "email"
    ConfidentialMarker    = "confidential_marker" // words like "konfidensielt"
)

// Finding says WHAT was found and WHERE. It never contains the sensitive value itself,
// so we can store findings safely.
type Finding struct {
    Type  string `json:"type"`
    Start int    `json:"start"` // byte position where it starts
    End   int    `json:"end"`   // byte position where it ends
}

var (
    reFnr    = regexp.MustCompile(`\b\d{6} ?\d{5}\b`)
    reEmail  = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
    reMarker = regexp.MustCompile(`(?i)\b(strengt fortrolig|fortrolig|konfidensiell|konfidensielt|taushetsplikt|confidential|internal use only)\b`)
)

// Scan returns everything suspicious in the prompt, sorted by position.
func Scan(prompt string) []Finding {
    found := []Finding{}

    for _, m := range reFnr.FindAllStringIndex(prompt, -1) {
        digits := strings.ReplaceAll(prompt[m[0]:m[1]], " ", "")
        kind := PossibleFodselsnummer
        if ValidFodselsnummer(digits) {
            kind = Fodselsnummer
        }
        found = append(found, Finding{kind, m[0], m[1]})
    }
    for _, m := range reEmail.FindAllStringIndex(prompt, -1) {
        found = append(found, Finding{Email, m[0], m[1]})
    }
    for _, m := range reMarker.FindAllStringIndex(prompt, -1) {
        found = append(found, Finding{ConfidentialMarker, m[0], m[1]})
    }

    sort.Slice(found, func(i, j int) bool { return found[i].Start < found[j].Start })
    return found
}

// Redact replaces every finding with a label such as [FODSELSNUMMER].
// We store the redacted prompt, never the original.
func Redact(prompt string, findings []Finding) string {
    var b strings.Builder
    pos := 0
    for _, f := range findings {
        if f.Start < pos { // overlaps the previous finding: skip it
            continue
        }
        b.WriteString(prompt[pos:f.Start])
        b.WriteString("[" + strings.ToUpper(f.Type) + "]")
        pos = f.End
    }
    b.WriteString(prompt[pos:])
    return b.String()
}

// ValidFodselsnummer checks an 11-digit string: a real date and two control digits.
func ValidFodselsnummer(s string) bool {
    if len(s) != 11 {
        return false
    }
    d := make([]int, 11)
    for i, r := range s {
        if r < '0' || r > '9' {
            return false
        }
        d[i] = int(r - '0')
    }

    // 1) The date part (DDMMYY) must be a real date.
    day, month, yy := d[0]*10+d[1], d[2]*10+d[3], d[4]*10+d[5]
    if day > 40 { // D-number: 40 is added to the day
        day -= 40
    }
    if month > 40 { // H-number: 40 is added to the month
        month -= 40
    }
    ind := d[6]*100 + d[7]*10 + d[8] // individual number
    century := centuryFor(yy, ind)
    if century == 0 {
        return false
    }
    date := time.Date(century+yy, time.Month(month), day, 0, 0, 0, 0, time.UTC)
    if date.Day() != day || int(date.Month()) != month { // Go rolls 31 February over to March
        return false
    }

    // 2) The two control digits (modulus 11).
    k1 := control([]int{3, 7, 6, 1, 8, 9, 4, 5, 2}, d[:9])
    if k1 < 0 || k1 != d[9] {
        return false
    }
    k2 := control([]int{5, 4, 3, 2, 7, 6, 5, 4, 3, 2}, d[:10])
    return k2 >= 0 && k2 == d[10]
}

// control returns the control digit, or -1 when no valid digit exists.
func control(weights, digits []int) int {
    sum := 0
    for i, w := range weights {
        sum += w * digits[i]
    }
    k := 11 - sum%11
    switch k {
    case 11:
        return 0
    case 10:
        return -1
    }
    return k
}

// centuryFor uses the individual number to decide which century a two-digit year is in.
func centuryFor(yy, ind int) int {
    switch {
    case ind <= 499:
        return 1900
    case ind <= 749 && yy >= 54:
        return 1800
    case yy < 40:
        return 2000
    case ind >= 900 && yy >= 40:
        return 1900
    }
    return 0
}
