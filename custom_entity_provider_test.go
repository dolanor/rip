package rip

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dolanor/rip/encoding/json"
)

func TestCustomEntityProvider(t *testing.T) {
	p := CustomEntityProvider[user]{
		GetFunc: func(ctx context.Context, id string) (user, error) {
			return user{Name: id}, nil
		},
	}
	route := NewEntityRoute("/users/", p, WithCodecs(json.Codec))
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{http.MethodGet, "/users/jen", http.StatusOK},
		{http.MethodGet, "/users/", http.StatusNotImplemented},
		{http.MethodPost, "/users/", http.StatusNotImplemented},
		{http.MethodPut, "/users/jen", http.StatusNotImplemented},
		{http.MethodDelete, "/users/jen", http.StatusNotImplemented},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(`{"name":"jen"}`))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			route.Handler().ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("got %d, want %d: %s", rec.Code, tc.status, rec.Body)
			}
			if tc.status == http.StatusOK && !strings.Contains(rec.Body.String(), `"name":"jen"`) {
				t.Errorf("expected user from GetFunc, got %s", rec.Body)
			}
		})
	}

	paths := route.OpenAPISchema().Paths
	item := paths.Value("/users/{id}")
	if paths.Len() != 1 || item == nil || item.Get == nil || len(item.Operations()) != 1 {
		t.Error("expected only GET /users/{id} in OpenAPI")
	}
}

func TestCustomEntityProviderCollection(t *testing.T) {
	p := &CustomEntityProvider[user]{
		ListFunc: func(ctx context.Context, offset, limit int) ([]user, error) {
			if offset != 4 || limit != 2 {
				t.Errorf("got offset %d and limit %d, want 4 and 2", offset, limit)
			}
			return []user{{Name: "jen"}}, nil
		},
	}
	route := NewEntityRoute("/users/", p, WithCodecs(json.Codec))
	paths := route.OpenAPISchema().Paths
	collection := paths.Value("/users/")
	if paths.Len() != 1 || collection == nil || collection.Get == nil || collection.Post != nil {
		t.Error("expected only GET /users/ in OpenAPI")
	}
	req := httptest.NewRequest(http.MethodGet, "/users/?page=3&page_size=2", nil)
	rec := httptest.NewRecorder()
	route.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"name":"jen"`) {
		t.Errorf("unexpected list response: %d %s", rec.Code, rec.Body)
	}

	_, err := p.Get(t.Context(), "jen")
	if e, ok := err.(Error); !ok || e.Code != ErrorCodeNotImplemented {
		t.Errorf("Get returned %v, want ErrNotImplemented", err)
	}
}

func TestCustomEntityProviderWrites(t *testing.T) {
	users := newUserProvider()
	p := CustomEntityProvider[*user]{
		CreateFunc: users.Create,
		UpdateFunc: users.Update,
		DeleteFunc: users.Delete,
	}
	route := NewEntityRoute("/users/", p, WithCodecs(json.Codec))
	paths := route.OpenAPISchema().Paths
	collection, item := paths.Value("/users/"), paths.Value("/users/{id}")
	if collection == nil || collection.Post == nil || collection.Get != nil ||
		item == nil || item.Put == nil || item.Delete == nil || item.Get != nil {
		t.Error("expected only POST, PUT and DELETE in OpenAPI")
	}

	created, err := p.Create(t.Context(), &user{Name: "jen"})
	if err != nil || created == nil || created.Name != "jen" {
		t.Fatalf("Create returned %v, %v", created, err)
	}
	created.EmailAddress = "jen@example.org"
	if err := p.Update(t.Context(), created); err != nil || users.mem["jen"] != *created {
		t.Fatalf("Update did not save the user: %v", err)
	}
	if err := p.Delete(t.Context(), "jen"); err != nil || len(users.mem) != 0 {
		t.Fatalf("Delete did not remove the user: %v", err)
	}
}
