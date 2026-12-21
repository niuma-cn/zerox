package i18n

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"

	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/text/language"
)

const DefaultLang = "zh"

var fallbackTag = language.Chinese

type Conf struct {
	Dir string
}

type Translator struct {
	bundle    *goi18n.Bundle
	localizer map[language.Tag]*goi18n.Localizer
	support   []language.Tag
}

func NewTranslator(conf Conf, efs fs.FS) (*Translator, error) {
	t := &Translator{
		bundle:    goi18n.NewBundle(fallbackTag),
		localizer: make(map[language.Tag]*goi18n.Localizer),
	}
	t.bundle.RegisterUnmarshalFunc("json", json.Unmarshal)

	if conf.Dir != "" {
		if err := t.loadDir(conf.Dir); err != nil {
			return nil, err
		}
		return t, nil
	}

	if err := t.loadFS(efs); err != nil {
		return nil, err
	}
	return t, nil
}

func MustNewTranslator(conf Conf, efs fs.FS) *Translator {
	t, err := NewTranslator(conf, efs)
	logx.Must(err)

	return t
}

func (t *Translator) loadFS(efs fs.FS) error {
	return fs.WalkDir(efs, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		lang := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		if err := t.addLanguage(lang); err != nil {
			return err
		}

		if _, err := t.bundle.LoadMessageFileFS(efs, path); err != nil {
			return fmt.Errorf("i18n: load %s: %w", path, err)
		}
		return nil
	})
}

func (t *Translator) loadDir(dir string) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		lang := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		if err := t.addLanguage(lang); err != nil {
			return err
		}

		if _, err := t.bundle.LoadMessageFile(path); err != nil {
			return fmt.Errorf("i18n: load %s: %w", path, err)
		}
		return nil
	})
}

func (t *Translator) addLanguage(lang string) error {
	tag, err := language.Parse(lang)
	if err != nil {
		return fmt.Errorf("i18n: invalid locale file name %q: %w", lang, err)
	}
	for _, v := range t.support {
		if v == tag {
			return nil
		}
	}

	t.support = append(t.support, tag)
	t.localizer[tag] = goi18n.NewLocalizer(t.bundle, tag.String())
	return nil
}

func (t *Translator) Trans(ctx context.Context, msgID string) string {
	message, err := t.MatchLocalizer(LangFromContext(ctx)).LocalizeMessage(&goi18n.Message{ID: msgID})
	if err != nil || message == "" {
		return msgID
	}
	return message
}

func (t *Translator) TransCode(ctx context.Context, code int, fallback string) string {
	message, err := t.MatchLocalizer(LangFromContext(ctx)).LocalizeMessage(
		&goi18n.Message{ID: ErrorKey(code)},
	)
	if err != nil || message == "" {
		return fallback
	}
	return message
}

func ErrorKey(code int) string {
	return "error." + strconv.Itoa(code)
}

func (t *Translator) MatchLocalizer(lang string) *goi18n.Localizer {
	if len(t.support) == 0 {
		return goi18n.NewLocalizer(t.bundle, fallbackTag.String())
	}

	tags, _, err := language.ParseAcceptLanguage(lang)
	if err != nil || len(tags) == 0 {
		tags = []language.Tag{fallbackTag}
	}

	_, idx, _ := language.NewMatcher(t.support).Match(tags...)
	return t.localizer[t.support[idx]]
}
