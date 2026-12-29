package store

import (
	"context"
	"errors"
	"reflect"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// exists says whether query matches a row, reading no further than the first.
func exists(query *gorm.DB) (bool, error) {
	var found bool
	err := query.Session(&gorm.Session{NewDB: true}).
		Raw("SELECT EXISTS (?)", query.Select("1")).Scan(&found).Error

	return found, err
}

// lockUntilCommit makes transactions that name the same key take turns, where
// there is no row yet to lock.
func lockUntilCommit(tx *gorm.DB, key string) error {
	return tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", key).Error
}

// lockRow locks a row until commit; ErrNotFound when it is gone.
func lockRow(tx *gorm.DB, table any, id uuid.UUID) error {
	var locked []uuid.UUID
	err := tx.Model(table).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Pluck("id", &locked).Error
	if err == nil && len(locked) == 0 {
		return ErrNotFound
	}

	return err
}

// saveChanges writes the columns after changed from before, two copies of one
// row, and no other: what was written to the rest since before was read, a new
// password say, is kept. ErrNotFound when the row is gone.
func saveChanges[T any](tx *gorm.DB, before, after *T) error {
	statement := &gorm.Statement{DB: tx}
	if err := statement.Parse(after); err != nil {
		return err
	}

	ctx := tx.Statement.Context
	was, now := reflect.ValueOf(before).Elem(), reflect.ValueOf(after).Elem()

	var columns []string
	for _, field := range statement.Schema.Fields {
		if field.DBName == "" || field.PrimaryKey || field.AutoCreateTime > 0 || field.AutoUpdateTime > 0 {
			continue
		}
		if !reflect.DeepEqual(field.ReflectValueOf(ctx, was).Interface(), field.ReflectValueOf(ctx, now).Interface()) {
			columns = append(columns, field.DBName)
		}
	}
	if len(columns) == 0 {
		return nil
	}

	return updated(tx.Model(after).Select(columns).Updates(after))
}

// saveRow writes every column of a row that exists. GORM's Save would put a
// row deleted meanwhile back.
func saveRow(tx *gorm.DB, row any) error {
	return updated(tx.Model(row).Select("*").Omit("id", "created_at", clause.Associations).Updates(row))
}

func updated(result *gorm.DB) error {
	if result.Error == nil && result.RowsAffected == 0 {
		return ErrNotFound
	}
	return translate(result.Error)
}

// findOrMake returns query's first row, making it from fallback where there is
// none. Servers racing to make it end up with the same one.
func findOrMake[T any](query *gorm.DB, fallback func() T) (*T, error) {
	query = query.Session(&gorm.Session{})

	var row T
	err := translate(query.First(&row).Error)
	if !errors.Is(err, ErrNotFound) {
		return &row, err
	}

	if err := makeIfMissing(query.Session(&gorm.Session{NewDB: true}), fallback()); err != nil {
		return nil, err
	}

	var made T
	return &made, translate(query.First(&made).Error)
}

func makeIfMissing[T any](db *gorm.DB, row T) error {
	return translate(db.Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error)
}

// demoteDefault takes the default from whichever row of a table has it, before
// another is written as the default: a unique index allows one at a time.
func demoteDefault(tx *gorm.DB, table any, name string, except uuid.UUID) error {
	if err := lockUntilCommit(tx, name+" default"); err != nil {
		return err
	}

	return tx.Model(table).Where("is_default AND id <> ?", except).Update("is_default", false).Error
}

// nextPosition is where a new row of an ordered table goes: after the last.
func (s *Store) nextPosition(ctx context.Context, table any) (int, error) {
	var next int
	err := s.db.WithContext(ctx).Model(table).Select("COALESCE(MAX(position), 0) + 1").Scan(&next).Error

	return next, err
}

// byID reads the rows ids name into `into`; ErrNotFound unless found has every
// one of them.
func (s *Store) byID(ctx context.Context, ids []uuid.UUID, into any, found func() int) error {
	seen := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		seen[id] = true
	}
	if len(seen) == 0 {
		return nil
	}

	if err := s.db.WithContext(ctx).Where("id IN ?", ids).Order("name").Find(into).Error; err != nil {
		return err
	}
	if found() != len(seen) {
		return ErrNotFound
	}

	return nil
}

// countBy counts a table's rows by the id in column: for the ids in only, or
// for every one when it is nil.
func (s *Store) countBy(ctx context.Context, table, column string, only []uuid.UUID) (map[uuid.UUID]int64, error) {
	query := s.db.WithContext(ctx).Table(table).
		Select(column + " AS id, COUNT(*) AS count").
		Where(column + " IS NOT NULL").
		Group(column)
	if only != nil {
		query = query.Where(column+" IN ?", only)
	}

	return countsOf(query)
}

// countsOf reads rows of an id and a count.
func countsOf(query *gorm.DB) (map[uuid.UUID]int64, error) {
	var rows []struct {
		ID    uuid.UUID
		Count int64
	}
	if err := query.Scan(&rows).Error; err != nil {
		return nil, err
	}

	counts := make(map[uuid.UUID]int64, len(rows))
	for _, row := range rows {
		counts[row.ID] = row.Count
	}

	return counts, nil
}
