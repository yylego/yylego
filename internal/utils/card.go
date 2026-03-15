package utils

import (
	"strings"

	"github.com/google/uuid"
)

func MakeCardLine(username string, repoName string, repoLink string, cardTheme string) string {
	const cardTemplate = `<a href="{{ repo_link }}"><img src="https://github-readme-stats.vercel.app/api/pin/?username={{ username }}&repo={{ repo_name }}&theme={{ card_theme }}&unique={{ unique_uuid }}" width="465"></a>`

	rep := strings.NewReplacer(
		"{{ username }}", username,
		"{{ repo_name }}", repoName,
		"{{ card_theme }}", cardTheme,
		"{{ unique_uuid }}", uuid.New().String(),
		"{{ repo_link }}", repoLink,
	)
	return rep.Replace(cardTemplate)
}
