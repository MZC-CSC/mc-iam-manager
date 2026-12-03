package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/m-cmp/mc-iam-manager/model"
)

// AWS 사용자 발급의 SAML 설정 (IAM-TECH-058 3단계).
// 쌍 반영·발급·진단·readiness 가 모두 같은 함수로 SAML 클라이언트와 발급 방식을 정한다.

// userSamlClientID AWS 사용자 발급에 쓸 Keycloak SAML 클라이언트 ID.
// CspRole extendedConfig.saml_client_id → 소속 IdP Config 의 saml_client_id 순서이고, env 로 대체하지 않는다.
// 관리용 SAML 클라이언트(management_saml_client_id)와는 서로 대신하지 않으며, 같은 값이면 설정 오류다.
func userSamlClientID(role *model.CspRole) (string, error) {
	if role == nil {
		return "", errors.New("CSP role is nil")
	}
	value := ""
	if v, _ := role.ExtendedConfig[configKeyUserSamlClient].(string); strings.TrimSpace(v) != "" {
		value = v
	} else if v := idpConfigValue(role.CspIdpConfig, configKeyUserSamlClient); v != "" {
		value = v
	}
	if value == "" {
		return "", awsSamlClientIDMissingError(role)
	}
	if isManagementSamlClient(value, role.CspIdpConfig) {
		return "", samlConfigMissingErrorf("[설정 오류: DB] CspRole(id=%d)의 사용자용 saml_client_id '%s' 는 관리용 SAML 클라이언트다. "+
			"조치: 사용자용 SAML 클라이언트(예: %s)로 바꾸기 — 관리용(%s)과 사용자용은 서로 대신하지 않는다",
			role.ID, value, awsSamlClientIDExample, configKeyManagementSamlClient)
	}
	return value, nil
}

// isManagementSamlClient value 가 관리용 SAML 클라이언트(기본값이나 Config 의 관리용 값)인지
func isManagementSamlClient(value string, cfg *model.CspIdpConfig) bool {
	v := strings.TrimSpace(value)
	if v == "" {
		return false
	}
	return v == defaultManagementSamlClient || v == strings.TrimSpace(idpConfigValue(cfg, configKeyManagementSamlClient))
}

// samlIssueByServiceAccount 소속 Config 에 saml_client_id 가 있으면 사용자용 교환 서비스 계정으로 발급한다(새 방식).
// 없으면 지금처럼 password grant 다. CspRole 에만 값이 있는 경우도 password grant 이고 Role 쌍을 만들지 않는다.
func samlIssueByServiceAccount(role *model.CspRole) bool {
	if role == nil || role.CspType != "aws" {
		return false
	}
	cfg := role.CspIdpConfig
	return cfg != nil && cfg.AuthMethod == model.AuthMethodSAML && idpConfigValue(cfg, configKeyUserSamlClient) != ""
}

// issueSamlPair 대상 Role 의 쌍 (RoleARN,ProviderARN)
func issueSamlPair(role *model.CspRole) string {
	return role.IamIdentifier + "," + role.IdpIdentifier
}

// awsSamlClientIDMissingError CspRole 과 소속 Config 모두 saml_client_id 가 없을 때의 설정 누락 오류
func awsSamlClientIDMissingError(role *model.CspRole) error {
	cfgID := "-"
	if role.CspIdpConfigID != nil {
		cfgID = fmt.Sprintf("%d", *role.CspIdpConfigID)
	}
	return samlConfigMissingErrorf("[설정 누락: DB] CspRole(id=%d)과 소속 IdP Config(id=%s)에 saml_client_id 미등록. "+
		"조치: IdP Config 의 config.saml_client_id 설정(그 Config 의 Role 에 적용, 사용자용 교환 서비스 계정으로 발급) 또는 "+
		"PUT /api/roles/csp/id/%d {\"extendedConfig\":{\"saml_client_id\":\"%s\"}}(이 Role 만, 기존 방식으로 발급)",
		role.ID, cfgID, role.ID, awsSamlClientIDExample)
}

// guardUserSamlClient CspRole 에 저장할 사용자용 saml_client_id 가 관리용 SAML 클라이언트이면 거절한다 (400).
// 설정 API·Config 저장에서 하는 검사(checkRolesDoNotUseClient)의 반대 방향이다.
func (s *CspRoleService) guardUserSamlClient(ext map[string]interface{}) error {
	v, _ := ext[configKeyUserSamlClient].(string)
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	if v == defaultManagementSamlClient {
		return cspRoleRequestErrorf("extendedConfig.%s %q is reserved for management; use the user SAML client (for example %s)",
			configKeyUserSamlClient, v, awsSamlClientIDExample)
	}
	configs, err := s.cspIdpConfigRepo.List(nil)
	if err != nil {
		return fmt.Errorf("failed to list IdP configs: %w", err)
	}
	for _, cfg := range configs {
		if isAwsSamlConfig(cfg) && strings.TrimSpace(idpConfigValue(cfg, configKeyManagementSamlClient)) == v {
			return cspRoleRequestErrorf("extendedConfig.%s %q is the management SAML client of IdP config %d (%s); use a separate user SAML client",
				configKeyUserSamlClient, v, cfg.ID, cfg.Name)
		}
	}
	return nil
}
