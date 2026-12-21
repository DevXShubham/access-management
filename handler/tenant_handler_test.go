package handler_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"iam/apperrors"
	"iam/handler"
	"iam/models"
	"iam/repository"
	"iam/service"

	"github.com/labstack/echo/v5"
)

type fakeTenantRepository struct {
	createdTenant   models.Tenant
	createCalls     int
	updatedTenant   models.Tenant
	tenant          models.Tenant
	deletedID       string
	gotGetByID      string
	gotGetByName    string
	gotGetAllLimit  int
	gotGetAllCursor *models.TenantCursor
	tenants         []models.Tenant
	nextCursor      *models.TenantCursor

	createErr    error
	getByIDErr   error
	getByNameErr error
	updateErr    error
	deleteErr    error
	getAllErr    error
}

func (f *fakeTenantRepository) Create(ctx context.Context, tenant models.Tenant) error {
	f.createCalls++
	f.createdTenant = tenant
	return f.createErr
}

func (f *fakeTenantRepository) GetByID(ctx context.Context, id string) (models.Tenant, error) {
	f.gotGetByID = id
	return f.tenant, f.getByIDErr
}

func (f *fakeTenantRepository) GetByName(ctx context.Context, name string) (models.Tenant, error) {
	f.gotGetByName = name
	return f.tenant, f.getByNameErr
}

func (f *fakeTenantRepository) Update(ctx context.Context, id string, name, description *string) (models.Tenant, error) {
	f.updatedTenant.ID = id
	if name != nil {
		f.updatedTenant.Name = *name
	}
	if description != nil {
		f.updatedTenant.Description = *description
	}
	return f.updatedTenant, f.updateErr
}

func (f *fakeTenantRepository) Delete(
	ctx context.Context,
	id string,
) error {
	f.deletedID = id
	return f.deleteErr
}

func (f *fakeTenantRepository) GetAll(
	ctx context.Context,
	limit int,
	cursor *models.TenantCursor,
) ([]models.Tenant, *models.TenantCursor, error) {
	f.gotGetAllLimit = limit
	f.gotGetAllCursor = cursor
	return f.tenants, f.nextCursor, f.getAllErr
}

var _ repository.TenantRepository = (*fakeTenantRepository)(nil)

var (
	tTenant              = "tenant-x"
	tDescription         = "description-x"
	tTenantID            = "tenant-1"
	tTenantName          = "Tenant One"
	tTenantDescription   = "One"
	tOldValue            = "old"
	tTestName            = "name"
	tTestDescription     = "desc"
	tUpdatedName         = "new"
	tUpdatedDescription  = "new desc"
	tDatabaseUnavailable = "database unavailable"
)

func TestCreateTenant_Success(t *testing.T) {
	repo := &fakeTenantRepository{}
	svc := service.NewTenantService(repo)
	h := handler.NewTenantHandler(svc)

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/tenants", strings.NewReader(fmt.Sprintf(`{"name":%q,"description":%q}`, tTenant, tDescription)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	if err := h.CreateTenant(c); err != nil {
		t.Fatalf("CreateTenant() error = %v", err)
	}

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusCreated)
	}

	var got handler.CreateTenantResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Message != "tenant created" {
		t.Errorf("message = %q, expected %q", got.Message, "tenant created")
	}
	if got.Tenant.ID == "" {
		t.Error("response tenant ID is empty")
	}
	if got.Tenant.Name != tTenant || got.Tenant.Description != tDescription {
		t.Errorf("response tenant = %+v, expected name %q and description %q", got.Tenant, tTenant, tDescription)
	}

	if repo.createdTenant.ID != got.Tenant.ID {
		t.Errorf("repository tenant ID = %q, response tenant ID = %q", repo.createdTenant.ID, got.Tenant.ID)
	}
	if repo.createdTenant.Name != tTenant || repo.createdTenant.Description != tDescription {
		t.Errorf("repository tenant = %+v, expected name %q and description %q", repo.createdTenant, tTenant, tDescription)
	}
}

