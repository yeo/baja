package baja

import (
	"fmt"
	"html/template"
	"math"
	"path/filepath"
	"strings"
	"time"

	"github.com/russross/blackfriday"

	"github.com/yeo/baja/utils"
)

type Theme struct {
	Name string
	path string
}

func NewThemeFromConfig(config *Config) *Theme {
	path, _ := filepath.Abs("themes/" + config.Theme)

	t := Theme{
		Name: config.Theme,
		path: path,
	}

	return &t
}

func (t *Theme) LayoutPath(name string) string {
	return t.path + "/layout/" + name + ".html"
}

func (t *Theme) NodePath(node string) string {
	return t.path + "/" + node + ".html"
}

func (t *Theme) Path() string {
	return t.path + "/"
}

func (t *Theme) SubPath(subpath string) string {
	return t.path + "/" + subpath
}

func FuncMaps() template.FuncMap {
	funcMap := template.FuncMap{
		"asset":      utils.GenerateAssetHash,
		"markdown":   markdown,
		"formatDate": formatDate,
		"countBy":    countBy,
		"percent":    percent,
		"add":        func(a, b interface{}) int { return toInt(a) + toInt(b) },
		"sub":        func(a, b interface{}) int { return toInt(a) - toInt(b) },
		"trunc":      trunc,
		"lower":      strings.ToLower,
		"list":       func(items ...interface{}) []interface{} { return items },
	}

	return funcMap
}

// markdown renders a markdown string, such as a front matter param, to html
func markdown(s string) template.HTML {
	return template.HTML(blackfriday.Run([]byte(s)))
}

// formatDate formats a front matter date, either a toml datetime or a YYYY-MM-DD string
func formatDate(v interface{}, layout string) string {
	switch d := v.(type) {
	case time.Time:
		return d.Format(layout)
	case string:
		for _, l := range []string{"2006-01-02", time.RFC3339} {
			if t, err := time.Parse(l, d); err == nil {
				return t.Format(layout)
			}
		}
		return d
	}

	return ""
}

// countBy counts the items whose fields match every key/value pair, eg countBy .findings "status" "open"
func countBy(items interface{}, pairs ...interface{}) int {
	list, ok := items.([]map[string]interface{})
	if !ok {
		return 0
	}

	count := 0
	for _, item := range list {
		match := true
		for i := 0; i+1 < len(pairs); i += 2 {
			if fmt.Sprint(item[fmt.Sprint(pairs[i])]) != fmt.Sprint(pairs[i+1]) {
				match = false
				break
			}
		}
		if match {
			count++
		}
	}

	return count
}

// percent returns part as a rounded percentage of total
func percent(part, total interface{}) int {
	t := toInt(total)
	if t == 0 {
		return 0
	}

	return int(math.Round(float64(toInt(part)) * 100 / float64(t)))
}

// trunc cuts a string to at most n characters
func trunc(n int, s string) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}

	return string(r[:n])
}

func toInt(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	}

	return 0
}
