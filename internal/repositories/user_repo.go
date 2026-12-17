package repositories

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/hoshina-dev/custapi/internal/models"
	"github.com/lib/pq"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// UserRepository defines user persistence operations
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	FindByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindAll(ctx context.Context) ([]models.User, error)
	FindUserOrganizations(ctx context.Context, userID uuid.UUID) ([]models.UserOrganization, error)
	Update(ctx context.Context, user *models.User, metadataPatch models.Metadata) error
	Delete(ctx context.Context, id uuid.UUID) error
	Search(ctx context.Context, query string, limit int) ([]models.User, error)
}

// userRepository is the concrete implementation of UserRepository
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// Create creates a new user
func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// FindByID finds a user by ID
func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindByEmail finds a user by email address
func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindAll retrieves all users
func (r *userRepository) FindAll(ctx context.Context) ([]models.User, error) {
	var users []models.User
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&users).Error
	return users, err
}

// FindUserOrganizations finds all organizations a user belongs to
func (r *userRepository) FindUserOrganizations(ctx context.Context, userID uuid.UUID) ([]models.UserOrganization, error) {
	var memberships []models.UserOrganization
	err := r.db.WithContext(ctx).
		Where("user_organizations.user_id = ?", userID).
		Joins("JOIN organizations ON organizations.id = user_organizations.organization_id AND organizations.deleted_at IS NULL").
		Preload("Organization").
		Order("user_organizations.created_at DESC").
		Find(&memberships).Error
	return memberships, err
}

// Update applies non-zero fields of user. metadataPatch is merged into the stored
// metadata in SQL so concurrent writers touching different keys don't clobber each other.
func (r *userRepository) Update(ctx context.Context, user *models.User, metadataPatch models.Metadata) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if metadataPatch != nil {
			set, del := metadataPatch.Split()
			err := tx.Model(&models.User{}).Where("id = ?", user.ID).
				UpdateColumn("metadata", gorm.Expr("(metadata || ?::jsonb) - ?::text[]", set, pq.Array(del))).Error
			if err != nil {
				return err
			}
		}
		return tx.Model(user).Clauses(clause.Returning{}).Updates(user).Error
	})
}

func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&models.User{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("user not found")
	}
	return nil
}

// Search searches users by name or email using ILIKE
func (r *userRepository) Search(ctx context.Context, query string, limit int) ([]models.User, error) {
	var users []models.User
	escaped := escapeLike(query)
	searchPattern := "%" + escaped + "%"
	db := r.db.WithContext(ctx).
		Where("name ILIKE ? ESCAPE '\\' OR email ILIKE ? ESCAPE '\\'", searchPattern, searchPattern).
		Order("name ASC")

	if limit > 0 {
		db = db.Limit(limit)
	}

	err := db.Find(&users).Error
	return users, err
}
