package imap

import (
	"testing"

	"github.com/emersion/go-imap/v2"
)

// Proton Mail Bridge advertises neither LIST-STATUS nor IMAP4rev2 and rejects LIST ... RETURN (STATUS ...).
func TestHasListStatus(t *testing.T) {
	bridge := imap.CapSet{imap.CapIMAP4rev1: {}, imap.CapIdle: {}, imap.CapMove: {}, imap.CapUIDPlus: {}, imap.CapUnselect: {}}
	if hasListStatus(bridge) {
		t.Fatal("Bridge-like server must get a plain LIST")
	}
	if !hasListStatus(imap.CapSet{imap.CapIMAP4rev1: {}, imap.CapListStatus: {}}) {
		t.Fatal("LIST-STATUS server should get counts inside LIST")
	}
	if !hasListStatus(imap.CapSet{imap.CapIMAP4rev2: {}}) {
		t.Fatal("IMAP4rev2 includes LIST-STATUS")
	}
}