func TestCreateTenant_ServiceError(t *testing.T) {
	repo := &fakeTenantRepository{
		createErr: errors.New(tDatabaseUnavailable),
	}
	svc := service.NewTenantService(repo)
	h := handler.NewTenantHandler(svc)

	e := echo.New()
	e.HTTPErrorHandler = handler.ErrorHandler
	e.POST("/tenants", h.CreateTenant)

	req := httptest.NewRequest(http.MethodPost, "/tenants", strings.NewReader(fmt.Sprintf(`{"name":%q,"description":%q}`, tTenant, tDescription)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusInternalServerError)
	}

	var got handler.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if got.Error != "internal server error" {
		t.Fatalf("response error message = %v, expected %v", got.Error, "internal server error")
	}
}

func TestCreateTenant_InvalidBody(t *testing.T) {
	repo := &fakeTenantRepository{}
	svc := service.NewTenantService(repo)
	h := handler.NewTenantHandler(svc)

	e := echo.New()
	e.HTTPErrorHandler = handler.ErrorHandler
	e.POST("/tenants", h.CreateTenant)

	req := httptest.NewRequest(http.MethodPost, "/tenants", strings.NewReader(`{"name":`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusBadRequest)
	}

	var got handler.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Error != "Bad Request" {
		t.Errorf("response error = %q, expected %q", got.Error, "Bad Request")
	}
	if repo.createCalls != 0 {
		t.Errorf("repository Create calls = %d, expected 0", repo.createCalls)
	}
}

func TestGetTenantByID_Success(t *testing.T) {
	repo := &fakeTenantRepository{
		tenant: models.Tenant{ID: tTenantID, Name: tTenantName, Description: tTenantDescription, CreatedAt: time.Now().UTC()},
	}
	h := handler.NewTenantHandler(service.NewTenantService(repo))
	e := echo.New()
	e.GET("/tenants/:id", h.GetTenantByID)

	req := httptest.NewRequest(http.MethodGet, "/tenants/"+tTenantID, nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusOK)
	}
	if repo.gotGetByID != tTenantID {
		t.Errorf("repository ID = %q, expected %q", repo.gotGetByID, tTenantID)
	}
	var got handler.GetTenantResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Message != "tenant found" || got.Tenant != repo.tenant {
		t.Errorf("response = %+v, expected tenant found and %+v", got, repo.tenant)
	}
}

func TestGetTenantByID_ServiceError(t *testing.T) {
	repo := &fakeTenantRepository{getByIDErr: errors.New(tDatabaseUnavailable)}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.HTTPErrorHandler = handler.ErrorHandler
	e.GET("/tenants/:id", h.GetTenantByID)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tenants/"+tTenantID, nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestGetTenantByName_Success(t *testing.T) {
	repo := &fakeTenantRepository{tenant: models.Tenant{ID: tTenantID, Name: tTenantName}}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.GET("/tenants/name/:name", h.GetTenantByName)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tenants/name/"+url.PathEscape(tTenantName), nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusOK)
	}

	if repo.gotGetByName != tTenantName {
		t.Errorf("repository name = %q, expected %q", repo.gotGetByName, tTenantName)
	}
}

func TestGetTenantByName_ServiceError(t *testing.T) {
	repo := &fakeTenantRepository{getByNameErr: errors.New(tDatabaseUnavailable)}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.HTTPErrorHandler = handler.ErrorHandler
	e.GET("/tenants/name/:name", h.GetTenantByName)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tenants/name/TenantOne", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestUpdateTenant_NameOnly(t *testing.T) {
	repo := &fakeTenantRepository{updatedTenant: models.Tenant{ID: tTenantID, Name: tOldValue, Description: tTestDescription}}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.PATCH("/tenants", h.UpdateTenant)

	req := httptest.NewRequest(http.MethodPatch, "/tenants", strings.NewReader(fmt.Sprintf(`{"id":%q,"name":%q}`, tTenantID, tUpdatedName)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusAccepted)
	}

	if repo.updatedTenant.Name != tUpdatedName || repo.updatedTenant.Description != tTestDescription {
		t.Errorf("updated tenant = %+v", repo.updatedTenant)
	}
}

