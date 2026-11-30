package model

import "time"

// CspSamlRolePair Keycloak 에 등록한 AWS Role 쌍(RoleARN,ProviderARN)의 상태 (IAM-TECH-058).
// 쌍은 SAML 클라이언트의 client role 이고, 교환 클라이언트의 서비스 계정에 할당한다.
// CspRole·IdP Config 행이 지워져도 정리를 다시 시도할 수 있게 별도 테이블에 둔다(외래 키 없음).
type CspSamlRolePair struct {
	ID               uint   `gorm:"primaryKey" json:"id"`
	OwnerType        string `gorm:"size:20;not null;uniqueIndex:idx_csp_saml_role_pair" json:"owner_type"` // idp_config | csp_role
	OwnerID          uint   `gorm:"not null;uniqueIndex:idx_csp_saml_role_pair" json:"owner_id"`
	Purpose          string `gorm:"size:20;not null" json:"purpose"` // management | issue
	SamlClientID     string `gorm:"size:255;not null;uniqueIndex:idx_csp_saml_role_pair" json:"saml_client_id"`
	ExchangeClientID string `gorm:"size:255;not null" json:"exchange_client_id"`
	Pair             string `gorm:"type:text;not null;uniqueIndex:idx_csp_saml_role_pair" json:"pair"`
	Status           string `gorm:"size:20;not null" json:"status"` // pending | applied | failed
	LastError        string `gorm:"type:text" json:"last_error"`
	// Keycloak role 의 id. 관리자가 지우고 다시 만든 같은 이름의 role 과 구분한다
	KeycloakRoleID string `gorm:"size:64" json:"keycloak_role_id"`
	// IAM 이 만들었거나 할당한 것만 true. 관리자가 만든 것은 지우지 않는다
	RoleCreatedByIam bool      `gorm:"not null;default:false" json:"role_created_by_iam"`
	AssignedByIam    bool      `gorm:"not null;default:false" json:"assigned_by_iam"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// TableName CspSamlRolePair 테이블 이름 반환
func (CspSamlRolePair) TableName() string {
	return "mcmp_csp_saml_role_pairs"
}

// CspSamlRolePair 값
const (
	SamlPairOwnerIdpConfig = "idp_config"
	SamlPairOwnerCspRole   = "csp_role"

	SamlPairPurposeManagement = "management"
	SamlPairPurposeIssue      = "issue"

	SamlPairPending = "pending"
	SamlPairApplied = "applied"
	SamlPairFailed  = "failed"
)

// SetupKeycloakSamlRequest Keycloak SAML 설정 요청
type SetupKeycloakSamlRequest struct {
	// 선택. aws SAML IdP Config ID. 있으면 그 Config 의 관리용 쌍(role_arn,saml_provider_arn)도 등록한다
	CspIdpConfigID *uint `json:"cspIdpConfigId"`
}

// KeycloakSamlSetupItem Keycloak 클라이언트나 교환 policy 하나의 결과
type KeycloakSamlSetupItem struct {
	Kind        string   `json:"kind"` // exchange_client | saml_client | exchange_policy
	Name        string   `json:"name"` // exchange_policy 는 대상 SAML 클라이언트
	Purpose     string   `json:"purpose"`
	Result      string   `json:"result"` // created | unchanged | needs_attention
	Differences []string `json:"differences"`
}

// KeycloakSamlSetupPair 관리용 쌍 등록 결과
type KeycloakSamlSetupPair struct {
	Pair             string `json:"pair"`
	Status           string `json:"status"`
	LastError        string `json:"lastError"`
	RoleCreatedByIam bool   `json:"roleCreatedByIam"`
	AssignedByIam    bool   `json:"assignedByIam"`
}

// KeycloakSamlSetupResult Keycloak SAML 설정 결과. secret·토큰은 담지 않는다
type KeycloakSamlSetupResult struct {
	Result                 string                   `json:"result"`            // completed | needs_attention | failed
	AdminEventDetails      string                   `json:"adminEventDetails"` // on | off | unknown
	ManagementSamlClientID string                   `json:"managementSamlClientId"`
	UserSamlClientID       string                   `json:"userSamlClientId"`
	Items                  []*KeycloakSamlSetupItem `json:"items"`
	ManagementPair         *KeycloakSamlSetupPair   `json:"managementPair,omitempty"`
	Warnings               []string                 `json:"warnings"`
	Error                  string                   `json:"error,omitempty"`
}

// Keycloak SAML 설정 결과 값
const (
	SamlSetupCompleted      = "completed"
	SamlSetupNeedsAttention = "needs_attention"
	SamlSetupFailed         = "failed"

	SamlSetupItemCreated   = "created"
	SamlSetupItemUnchanged = "unchanged"
)
