package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/m-cmp/mc-iam-manager/model"
	"github.com/m-cmp/mc-iam-manager/service"
	"gorm.io/gorm"
)

// KeycloakSamlSetupHandler Keycloak SAML 설정 핸들러
type KeycloakSamlSetupHandler struct {
	setupService *service.KeycloakSamlSetupService
}

// NewKeycloakSamlSetupHandler 새 KeycloakSamlSetupHandler 인스턴스 생성
func NewKeycloakSamlSetupHandler(db *gorm.DB) *KeycloakSamlSetupHandler {
	return &KeycloakSamlSetupHandler{setupService: service.NewKeycloakSamlSetupService(db)}
}

// SetupKeycloakSaml POST /api/setup/keycloak-saml (platformAdmin 전용)
// 없는 교환 클라이언트·SAML 클라이언트·교환 policy 만 만들고, 이미 있는 설정은 바꾸지 않고 다른 점만 알려준다.
// cspIdpConfigId 가 있으면 그 aws SAML Config 의 관리용 쌍도 등록한다. 실패한 뒤 다시 실행할 수 있다.
// 응답: 200 결과, 400 요청 값 오류, 404 Config 없음, 500 준비 실패, 502 중간 실패(그때까지의 결과 포함)
func (h *KeycloakSamlSetupHandler) SetupKeycloakSaml(c echo.Context) error {
	var req model.SetupKeycloakSamlRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request format"})
	}
	res, err := h.setupService.Setup(c.Request().Context(), &req)
	switch {
	case err == nil:
		return c.JSON(http.StatusOK, res)
	case res != nil:
		log.Printf("[ERROR] Keycloak SAML setup failed: %v", err)
		return c.JSON(http.StatusBadGateway, res)
	case errors.Is(err, service.ErrIdpConfigNotFound):
		return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	case service.IsIdpConfigRequestError(err):
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	default:
		log.Printf("[ERROR] Keycloak SAML setup failed: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to prepare the Keycloak SAML setup"})
	}
}
