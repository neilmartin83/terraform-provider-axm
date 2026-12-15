// Copyright Neil Martin 2026
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

func TestGetMdmDevices_SinglePage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/mdmDevices" {
			t.Errorf("expected path /v1/mdmDevices, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		resp := MdmDeviceResponse{
			Data: []MdmDevice{
				{Type: "mdmDevices", ID: "dev-1", Attributes: MdmDeviceAttribute{SerialNumber: "SN001", DeviceName: "Neil's MacBook Pro", ProductFamily: "Mac", Model: "MacBook Pro", DeviceCapacity: "512GB", InstalledAppCount: new(int64(3))}},
				{Type: "mdmDevices", ID: "dev-2", Attributes: MdmDeviceAttribute{SerialNumber: "SN002", DeviceName: "Classroom iPad", ProductFamily: "iPad"}},
			},
			Meta: Meta{Paging: Paging{Limit: 100}},
		}
		_, _ = w.Write(mustMarshalJSON(t, resp))
	}))
	defer server.Close()

	c := newTestClient(t, server)
	devices, err := c.GetMdmDevices(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(devices) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(devices))
	}
	if devices[0].Attributes.SerialNumber != "SN001" {
		t.Errorf("expected serial SN001, got %s", devices[0].Attributes.SerialNumber)
	}
	if devices[0].Attributes.DeviceName != "Neil's MacBook Pro" {
		t.Errorf("expected deviceName 'Neil\\'s MacBook Pro', got %s", devices[0].Attributes.DeviceName)
	}
	if devices[0].Attributes.Model != "MacBook Pro" {
		t.Errorf("expected model MacBook Pro, got %s", devices[0].Attributes.Model)
	}
	if devices[0].Attributes.DeviceCapacity != "512GB" {
		t.Errorf("expected deviceCapacity 512GB, got %s", devices[0].Attributes.DeviceCapacity)
	}
	if devices[0].Attributes.InstalledAppCount == nil || *devices[0].Attributes.InstalledAppCount != 3 {
		t.Errorf("expected installedAppCount 3, got %v", devices[0].Attributes.InstalledAppCount)
	}
	if devices[1].ID != "dev-2" {
		t.Errorf("expected ID dev-2, got %s", devices[1].ID)
	}
	if devices[1].Attributes.InstalledAppCount != nil {
		t.Errorf("expected nil installedAppCount for second device, got %v", *devices[1].Attributes.InstalledAppCount)
	}
}

func TestGetMdmDevices_MultiPage_PreservesQueryParams(t *testing.T) {
	var requestCount atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := requestCount.Add(1)
		q := r.URL.Query()

		if q.Get("limit") != "1000" {
			t.Errorf("expected limit=1000, got %s", q.Get("limit"))
		}
		if q.Get("filter[serialNumber]") != "SN001" {
			t.Errorf("expected filter[serialNumber]=SN001, got %s", q.Get("filter[serialNumber]"))
		}
		if q.Get("filter[platform]") != "PLATFORM_MACOS" {
			t.Errorf("expected filter[platform]=PLATFORM_MACOS, got %s", q.Get("filter[platform]"))
		}
		if q.Get("fields[mdmDevices]") != "serialNumber,model,installedAppCount" {
			t.Errorf("expected fields[mdmDevices] preserved, got %s", q.Get("fields[mdmDevices]"))
		}

		w.Header().Set("Content-Type", "application/json")
		if count == 1 {
			resp := MdmDeviceResponse{
				Data: []MdmDevice{
					{Type: "mdmDevices", ID: "dev-1", Attributes: MdmDeviceAttribute{SerialNumber: "SN001", Model: "MacBook Pro", InstalledAppCount: new(int64(1))}},
				},
				Meta: Meta{Paging: Paging{Limit: 1000, NextCursor: "next-page"}},
			}
			_, _ = w.Write(mustMarshalJSON(t, resp))
			return
		}
		if q.Get("cursor") != "next-page" {
			t.Errorf("expected cursor=next-page, got %s", q.Get("cursor"))
		}
		resp := MdmDeviceResponse{
			Data: []MdmDevice{
				{Type: "mdmDevices", ID: "dev-2", Attributes: MdmDeviceAttribute{SerialNumber: "SN002", Model: "Mac mini", InstalledAppCount: new(int64(2))}},
			},
			Meta: Meta{Paging: Paging{Limit: 100}},
		}
		_, _ = w.Write(mustMarshalJSON(t, resp))
	}))
	defer server.Close()

	c := newTestClient(t, server)
	params := url.Values{}
	params.Set("filter[serialNumber]", "SN001")
	params.Set("filter[platform]", "PLATFORM_MACOS")
	params.Set("fields[mdmDevices]", "serialNumber,model,installedAppCount")
	devices, err := c.GetMdmDevices(context.Background(), params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(devices) != 2 {
		t.Fatalf("expected 2 devices, got %d", len(devices))
	}
	if got := requestCount.Load(); got != 2 {
		t.Fatalf("expected 2 requests, got %d", got)
	}
	if devices[1].Attributes.InstalledAppCount == nil || *devices[1].Attributes.InstalledAppCount != 2 {
		t.Errorf("expected installedAppCount 2, got %v", devices[1].Attributes.InstalledAppCount)
	}
}

func TestGetMdmDevices_Empty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := MdmDeviceResponse{
			Data: []MdmDevice{},
			Meta: Meta{Paging: Paging{Limit: 100}},
		}
		_, _ = w.Write(mustMarshalJSON(t, resp))
	}))
	defer server.Close()

	c := newTestClient(t, server)
	devices, err := c.GetMdmDevices(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(devices) != 0 {
		t.Fatalf("expected 0 devices, got %d", len(devices))
	}
}

