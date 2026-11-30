package repository

import (
	"errors"
	"fmt"

	"github.com/m-cmp/mc-iam-manager/model"
	"gorm.io/gorm"
)

// CspSamlRolePairRepository Keycloak Role 쌍 상태 레포지토리
type CspSamlRolePairRepository struct {
	db *gorm.DB
}

// NewCspSamlRolePairRepository 새 CspSamlRolePairRepository 인스턴스 생성
func NewCspSamlRolePairRepository(db *gorm.DB) *CspSamlRolePairRepository {
	return &CspSamlRolePairRepository{db: db}
}

// Find 소유자·SAML 클라이언트·쌍이 같은 행. 없으면 nil
func (r *CspSamlRolePairRepository) Find(ownerType string, ownerID uint, samlClientID, pair string) (*model.CspSamlRolePair, error) {
	var row model.CspSamlRolePair
	err := r.db.Where("owner_type = ? AND owner_id = ? AND saml_client_id = ? AND pair = ?", ownerType, ownerID, samlClientID, pair).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get SAML role pair: %w", err)
	}
	return &row, nil
}

// ListByOwner 소유자의 모든 쌍
func (r *CspSamlRolePairRepository) ListByOwner(ownerType string, ownerID uint) ([]*model.CspSamlRolePair, error) {
	var rows []*model.CspSamlRolePair
	if err := r.db.Where("owner_type = ? AND owner_id = ?", ownerType, ownerID).Order("id").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list SAML role pairs: %w", err)
	}
	return rows, nil
}

// Save 쌍 상태를 저장한다 (ID 가 없으면 새로 만든다)
func (r *CspSamlRolePairRepository) Save(row *model.CspSamlRolePair) error {
	if err := r.db.Save(row).Error; err != nil {
		return fmt.Errorf("failed to save SAML role pair: %w", err)
	}
	return nil
}
