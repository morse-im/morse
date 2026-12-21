package telegram

import (
	"strings"

	"github.com/gotd/td/tg"
)

// MediaInfo describes a history attachment without retaining Telegram file references.
// The zero value means the message has no attachment.
type MediaInfo struct {
	Kind         string
	FileName     string
	Duration     int // whole seconds
	Width        int
	Height       int
	Size         int64 // bytes
	Spoiler      bool
	Voice        bool
	Downloadable bool // Document available, subject to message-level restrictions.
}

func mediaInfo(media tg.MessageMediaClass) MediaInfo {
	switch m := media.(type) {
	case nil, *tg.MessageMediaEmpty:
		return MediaInfo{}
	case *tg.MessageMediaDocument:
		return documentInfo(m)
	case *tg.MessageMediaPhoto:
		return photoInfo(m)
	default:
		return MediaInfo{Kind: strings.ToLower(strings.TrimPrefix(media.TypeName(), "messageMedia"))}
	}
}

func documentInfo(m *tg.MessageMediaDocument) MediaInfo {
	info := MediaInfo{Spoiler: m.Spoiler, Voice: m.Voice}
	flags := documentFlags{round: m.Round, video: m.Video}
	if doc, ok := m.Document.(*tg.Document); ok {
		info.Size, info.Downloadable = doc.Size, doc.ID != 0 && m.TTLSeconds == 0
		for _, attr := range doc.Attributes {
			flags.apply(&info, attr)
		}
	}
	info.Kind = flags.kind(info.Voice)
	return info
}

// A video sticker can carry several attributes in any order.
type documentFlags struct{ round, video, audio, sticker, animated bool }

func (f *documentFlags) apply(info *MediaInfo, attr tg.DocumentAttributeClass) {
	switch a := attr.(type) {
	case *tg.DocumentAttributeFilename:
		info.FileName = a.FileName
	case *tg.DocumentAttributeImageSize:
		info.Width, info.Height = a.W, a.H
	case *tg.DocumentAttributeAudio:
		f.audio, info.Duration = true, a.Duration
		info.Voice = info.Voice || a.Voice
	case *tg.DocumentAttributeVideo:
		f.video, f.round = true, f.round || a.RoundMessage
		info.Width, info.Height, info.Duration = a.W, a.H, int(a.Duration)
	case *tg.DocumentAttributeSticker:
		f.sticker = true
	case *tg.DocumentAttributeAnimated:
		f.animated = true
	}
}

func (f *documentFlags) kind(voice bool) string {
	switch {
	case voice:
		return "voice"
	case f.round:
		return "video_note"
	case f.sticker:
		return "sticker"
	case f.animated:
		return "animation"
	case f.video:
		return "video"
	case f.audio:
		return "audio"
	default:
		return "file"
	}
}

func photoInfo(m *tg.MessageMediaPhoto) MediaInfo {
	info := MediaInfo{Kind: "photo", Spoiler: m.Spoiler}
	photo, ok := m.Photo.(*tg.Photo)
	if !ok {
		return info
	}
	for _, size := range photo.Sizes {
		var w, h, n int
		switch s := size.(type) {
		case *tg.PhotoSize:
			w, h, n = s.W, s.H, s.Size
		case *tg.PhotoSizeProgressive:
			w, h = s.W, s.H
			for _, length := range s.Sizes {
				n = max(n, length)
			}
		case *tg.PhotoCachedSize:
			w, h, n = s.W, s.H, len(s.Bytes)
		default:
			continue
		}
		if w*h > info.Width*info.Height {
			info.Width, info.Height, info.Size = w, h, int64(n)
		}
	}
	return info
}
