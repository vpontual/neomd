package imap

import (
	"github.com/emersion/go-imap/v2"
	"testing"
)

func TestThreadIdentity(t *testing.T) {
	var e Email
	setThreadIdentity(&e, &imap.Envelope{MessageID: "current", InReplyTo: []string{"parent"}})
	if e.MessageID != "current" || e.InReplyTo != "parent" {
		t.Fatal(e)
	}
}
