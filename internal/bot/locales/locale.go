package locales

import (
	"embed"
	"log"

	"gopkg.in/yaml.v3"
)

//go:embed *.locale.yml
var localeFiles embed.FS

type LocaleCode string

const (
	Ru LocaleCode = "ru"
)

type Locale struct {
	Messages `yaml:",inline"`
	Buttons  `yaml:",inline"`
	Units    `yaml:",inline"`
}

type Messages struct {
	Welcome        string `yaml:"welcome"`
	Buy            string `yaml:"buy"`
	UnknownCommand string `yaml:"unknown_command"`
}

type Buttons struct {
	Buy string `yaml:"buy_button"`
}

type Units struct {
	GB string `yaml:"gb"`
}

var locales map[LocaleCode]Locale

func init() {
	locales = make(map[LocaleCode]Locale)

	ruLoc, err := load(Ru)
	if err != nil {
		log.Fatalf("error occurred: %s", err)
	}

	locales[Ru] = ruLoc
}

func Get(code LocaleCode) (Locale, bool) {
	loc, ok := locales[code]
	return loc, ok
}

func load(code LocaleCode) (Locale, error) {
	data, err := localeFiles.ReadFile(string(code) + ".locale.yml")
	if err != nil {
		return Locale{}, err
	}

	var loc Locale
	if err := yaml.Unmarshal(data, &loc); err != nil {
		return Locale{}, err
	}

	return loc, nil
}
