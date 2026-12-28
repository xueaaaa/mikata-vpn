package locales

import (
	"embed"
	"io/fs"
	"strings"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

//go:embed *.locale.yml
var localeFiles embed.FS

var bundle = i18n.NewBundle(language.Russian)

func init() {
	bundle.RegisterUnmarshalFunc("yml", yaml.Unmarshal)
	files, err := fs.Glob(localeFiles, "*.locale.yml")
	if err != nil {
		panic(err)
	}
	for _, file := range files {
		data, err := localeFiles.ReadFile(file)
		if err != nil {
			panic(err)
		}
		code := strings.TrimSuffix(file, ".locale.yml")
		if _, err := bundle.ParseMessageFileBytes(data, code+".yml"); err != nil {
			panic(err)
		}
	}
}

type Locale struct {
	localizer *i18n.Localizer
}

func Get(code string) Locale {
	return Locale{i18n.NewLocalizer(bundle, code)}
}

func (l Locale) Text(id string) string {
	return l.localizer.MustLocalize(&i18n.LocalizeConfig{MessageID: id})
}

func (l Locale) Plural(id string, count int) string {
	return l.localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID:   id,
		PluralCount: count,
	})
}

func (l Locale) Template(id string, data any) string {
	return l.localizer.MustLocalize(&i18n.LocalizeConfig{
		MessageID:    id,
		TemplateData: data,
	})
}
