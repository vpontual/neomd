package main

import "testing"

func TestIMAPSecurity(t *testing.T) {
	cases := []struct {
		port      string
		starttls  bool
		tls, stls bool
	}{
		{"993", false, true, false},
		{"143", false, false, true},
		{"1143", false, true, false}, // Proton Mail Bridge default: TLS, never plain
		{"1143", true, false, true},  // Bridge set to STARTTLS, with starttls = true in the config
		{"993", true, false, true},   // an explicit starttls always wins
	}
	for _, c := range cases {
		tls, stls := imapSecurity(c.port, c.starttls)
		if tls != c.tls || stls != c.stls {
			t.Errorf("imapSecurity(%q, %v) = (%v, %v), want (%v, %v)", c.port, c.starttls, tls, stls, c.tls, c.stls)
		}
	}
}
