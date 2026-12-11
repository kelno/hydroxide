package protonmail

import (
	"log"
	"strings"

	"github.com/emersion/go-message/mail"
)

// maxParentLookups caps how many of a reply's Message-IDs are looked up.
const maxParentLookups = 10

// ReplyToIDs returns the Message-IDs a message replies to, most likely parent
// first: In-Reply-To, then References from the newest.
func ReplyToIDs(h mail.Header) []string {
	var ids []string
	seen := make(map[string]bool)
	add := func(id string) {
		if id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}

	inReplyTo, err := h.MsgIDList("In-Reply-To")
	if err != nil {
		log.Printf("cannot parse In-Reply-To: %v", err)
	}
	for _, id := range inReplyTo {
		add(id)
	}

	refs, err := h.MsgIDList("References")
	if err != nil {
		log.Printf("cannot parse References: %v", err)
	}
	for i := len(refs) - 1; i >= 0; i-- {
		add(refs[i])
	}

	if len(ids) > maxParentLookups {
		ids = ids[:maxParentLookups]
	}
	return ids
}

// FindParent returns the API ID of the message a reply answers, or "" for a
// message that isn't a reply or whose parent Proton doesn't have. Proton
// builds a sent message's In-Reply-To and References from its draft's parent:
// it doesn't keep the ones in the client's copy, so without a parent the reply
// leaves without them. what names the message in the log ("sending",
// "draft").
func (c *Client) FindParent(h mail.Header, what string) string {
	ids := ReplyToIDs(h)
	if len(ids) == 0 {
		return ""
	}

	for _, id := range ids {
		msgs, err := c.FindMessagesByExternalID(id)
		if err != nil {
			log.Printf("cannot look up message <%s>: %v", id, err)
			continue
		}
		if len(msgs) > 0 {
			log.Printf("%s: a reply to <%s> (message %s)", what, id, msgs[0].ID)
			return msgs[0].ID
		}
	}

	log.Printf("%s: cannot find the message this one replies to (%s), so Proton won't give it In-Reply-To and References", what, strings.Join(ids, ", "))
	return ""
}
