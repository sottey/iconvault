package handlers

import (
	"html/template"
	"net/url"
)

var FuncMap = template.FuncMap{
	"staticURL": func(path string) string { return (&url.URL{Path: "/static/" + path}).EscapedPath() },
	"inSlice": func(val string, list []string) bool {
		for _, v := range list {
			if v == val {
				return true
			}
		}
		return false
	},
	"add": func(a, b int) int { return a + b },
	"sub": func(a, b int) int { return a - b },
}

func ParseTemplates(files ...string) *template.Template {
	return template.Must(
		template.New("").Funcs(FuncMap).ParseFiles(files...),
	)
}
