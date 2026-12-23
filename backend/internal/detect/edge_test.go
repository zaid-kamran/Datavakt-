package detect

import (
    "strings"
    "testing"
)

func TestScanEmptyInput(t *testing.T) {
    if got := Scan(""); len(got) != 0 {
        t.Errorf("empty input produced %v", got)
    }
}

func TestScanWhitespaceOnly(t *testing.T) {
    for _, p := range []string{" ", "\n", "\t", "   \n\t  "} {
        if got := Scan(p); len(got) != 0 {
            t.Errorf("%q produced %v", p, got)
        }
    }
}

func TestScanVeryLargeInput(t *testing.T) {
    // 1 MB of harmless text, then a real number at the end.
    big := strings.Repeat("hello world ", 80000) + " 01019010046"
    findings := Scan(big)
    if len(findings) != 1 || findings[0].Type != Fodselsnummer {
        t.Fatalf("large input: got %v", findings)
    }
    // The position must point at the number near the end, not somewhere random.
    if findings[0].Start < len(big)-20 {
        t.Errorf("wrong position: start=%d, len=%d", findings[0].Start, len(big))
    }
}

func TestScanManyFindings(t *testing.T) {
    // 1000 emails; Scan must return all of them and stay fast enough to not time out.
    one := "kari@example.no "
    findings := Scan(strings.Repeat(one, 1000))
    if len(findings) != 1000 {
        t.Fatalf("expected 1000 findings, got %d", len(findings))
    }
    // Sorted by position.
    for i := 1; i < len(findings); i++ {
        if findings[i].Start < findings[i-1].Start {
            t.Fatalf("findings not sorted at %d", i)
        }
    }
}

func TestRedactOverlappingFindings(t *testing.T) {
    // Construct a case where two findings could overlap: an email embedded in a number-ish string.
    // Our detectors should never produce overlapping findings, but if they ever did, Redact must not panic.
    prompt := "contact kari@example.no or 01019010046"
    got := Redact(prompt, Scan(prompt))
    if !strings.Contains(got, "[EMAIL]") || !strings.Contains(got, "[FODSELSNUMMER]") {
        t.Errorf("got %q", got)
    }
}

func TestRedactEmptyFindingsReturnsPrompt(t *testing.T) {
    prompt := "no sensitive data here"
    if got := Redact(prompt, nil); got != prompt {
        t.Errorf("got %q, want %q", got, prompt)
    }
}

func TestRedactAtStartAndEnd(t *testing.T) {
    cases := []struct{ in, want string }{
        {"01019010046", "[FODSELSNUMMER]"},
        {"01019010046 is the number", "[FODSELSNUMMER] is the number"},
        {"the number is 01019010046", "the number is [FODSELSNUMMER]"},
    }
    for _, c := range cases {
        if got := Redact(c.in, Scan(c.in)); got != c.want {
            t.Errorf("in %q: got %q, want %q", c.in, got, c.want)
        }
    }
}

func TestValidFodselsnummerEdgeCases(t *testing.T) {
    // These should all be false and never panic.
    cases := []string{
        "",
        "00000000000",
        "11111111111",
        "99999999999",
        "-01019010046",
        "0101901004a",
        "01019010046 ",
        " 01019010046",
        "010190100460", // 12 digits
    }
    for _, c := range cases {
        if ValidFodselsnummer(c) {
            t.Errorf("%q was accepted as a valid fødselsnummer", c)
        }
    }
}

func TestFodselsnummerWithUnicodeAdjacent(t *testing.T) {
    // Norwegian letters right next to a number must not confuse the regex.
    prompt := "Kunden på Åsgårdstrand (01019010046)"
    got := Scan(prompt)
    if len(got) != 1 || got[0].Type != Fodselsnummer {
        t.Fatalf("got %v", got)
    }
    redacted := Redact(prompt, got)
    if redacted != "Kunden på Åsgårdstrand ([FODSELSNUMMER])" {
        t.Errorf("got %q", redacted)
    }
}
