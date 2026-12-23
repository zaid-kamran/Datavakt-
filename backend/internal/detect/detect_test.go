package detect

import "testing"

func types(fs []Finding) []string {
    out := []string{}
    for _, f := range fs {
        out = append(out, f.Type)
    }
    return out
}

func TestValidFodselsnummer(t *testing.T) {
    cases := []struct {
        name, number string
        want         bool
    }{
        {"normal", "01019010046", true},
        {"d-number (day + 40)", "41019010110", true},
        {"born 2005", "15050550025", true},
        {"29 Feb in a leap year", "29020050088", true},
        {"born 1985", "31128520026", true},
        {"wrong control digit", "01019010047", false},
        {"29 Feb in a normal year", "29029910039", false},
        {"month 13", "01139010074", false},
        {"too short", "0101901004", false},
        {"letters", "0101901004a", false},
    }
    for _, c := range cases {
        if got := ValidFodselsnummer(c.number); got != c.want {
            t.Errorf("%s (%s): got %v, want %v", c.name, c.number, got, c.want)
        }
    }
}

func TestScanFindsValidFodselsnummer(t *testing.T) {
    got := types(Scan("Customer number is 01019010046, please analyse."))
    if len(got) != 1 || got[0] != Fodselsnummer {
        t.Errorf("got %v", got)
    }
}

func TestScanFindsNumberWithSpace(t *testing.T) {
    got := types(Scan("fnr 010190 10046"))
    if len(got) != 1 || got[0] != Fodselsnummer {
        t.Errorf("got %v", got)
    }
}

func TestScanFlagsPossibleFodselsnummer(t *testing.T) {
    got := types(Scan("number 01019012345"))
    if len(got) != 1 || got[0] != PossibleFodselsnummer {
        t.Errorf("got %v", got)
    }
}

func TestScanIgnoresLongerNumbers(t *testing.T) {
    if got := Scan("order 123456789012"); len(got) != 0 {
        t.Errorf("a 12-digit number was flagged: %v", got)
    }
}

func TestScanFindsEmail(t *testing.T) {
    got := types(Scan("Contact kari.nordmann@example.no about it"))
    if len(got) != 1 || got[0] != Email {
        t.Errorf("got %v", got)
    }
}

func TestScanFindsMarker(t *testing.T) {
    got := types(Scan("Dette er KONFIDENSIELT materiale"))
    if len(got) != 1 || got[0] != ConfidentialMarker {
        t.Errorf("got %v", got)
    }
}

func TestScanCleanText(t *testing.T) {
    if got := Scan("Can you summarise this meeting for me?"); len(got) != 0 {
        t.Errorf("clean text was flagged: %v", got)
    }
}

func TestRedactRemovesTheValue(t *testing.T) {
    prompt := "Mail kari@example.no about 01019010046 today"
    got := Redact(prompt, Scan(prompt))
    want := "Mail [EMAIL] about [FODSELSNUMMER] today"
    if got != want {
        t.Errorf("got %q, want %q", got, want)
    }
}

func TestRedactNorwegianLetters(t *testing.T) {
    prompt := "Kunden på Åsgårdstrand: 01019010046"
    got := Redact(prompt, Scan(prompt))
    if got != "Kunden på Åsgårdstrand: [FODSELSNUMMER]" {
        t.Errorf("got %q", got)
    }
}