func TestGetMdmDevices_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"errors":[{"id":"e1","status":"500","code":"INTERNAL","title":"Server Error","detail":"Internal failure"}]}`))
	}))
	defer server.Close()

	c := newTestClient(t, server)
	_, err := c.GetMdmDevices(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "Server Error") {
		t.Errorf("expected 'Server Error' in error, got %q", err.Error())
	}
}

func TestGetMdmDeviceDetail_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/v1/mdmDevices/dev-1/details" {
			t.Errorf("expected path /v1/mdmDevices/dev-1/details, got %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("fields[mdmDeviceDetails]"); got != "serialNumber,udid,installedApps" {
			t.Errorf("expected fields[mdmDeviceDetails] query, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		resp := MdmDeviceDetailResponse{
			Data: MdmDeviceDetail{
				Type: "mdmDeviceDetails",
				ID:   "dev-1",
				Attributes: MdmDeviceDetailAttribute{
					SerialNumber:                       "SN001",
					DeviceModel:                        "MacBook Pro",
					DeviceName:                         "Neil's MacBook Pro",
					OsVersion:                          "15.4",
					Platform:                           "mac",
					WifiMacAddress:                     "00:11:22:33:44:55",
					BluetoothMacAddress:                "66:77:88:99:AA:BB",
					IsFirewallEnabled:                  new(true),
					UDID:                               "UDID-1",
					BuildVersion:                       "24E248",
					IsSupervised:                       new(true),
					IsAppleSilicon:                     new(true),
					IsMultiUser:                        new(false),
					IsSystemIntegrityProtectionEnabled: new(true),
					IsUserApprovedMdm:                  new(true),
					IsDeclarativeManagementEnabled:     new(true),
					LastEnrollment:                     "2026-04-01T10:00:00Z",
					DeviceCapacityInBytes:              new(int64(512000000000)),
					AvailableDeviceCapacityInBytes:     new(int64(256000000000)),
					InstalledApps: []InstalledApp{
						{BundleID: "com.apple.Safari", AppName: new("Safari"), AppVersion: new("18.0"), InstallState: new("MANAGED"), UpdateAvailable: new(false)},
					},
				},
			},
			Links: DocumentLinks{Self: "http://example.com/v1/mdmDevices/dev-1/details"},
		}
		_, _ = w.Write(mustMarshalJSON(t, resp))
	}))
	defer server.Close()

	c := newTestClient(t, server)
	params := url.Values{}
	params.Set("fields[mdmDeviceDetails]", "serialNumber,udid,installedApps")
	detail, err := c.GetMdmDeviceDetail(context.Background(), "dev-1", params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if detail.ID != "dev-1" {
		t.Errorf("expected ID dev-1, got %s", detail.ID)
	}
	if detail.Attributes.SerialNumber != "SN001" {
		t.Errorf("expected serial SN001, got %s", detail.Attributes.SerialNumber)
	}
	if detail.Attributes.UDID != "UDID-1" {
		t.Errorf("expected UDID UDID-1, got %s", detail.Attributes.UDID)
	}
	if detail.Attributes.BuildVersion != "24E248" {
		t.Errorf("expected buildVersion 24E248, got %s", detail.Attributes.BuildVersion)
	}
	if detail.Attributes.IsSupervised == nil || !*detail.Attributes.IsSupervised {
		t.Errorf("expected isSupervised true, got %v", detail.Attributes.IsSupervised)
	}
	if detail.Attributes.IsAppleSilicon == nil || !*detail.Attributes.IsAppleSilicon {
		t.Errorf("expected isAppleSilicon true, got %v", detail.Attributes.IsAppleSilicon)
	}
	if detail.Attributes.IsMultiUser == nil || *detail.Attributes.IsMultiUser {
		t.Errorf("expected isMultiUser false, got %v", detail.Attributes.IsMultiUser)
	}
	if detail.Attributes.DeviceCapacityInBytes == nil || *detail.Attributes.DeviceCapacityInBytes != 512000000000 {
		t.Errorf("expected deviceCapacityInBytes, got %v", detail.Attributes.DeviceCapacityInBytes)
	}
	if detail.Attributes.AvailableDeviceCapacityInBytes == nil || *detail.Attributes.AvailableDeviceCapacityInBytes != 256000000000 {
		t.Errorf("expected availableDeviceCapacityInBytes, got %v", detail.Attributes.AvailableDeviceCapacityInBytes)
	}
	if len(detail.Attributes.InstalledApps) != 1 {
		t.Fatalf("expected 1 installed app, got %d", len(detail.Attributes.InstalledApps))
	}
	app := detail.Attributes.InstalledApps[0]
	if app.BundleID != "com.apple.Safari" {
		t.Errorf("expected bundleId com.apple.Safari, got %s", app.BundleID)
	}
	if app.AppName == nil || *app.AppName != "Safari" {
		t.Errorf("expected appName Safari, got %v", app.AppName)
	}
	if app.UpdateAvailable == nil || *app.UpdateAvailable {
		t.Errorf("expected updateAvailable false, got %v", app.UpdateAvailable)
	}
}

func TestGetMdmDeviceDetail_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"errors":[{"id":"e1","status":"404","code":"NOT_FOUND","title":"Not Found","detail":"Resource not found"}]}`))
	}))
	defer server.Close()

	c := newTestClient(t, server)
	_, err := c.GetMdmDeviceDetail(context.Background(), "missing", nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "Not Found") {
		t.Errorf("expected 'Not Found' in error, got %q", err.Error())
	}
}
