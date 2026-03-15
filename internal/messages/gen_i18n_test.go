package messages_test

import (
	"testing"

	"github.com/yylego/goi18n"
	"github.com/yylego/runpath"
	"github.com/yylego/yylego/internal/messages"
)

func TestGenerateI18nCode(t *testing.T) {
	_, messageFiles := messages.LoadBundle()

	goi18n.Generate(messageFiles, goi18n.NewOptions().
		WithOutputPathWithPkgName(runpath.PARENT.Join("gen_i18n.go")).
		WithGenerateNewMessage(true).
		WithGoBuildDirective(goi18n.DirectiveSkipGenerate))
	t.Log("generated i18n code")
}
