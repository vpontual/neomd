package main

import (
	"encoding/base64"
	"mime"
	"net/mail"
	"strings"
	"testing"
	"time"
)

func TestBuildPlainMessage(t *testing.T) {
	body := "+  keep leading spaces\n-" + strings.Repeat("x", 2000) + "\n"
	subj := "[Nightly Engineer] veetv: ⏸ deferred"
	raw, err := buildPlainMessage("VP <vp@example.com>", "vp@example.com", subj, []byte(body),
		time.Date(2026, 10, 2, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(raw), "\r\n") {
		if len(line) > 998 {
			t.Fatalf("line of %d bytes breaks SMTP's limit", len(line))
		}
	}
	msg, err := mail.ReadMessage(strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	got, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if err != nil || got != subj {
		t.Fatalf("subject round-trip: got %q, %v", got, err)
	}
	enc := strings.ReplaceAll(readAll(t, msg), "\r\n", "")
	dec, err := base64.StdEncoding.DecodeString(enc)
	if err != nil || string(dec) != body {
		t.Fatalf("body round-trip failed: %v", err)
	}
}

func TestBuildPlainMessageRejectsHeaderInjection(t *testing.T) {
	if _, err := buildPlainMessage("vp@example.com", "vp@example.com", "a\r\nBcc: x@evil", nil, time.Now()); err == nil {
		t.Fatal("a subject with a line break must be refused")
	}
}

func readAll(t *testing.T, m *mail.Message) string {
	t.Helper()
	var sb strings.Builder
	buf := make([]byte, 4096)
	for {
		n, err := m.Body.Read(buf)
		sb.Write(buf[:n])
		if err != nil {
			break
		}
	}
	return sb.String()
}
