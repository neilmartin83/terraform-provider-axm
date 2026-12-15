// Copyright Neil Martin 2026
// SPDX-License-Identifier: MPL-2.0

package apple_device_management_devices_test

import (
	"context"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/neilmartin83/terraform-provider-axm/internal/provider"
	"github.com/neilmartin83/terraform-provider-axm/internal/resources/apple_device_management_devices"
)

func TestAppleDeviceManagementDevicesDataSourceMetadata(t *testing.T) {
	ds := apple_device_management_devices.NewAppleDeviceManagementDevicesDataSource()
	resp := datasource.MetadataResponse{}
	ds.Metadata(context.Background(), datasource.MetadataRequest{ProviderTypeName: "axm"}, &resp)

	if resp.TypeName != "axm_apple_device_management_devices" {
		t.Errorf("expected TypeName %q, got %q", "axm_apple_device_management_devices", resp.TypeName)
	}
}

func TestAppleDeviceManagementDevicesDataSourceSchema(t *testing.T) {
	ds := apple_device_management_devices.NewAppleDeviceManagementDevicesDataSource()
	resp := datasource.SchemaResponse{}
	ds.Schema(context.Background(), datasource.SchemaRequest{}, &resp)

	if resp.Schema.Description == "" {
		t.Error("expected non-empty schema Description")
	}

	optionalFilters := []string{
		"serial_number", "device_name", "platform", "os_version", "os_version_gt", "os_version_gte",
		"os_version_lt", "os_version_lte", "model", "device_capacity", "enrollment_type", "is_supervised",
		"is_apple_silicon", "product_family", "bundle_id", "app_name", "app_version",
	}
	for _, name := range optionalFilters {
		attr, ok := resp.Schema.Attributes[name]
		if !ok {
			t.Fatalf("expected %q attribute", name)
		}
		if !attr.IsOptional() {
			t.Errorf("expected %q to be Optional", name)
		}
	}

	fieldsAttr, ok := resp.Schema.Attributes["fields"]
	if !ok {
		t.Fatal("expected 'fields' attribute")
	}
	list, ok := fieldsAttr.(dsschema.ListAttribute)
	if !ok {
		t.Fatal("expected 'fields' to be ListAttribute")
	}
	if list.ElementType != types.StringType {
		t.Errorf("expected fields ElementType StringType, got %v", list.ElementType)
	}
	if !list.IsOptional() {
		t.Error("expected 'fields' to be Optional")
	}

	devicesAttr, ok := resp.Schema.Attributes["devices"]
	if !ok {
		t.Fatal("expected 'devices' attribute")
	}
	nested, ok := devicesAttr.(dsschema.ListNestedAttribute)
	if !ok {
		t.Fatal("expected 'devices' to be ListNestedAttribute")
	}

	expectedNestedAttrs := []string{
		"id", "type", "device_name", "enrolled_user_id", "product_family", "serial_number", "model", "device_capacity", "installed_app_count",
	}
	for _, name := range expectedNestedAttrs {
		attr, ok := nested.NestedObject.Attributes[name]
		if !ok {
			t.Errorf("nested attribute %q not found in devices", name)
			continue
		}
		if name == "id" {
			if !attr.IsRequired() {
				t.Errorf("expected nested attribute %q to be Required", name)
			}
			continue
		}
		if !attr.IsComputed() {
			t.Errorf("expected nested attribute %q to be Computed", name)
		}
	}

	if _, ok := nested.NestedObject.Attributes["installed_app_count"].(dsschema.Int64Attribute); !ok {
		t.Error("expected installed_app_count to be Int64Attribute")
	}
}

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

func TestAccAppleDeviceManagementDevicesDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `data "axm_apple_device_management_devices" "all" {}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.axm_apple_device_management_devices.all", "id"),
				),
			},
			{
				Config: `
data "axm_apple_device_management_devices" "filtered" {
  serial_number    = "NONEXISTENT-SERIAL"
  device_name      = "NONEXISTENT-NAME"
  platform         = "PLATFORM_MACOS"
  os_version_gte   = "10.0"
  model            = "MacBook"
  device_capacity  = "512GB"
  enrollment_type  = "ORGO"
  is_supervised    = false
  is_apple_silicon = true
  product_family   = "PRODUCT_FAMILY_MAC"
  fields           = ["serialNumber", "model", "deviceCapacity", "installedAppCount", "deviceName", "productFamily"]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.axm_apple_device_management_devices.filtered", "id"),
				),
			},
		},
	})
}
