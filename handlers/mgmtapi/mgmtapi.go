package mgmtapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

func authenticate(r *web.Request, requiredScope string) (*models.OrganizationToken, *web.Response) {
	authz := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(strings.ToLower(authz), "bearer ") {
		return nil, apiError(http.StatusUnauthorized, "missing_token", "Organization management token required.")
	}
	raw := strings.TrimSpace(authz[7:])
	pepper := config.From(r).App.Key
	var legacy []string
	if svcs := services.From(r); svcs != nil && svcs.Gateway != nil {
		legacy = svcs.Gateway.LegacyPeppers
	}
	tok, scopes, err := actions.VerifyOrganizationToken(r, raw, pepper, legacy...)
	if err != nil {
		return nil, apiError(http.StatusUnauthorized, "invalid_token", "Invalid, expired, or revoked management token.")
	}
	if requiredScope != "" && !actions.HasRequiredScopes(scopes, []string{requiredScope}) {
		return nil, apiError(http.StatusForbidden, "insufficient_scope", "Management token lacks required scope: "+requiredScope)
	}
	return tok, nil
}

func apiError(status int, code, msg string) *web.Response {
	return web.JSON(map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": msg,
		},
	}).WithStatus(status)
}

func ListProjects(r *web.Request) *web.Response {
	tok, fail := authenticate(r, "projects:read")
	if fail != nil {
		return fail
	}
	projects, err := model.Query[models.Project]().
		Where("organization_id", "=", tok.OrganizationID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return apiError(http.StatusInternalServerError, "internal_error", "Unable to list projects.")
	}
	return web.JSON(map[string]any{"data": projects})
}

type createProjectInput struct {
	Name            string  `json:"name"`
	Description     *string `json:"description"`
	Environment     string  `json:"environment"`
	UpstreamBaseURL string  `json:"upstream_base_url"`
	TimeoutMS       int     `json:"timeout_ms"`
	MaxRetries      int     `json:"max_retries"`
}

func (f *createProjectInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Environment, rule.Required, rule.In(models.EnvDevelopment, models.EnvStaging, models.EnvProduction)),
		rule.Field(&f.UpstreamBaseURL, rule.Required, rule.URL, rule.Max(512)),
	)
}

func CreateProject(r *web.Request) *web.Response {
	tok, fail := authenticate(r, "projects:write")
	if fail != nil {
		return fail
	}
	form, err := r.Validate[createProjectInput]()
	if err != nil {
		return web.Fail(err)
	}
	project, err := actions.CreateProject(r, tok.OrganizationID, tok.CreatedByUserID, form.Name, form.Environment, form.UpstreamBaseURL, form.Description, form.TimeoutMS, form.MaxRetries, r.IP())
	if err != nil {
		return apiError(http.StatusInternalServerError, "create_failed", err.Error())
	}
	return web.JSON(map[string]any{"data": project}).WithStatus(http.StatusCreated)
}

func resolveScopedProject(r *web.Request, orgID int64) (*models.Project, *web.Response) {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil || project.OrganizationID != orgID {
		return nil, apiError(http.StatusNotFound, "project_not_found", "Project not found in this organization.")
	}
	return &project, nil
}

func ListRoutes(r *web.Request) *web.Response {
	tok, fail := authenticate(r, "routes:read")
	if fail != nil {
		return fail
	}
	project, fail := resolveScopedProject(r, tok.OrganizationID)
	if fail != nil {
		return fail
	}
	routes, err := model.Query[models.UpstreamRoute]().
		Where("project_id", "=", project.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return apiError(http.StatusInternalServerError, "internal_error", "Unable to list routes.")
	}
	return web.JSON(map[string]any{"data": routes})
}

type createRouteInput struct {
	Method         string   `json:"method"`
	PublicPath     string   `json:"public_path"`
	UpstreamPath   string   `json:"upstream_path"`
	RequiredScopes []string `json:"required_scopes"`
}

func (f *createRouteInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Method, rule.Required, rule.In("GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS")),
		rule.Field(&f.PublicPath, rule.Required, rule.Max(255)),
		rule.Field(&f.UpstreamPath, rule.Required, rule.Max(255)),
	)
}

