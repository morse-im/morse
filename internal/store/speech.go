package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// SpeechSettings holds per-account automatic reading preferences.
type SpeechSettings struct {
	AutoRead   bool     `json:"autoRead"`
	MutedPeers []string `json:"mutedPeers,omitempty"`
}

func speechSettingKey(accountID string) string {
	return "speech:" + accountID
}

// Speech returns stored speech preferences for an account, or the defaults.
func (s *Store) Speech(ctx context.Context, accountID string) (SpeechSettings, error) {
	err := validateAccountID(accountID)
	if err != nil {
		return SpeechSettings{}, err
	}
	raw, err := s.Setting(ctx, speechSettingKey(accountID))
	if errors.Is(err, ErrNotFound) {
		return SpeechSettings{}, nil
	}
	if err != nil {
		return SpeechSettings{}, err
	}
	var settings SpeechSettings
	err = json.Unmarshal([]byte(raw), &settings)
	if err != nil {
		return SpeechSettings{}, fmt.Errorf("store: decode speech settings: %w", err)
	}
	return settings, nil
}

// SaveSpeech stores encrypted per-account speech preferences, normalizing muted peers.
func (s *Store) SaveSpeech(ctx context.Context, accountID string, settings SpeechSettings) error {
	err := validateAccountID(accountID)
	if err != nil {
		return err
	}
	peers := make([]string, 0, len(settings.MutedPeers))
	for _, peer := range settings.MutedPeers {
		peer = strings.TrimSpace(peer)
		if peer == "" {
			return errors.New("store: speech muted peer is required")
		}
		if !slices.Contains(peers, peer) {
			peers = append(peers, peer)
		}
	}
	slices.Sort(peers)
	settings.MutedPeers = peers
	raw, err := json.Marshal(settings)
	if err != nil {
		return fmt.Errorf("store: encode speech settings: %w", err)
	}
	return s.SetSetting(ctx, speechSettingKey(accountID), string(raw))
}
