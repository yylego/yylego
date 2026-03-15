//go:build !goi18n_generate

package messages

import (
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type AboutBornParam struct {
	Born any
}

func (p *AboutBornParam) GetTemplateValues() map[string]any {
	res := make(map[string]any)
	if p.Born != nil {
		res["born"] = p.Born
	}
	return res
}

func NewAboutBorn(data *AboutBornParam) (string, map[string]any) {
	return "ABOUT_BORN", data.GetTemplateValues()
}

func I18nAboutBorn(data *AboutBornParam) *i18n.LocalizeConfig {
	messageID, valuesMap := NewAboutBorn(data)
	return &i18n.LocalizeConfig{
		MessageID:    messageID,
		TemplateData: valuesMap,
	}
}

type AboutEducationParam struct {
	Campus           any
	CampusLink       any
	CampusYearsRange any
}

func (p *AboutEducationParam) GetTemplateValues() map[string]any {
	res := make(map[string]any)
	if p.Campus != nil {
		res["campus"] = p.Campus
	}
	if p.CampusLink != nil {
		res["campusLink"] = p.CampusLink
	}
	if p.CampusYearsRange != nil {
		res["campusYearsRange"] = p.CampusYearsRange
	}
	return res
}

func NewAboutEducation(data *AboutEducationParam) (string, map[string]any) {
	return "ABOUT_EDUCATION", data.GetTemplateValues()
}

func I18nAboutEducation(data *AboutEducationParam) *i18n.LocalizeConfig {
	messageID, valuesMap := NewAboutEducation(data)
	return &i18n.LocalizeConfig{
		MessageID:    messageID,
		TemplateData: valuesMap,
	}
}

type AboutGenderParam struct {
	Gender any
}

func (p *AboutGenderParam) GetTemplateValues() map[string]any {
	res := make(map[string]any)
	if p.Gender != nil {
		res["gender"] = p.Gender
	}
	return res
}

func NewAboutGender(data *AboutGenderParam) (string, map[string]any) {
	return "ABOUT_GENDER", data.GetTemplateValues()
}

func I18nAboutGender(data *AboutGenderParam) *i18n.LocalizeConfig {
	messageID, valuesMap := NewAboutGender(data)
	return &i18n.LocalizeConfig{
		MessageID:    messageID,
		TemplateData: valuesMap,
	}
}

type AboutGithubParam struct {
	Username any
}

func (p *AboutGithubParam) GetTemplateValues() map[string]any {
	res := make(map[string]any)
	if p.Username != nil {
		res["username"] = p.Username
	}
	return res
}

func NewAboutGithub(data *AboutGithubParam) (string, map[string]any) {
	return "ABOUT_GITHUB", data.GetTemplateValues()
}

func I18nAboutGithub(data *AboutGithubParam) *i18n.LocalizeConfig {
	messageID, valuesMap := NewAboutGithub(data)
	return &i18n.LocalizeConfig{
		MessageID:    messageID,
		TemplateData: valuesMap,
	}
}

type AboutMainLangParam struct {
	MainLang any
}

func (p *AboutMainLangParam) GetTemplateValues() map[string]any {
	res := make(map[string]any)
	if p.MainLang != nil {
		res["mainLang"] = p.MainLang
	}
	return res
}

func NewAboutMainLang(data *AboutMainLangParam) (string, map[string]any) {
	return "ABOUT_MAIN_LANG", data.GetTemplateValues()
}

func I18nAboutMainLang(data *AboutMainLangParam) *i18n.LocalizeConfig {
	messageID, valuesMap := NewAboutMainLang(data)
	return &i18n.LocalizeConfig{
		MessageID:    messageID,
		TemplateData: valuesMap,
	}
}

type AboutNameParam struct {
	Name any
}

func (p *AboutNameParam) GetTemplateValues() map[string]any {
	res := make(map[string]any)
	if p.Name != nil {
		res["name"] = p.Name
	}
	return res
}

func NewAboutName(data *AboutNameParam) (string, map[string]any) {
	return "ABOUT_NAME", data.GetTemplateValues()
}

func I18nAboutName(data *AboutNameParam) *i18n.LocalizeConfig {
	messageID, valuesMap := NewAboutName(data)
	return &i18n.LocalizeConfig{
		MessageID:    messageID,
		TemplateData: valuesMap,
	}
}

func NewAboutPassion() string {
	return "ABOUT_PASSION"
}

func I18nAboutPassion() *i18n.LocalizeConfig {
	messageID := NewAboutPassion()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewAboutStars() string {
	return "ABOUT_STARS"
}

func I18nAboutStars() *i18n.LocalizeConfig {
	messageID := NewAboutStars()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewAboutThanks() string {
	return "ABOUT_THANKS"
}

func I18nAboutThanks() *i18n.LocalizeConfig {
	messageID := NewAboutThanks()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewProjectsIntro() string {
	return "PROJECTS_INTRO"
}

func I18nProjectsIntro() *i18n.LocalizeConfig {
	messageID := NewProjectsIntro()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewProjectsOutro() string {
	return "PROJECTS_OUTRO"
}

func I18nProjectsOutro() *i18n.LocalizeConfig {
	messageID := NewProjectsOutro()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewSectionAbout() string {
	return "SECTION_ABOUT"
}

func I18nSectionAbout() *i18n.LocalizeConfig {
	messageID := NewSectionAbout()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewSectionContributions() string {
	return "SECTION_CONTRIBUTIONS"
}

func I18nSectionContributions() *i18n.LocalizeConfig {
	messageID := NewSectionContributions()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewSectionLanguages() string {
	return "SECTION_LANGUAGES"
}

func I18nSectionLanguages() *i18n.LocalizeConfig {
	messageID := NewSectionLanguages()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}

func NewSectionProjects() string {
	return "SECTION_PROJECTS"
}

func I18nSectionProjects() *i18n.LocalizeConfig {
	messageID := NewSectionProjects()
	return &i18n.LocalizeConfig{
		MessageID: messageID,
	}
}
