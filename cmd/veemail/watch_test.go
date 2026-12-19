package main

import (
	"github.com/sspaeti/neomd/internal/config"
	"github.com/sspaeti/neomd/internal/imap"
	"slices"
	"testing"
)

func TestWatcherWindow(t *testing.T) {
	ids := []uint32{10}
	for i := 110; i > 10; i-- {
		ids = append(ids, uint32(i))
	}
	first := nextUIDs(ids, 10, 41)
	if first[0] != 11 || first[40] != 51 {
		t.Fatal(first)
	}
	if !slices.Equal(nextUIDs([]uint32{1, 9, 20}, 2, 40), []uint32{9, 20}) || len(nextUIDs(nil, 7, 40)) > 0 {
		t.Fatal("gap handling")
	}
	window := []uint32{2, 3}
	if completeWindow(window, []imap.Email{{UID: 2}}) || completeWindow(window, []imap.Email{{UID: 3}, {UID: 3}}) || !completeWindow(window, []imap.Email{{UID: 3}, {UID: 2}}) {
		t.Fatal("incomplete or reordered result")
	}
}
func TestDuplicateAccount(t *testing.T) {
	rows := []config.AccountConfig{{Name: "Home"}, {Name: "home"}}
	if _, err := chooseAccount(rows, "HOME"); err == nil {
		t.Fatal("ambiguous mailbox accepted")
	}
	if _, err := chooseAccount(rows[:1], "HOME"); err != nil {
		t.Fatal(err)
	}
}
