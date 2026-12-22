package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"iam/apperrors"
	"iam/models"
)

func newTestTenantRepository(t *testing.T) (*sql.DB, *TenantRepository) {
	t.Helper()

	db, err := sql.Open("sqlite3", fmt.Sprintf("file:tenant_repository_test_%d?mode=memory&cache=shared", time.Now().UnixNano()))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := IntializeSchema(db); err != nil {
		t.Fatalf("initialize schema: %v", err)
	}

	return db, NewTenantRepository(db)
}

func testTenant(id, name, description string, createdAt time.Time) models.Tenant {
	return models.Tenant{
		ID:          id,
		Name:        name,
		Description: description,
		CreatedAt:   createdAt,
	}
}

func insertTestTenant(t *testing.T, repo *TenantRepository, tenant models.Tenant) {
	t.Helper()

	if err := repo.Create(context.Background(), tenant); err != nil {
		t.Fatalf("create tenant %q: %v", tenant.ID, err)
	}
}

func TestTenantRepositoryCreate(t *testing.T) {
	_, repo := newTestTenantRepository(t)
	tenant := testTenant("tenant-1", "Tenant One", "first tenant", time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC))

	if err := repo.Create(context.Background(), tenant); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	duplicate := testTenant("tenant-2", tenant.Name, "duplicate name", tenant.CreatedAt)
	err := repo.Create(context.Background(), duplicate)
	if !errors.Is(err, apperrors.ErrTenantAlreadyExists) {
		t.Errorf("Create() duplicate error = %v, expected ErrTenantAlreadyExists", err)
	}

	got, err := repo.GetByID(context.Background(), tenant.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if got.ID != tenant.ID || got.Name != tenant.Name || got.Description != tenant.Description || !got.CreatedAt.Equal(tenant.CreatedAt) {
		t.Errorf("GetByID() = %+v, expected %+v", got, tenant)
	}
}

func TestTenantRepositoryGetByIDAndName(t *testing.T) {
	_, repo := newTestTenantRepository(t)
	tenant := testTenant("tenant-1", "Tenant One", "first tenant", time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC))
	insertTestTenant(t, repo, tenant)

	tests := []struct {
		name string
		get  func() (models.Tenant, error)
	}{
		{name: "by ID", get: func() (models.Tenant, error) { return repo.GetByID(context.Background(), tenant.ID) }},
		{name: "by name", get: func() (models.Tenant, error) { return repo.GetByName(context.Background(), tenant.Name) }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := test.get()
			if err != nil {
				t.Fatalf("get tenant error = %v", err)
			}
			if got.ID != tenant.ID || got.Name != tenant.Name || got.Description != tenant.Description || !got.CreatedAt.Equal(tenant.CreatedAt) {
				t.Errorf("get tenant = %+v, expected %+v", got, tenant)
			}
		})
	}

	if _, err := repo.GetByID(context.Background(), "missing"); !errors.Is(err, apperrors.ErrTenantNotFound) {
		t.Errorf("GetByID() missing error = %v, expected ErrTenantNotFound", err)
	}
	if _, err := repo.GetByName(context.Background(), "missing"); !errors.Is(err, apperrors.ErrTenantNotFound) {
		t.Errorf("GetByName() missing error = %v, expected ErrTenantNotFound", err)
	}
}

func TestTenantRepositoryUpdate(t *testing.T) {
	tests := []struct {
		name       string
		nameUpdate *string
		descUpdate *string
		wantName   string
		wantDesc   string
	}{
		{name: "both fields", nameUpdate: stringPointer("Updated"), descUpdate: stringPointer("updated description"), wantName: "Updated", wantDesc: "updated description"},
		{name: "name only", nameUpdate: stringPointer("Updated"), wantName: "Updated", wantDesc: "original description"},
		{name: "description only", descUpdate: stringPointer("updated description"), wantName: "Original", wantDesc: "updated description"},
		{name: "no fields", wantName: "Original", wantDesc: "original description"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, repo := newTestTenantRepository(t)
			createdAt := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
			insertTestTenant(t, repo, testTenant("tenant-1", "Original", "original description", createdAt))

			got, err := repo.Update(context.Background(), "tenant-1", test.nameUpdate, test.descUpdate)
			if err != nil {
				t.Fatalf("Update() error = %v", err)
			}
			if got.Name != test.wantName || got.Description != test.wantDesc || !got.CreatedAt.Equal(createdAt) {
				t.Errorf("Update() = %+v, expected name %q, description %q, createdAt %v", got, test.wantName, test.wantDesc, createdAt)
			}
		})
	}

	_, repo := newTestTenantRepository(t)
	if _, err := repo.Update(context.Background(), "missing", stringPointer("Updated"), nil); !errors.Is(err, apperrors.ErrTenantNotFound) {
		t.Errorf("Update() missing error = %v, expected ErrTenantNotFound", err)
	}
	insertTestTenant(t, repo, testTenant("tenant-1", "First", "one", time.Now().UTC()))
	insertTestTenant(t, repo, testTenant("tenant-2", "Second", "two", time.Now().UTC()))
	if _, err := repo.Update(context.Background(), "tenant-2", stringPointer("First"), nil); !errors.Is(err, apperrors.ErrDBExecution) {
		t.Errorf("Update() duplicate name error = %v, expected ErrDBExecution", err)
	}
}

