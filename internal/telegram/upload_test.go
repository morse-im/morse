package telegram

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
)

type uploadRPC struct {
	sent  *tg.MessagesSendMediaRequest
	saved atomic.Int64
}

func (r *uploadRPC) Invoke(_ context.Context, in bin.Encoder, out bin.Decoder) error {
	switch req := in.(type) {
	case *tg.UploadSaveFilePartRequest:
		r.saved.Add(int64(len(req.Bytes)))
		box, ok := out.(*tg.BoolBox)
		if !ok {
			return errors.New("expected BoolBox response")
		}
		box.Bool = &tg.BoolTrue{}
	case *tg.MessagesSendMediaRequest:
		r.sent = req
		box, ok := out.(*tg.UpdatesBox)
		if !ok {
			return errors.New("expected UpdatesBox response")
		}
		box.Updates = &tg.Updates{}
	default:
		return errors.New("unexpected RPC")
	}
	return nil
}

func TestUploadDocument(t *testing.T) {
	const name = "документ.pdf"
	for _, test := range []struct {
		label  string
		size   int64
		cancel bool
	}{{"success", 5, false}, {"short", 6, false}, {"cancel", 5, true}} {
		t.Run(test.label, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			rpc := new(uploadRPC)
			var progress atomic.Int64
			err := uploadDocument(ctx, tg.NewClient(rpc), &tg.InputPeerSelf{}, name, test.size, strings.NewReader("hello"), func(n int64) {
				progress.Store(n)
				if test.cancel {
					cancel()
				}
			})
			if test.label != "success" {
				if err == nil || rpc.sent != nil {
					t.Fatalf("send = %v, error = %v", rpc.sent, err)
				}
				return
			}
			if err != nil || rpc.sent == nil || rpc.saved.Load() != 5 || progress.Load() != 5 {
				t.Fatalf("send = %v, saved = %d, progress = %d, error = %v", rpc.sent, rpc.saved.Load(), progress.Load(), err)
			}
			doc, ok := rpc.sent.Media.(*tg.InputMediaUploadedDocument)
			if !ok || len(doc.Attributes) == 0 {
				t.Fatalf("invalid media: %+v", rpc.sent.Media)
			}
			attr, hasName := doc.Attributes[0].(*tg.DocumentAttributeFilename)
			file, ok := doc.File.(*tg.InputFile)
			if !doc.ForceFile || !hasName || attr.FileName != name || !ok || file.Name != name || rpc.sent.RandomID == 0 {
				t.Fatalf("document = %+v", doc)
			}
		})
	}
}
