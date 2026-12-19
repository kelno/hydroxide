# hydroxide

Fork of https://hub.docker.com/r/heywoodlh/hydroxide, with docker support and those pull requests merged:

- [protonmail: implement attachment signature support](https://github.com/emersion/hydroxide/pull/323)
- [carddav: fix contact encryption key selection (user key vs address key)](https://github.com/emersion/hydroxide/pull/327)

Its own changes:

- IMAP: a client can save its copy of a sent message in Sent; the copy is accepted when Proton already has that message in Sent, without creating a duplicate.
- IMAP: messages keep their UID when a client reconnects or hydroxide restarts (upstream renumbers each mailbox on every new login, with UIDVALIDITY always 1), and each mailbox gets its own UIDVALIDITY. The `\Deleted` flag is kept in the local database, rather than in memory, until the message leaves the mailbox: an expunge doesn't clear it, Proton's events do once the message has moved. EXPUNGE moves messages to Trash; it deletes them for good only in Trash, and removes the label in Starred (upstream deletes them for good everywhere).
- IMAP: the UIDPLUS extension's UID EXPUNGE (RFC 4315), so a client can expunge just the messages it flagged, and a move to another server or a local folder completes at once; and its APPENDUID response code, giving the UID of a message appended to Sent or Drafts (Thunderbird up to 160 relies on it when UIDPLUS is offered: without it, it takes the copy for message 0 or for an earlier message, and reports an error running filters after every send). The COPYUID response code is not sent yet.
- SMTP: a reply is sent as a reply to its parent in Proton, found from In-Reply-To and then References (upstream only tries In-Reply-To, and gives up unless exactly one message matches), so Proton gives it In-Reply-To and References; the lookup is logged.
- IMAP: a reply saved in Drafts is created as a reply to its parent in Proton, found the same way (upstream creates every draft without a parent), so it keeps its thread when sent from any client. The draft is served with the In-Reply-To and References it was saved with, kept in the local database, since Proton doesn't give them back (upstream serves none).
- IMAP: SEARCH on a header (From, To, Subject…) compares the decoded value, so a name or subject outside ASCII matches (upstream compares the header as served, where such a value is encoded and matches nothing).
- IMAP: a message's Reply-To, which Proton's message summaries leave out, is read once from the full message and kept, so clients see it (upstream shows none for most messages, so replies through services such as Firefox Relay go to the wrong address).
- IMAP: a login that fails after opening the user's local database (Proton refusing or failing a request, say) closes it again, opening that database gives up after 10 seconds when its file is locked, and failed logins are logged. Upstream leaves the database open and locked on such a failure, and the user's next login then waits on it forever while holding the lock every IMAP login goes through, so all IMAP logins hang until hydroxide restarts.
- Proton API: when a request acting on several messages (read, delete, label…) is refused for some of them, that is logged and returned as an error rather than ignored, except for messages Proton says don't exist (code 2501), which are only logged; EXPUNGE logs what it does. Those requests (read, unread, delete, label, unlabel) use Proton's current `/mail/v4/messages/...` addresses rather than the older `/messages/...` ones. So do folder listings, message counts, reading a full message and looking up a reply's parent by Message-ID, falling back to the older address, with a log line, when the newer one fails or answers in an unexpected format.

---

[![Casual Maintenance Intended](https://casuallymaintained.tech/badge.svg)](https://casuallymaintained.tech/)

A third-party, open-source ProtonMail bridge. For power users only, designed to
run on a server.

hydroxide supports CardDAV, IMAP and SMTP.

Rationale:

- No GUI, only a CLI (so it runs in headless environments)
- Standard-compliant (we don't care about Microsoft Outlook)
- Fully open-source

Feel free to join the IRC channel: #emersion on Libera Chat.

## How does it work?

hydroxide is a server that translates standard protocols (SMTP, IMAP, CardDAV)
into ProtonMail API requests. It allows you to use your preferred e-mail clients
and `git-send-email` with ProtonMail.

    +-----------------+             +-------------+  ProtonMail  +--------------+
    |                 | IMAP, SMTP  |             |     API      |              |
    |  E-mail client  <------------->  hydroxide  <-------------->  ProtonMail  |
    |                 |             |             |              |              |
    +-----------------+             +-------------+              +--------------+

## Setup

### Go

hydroxide is implemented in Go. Head to [Go website](https://golang.org) for
setup information.

### Installing

Start by installing hydroxide:

```shell
git clone https://github.com/emersion/hydroxide.git
go build ./cmd/hydroxide
```

Then you'll need to login to ProtonMail via hydroxide, so that hydroxide can
retrieve e-mails from ProtonMail. You can do so with this command:

```shell
hydroxide auth <username>
```

Once you're logged in, a "bridge password" will be printed. Don't close your
terminal yet, as this password is not stored anywhere by hydroxide and will be
needed when configuring your e-mail client.

Your ProtonMail credentials are stored on disk encrypted with this bridge
password (a 32-byte random password generated when logging in).

## Usage

hydroxide can be used in multiple modes.

> Don't start hydroxide multiple times, instead you can use `hydroxide serve`.
> This requires ports 1025 (smtp), 1143 (imap), and 8080 (carddav).

### SMTP

To run hydroxide as an SMTP server:

```shell
hydroxide smtp
```

Once the bridge is started, you can configure your e-mail client with the
following settings:

- Hostname: `localhost`
- Port: 1025
- Security: none
- Username: your ProtonMail username
- Password: the bridge password (not your ProtonMail password)

### CardDAV

You must setup an HTTPS reverse proxy to forward requests to `hydroxide`.

```shell
hydroxide carddav
```

Tested on GNOME (Evolution) and Android (DAVDroid).

### IMAP

⚠️ **Warning**: IMAP support is work-in-progress. Here be dragons.

For now, it only supports unencrypted local connections.

```shell
hydroxide imap
```

## Contributing

This project is [casually maintained]: pull requests are welcome, but the
maintainer is busy with lots of other things and will be slow to respond.

Also see [CONTRIBUTING.md].

## License

MIT

[casually maintained]: https://casuallymaintained.tech/
[CONTRIBUTING.md]: https://github.com/emersion/.github/blob/main/CONTRIBUTING.md

---

## Running with Docker

Image: `ghcr.io/kelno/hydroxide:latest`

GitHub Actions (`.github/workflows/container-image.yml`) builds and publishes the
image on every push to `master` and on `v*` tags.

### Building the Docker image locally

```sh
podman build --build-arg COMMIT=$(git rev-parse HEAD) -t hydroxide .
```
