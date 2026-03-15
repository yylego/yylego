package yylego

import (
	"net/http"
	"os"
	"strings"
	"time"

	restyv2 "github.com/go-resty/resty/v2"
	"github.com/yylego/erero"
	"github.com/yylego/neatjson/neatjsons"
	"github.com/yylego/sortx"
	"github.com/yylego/zaplog"
)

type Repo struct {
	Name       string    `json:"name"`
	Link       string    `json:"html_url"`
	Desc       string    `json:"description"`
	Stargazers int       `json:"stargazers_count"`
	PushedAt   time.Time `json:"pushed_at"`
}

func GetGithubRepos(username string) ([]*Repo, error) {
	var repos []*Repo

	githubToken := os.Getenv("GITHUB_TOKEN")

	request := restyv2.New().SetTimeout(time.Minute).R()
	if githubToken != "" {
		request = request.SetHeader("Authorization", "token "+githubToken)
	}
	response, err := request.SetPathParam("username", username).
		SetResult(&repos).
		Get("https://api.github.com/users/{username}/repos")
	if err != nil {
		return nil, erero.Wro(err)
	}
	if response.StatusCode() != http.StatusOK {
		return nil, erero.New(response.Status())
	}
	zaplog.SUG.Debugln(neatjsons.SxB(response.Body()))

	sortx.SortVStable(repos, func(a, b *Repo) bool {
		if strings.HasPrefix(a.Name, ".") || strings.HasPrefix(b.Name, ".") {
			return !strings.HasPrefix(a.Name, ".")
		} else if a.Name == username || b.Name == username {
			return a.Name != username
		} else if a.Stargazers > b.Stargazers {
			return true
		} else if a.Stargazers < b.Stargazers {
			return false
		} else {
			return a.PushedAt.After(b.PushedAt)
		}
	})

	zaplog.SUG.Debugln(neatjsons.S(repos))
	return repos, nil
}
