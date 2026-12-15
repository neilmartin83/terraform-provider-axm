// Copyright Neil Martin 2026
// SPDX-License-Identifier: MPL-2.0

package organization_device_activation_lock_status_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/neilmartin83/terraform-provider-axm/internal/provider"
	"github.com/neilmartin83/terraform-provider-axm/internal/resources/organization_device_activation_lock_status"
)

func testAccProtoV6ProviderFactories() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"axm": providerserver.NewProtocol6WithError(provider.New("test")()),
	}
}

func testAccPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set; skipping acceptance test")
	}
	for _, envVar := range []string{"AXM_CLIENT_ID", "AXM_KEY_ID", "AXM_PRIVATE_KEY", "AXM_SCOPE"} {
		if os.Getenv(envVar) == "" {
			t.Skipf("%s must be set for acceptance tests", envVar)
		}
	}
}

func TestOrganizationDeviceActivationLockStatusDataSourceMetadata(t *testing.T) {
	ds := organization_device_activation_lock_status.NewOrganizationDeviceActivationLockStatusDataSource()
	resp := datasource.MetadataResponse{}
	ds.Metadata(context.Background(), datasource.MetadataRequest{ProviderTypeName: "axm"}, &resp)

	if resp.TypeName != "axm_organization_device_activation_lock_status" {
		t.Errorf("expected TypeName %q, got %q", "axm_organization_device_activation_lock_status", resp.TypeName)
	}
}

func TestOrganizationDeviceActivationLockStatusDataSourceSchema(t *testing.T) {
	ds := organization_device_activation_lock_status.NewOrganizationDeviceActivationLockStatusDataSource()
	resp := datasource.SchemaResponse{}
	ds.Schema(context.Background(), datasource.SchemaRequest{}, &resp)

	if resp.Schema.Description == "" {
		t.Error("expected non-empty schema Description")
	}

	deviceIDAttr, ok := resp.Schema.Attributes["device_id"]
	if !ok {
		t.Fatal("attribute 'device_id' not found")
	}
	if !deviceIDAttr.IsRequired() {
		t.Error("expected 'device_id' to be Required")
	}

	for _, name := range []string{"id", "is_locked", "lock_type"} {
		attr, ok := resp.Schema.Attributes[name]
		if !ok {
			t.Errorf("attribute %q not found", name)
			continue
		}
		if !attr.IsComputed() {
			t.Errorf("expected attribute %q to be Computed", name)
		}
	}
}

func TestAccOrganizationDeviceActivationLockStatusDataSource(t *testing.T) {
	deviceID := os.Getenv("AXM_TEST_DEVICE_ID")
	if deviceID == "" {
		t.Skip("AXM_TEST_DEVICE_ID must be set for this test")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
					data "axm_organization_device_activation_lock_status" "test" {
						device_id = %q
					}
				`, deviceID),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.axm_organization_device_activation_lock_status.test", "id", deviceID),
					resource.TestCheckResourceAttrSet("data.axm_organization_device_activation_lock_status.test", "is_locked"),
					resource.TestCheckResourceAttrSet("data.axm_organization_device_activation_lock_status.test", "lock_type"),
				),
			},
		},
	})
}