func TestUpdateTenant_DescriptionOnly(t *testing.T) {
	repo := &fakeTenantRepository{updatedTenant: models.Tenant{ID: tTenantID, Name: tTestName, Description: tOldValue}}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.PATCH("/tenants", h.UpdateTenant)

	req := httptest.NewRequest(http.MethodPatch, "/tenants", strings.NewReader(fmt.Sprintf(`{"id":%q,"description":%q}`, tTenantID, tUpdatedName)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusAccepted)
	}

	if repo.updatedTenant.Description != tUpdatedName || repo.updatedTenant.Name != tTestName {
		t.Errorf("updated tenant = %+v", repo.updatedTenant)
	}
}

func TestUpdateTenant_NameAndDescription(t *testing.T) {
	repo := &fakeTenantRepository{updatedTenant: models.Tenant{ID: tTenantID, Name: tOldValue, Description: tOldValue}}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.PATCH("/tenants", h.UpdateTenant)

	req := httptest.NewRequest(http.MethodPatch, "/tenants", strings.NewReader(fmt.Sprintf(`{"id":%q,"name":%q,"description":%q}`, tTenantID, tUpdatedName, tUpdatedDescription)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusAccepted)
	}

	if repo.updatedTenant.Name != tUpdatedName || repo.updatedTenant.Description != tUpdatedDescription {
		t.Errorf("updated tenant = %+v", repo.updatedTenant)
	}
}

func TestUpdateTenant_NeitherField(t *testing.T) {
	repo := &fakeTenantRepository{updatedTenant: models.Tenant{ID: tTenantID, Name: tTestName, Description: tTestDescription}}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.PATCH("/tenants", h.UpdateTenant)

	req := httptest.NewRequest(http.MethodPatch, "/tenants", strings.NewReader(fmt.Sprintf(`{"id":%q}`, tTenantID)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusAccepted)
	}
}

func TestUpdateTenant_ServiceError(t *testing.T) {
	repo := &fakeTenantRepository{updateErr: errors.New(tDatabaseUnavailable)}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.HTTPErrorHandler = handler.ErrorHandler
	e.PATCH("/tenants", h.UpdateTenant)

	req := httptest.NewRequest(http.MethodPatch, "/tenants", strings.NewReader(fmt.Sprintf(`{"id":%q,"name":%q}`, tTenantID, tUpdatedName)))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestUpdateTenant_InvalidBody(t *testing.T) {
	repo := &fakeTenantRepository{}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.HTTPErrorHandler = handler.ErrorHandler
	e.PATCH("/tenants", h.UpdateTenant)

	req := httptest.NewRequest(http.MethodPatch, "/tenants", strings.NewReader(`{"id":`))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusBadRequest)
	}
}

func TestDeleteTenant_Success(t *testing.T) {
	repo := &fakeTenantRepository{}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.DELETE("/tenants/:id", h.DeleteTenant)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/tenants/"+tTenantID, nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusOK)
	}

	if repo.deletedID != tTenantID {
		t.Errorf("deleted ID = %q, expected %q", repo.deletedID, tTenantID)
	}
}

func TestDeleteTenant_ServiceError(t *testing.T) {
	repo := &fakeTenantRepository{deleteErr: errors.New(tDatabaseUnavailable)}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.HTTPErrorHandler = handler.ErrorHandler
	e.DELETE("/tenants/:id", h.DeleteTenant)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/tenants/"+tTenantID, nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestGetAllTenants_DefaultLimit(t *testing.T) {
	repo := &fakeTenantRepository{tenants: []models.Tenant{{ID: tTenantID}}}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.GET("/tenants", h.GetAllTenants)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tenants", nil))

	if rec.Code != http.StatusOK || repo.gotGetAllLimit != 10 {
		t.Fatalf("status = %d, limit = %d", rec.Code, repo.gotGetAllLimit)
	}
}

