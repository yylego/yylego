//go:build !goi18n_generate

package profile

import (
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func NewBorn() string {
	return "BORN"
}

func I18nBorn() *i18n.LocalizeConfig {
	messageID := NewBorn()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewCampus() string {
	return "CAMPUS"
}

func I18nCampus() *i18n.LocalizeConfig {
	messageID := NewCampus()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewCampusLink() string {
	return "CAMPUS_LINK"
}

func I18nCampusLink() *i18n.LocalizeConfig {
	messageID := NewCampusLink()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewCampusYearsRange() string {
	return "CAMPUS_YEARS_RANGE"
}

func I18nCampusYearsRange() *i18n.LocalizeConfig {
	messageID := NewCampusYearsRange()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewGender() string {
	return "GENDER"
}

func I18nGender() *i18n.LocalizeConfig {
	messageID := NewGender()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewMainLang() string {
	return "MAIN_LANG"
}

func I18nMainLang() *i18n.LocalizeConfig {
	messageID := NewMainLang()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewName() string {
	return "NAME"
}

func I18nName() *i18n.LocalizeConfig {
	messageID := NewName()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewUsername() string {
	return "USERNAME"
}

func I18nUsername() *i18n.LocalizeConfig {
	messageID := NewUsername()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}
