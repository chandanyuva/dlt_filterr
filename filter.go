package main

import (
	"encoding/json"
	"os"
	"regexp"
)

type Template struct {
	Name    string `json:"name"`
	Match   string `json:"match"`
	compiled *regexp.Regexp
}

func LoadTemplates(path string) ([]*Template, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var raw []*Template
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	for _, t := range raw {
		t.compiled = regexp.MustCompile(t.Match)
	}

	return raw, nil
}

func MatchLine(line string, templates []*Template) *Template {
	for _, t := range templates {
		if t.compiled.MatchString(line) {
			return t
		}
	}
	return nil
}
