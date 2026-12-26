// Package i18n is the text that ships: the sign-in pages' (iam/) in the
// Shipped languages, and the admin API's problems (admin/) in English
// alone, as the panel is. A go-i18n Catalog
// that formats any language's text. More languages are added from the panel,
// which may also change the shipped text: what is stored comes first. English
// is what every language falls back to, key by key. Placeholders are ICU
// {name}, as svelte-i18n formats them; there are no plural forms, so a
// sentence is written to read right with any number.
package i18n

import (
	"embed"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"sync"

	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

//go:embed iam/*.json admin/*.json
var files embed.FS

type App string

const (
	IAM   App = "iam"
	Admin App = "admin"
)

var Apps = []App{IAM}

var catalogued = []App{IAM, Admin}

func ParseApp(name string) (App, bool) {
	for _, app := range Apps {
		if string(app) == name {
			return app, true
		}
	}

	return "", false
}

const Base = "en"

type ShippedLanguage struct {
	Code       string
	Name       string
	NativeName string
}

var Shipped = []ShippedLanguage{
	{Code: Base, Name: "English", NativeName: "English"},
	{Code: "ru", Name: "Russian", NativeName: "Русский"},
	{Code: "ky", Name: "Kyrgyz", NativeName: "Кыргызча"},
}

func shippedFor(app App) []ShippedLanguage {
	if app == Admin {
		return Shipped[:1]
	}
	return Shipped
}

func IsShipped(code string) bool {
	return slices.ContainsFunc(Shipped, func(one ShippedLanguage) bool { return one.Code == code })
}

func Translation(app App, code string) Messages {
	return load().text[app][code]
}

func Own(app App, code string, stored Messages) Messages {
	out := Messages{}
	for _, layer := range []Messages{Translation(app, code), stored} {
		for key, text := range layer {
			if strings.TrimSpace(text) != "" {
				out[key] = text
			}
		}
	}

	return out
}

func Overrides(app App, code string, messages Messages) Messages {
	shipped := Translation(app, code)
	out := Messages{}
	for key, text := range messages {
		if text != shipped[key] {
			out[key] = text
		}
	}

	return out
}

type Messages = map[string]string

func Keys(app App) []string {
	return load().keys[app]
}

func Text(app App, key string) (string, bool) {
	text, ok := load().english[app][key]

	return text, ok
}

func English(app App) *Catalog {
	return load().catalogs[app][Base]
}

func Coverage(app App, messages Messages) (percent, missing int) {
	keys := Keys(app)
	if len(keys) == 0 {
		return 100, 0
	}

	translated := 0
	for _, key := range keys {
		if strings.TrimSpace(messages[key]) != "" {
			translated++
		}
	}

	return translated * 100 / len(keys), len(keys) - translated
}

func Resolve(app App, layers ...Messages) Messages {
	english := load().english[app]
	out := make(Messages, len(english))

	for key, text := range english {
		out[key] = text

		for _, layer := range layers {
			if value := layer[key]; strings.TrimSpace(value) != "" {
				out[key] = value
				break
			}
		}
	}

	return out
}

func Known(app App, messages Messages) (Messages, int) {
	english := load().english[app]
	out := make(Messages, len(messages))
	dropped := 0

	for key, value := range messages {
		switch {
		case strings.HasPrefix(key, "$"):
		case english[key] == "":
			dropped++
		case strings.TrimSpace(value) != "":
			out[key] = value
		}
	}

	return out, dropped
}

type Catalog struct {
	localizer *goi18n.Localizer
}

func NewCatalog(code string, messages Messages) *Catalog {
	tag, err := language.Parse(code)
	if err != nil {
		tag = language.English
	}

	bundle := goi18n.NewBundle(tag)
	for key, text := range messages {
		bundle.MustAddMessages(tag, &goi18n.Message{ID: key, Other: text})
	}

	return &Catalog{localizer: goi18n.NewLocalizer(bundle, tag.String())}
}

func (c *Catalog) Has(key string) bool {
	_, err := c.localizer.Localize(&goi18n.LocalizeConfig{MessageID: key, TemplateParser: placeholders})

	return err == nil
}

func (c *Catalog) Localize(key string, params map[string]any) string {
	text, err := c.localizer.Localize(&goi18n.LocalizeConfig{
		MessageID:      key,
		TemplateData:   params,
		TemplateParser: placeholders,
	})
	if err != nil {
		return key
	}

	return text
}

type shipped struct {
	english map[App]Messages
	keys    map[App][]string
	// text is each shipped language's own, and catalogs each one's filled
	// in with English, by app and code.
	text     map[App]map[string]Messages
	catalogs map[App]map[string]*Catalog
}

var load = sync.OnceValue(func() *shipped {
	out := &shipped{
		english: map[App]Messages{}, keys: map[App][]string{},
		text: map[App]map[string]Messages{}, catalogs: map[App]map[string]*Catalog{},
	}

	for _, app := range catalogued {
		out.text[app] = map[string]Messages{}
		out.catalogs[app] = map[string]*Catalog{}

		for _, one := range shippedFor(app) {
			text, err := readApp(app, one.Code)
			if err != nil {
				panic(err)
			}
			out.text[app][one.Code] = text
		}

		english := out.text[app][Base]
		if len(english) == 0 {
			panic(fmt.Sprintf("i18n/%s has no %s text: it is what every language falls back to", app, Base))
		}
		out.english[app] = english
		out.keys[app] = slices.Sorted(maps.Keys(english))
	}

	// Resolve reads load() too, so the catalogs are made once the English is
	// in place, without it.
	for _, app := range catalogued {
		for _, one := range shippedFor(app) {
			filled := Messages{}
			for key, text := range out.english[app] {
				filled[key] = text
				if own := out.text[app][one.Code][key]; strings.TrimSpace(own) != "" {
					filled[key] = own
				}
			}
			out.catalogs[app][one.Code] = NewCatalog(one.Code, filled)
		}
	}

	return out
})

func readApp(app App, code string) (Messages, error) {
	paths, err := fs.Glob(files, string(app)+"/*."+code+".json")
	if err != nil {
		return nil, err
	}

	bundle := goi18n.NewBundle(language.English)
	out := Messages{}

	for _, path := range paths {
		file, err := bundle.LoadMessageFileFS(files, path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}

		for _, message := range file.Messages {
			if _, twice := out[message.ID]; twice {
				return nil, fmt.Errorf("read %s: %s is given twice", path, message.ID)
			}
			out[message.ID] = message.Other
		}
	}

	return out, nil
}
