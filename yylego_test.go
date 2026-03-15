package yylego_test

import (
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/stretchr/testify/require"
	"github.com/yylego/done"
	"github.com/yylego/must"
	"github.com/yylego/printgo"
	"github.com/yylego/runpath"
	"github.com/yylego/yylego"
	"github.com/yylego/yylego/internal/messages"
	"github.com/yylego/yylego/internal/profile"
	"github.com/yylego/yylego/internal/utils"
)

const generatedBeginTag = "<!-- GENERATED CONTENT-I18N BEGIN -->"
const generatedEndTag = "<!-- GENERATED CONTENT-I18N END -->"

type ReadmeGenParam struct {
	lang string
	file string
}

func TestGenReadme(t *testing.T) {
	msgBundle, _ := messages.LoadBundle()
	pfBundle, _ := profile.LoadBundle()

	username := i18n.NewLocalizer(pfBundle, "en-US").MustLocalize(profile.I18nUsername())

	repos := done.VAE(yylego.GetGithubRepos(username)).Nice()
	require.NotEmpty(t, repos)

	genReadmeContent(t, msgBundle, pfBundle, repos, &ReadmeGenParam{
		lang: "en-US",
		file: "README.md",
	})
	genReadmeContent(t, msgBundle, pfBundle, repos, &ReadmeGenParam{
		lang: "zh-CN",
		file: "README.zh.md",
	})
}

func genReadmeContent(t *testing.T, msgBundle *i18n.Bundle, pfBundle *i18n.Bundle, repos []*yylego.Repo, param *ReadmeGenParam) {
	loc := i18n.NewLocalizer(msgBundle, param.lang)
	pf := i18n.NewLocalizer(pfBundle, param.lang)

	username := pf.MustLocalize(profile.I18nUsername())

	// Generate middle content
	ptx := printgo.NewPTX()

	// --- About Me ---
	ptx.Println("## " + loc.MustLocalize(messages.I18nSectionAbout()))
	ptx.Println()
	ptx.Println(loc.MustLocalize(messages.I18nAboutName(&messages.AboutNameParam{Name: pf.MustLocalize(profile.I18nName())})))
	ptx.Println(loc.MustLocalize(messages.I18nAboutBorn(&messages.AboutBornParam{Born: pf.MustLocalize(profile.I18nBorn())})))
	ptx.Println(loc.MustLocalize(messages.I18nAboutGender(&messages.AboutGenderParam{Gender: pf.MustLocalize(profile.I18nGender())})))
	ptx.Println(loc.MustLocalize(messages.I18nAboutEducation(&messages.AboutEducationParam{
		Campus:           pf.MustLocalize(profile.I18nCampus()),
		CampusLink:       pf.MustLocalize(profile.I18nCampusLink()),
		CampusYearsRange: pf.MustLocalize(profile.I18nCampusYearsRange()),
	})))
	ptx.Println(loc.MustLocalize(messages.I18nAboutMainLang(&messages.AboutMainLangParam{MainLang: pf.MustLocalize(profile.I18nMainLang())})))
	ptx.Println(loc.MustLocalize(messages.I18nAboutPassion()))
	ptx.Println(loc.MustLocalize(messages.I18nAboutGithub(&messages.AboutGithubParam{Username: username})))
	ptx.Println(loc.MustLocalize(messages.I18nAboutStars()))
	ptx.Println(loc.MustLocalize(messages.I18nAboutThanks()))
	ptx.Println()
	ptx.Println("---")
	ptx.Println()

	// --- Languages ---
	ptx.Println("## " + loc.MustLocalize(messages.I18nSectionLanguages()))
	ptx.Println()
	ptx.Println("![Top Lang](https://github-readme-stats.vercel.app/api/top-langs/?username=" + username + "&hide=html&card_width=465)")
	ptx.Println()
	ptx.Println("---")
	ptx.Println()

	// --- Contributions ---
	ptx.Println("## " + loc.MustLocalize(messages.I18nSectionContributions()))
	ptx.Println()
	ptx.Println("![GitHub stats](https://github-readme-stats.vercel.app/api?username=" + username + "&show_icons=true&theme=radical&show=reviews,prs_merged,prs_merged_percentage&hide=contribs&card_width=465)")
	ptx.Println()
	ptx.Println("---")
	ptx.Println()

	// --- Top Projects ---
	ptx.Println("## " + loc.MustLocalize(messages.I18nSectionProjects()))
	ptx.Println()
	ptx.Println(loc.MustLocalize(messages.I18nProjectsIntro()))
	ptx.Println()

	cardThemes := utils.GetRepoCardThemes()
	require.NotEmpty(t, cardThemes)

	subRepos := repos[:min(10, len(repos))]

	ptx.Println(`<div align="left">`)
	ptx.Println()
	for _, repo := range subRepos {
		ptx.Println(utils.MakeCardLine(username, repo.Name, repo.Link, cardThemes[rand.IntN(len(cardThemes))]))
		ptx.Println()
	}
	ptx.Println(`</div>`)

	ptx.Println(loc.MustLocalize(messages.I18nProjectsOutro()))
	ptx.Println()
	ptx.Println("---")
	ptx.Println()

	// --- Time graph ---
	ptx.Println(`<img src="http://github-profile-summary-cards.vercel.app/api/cards/productive-time?username=` + username + `&theme=radical&utcOffset=8.00" alt="TIME-GRAPH" width="465">`)
	ptx.Println()
	ptx.Println("---")
	ptx.Println()

	// --- Activity graph ---
	ptx.Println(`<a href="https://github.com/` + username + `"><img src="https://github-readme-activity-graph.vercel.app/graph?username=` + username + `&height=600" width="465"></a>`)
	ptx.Println()
	ptx.Println("---")

	// Read the README (which is both the product and template)
	readmePath := runpath.PARENT.Join(param.file)
	readmeContent := done.VAE(os.ReadFile(readmePath)).Nice()

	// Replace content between tags
	content := string(readmeContent)
	sdx := strings.Index(content, generatedBeginTag)
	edx := strings.Index(content, generatedEndTag)
	require.Positive(t, sdx)
	require.Positive(t, edx)

	result := content[:sdx+len(generatedBeginTag)] + "\n" + ptx.String() + content[edx:]

	must.Done(os.WriteFile(readmePath, []byte(result), 0666))
	t.Log("generated:", readmePath)
}
