package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"mime"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/sspaeti/neomd/internal/smtp"
)

// runSend sends one plain-text message through the account's SMTP server.
//
// The body goes out byte-for-byte as text/plain. It is not run through markdown
// rendering the way neomd's composer is, because the first caller (the Nightly
// Engineer's report) carries diffs whose leading spaces and +/- columns must survive.
func runSend(args []string) {
	fs := flag.NewFlagSet("send", flag.ExitOnError)
	to := fs.String("to", "", "recipient address (required)")
	subject := fs.String("subject", "", "subject line (required)")
	bodyFile := fs.String("body-file", "", "read the body from this file (default: stdin)")
	_ = fs.Parse(args)
	if *to == "" || *subject == "" {
		die("send: -to and -subject are required")
	}
	if _, err := mail.ParseAddress(*to); err != nil {
		die("send: bad -to %q: %v", *to, err)
	}

	var body []byte
	var err error
	if *bodyFile != "" {
		body, err = os.ReadFile(*bodyFile)
	} else {
		body, err = io.ReadAll(os.Stdin)
	}
	if err != nil {
		die("send: read body: %v", err)
	}

	acc, err := resolveAccount()
	if err != nil {
		die("send: %v", err)
	}
	if acc.IsOAuth2() {
		die("send: account %q uses OAuth2, which veemail does not support yet", acc.Name)
	}
	if acc.SMTP == "" {
		die("send: account %q has no smtp server configured", acc.Name)
	}
	from := acc.From
	if from == "" {
		from = acc.User
	}

	raw, err := buildPlainMessage(from, *to, *subject, body, time.Now())
	if err != nil {
		die("send: %v", err)
	}
	host, port := splitAddr(acc.SMTP)
	cfg := smtp.Config{
		Host: host, Port: port, User: acc.User, Password: acc.Password,
		From: from, STARTTLS: acc.STARTTLS, TLSCertFile: acc.TLSCertFile,
	}
	addr, _ := mail.ParseAddress(*to)
	if err := smtp.SendRaw(cfg, []string{addr.Address}, raw); err != nil {
		die("send: %v", err)
	}
	fmt.Printf("sent to %s via %s (%s)\n", addr.Address, acc.SMTP, acc.Name)
}

// buildPlainMessage builds a single-part text/plain UTF-8 message. The subject is
// RFC 2047 encoded when it is not ASCII, and the body is base64 so long diff lines
// never hit SMTP's 998-byte line limit.
func buildPlainMessage(from, to, subject string, body []byte, now time.Time) ([]byte, error) {
	if strings.ContainsAny(subject, "\r\n") {
		return nil, fmt.Errorf("subject contains a line break")
	}
	fromAddr, err := mail.ParseAddress(from)
	if err != nil {
		return nil, fmt.Errorf("bad from %q: %w", from, err)
	}
	id := make([]byte, 12)
	if _, err := rand.Read(id); err != nil {
		return nil, err
	}
	domain := fromAddr.Address[strings.LastIndex(fromAddr.Address, "@")+1:]

	var b bytes.Buffer
	fmt.Fprintf(&b, "From: %s\r\n", from)
	fmt.Fprintf(&b, "To: %s\r\n", to)
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.BEncoding.Encode("UTF-8", subject))
	fmt.Fprintf(&b, "Date: %s\r\n", now.Format(time.RFC1123Z))
	fmt.Fprintf(&b, "Message-ID: <%s@%s>\r\n", hex.EncodeToString(id), domain)
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=\"UTF-8\"\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	enc := base64.StdEncoding.EncodeToString(body)
	for len(enc) > 76 {
		b.WriteString(enc[:76] + "\r\n")
		enc = enc[76:]
	}
	b.WriteString(enc + "\r\n")
	return b.Bytes(), nil
}
