package store

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/a1i6ek/iam/internal/brand"
	"github.com/a1i6ek/iam/internal/cache"
	"github.com/a1i6ek/iam/internal/model"
)

var ErrAdminExists = errors.New("an administrator already exists")

const firstAdminLock = brand.AdminLock

func (s *Store) AdminsExist(ctx context.Context) (bool, error) {
	return exists(s.db.WithContext(ctx).Model(&model.Admin{}))
}

func (s *Store) CreateFirstAdmin(ctx context.Context, admin *model.Admin) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Without the lock, two concurrent setups would each count zero and
		// both insert.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", firstAdminLock).Error; err != nil {
			return err
		}

		if any, err := exists(tx.Model(&model.Admin{})); err != nil || any {
			return cmp.Or(err, ErrAdminExists)
		}

		var role model.AdminRole
		if err := tx.Where("name = ?", model.RoleSuperAdmin).First(&role).Error; err != nil {
			return err
		}

		admin.Assignments = nil
		if err := translate(tx.Omit(clause.Associations).Create(admin).Error); err != nil {
			return err
		}

		assignment := model.AdminRoleAssignment{AdminID: admin.ID, RoleID: role.ID, Role: role}
		if err := tx.Omit(clause.Associations).Create(&assignment).Error; err != nil {
			return err
		}

		admin.Assignments = []model.AdminRoleAssignment{assignment}

		return nil
	})
}

func withAssignments(db *gorm.DB) *gorm.DB {
	return db.
		Preload("Assignments", func(db *gorm.DB) *gorm.DB {
			return db.Order("application_id NULLS FIRST, created_at")
		}).
		Preload("Assignments.Role").
		Preload("Assignments.Application").
		Preload("Factors", "confirmed_at IS NOT NULL")
}

func (s *Store) AdminByUsername(ctx context.Context, username string) (*model.Admin, error) {
	var admin model.Admin
	err := withAssignments(s.db.WithContext(ctx)).
		Where("username = ?", username).
		First(&admin).Error
	if err != nil {
		return nil, translate(err)
	}

	return &admin, nil
}

func (s *Store) AdminByID(ctx context.Context, id uuid.UUID) (*model.Admin, error) {
	var admin model.Admin
	err := withAssignments(s.db.WithContext(ctx)).
		First(&admin, "id = ?", id).Error
	if err != nil {
		return nil, translate(err)
	}

	return &admin, nil
}

type principal struct {
	Admin       model.Admin                 `json:"admin"`
	Assignments []model.AdminRoleAssignment `json:"assignments"`
	Factors     []model.AdminFactor         `json:"factors"`
}

// AdminPrincipal is AdminByID for authorisation, read through the session
// cache. It carries no password hash, so never save it or check a password
// against it.
func (s *Store) AdminPrincipal(ctx context.Context, id uuid.UUID) (*model.Admin, error) {
	kept, err := cached(ctx, s, cache.Admins, "id:"+id.String(), func() (principal, error) {
		admin, err := s.AdminByID(ctx, id)
		if err != nil {
			return principal{}, err
		}

		return principal{Admin: *admin, Assignments: admin.Assignments, Factors: admin.Factors}, nil
	})
	if err != nil {
		return nil, err
	}

	admin := kept.Admin
	admin.Assignments = kept.Assignments
	admin.Factors = kept.Factors

	return &admin, nil
}

func (s *Store) MarkAdminSignedIn(ctx context.Context, admin *model.Admin, at time.Time, ip string) error {
	err := s.db.WithContext(ctx).Model(admin).Updates(map[string]any{
		"last_login_at": at,
		"last_login_ip": ip,
	}).Error
	if err == nil {
		s.forget(ctx, cache.Admins)
	}

	return err
}

type AdminQuery struct {
	Search string
	Status model.Status
	Role   *uuid.UUID
	Limit  int
	Offset int
}

func (s *Store) Admins(ctx context.Context, q AdminQuery) ([]model.Admin, int64, error) {
	query := s.db.WithContext(ctx).Model(&model.Admin{})

	if search := strings.TrimSpace(q.Search); search != "" {
		like := contains(search)
		query = query.Where(
			`LOWER(username) LIKE ? OR LOWER(email) LIKE ? OR LOWER(first_name) LIKE ? OR LOWER(last_name) LIKE ?`,
			like, like, like, like,
		)
	}

	if q.Status != "" {
		query = query.Where("status = ?", q.Status)
	}

	if q.Role != nil {
		query = query.Where("id IN (SELECT admin_id FROM admin_role_assignments WHERE role_id = ?)", *q.Role)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var admins []model.Admin
	err := withAssignments(query).
		Order("created_at DESC, id DESC").
		Limit(q.Limit).
		Offset(q.Offset).
		Find(&admins).Error

	return admins, total, err
}

func (s *Store) CreateAdmin(ctx context.Context, admin *model.Admin) error {
	return translate(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit(clause.Associations).Create(admin).Error; err != nil {
			return err
		}

		return writeAssignments(tx, admin)
	}))
}

// UpdateAdmin writes what an edit changed on an administrator, before being
// the administrator as the edit read them, and the roles they hold. With
// signOut every session of theirs ends in the same transaction.
func (s *Store) UpdateAdmin(ctx context.Context, before, admin *model.Admin, signOut bool, at time.Time) error {
	return s.forgetting(ctx, translate(s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockRow(tx, &model.Admin{}, admin.ID); err != nil {
			return err
		}
		if err := saveChanges(tx, before, admin); err != nil {
			return err
		}
		if err := tx.Where("admin_id = ?", admin.ID).Delete(&model.AdminRoleAssignment{}).Error; err != nil {
			return err
		}
		if err := writeAssignments(tx, admin); err != nil || !signOut {
			return err
		}

		_, err := revokeAdminSessionsIn(tx, at, "admin_id = ?", admin.ID)
		return err
	})), cache.Admins)
}

func (s *Store) SaveOwnAccount(ctx context.Context, admin *model.Admin) error {
	return s.forgetting(ctx, translate(s.db.WithContext(ctx).
		Model(admin).
		Select("first_name", "last_name", "email", "username", "avatar_url").
		Updates(admin).Error), cache.Admins)
}

func writeAssignments(tx *gorm.DB, admin *model.Admin) error {
	if len(admin.Assignments) == 0 {
		return nil
	}

	for i := range admin.Assignments {
		admin.Assignments[i].ID = uuid.Nil
		admin.Assignments[i].AdminID = admin.ID
	}

	return tx.Omit(clause.Associations).Create(&admin.Assignments).Error
}

// DeleteAdmin takes their roles, sessions and factors along (ON DELETE CASCADE).
func (s *Store) DeleteAdmin(ctx context.Context, admin *model.Admin) error {
	return s.forgetting(ctx, s.db.WithContext(ctx).Delete(admin).Error, cache.Admins)
}

// UpgradeAdminPasswordHash replaces an administrator's password hash with one
// made again from the same password, unless the password changed meanwhile.
func (s *Store) UpgradeAdminPasswordHash(ctx context.Context, admin uuid.UUID, was, now string) error {
	return s.db.WithContext(ctx).Model(&model.Admin{}).
		Where("id = ? AND password_hash = ?", admin, was).
		Update("password_hash", now).Error
}