func TestTenantRepositoryDelete(t *testing.T) {
	_, repo := newTestTenantRepository(t)
	insertTestTenant(t, repo, testTenant("tenant-1", "Tenant One", "first tenant", time.Now().UTC()))

	if err := repo.Delete(context.Background(), "tenant-1"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := repo.GetByID(context.Background(), "tenant-1"); !errors.Is(err, apperrors.ErrTenantNotFound) {
		t.Errorf("GetByID() after delete error = %v, expected ErrTenantNotFound", err)
	}
	if err := repo.Delete(context.Background(), "missing"); !errors.Is(err, apperrors.ErrTenantNotFound) {
		t.Errorf("Delete() missing error = %v, expected ErrTenantNotFound", err)
	}
}

func TestTenantRepositoryGetAll(t *testing.T) {
	t.Run("empty results", func(t *testing.T) {
		_, repo := newTestTenantRepository(t)
		got, cursor, err := repo.GetAll(context.Background(), 2, nil)
		if err != nil {
			t.Fatalf("GetAll() error = %v", err)
		}
		if len(got) != 0 || cursor != nil {
			t.Errorf("GetAll() = (%v, %v), expected no tenants and no cursor", got, cursor)
		}
	})

	t.Run("order and final page", func(t *testing.T) {
		_, repo := newTestTenantRepository(t)
		base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		tenants := []models.Tenant{
			testTenant("tenant-a", "A", "a", base),
			testTenant("tenant-b", "B", "b", base),
			testTenant("tenant-c", "C", "c", base.Add(time.Second)),
		}
		for _, tenant := range tenants {
			insertTestTenant(t, repo, tenant)
		}

		got, cursor, err := repo.GetAll(context.Background(), 3, nil)
		if err != nil {
			t.Fatalf("GetAll() error = %v", err)
		}
		wantIDs := []string{"tenant-c", "tenant-b", "tenant-a"}
		if gotIDs := tenantIDs(got); !reflect.DeepEqual(gotIDs, wantIDs) {
			t.Errorf("GetAll() IDs = %v, expected %v", gotIDs, wantIDs)
		}
		if cursor != nil {
			t.Errorf("GetAll() cursor = %+v, expected nil on final page", cursor)
		}
	})

	t.Run("next cursor continues without overlap", func(t *testing.T) {
		_, repo := newTestTenantRepository(t)
		base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		for _, tenant := range []models.Tenant{
			testTenant("tenant-a", "A", "a", base),
			testTenant("tenant-b", "B", "b", base),
			testTenant("tenant-c", "C", "c", base.Add(time.Second)),
		} {
			insertTestTenant(t, repo, tenant)
		}

		firstPage, cursor, err := repo.GetAll(context.Background(), 2, nil)
		if err != nil {
			t.Fatalf("GetAll() first page error = %v", err)
		}
		if gotIDs, wantIDs := tenantIDs(firstPage), []string{"tenant-c", "tenant-b"}; !reflect.DeepEqual(gotIDs, wantIDs) {
			t.Fatalf("GetAll() first page IDs = %v, expected %v", gotIDs, wantIDs)
		}
		if cursor == nil || cursor.ID != "tenant-b" {
			t.Fatalf("GetAll() cursor = %+v, expected cursor for tenant-b", cursor)
		}

		secondPage, nextCursor, err := repo.GetAll(context.Background(), 2, cursor)
		if err != nil {
			t.Fatalf("GetAll() second page error = %v", err)
		}
		if gotIDs, wantIDs := tenantIDs(secondPage), []string{"tenant-a"}; !reflect.DeepEqual(gotIDs, wantIDs) {
			t.Errorf("GetAll() second page IDs = %v, expected %v", gotIDs, wantIDs)
		}
		if nextCursor != nil {
			t.Errorf("GetAll() second cursor = %+v, expected nil", nextCursor)
		}
	})
}

func TestTenantRepositoryErrorsAndCancellation(t *testing.T) {
	t.Run("database failures are wrapped", func(t *testing.T) {
		db, repo := newTestTenantRepository(t)
		if err := db.Close(); err != nil {
			t.Fatalf("close database: %v", err)
		}

		if err := repo.Create(context.Background(), testTenant("tenant-1", "Tenant", "description", time.Now().UTC())); !errors.Is(err, apperrors.ErrDBExecution) {
			t.Errorf("Create() error = %v, expected ErrDBExecution", err)
		}
		if _, _, err := repo.GetAll(context.Background(), 1, nil); !errors.Is(err, apperrors.ErrDBExecution) {
			t.Errorf("GetAll() error = %v, expected ErrDBExecution", err)
		}
	})

	t.Run("malformed stored timestamp", func(t *testing.T) {
		db, repo := newTestTenantRepository(t)
		_, err := db.Exec("INSERT INTO tenants(id, name, description, createdAt) VALUES (?, ?, ?, ?)", "tenant-1", "Tenant", "description", "invalid timestamp")
		if err != nil {
			t.Fatalf("insert malformed tenant: %v", err)
		}

		if _, err := repo.GetByID(context.Background(), "tenant-1"); !errors.Is(err, apperrors.ErrParseTime) {
			t.Errorf("GetByID() error = %v, expected ErrParseTime", err)
		}
		if _, _, err := repo.GetAll(context.Background(), 1, nil); !errors.Is(err, apperrors.ErrParseTime) {
			t.Errorf("GetAll() error = %v, expected ErrParseTime", err)
		}
	})

	t.Run("canceled context", func(t *testing.T) {
		_, repo := newTestTenantRepository(t)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		err := repo.Create(ctx, testTenant("tenant-1", "Tenant", "description", time.Now().UTC()))
		if !errors.Is(err, apperrors.ErrDBExecution) {
			t.Errorf("Create() canceled error = %v, expected ErrDBExecution", err)
		}
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Create() canceled error = %v, expected context.Canceled", err)
		}
	})
}

func stringPointer(value string) *string {
	return &value
}

func tenantIDs(tenants []models.Tenant) []string {
	ids := make([]string, 0, len(tenants))
	for _, tenant := range tenants {
		ids = append(ids, tenant.ID)
	}
	return ids
}
