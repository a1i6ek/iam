package store

import (
	"context"
	"errors"
	"maps"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/i18n"
	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/model"
)

var ErrProtectedLanguage = errors.New("this language cannot be removed")

func (s *Store) Languages(ctx context.Context) ([]model.Language, error) {
	return cached(ctx, s, cache.Languages, "all", func() ([]model.Language, error) {
		var languages []model.Language
		err := s.db.WithContext(ctx).Order("position, code").Find(&languages).Error

		return languages, err
	})
}

func (s *Store) Language(ctx context.Context, code string) (*model.Language, error) {
	return cached(ctx, s, cache.Languages, "code:"+code, func() (*model.Language, error) {
		var language model.Language
		if err := s.db.WithContext(ctx).First(&language, "code = ?", code).Error; err != nil {
			return nil, translate(err)
		}

		return &language, nil
	})
}

func (s *Store) DefaultLanguage(ctx context.Context) (*model.Language, error) {
	language, err := cached(ctx, s, cache.Languages, "default", func() (model.Language, error) {
		loaded, err := findOrMake(s.db.WithContext(ctx).Where("is_default"), model.DefaultLanguage)
		if err != nil {
			return model.Language{}, err
		}
		return *loaded, nil
	})
	if err != nil {
		return nil, err
	}
	return &language, nil
}

func (s *Store) OfferedLanguages(ctx context.Context) ([]model.Language, error) {
	if _, err := s.DefaultLanguage(ctx); err != nil {
		return nil, err
	}

	return cached(ctx, s, cache.Languages, "offered", func() ([]model.Language, error) {
		var languages []model.Language
		err := s.db.WithContext(ctx).Where("is_enabled = ?", true).Order("position, code").Find(&languages).Error

		return languages, err
	})
}

func (s *Store) CreateLanguage(ctx context.Context, language *model.Language, messages map[string]map[string]string) error {
	language.Code = strings.TrimSpace(language.Code)

	return s.writeLanguage(ctx, language, func(tx *gorm.DB) error {
		if err := tx.Create(language).Error; err != nil {
			return err
		}
		return saveTranslations(tx, language.ID, messages)
	})
}

func (s *Store) SaveLanguage(ctx context.Context, language *model.Language) error {
	return s.writeLanguage(ctx, language, func(tx *gorm.DB) error { return saveRow(tx, language) })
}

func (s *Store) writeLanguage(ctx context.Context, language *model.Language, write func(*gorm.DB) error) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if language.IsDefault {
			if err := demoteDefault(tx, &model.Language{}, "language", language.ID); err != nil {
				return err
			}
		}
		return write(tx)
	})

	return s.forgetting(ctx, translate(err), cache.Languages)
}

func (s *Store) DeleteLanguage(ctx context.Context, language *model.Language) error {
	if i18n.IsShipped(language.Code) || language.IsDefault {
		return ErrProtectedLanguage
	}

	// Its translations go with it (ON DELETE CASCADE).
	return s.forgetting(ctx, s.db.WithContext(ctx).Delete(language).Error, cache.Languages)
}

func (s *Store) NextLanguagePosition(ctx context.Context) (int, error) {
	return s.nextPosition(ctx, &model.Language{})
}

func (s *Store) Translations(ctx context.Context, languages ...uuid.UUID) (map[uuid.UUID]map[string]map[string]string, error) {
	out := map[uuid.UUID]map[string]map[string]string{}
	if len(languages) == 0 {
		return out, nil
	}

	var rows []model.Translation
	if err := s.db.WithContext(ctx).Where("language_id IN ?", languages).Find(&rows).Error; err != nil {
		return nil, err
	}

	for _, row := range rows {
		if out[row.LanguageID] == nil {
			out[row.LanguageID] = map[string]map[string]string{}
		}
		out[row.LanguageID][row.App] = row.Messages
	}

	return out, nil
}

func (s *Store) Translation(ctx context.Context, language uuid.UUID, app string) (map[string]string, error) {
	var row model.Translation

	err := translate(s.db.WithContext(ctx).First(&row, "language_id = ? AND app = ?", language, app).Error)
	switch {
	case errors.Is(err, ErrNotFound):
		return map[string]string{}, nil
	case err != nil:
		return nil, err
	}

	return row.Messages, nil
}

func (s *Store) ResolvedTranslation(ctx context.Context, language *model.Language, app i18n.App) (map[string]string, error) {
	return cached(ctx, s, cache.Languages, "text:"+i18n.Fingerprint()+":"+language.Code+":"+string(app), func() (map[string]string, error) {
		return s.resolveTranslation(ctx, language, app)
	})
}

func (s *Store) resolveTranslation(ctx context.Context, language *model.Language, app i18n.App) (map[string]string, error) {
	stored, err := s.Translation(ctx, language.ID, string(app))
	if err != nil {
		return nil, err
	}
	own := i18n.Own(app, language.Code, stored)

	if language.Code == model.BaseLanguage {
		return i18n.Resolve(app, own), nil
	}

	base, err := s.Language(ctx, model.BaseLanguage)
	switch {
	case errors.Is(err, ErrNotFound):
		return i18n.Resolve(app, own), nil
	case err != nil:
		return nil, err
	}

	english, err := s.Translation(ctx, base.ID, string(app))
	if err != nil {
		return nil, err
	}

	return i18n.Resolve(app, own, english), nil
}

func (s *Store) SaveTranslation(ctx context.Context, language *model.Language, app string, messages map[string]string) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := saveTranslation(tx, language.ID, app, messages); err != nil {
			return err
		}

		return translate(tx.Model(language).Update("updated_at", time.Now()).Error)
	})
	if err != nil {
		return err
	}

	// Every language's text, not only this one's: English is what the rest
	// fall back to, so its keys are inside every other cached text.
	s.forget(ctx, cache.Languages)

	return nil
}

func (s *Store) SaveTranslationKeys(ctx context.Context, language *model.Language, app string, messages map[string]string) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The text is read, merged and written back: the language is locked, or
		// of two saves at once the later would drop the earlier's keys.
		if err := lockRow(tx, &model.Language{}, language.ID); err != nil {
			return err
		}

		var row model.Translation
		err := translate(tx.First(&row, "language_id = ? AND app = ?", language.ID, app).Error)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}

		merged := map[string]string{}
		maps.Copy(merged, row.Messages)
		for key, text := range messages {
			if text == "" {
				delete(merged, key)
				continue
			}
			merged[key] = text
		}

		if err := saveTranslation(tx, language.ID, app, merged); err != nil {
			return err
		}

		return translate(tx.Model(language).Update("updated_at", time.Now()).Error)
	})
	if err != nil {
		return err
	}

	s.forget(ctx, cache.Languages)

	return nil
}

func saveTranslation(tx *gorm.DB, language uuid.UUID, app string, messages map[string]string) error {
	return saveTranslations(tx, language, map[string]map[string]string{app: messages})
}

// saveTranslations writes a language's text for each app, replacing what it
// had.
func saveTranslations(tx *gorm.DB, language uuid.UUID, byApp map[string]map[string]string) error {
	if len(byApp) == 0 {
		return nil
	}

	rows := make([]model.Translation, 0, len(byApp))
	for app, messages := range byApp {
		if messages == nil {
			messages = map[string]string{}
		}
		rows = append(rows, model.Translation{LanguageID: language, App: app, Messages: messages})
	}

	return translate(tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "language_id"}, {Name: "app"}},
		DoUpdates: clause.AssignmentColumns([]string{"messages", "updated_at"}),
	}).Create(&rows).Error)
}
