package main

import "testing"

func TestDetectsEmail(t *testing.T) {
	ms := DetectSensitive("My email is test@example.no")
	if len(ms) != 1 || ms[0].Kind != "email" {
		t.Fatalf("expected one email match, got %+v", ms)
	}
}

func TestPlainTextIsNotFlagged(t *testing.T) {
	ms := DetectSensitive("Hello, what is the weather in Stavanger today?")
	if len(ms) != 0 {
		t.Fatalf("expected no matches, got %+v", ms)
	}
}

func TestDetectsPhone(t *testing.T) {
	ms := DetectSensitive("Call me on +47 91234567")
	if len(ms) != 1 || ms[0].Kind != "phone_no" {
		t.Fatalf("expected one phone match, got %+v", ms)
	}
}

func TestValidFodselsnummer(t *testing.T) {
	// synthetic number built to pass the mod-11 check
	ms := DetectSensitive("ID 01019012480")
	if len(ms) != 1 || ms[0].Kind != "fodselsnummer" || !ms[0].Valid {
		t.Fatalf("expected one valid fodselsnummer, got %+v", ms)
	}
}

func TestInvalidFodselsnummerIsMarkedInvalid(t *testing.T) {
	ms := DetectSensitive("ID 01019012345")
	if len(ms) != 1 || ms[0].Kind != "fodselsnummer" || ms[0].Valid {
		t.Fatalf("expected one INVALID fodselsnummer, got %+v", ms)
	}
}

func TestRedactEmail(t *testing.T) {
	in := "My email is test@example.no"
	got := RedactSensitive(in, DetectSensitive(in))
	want := "My email is [REDACTED:email]"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
