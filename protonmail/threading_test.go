package protonmail

import (
	"reflect"
	"strings"
	"testing"

	"github.com/emersion/go-message/mail"
)

func TestReplyToIDs(t *testing.T) {
	// A folded References, as a client sends it.
	raw := "From: owner@example.com\r\n" +
		"In-Reply-To: <d@example.com>\r\n" +
		"References: <a@example.com> <b@example.com>\r\n <c@example.com>\r\n" +
		"Content-Type: text/plain\r\n\r\nHello\r\n"
	mr, err := mail.CreateReader(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}

	got := ReplyToIDs(mr.Header)
	want := []string{"d@example.com", "c@example.com", "b@example.com", "a@example.com"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReplyToIDs() = %q, want %q", got, want)
	}

	if ids := ReplyToIDs(mail.Header{}); len(ids) != 0 {
		t.Errorf("ReplyToIDs() of a new message = %q, want none", ids)
	}
}
