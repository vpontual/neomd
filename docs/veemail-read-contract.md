# VeeMail and Appaloosa

Reviewed December 19, 2026. Changes are confined to VP's fork.

## Reliable inbox scans

Use `list -json -scan -n 41 -- FOLDER` for an initial page and add `-after-uid N` for incremental scans. The initial page gives the newest messages. Incremental scans give the oldest arrivals after N so a large backlog cannot skip directly to the latest 41. Check `uidValidity` on every response, including empty pages. A changed generation requires reconciliation. An empty page leaves an existing cursor in place. Checkpoints belong to an account and a folder together.

The envelope now supplies Message-ID and the first In-Reply-To when available. `show FOLDER UID EXPECTED_MESSAGE_ID` verifies the fetched message on the same request as the body. The body fetch uses PEEK. The optional expected ID is the exact value returned by the envelope.

Search covers From, To and Subject, with at most 100 matches per folder. Since December 25, 2026 the `text:` prefix searches whole messages, bodies included, for every word given: `search 'text:"happy birthday" ana'`. Matching is the server's own. Gmail matches whole words, iCloud ignores very common words such as "the", so zero hits for one of those proves nothing. The CLI prints full folder names, reports partial folder coverage on stderr and fails if no folder answered. `list -unread` filters the requested recent window. Neither operation guarantees complete results.

## Verification

Run `go test ./...` and `go vet ./...` before building `./cmd/veemail`. The old and staged binaries returned the same 15 message UIDs across five sources. The old one supplied zero Message-IDs and the new one supplied all 15. Generation checks passed twice per source. No bodies, draft changes or outbound messages were needed. Keep a verified copy of the previous binary. Roll back dependent callers before restoring a CLI without scan support.