func TestGetAllTenants_ExplicitLimit(t *testing.T) {
	repo := &fakeTenantRepository{}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.GET("/tenants", h.GetAllTenants)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tenants?limit=25", nil))

	if rec.Code != http.StatusOK || repo.gotGetAllLimit != 25 {
		t.Fatalf("status = %d, limit = %d", rec.Code, repo.gotGetAllLimit)
	}
}

func TestGetAllTenants_CursorRoundTrip(t *testing.T) {
	cursor := &models.TenantCursor{CreatedAt: time.Now().UTC().Truncate(time.Second), ID: tTenantID}
	cursorJSON, _ := json.Marshal(cursor)
	encoded := base64.StdEncoding.EncodeToString(cursorJSON)
	nextCursor := &models.TenantCursor{CreatedAt: cursor.CreatedAt.Add(time.Second), ID: "tenant-2"}

	repo := &fakeTenantRepository{nextCursor: nextCursor}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.GET("/tenants", h.GetAllTenants)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tenants?cursor="+encoded, nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusOK)
	}

	if repo.gotGetAllCursor == nil || *repo.gotGetAllCursor != *cursor {
		t.Errorf("received cursor = %+v, expected %+v", repo.gotGetAllCursor, cursor)
	}

	var got handler.GetAllTenantsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if got.NextCursor == nil {
		t.Fatal("nextCursor is nil")
	}
}

func TestGetAllTenants_MalformedLimit(t *testing.T) {
	repo := &fakeTenantRepository{}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.HTTPErrorHandler = handler.ErrorHandler
	e.GET("/tenants", h.GetAllTenants)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tenants?limit=nope", nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusBadRequest)
	}
}

func TestGetAllTenants_InvalidBase64Cursor(t *testing.T) {
	repo := &fakeTenantRepository{}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.HTTPErrorHandler = handler.ErrorHandler
	e.GET("/tenants", h.GetAllTenants)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tenants?cursor=not-base64!", nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusBadRequest)
	}
}

func TestGetAllTenants_InvalidJSONCursor(t *testing.T) {
	repo := &fakeTenantRepository{}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.HTTPErrorHandler = handler.ErrorHandler
	e.GET("/tenants", h.GetAllTenants)

	encoded := base64.StdEncoding.EncodeToString([]byte("{"))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tenants?cursor="+encoded, nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusBadRequest)
	}
}

func TestGetAllTenants_ServiceError(t *testing.T) {
	repo := &fakeTenantRepository{getAllErr: errors.New(tDatabaseUnavailable)}
	h := handler.NewTenantHandler(service.NewTenantService(repo))

	e := echo.New()
	e.HTTPErrorHandler = handler.ErrorHandler
	e.GET("/tenants", h.GetAllTenants)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tenants", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, expected %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestTenantHandlers_ValidationAndNotFoundErrors(t *testing.T) {
	t.Run("invalid id", func(t *testing.T) {
		repo := &fakeTenantRepository{}
		h := handler.NewTenantHandler(service.NewTenantService(repo))

		e := echo.New()
		e.HTTPErrorHandler = handler.ErrorHandler
		e.GET("/tenants/:id", h.GetTenantByID)

		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tenants/%20", nil))

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, expected %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("tenant not found", func(t *testing.T) {
		repo := &fakeTenantRepository{getByIDErr: apperrors.ErrTenantNotFound}
		h := handler.NewTenantHandler(service.NewTenantService(repo))

		e := echo.New()
		e.HTTPErrorHandler = handler.ErrorHandler
		e.GET("/tenants/:id", h.GetTenantByID)

		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/tenants/missing", nil))

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, expected %d", rec.Code, http.StatusNotFound)
		}
	})
}
