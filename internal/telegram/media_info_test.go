package telegram

import (
	"testing"

	"github.com/gotd/td/tg"
)

func TestMediaInfo(t *testing.T) {
	t.Parallel()
	const (
		kindPhoto   = "photo"
		kindFile    = "file"
		kindSticker = "sticker"
		kindVoice   = "voice"
		kindVideo   = "video"
	)
	document := func(attrs ...tg.DocumentAttributeClass) *tg.MessageMediaDocument {
		return &tg.MessageMediaDocument{Document: &tg.Document{ID: 42, Size: 1 << 33, Attributes: attrs}}
	}
	voice := document(&tg.DocumentAttributeAudio{Voice: true, Duration: 17}, &tg.DocumentAttributeFilename{FileName: "note.ogg"})
	voice.Spoiler = true
	photo := &tg.MessageMediaPhoto{Spoiler: true, Photo: &tg.Photo{ID: 7, Sizes: []tg.PhotoSizeClass{
		&tg.PhotoStrippedSize{}, &tg.PhotoSize{W: 320, H: 240, Size: 300},
		&tg.PhotoSizeProgressive{W: 1280, H: 960, Sizes: []int{500, 1200}}, &tg.PhotoSize{W: 80, H: 60, Size: 100},
	}}}
	for _, tc := range []struct {
		name  string
		media tg.MessageMediaClass
		want  MediaInfo
	}{
		{"text", nil, MediaInfo{}},
		{"empty", &tg.MessageMediaEmpty{}, MediaInfo{}},
		{"poll", &tg.MessageMediaPoll{}, MediaInfo{Kind: "poll"}},
		{"expired photo", &tg.MessageMediaPhoto{Photo: &tg.PhotoEmpty{}}, MediaInfo{Kind: kindPhoto}},
		{kindPhoto, photo, MediaInfo{Kind: kindPhoto, Width: 1280, Height: 960, Size: 1200, Spoiler: true}},
		{"expiring", &tg.MessageMediaDocument{TTLSeconds: 10, Document: &tg.Document{ID: 1}}, MediaInfo{Kind: kindFile}},
		{"animated sticker", document(&tg.DocumentAttributeSticker{}, &tg.DocumentAttributeAnimated{}, &tg.DocumentAttributeVideo{}), MediaInfo{Kind: kindSticker, Size: 1 << 33, Downloadable: true}},
		{"thumbnail only", &tg.MessageMediaPhoto{Photo: &tg.Photo{ID: 1, Sizes: []tg.PhotoSizeClass{&tg.PhotoCachedSize{W: 10, H: 20, Bytes: []byte{1, 2}}}}}, MediaInfo{Kind: kindPhoto, Width: 10, Height: 20, Size: 2}},
		{kindVoice, voice, MediaInfo{Kind: kindVoice, Voice: true, Duration: 17, FileName: "note.ogg", Size: 1 << 33, Spoiler: true, Downloadable: true}},
		{"expired voice", &tg.MessageMediaDocument{Voice: true, Document: &tg.DocumentEmpty{}}, MediaInfo{Kind: kindVoice, Voice: true}},
		{"music", document(&tg.DocumentAttributeAudio{Duration: 231}), MediaInfo{Kind: "audio", Duration: 231, Size: 1 << 33, Downloadable: true}},
		{kindVideo, document(&tg.DocumentAttributeVideo{Duration: 4.7, W: 640, H: 360}), MediaInfo{Kind: kindVideo, Duration: 4, Width: 640, Height: 360, Size: 1 << 33, Downloadable: true}},
		{"round", &tg.MessageMediaDocument{Round: true, Video: true}, MediaInfo{Kind: "video_note"}},
		{"video flag", &tg.MessageMediaDocument{Video: true}, MediaInfo{Kind: kindVideo}},
		{"animation", document(&tg.DocumentAttributeAnimated{}, &tg.DocumentAttributeVideo{W: 20, H: 40}), MediaInfo{Kind: "animation", Width: 20, Height: 40, Size: 1 << 33, Downloadable: true}},
		{kindSticker, document(&tg.DocumentAttributeImageSize{W: 512, H: 256}, &tg.DocumentAttributeSticker{}), MediaInfo{Kind: kindSticker, Width: 512, Height: 256, Size: 1 << 33, Downloadable: true}},
		{kindFile, document(&tg.DocumentAttributeFilename{FileName: "report.pdf"}), MediaInfo{Kind: kindFile, FileName: "report.pdf", Size: 1 << 33, Downloadable: true}},
	} {
		if got := mediaInfo(tc.media); got != tc.want {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
