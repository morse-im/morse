package telegram

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
)

type downloadRPC struct {
	msg     *tg.Message
	channel bool
	fetched bool
}

func (d *downloadRPC) Invoke(_ context.Context, in bin.Encoder, out bin.Decoder) error {
	switch req := in.(type) {
	case *tg.ChannelsGetMessagesRequest:
		ch, ok := req.Channel.(*tg.InputChannel)
		if !ok || len(req.ID) == 0 {
			return context.Canceled
		}
		id, ok := req.ID[0].(*tg.InputMessageID)
		d.channel = ch.ChannelID == 7 && ch.AccessHash == 88 && ok && id.ID == 5
	case *tg.MessagesGetMessagesRequest:
		if len(req.ID) == 0 {
			return context.Canceled
		}
		id, ok := req.ID[0].(*tg.InputMessageID)
		if !ok || id.ID != 5 {
			return context.Canceled
		}
	case *tg.UploadGetFileRequest:
		loc, ok := req.Location.(*tg.InputDocumentFileLocation)
		d.fetched = true
		if !ok || loc.ID != 9 || loc.AccessHash != 10 || string(loc.FileReference) != "fresh" {
			return context.Canceled
		}
		box, ok := out.(*tg.UploadFileBox)
		if !ok {
			return context.Canceled
		}
		box.File = &tg.UploadFile{Type: &tg.StorageFileUnknown{}, Bytes: []byte("abc")}
		return nil
	default:
		return context.Canceled
	}
	box, ok := out.(*tg.MessagesMessagesBox)
	if !ok {
		return context.Canceled
	}
	box.Messages = &tg.MessagesMessages{Messages: []tg.MessageClass{d.msg}}
	return nil
}

func TestDownloadDocument(t *testing.T) {
	doc := &tg.Document{ID: 9, AccessHash: 10, FileReference: []byte("fresh"), Size: 3, Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeFilename{FileName: "note.txt"}}}
	for _, tc := range []struct {
		peer           tg.PeerClass
		id             int
		channel, valid bool
	}{
		{&tg.PeerUser{UserID: 1}, 5, false, true}, {&tg.PeerChannel{ChannelID: 7}, 5, true, true}, {&tg.PeerUser{UserID: 2}, 5, false, false}, {&tg.PeerUser{UserID: 1}, 4, false, false},
	} {
		input := tg.InputPeerClass(&tg.InputPeerSelf{})
		if tc.channel {
			input = &tg.InputPeerChannel{ChannelID: 7, AccessHash: 88}
		}
		rpc := &downloadRPC{msg: &tg.Message{ID: tc.id, PeerID: tc.peer, Media: &tg.MessageMediaDocument{Document: doc}}}
		var body bytes.Buffer
		err := downloadDocument(t.Context(), tg.NewClient(rpc), input, 1, 5, func(name string, size int64) io.Writer {
			if name != "note.txt" || size != 3 {
				t.Errorf("metadata %q %d", name, size)
			}
			return &body
		})
		if (err == nil) != tc.valid || rpc.fetched != tc.valid || rpc.channel != tc.channel || (tc.valid && body.String() != "abc") {
			t.Errorf("%+v: %v, body %q", tc, err, body.String())
		}
	}
}
