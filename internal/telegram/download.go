package telegram

import (
	"context"
	"errors"
	"io"

	"github.com/gotd/td/telegram/downloader"
	"github.com/gotd/td/tg"
)

// Download resolves a fresh file reference and streams the original document.
func Download(ctx context.Context, cfg Config, peer string, id int, start func(string, int64) io.Writer) error {
	return runAction(ctx, cfg, peer, id, func(ctx context.Context, api *tg.Client, input tg.InputPeerClass, self int64) error {
		return downloadDocument(ctx, api, input, self, id, start)
	})
}

func downloadDocument(ctx context.Context, api *tg.Client, input tg.InputPeerClass, self int64, id int, start func(string, int64) io.Writer) error {
	ids := []tg.InputMessageClass{&tg.InputMessageID{ID: id}}
	var response tg.MessagesMessagesClass
	var err error
	if ch, ok := input.(*tg.InputPeerChannel); ok {
		response, err = api.ChannelsGetMessages(ctx, &tg.ChannelsGetMessagesRequest{Channel: &tg.InputChannel{ChannelID: ch.ChannelID, AccessHash: ch.AccessHash}, ID: ids})
	} else {
		response, err = api.MessagesGetMessages(ctx, ids)
	}
	if err != nil {
		return err
	}
	for _, item := range messageList(response) {
		msg, ok := item.(*tg.Message)
		if !ok || msg.ID != id || dialogPeerKey(msg.PeerID) != inputPeerKey(input, self) {
			continue
		}
		doc := messageDocument(msg)
		if doc == nil {
			break
		}
		output := start(documentName(doc), doc.Size)
		_, err = downloader.NewDownloader().Download(api, doc.AsInputDocumentFileLocation("")).Stream(ctx, output)
		return err
	}
	return errors.New("telegram: document unavailable in this chat")
}

func messageDocument(msg *tg.Message) *tg.Document {
	media, ok := msg.Media.(*tg.MessageMediaDocument)
	if !ok || msg.Noforwards || media.TTLSeconds != 0 {
		return nil
	}
	doc, _ := media.Document.(*tg.Document)
	return doc
}

func documentName(doc *tg.Document) string {
	for _, attr := range doc.Attributes {
		if name, ok := attr.(*tg.DocumentAttributeFilename); ok && name.FileName != "" {
			return name.FileName
		}
	}
	return "document"
}

// DownloadName returns an empty string for messages without a downloadable document.
func DownloadName(msg *tg.Message) string {
	if doc := messageDocument(msg); doc != nil {
		return documentName(doc)
	}
	return ""
}