func CreateRoute(r *web.Request) *web.Response {
	tok, fail := authenticate(r, "routes:write")
	if fail != nil {
		return fail
	}
	project, fail := resolveScopedProject(r, tok.OrganizationID)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[createRouteInput]()
	if err != nil {
		return web.Fail(err)
	}

	var scopesJSON *string
	if len(form.RequiredScopes) > 0 {
		if raw, err := json.Marshal(form.RequiredScopes); err == nil {
			s := string(raw)
			scopesJSON = &s
		}
	}
	pub := strings.TrimSpace(form.PublicPath)
	if !strings.HasPrefix(pub, "/") {
		pub = "/" + pub
	}
	up := strings.TrimSpace(form.UpstreamPath)
	if !strings.HasPrefix(up, "/") {
		up = "/" + up
	}

	rt := models.UpstreamRoute{
		UUID:           uuid.New(),
		ProjectID:      project.ID,
		Method:         strings.ToUpper(form.Method),
		PublicPath:     pub,
		UpstreamPath:   up,
		RequiredScopes: scopesJSON,
		IsEnabled:      true,
	}
	if err := model.Create(r, &rt); err != nil {
		return apiError(http.StatusInternalServerError, "create_failed", err.Error())
	}
	_ = actions.RecordAuditLog(r, &tok.OrganizationID, &tok.CreatedByUserID, "route.created_via_api", "upstream_route", rt.UUID.String(), map[string]any{"method": rt.Method, "public_path": rt.PublicPath}, r.IP())
	if svcs := services.From(r); svcs != nil && svcs.Gateway != nil && svcs.Gateway.Config != nil {
		svcs.Gateway.Config.InvalidateProject(r, project.OrganizationID, project.Slug)
	}
	return web.JSON(map[string]any{"data": rt}).WithStatus(http.StatusCreated)
}

func ListUpstreams(r *web.Request) *web.Response {
	tok, fail := authenticate(r, "projects:read")
	if fail != nil {
		return fail
	}
	project, fail := resolveScopedProject(r, tok.OrganizationID)
	if fail != nil {
		return fail
	}
	upstreams, err := model.Query[models.ProjectUpstream]().
		Where("project_id", "=", project.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return apiError(http.StatusInternalServerError, "internal_error", "Unable to list upstreams.")
	}
	return web.JSON(map[string]any{"data": upstreams})
}

type createUpstreamInput struct {
	Name            string  `json:"name"`
	URL             string  `json:"url"`
	Weight          int     `json:"weight"`
	HealthCheckPath *string `json:"health_check_path"`
}

func (f *createUpstreamInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.URL, rule.Required, rule.URL, rule.Max(512)),
		rule.Field(&f.Weight, rule.Min(1), rule.Max(1000)),
	)
}

func CreateUpstream(r *web.Request) *web.Response {
	tok, fail := authenticate(r, "projects:write")
	if fail != nil {
		return fail
	}
	project, fail := resolveScopedProject(r, tok.OrganizationID)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[createUpstreamInput]()
	if err != nil {
		return web.Fail(err)
	}
	w := form.Weight
	if w <= 0 {
		w = 100
	}
	up := models.ProjectUpstream{
		UUID:            uuid.New(),
		ProjectID:       project.ID,
		Name:            form.Name,
		URL:             form.URL,
		Weight:          w,
		IsActive:        true,
		HealthCheckPath: form.HealthCheckPath,
	}
	if err := model.Create(r, &up); err != nil {
		return apiError(http.StatusInternalServerError, "create_failed", err.Error())
	}
	_ = actions.RecordAuditLog(r, &tok.OrganizationID, &tok.CreatedByUserID, "project_upstream.created_via_api", "project_upstream", up.UUID.String(), map[string]any{"url": up.URL, "weight": up.Weight}, r.IP())
	if svcs := services.From(r); svcs != nil && svcs.Gateway != nil && svcs.Gateway.Config != nil {
		svcs.Gateway.Config.InvalidateProject(r, project.OrganizationID, project.Slug)
	}
	return web.JSON(map[string]any{"data": up}).WithStatus(http.StatusCreated)
}

func ListAuditLogs(r *web.Request) *web.Response {
	tok, fail := authenticate(r, "audit:read")
	if fail != nil {
		return fail
	}
	report, err := actions.VerifyAuditLogChain(r, tok.OrganizationID)
	if err != nil {
		return apiError(http.StatusInternalServerError, "internal_error", "Unable to verify audit chain.")
	}
	logs, err := model.Query[models.AuditLog]().
		Where("organization_id", "=", tok.OrganizationID).
		OrderByDesc("id").
		Limit(200).
		Get(r)
	if err != nil {
		return apiError(http.StatusInternalServerError, "internal_error", "Unable to query audit logs.")
	}
	return web.JSON(map[string]any{
		"chain": report,
		"data":  logs,
	})
}
