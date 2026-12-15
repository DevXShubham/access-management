package handler

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"

	"iam/apperrors"
	"iam/models"
	"iam/service"

	"github.com/gorilla/mux"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

type TenantHandler struct {
	service *service.TenantService
	tracer  trace.Tracer
}

func NewTenantHandler(service *service.TenantService) *TenantHandler {
	return &TenantHandler{
		service: service,
		tracer:  otel.Tracer("tenant-handler"),
	}
}

type CreateTenantRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateTenantResponse struct {
	Message string        `json:"message"`
	Tenant  models.Tenant `json:"tenant"`
}

func (h *TenantHandler) CreateTenant(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx, span := h.tracer.Start(r.Context(), "create-tenant")
	defer span.End()

	var req CreateTenantRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	tenant, err := h.service.CreateTenant(ctx, req.Name, req.Description)

	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, CreateTenantResponse{
		Message: "tenant created",
		Tenant:  tenant,
	})
}

type GetTenantResponse struct {
	Message string        `json:"message"`
	Tenant  models.Tenant `json:"tenant"`
}

func (h *TenantHandler) GetTenantByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx, span := h.tracer.Start(r.Context(), "get-tenant-by-id")
	defer span.End()

	id := mux.Vars(r)["id"]

	tenant, err := h.service.GetTenantByID(ctx, id)

	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, GetTenantResponse{
		Message: "tenant found",
		Tenant:  tenant,
	})
}

func (h *TenantHandler) GetTenantByName(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx, span := h.tracer.Start(r.Context(), "get-tenant-by-name")
	defer span.End()

	name := mux.Vars(r)["name"]

	tenant, err := h.service.GetTenantByName(ctx, name)

	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, GetTenantResponse{
		Message: "tenant found",
		Tenant:  tenant,
	})
}

type UpdateTenantRequest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UpdateTenantResponse struct {
	Message string        `json:"message"`
	Tenant  models.Tenant `json:"tenant"`
}

func (h *TenantHandler) UpdateTenant(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx, span := h.tracer.Start(r.Context(), "update-tenant")
	defer span.End()

	var req UpdateTenantRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, err)
		return
	}

	tenantToUpdate := models.Tenant{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
	}

	updatedTenant, err := h.service.UpdateTenant(ctx, tenantToUpdate)

	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusAccepted, UpdateTenantResponse{
		Message: "tenant updated",
		Tenant:  updatedTenant,
	})
}

type DeleteTenantResponse struct {
	Message  string `json:"message"`
	TenantID string `json:"id"`
}

func (h *TenantHandler) DeleteTenant(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx, span := h.tracer.Start(r.Context(), "delete-tenant")
	defer span.End()

	id := mux.Vars(r)["id"]

	err := h.service.DeleteTenant(ctx, id)

	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, DeleteTenantResponse{
		Message:  "tenant deleted",
		TenantID: id,
	})
}

type GetAllTenantsResponse struct {
	Message    string          `json:"message"`
	Tenants    []models.Tenant `json:"tenants"`
	NextCursor *string         `json:"nextCursor"`
}

func (h *TenantHandler) GetAllTenants(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx, span := h.tracer.Start(r.Context(), "get-all-tenants")
	defer span.End()

	limitStr := r.URL.Query().Get("limit")

	limit := 10

	if limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)

		if err != nil {
			WriteError(w, apperrors.ErrInvalidInput)
			return
		}

		limit = parsedLimit
	}

	var cursor *models.TenantCursor

	cursorStr := r.URL.Query().Get("cursor")

	if cursorStr != "" {
		decoded, err := base64.StdEncoding.DecodeString(cursorStr)

		if err != nil {
			WriteError(w, apperrors.ErrInvalidInput)
			return
		}

		var parsedCursor models.TenantCursor

		if err := json.Unmarshal(decoded, &parsedCursor); err != nil {
			WriteError(w, apperrors.ErrInvalidInput)
			return
		}

		cursor = &parsedCursor
	}

	tenants, nextCursor, err := h.service.GetAllTenants(ctx, limit, cursor)

	if err != nil {
		WriteError(w, err)
		return
	}

	var nextCursorEncoded *string

	if nextCursor != nil {
		nextCursorJson, err := json.Marshal(nextCursor)
		if err != nil {
			WriteError(w, err)
			return
		}

		enc := base64.StdEncoding.EncodeToString(nextCursorJson)
		nextCursorEncoded = &enc
	}

	WriteJSON(w, http.StatusOK, GetAllTenantsResponse{
		Message:    "tenants retrieved",
		Tenants:    tenants,
		NextCursor: nextCursorEncoded,
	})
}
