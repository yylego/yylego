package messages

import (
	_ "embed"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/yylego/rese"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

//go:embed en-US.yaml
var enMessages []byte

//go:embed zh-CN.yaml
var zhMessages []byte

func LoadBundle() (*i18n.Bundle, []*i18n.MessageFile) {
	bundle := i18n.NewBundle(language.AmericanEnglish)
	bundle.RegisterUnmarshalFunc("yaml", yaml.Unmarshal)

	var messageFiles []*i18n.MessageFile

	enFile := rese.P1(bundle.ParseMessageFileBytes(enMessages, "en-US.yaml"))
	messageFiles = append(messageFiles, enFile)

	zhFile := rese.P1(bundle.ParseMessageFileBytes(zhMessages, "zh-CN.yaml"))
	messageFiles = append(messageFiles, zhFile)

	return bundle, messageFiles
}
