package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// PrivacySettings holds per-account preferences that affect what MORSE sends.
type PrivacySettings struct {
	GhostMode bool `json:"ghostMode"`
}

func privacySettingKey(accountID string) string {
	return "privacy:" + accountID
}

// Privacy returns the stored privacy settings for an account, or the defaults.
func (s *Store) Privacy(ctx context.Context, accountID string) (PrivacySettings, error) {
	err := validateAccountID(accountID)
	if err != nil {
		return PrivacySettings{}, err
	}
	raw, err := s.Setting(ctx, privacySettingKey(accountID))
	if errors.Is(err, ErrNotFound) {
		return PrivacySettings{}, nil
	}
	if err != nil {
		return PrivacySettings{}, err
	}
	var settings PrivacySettings
	err = json.Unmarshal([]byte(raw), &settings)
	if err != nil {
		return PrivacySettings{}, fmt.Errorf("store: decode privacy settings: %w", err)
	}
	return settings, nil
}

// SavePrivacy stores encrypted per-account privacy settings.
func (s *Store) SavePrivacy(ctx context.Context, accountID string, settings PrivacySettings) error {
	err := validateAccountID(accountID)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(settings)
	if err != nil {
		return fmt.Errorf("store: encode privacy settings: %w", err)
	}
	return s.SetSetting(ctx, privacySettingKey(accountID), string(raw))
}
