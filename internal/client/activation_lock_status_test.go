// Copyright Neil Martin 2026
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetOrgDeviceActivationLockStatus_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/orgDevices/dev-1/activationLockStatus" {
			t.Errorf("expected path /v1/orgDevices/dev-1/activationLockStatus, got %s", r.URL.Path)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("expected Accept application/json, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"type":"activationLockStatus","id":"dev-1","attributes":{"isLocked":true,"lockType":"MDM"}},"links":{"self":"https://example.test"}}`))
	}))
	defer server.Close()

	c := newTestClient(t, server)
	status, err := c.GetOrgDeviceActivationLockStatus(context.Background(), "dev-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status.ID != "dev-1" {
		t.Errorf("expected ID dev-1, got %s", status.ID)
	}
	if status.Type != "activationLockStatus" {
		t.Errorf("expected type activationLockStatus, got %s", status.Type)
	}
	if status.Attributes.IsLocked == nil || !*status.Attributes.IsLocked {
		t.Errorf("expected isLocked true, got %v", status.Attributes.IsLocked)
	}
	if status.Attributes.LockType != "MDM" {
		t.Errorf("expected lockType MDM, got %s", status.Attributes.LockType)
	}
}

func TestGetOrgDeviceActivationLockStatus_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors":[{"id":"e1","status":"404","code":"NOT_FOUND","title":"Not Found","detail":"Resource not found"}]}`))
	}))
	defer server.Close()

	c := newTestClient(t, server)
	_, err := c.GetOrgDeviceActivationLockStatus(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "Not Found") {
		t.Errorf("expected 'Not Found' in error, got %q", err.Error())
	}
}
