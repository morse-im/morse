package main

import (
	"strconv"
	"strings"

	"github.com/morse-im/morse/internal/telegram"
)

func attachmentLabel(info telegram.MediaInfo) string {
	if info.Kind == "" {
		return ""
	}
	parts := []string{strings.ReplaceAll(info.Kind, "_", " ")}
	if info.Spoiler {
		parts = append(parts, "spoiler")
	}
	if info.FileName != "" {
		parts = append(parts, info.FileName)
	}
	if info.Duration > 0 {
		parts = append(parts, strconv.Itoa(info.Duration)+" seconds")
	}
	if info.Size > 0 {
		parts = append(parts, strconv.FormatInt(info.Size, 10)+" bytes")
	}
	return strings.Join(parts, ", ")
}
