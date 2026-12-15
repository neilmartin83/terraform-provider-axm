// Copyright Neil Martin 2026
// SPDX-License-Identifier: MPL-2.0

package apple_device_management_devices

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/neilmartin83/terraform-provider-axm/internal/client"
	"github.com/neilmartin83/terraform-provider-axm/internal/common"
)

var _ datasource.DataSource = &AppleDeviceManagementDevicesDataSource{}

var mdmDevicesPlatformValues = []string{
	"PLATFORM_MACOS",
	"PLATFORM_IOS",
	"PLATFORM_TVOS",
	"PLATFORM_VISIONOS",
}

var mdmDevicesEnrollmentTypeValues = []string{
	"ORGO",
	"UAORGO",
	"BYOD",
}

var mdmDevicesProductFamilyValues = []string{
	"PRODUCT_FAMILY_UNKNOWN",
	"PRODUCT_FAMILY_IPAD",
	"PRODUCT_FAMILY_IPOD",
	"PRODUCT_FAMILY_IPHONE",
	"PRODUCT_FAMILY_APPLE_TV",
	"PRODUCT_FAMILY_MAC",
	"PRODUCT_FAMILY_WATCH",
	"PRODUCT_FAMILY_VISION",
}

var mdmDevicesFieldValues = []string{
	"serialNumber",
	"deviceName",
	"productFamily",
	"model",
	"deviceCapacity",
	"installedAppCount",
}

// NewAppleDeviceManagementDevicesDataSource returns a new data source for all
// MDM-enrolled devices.
func NewAppleDeviceManagementDevicesDataSource() datasource.DataSource {
	return &AppleDeviceManagementDevicesDataSource{}
}

// AppleDeviceManagementDevicesDataSource defines the data source implementation.
type AppleDeviceManagementDevicesDataSource struct {
	client *client.Client
}

// AppleDeviceManagementDevicesDataSourceModel describes the data source data model.
type AppleDeviceManagementDevicesDataSourceModel struct {
	ID             types.String                       `tfsdk:"id"`
	Timeouts       timeouts.Value                     `tfsdk:"timeouts"`
	SerialNumber   types.String                       `tfsdk:"serial_number"`
	DeviceName     types.String                       `tfsdk:"device_name"`
	Platform       types.String                       `tfsdk:"platform"`
	OSVersion      types.String                       `tfsdk:"os_version"`
	OSVersionGT    types.String                       `tfsdk:"os_version_gt"`
	OSVersionGTE   types.String                       `tfsdk:"os_version_gte"`
	OSVersionLT    types.String                       `tfsdk:"os_version_lt"`
	OSVersionLTE   types.String                       `tfsdk:"os_version_lte"`
	Model          types.String                       `tfsdk:"model"`
	DeviceCapacity types.String                       `tfsdk:"device_capacity"`
	EnrollmentType types.String                       `tfsdk:"enrollment_type"`
	IsSupervised   types.Bool                         `tfsdk:"is_supervised"`
	IsAppleSilicon types.Bool                         `tfsdk:"is_apple_silicon"`
	ProductFamily  types.String                       `tfsdk:"product_family"`
	BundleID       types.String                       `tfsdk:"bundle_id"`
	AppName        types.String                       `tfsdk:"app_name"`
	AppVersion     types.String                       `tfsdk:"app_version"`
	Fields         []types.String                     `tfsdk:"fields"`
	Devices        []AppleDeviceManagementDeviceModel `tfsdk:"devices"`
}

// AppleDeviceManagementDeviceModel describes an MDM-enrolled device.
type AppleDeviceManagementDeviceModel struct {
	ID                types.String `tfsdk:"id"`
	Type              types.String `tfsdk:"type"`
	DeviceName        types.String `tfsdk:"device_name"`
	EnrolledUserID    types.String `tfsdk:"enrolled_user_id"`
	ProductFamily     types.String `tfsdk:"product_family"`
	SerialNumber      types.String `tfsdk:"serial_number"`
	Model             types.String `tfsdk:"model"`
	DeviceCapacity    types.String `tfsdk:"device_capacity"`
	InstalledAppCount types.Int64  `tfsdk:"installed_app_count"`
}

func (d *AppleDeviceManagementDevicesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_apple_device_management_devices"
}

func (d *AppleDeviceManagementDevicesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Get a list of devices enrolled in Apple Device Management service.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Identifier of the data source.",
				Computed:    true,
			},
			"timeouts": timeouts.Attributes(ctx),
			"serial_number": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices by serial number.",
			},
			"device_name": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices by device name.",
			},
			"platform": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices by platform. Possible values: " + strings.Join(mdmDevicesPlatformValues, ", ") + ".",
				Validators:  []validator.String{stringvalidator.OneOf(mdmDevicesPlatformValues...)},
			},
			"os_version": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices by exact operating system version.",
			},
			"os_version_gt": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices with an operating system version greater than this value. Mutually exclusive with other os_version_* attributes.",
			},
			"os_version_gte": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices with an operating system version greater than or equal to this value. Mutually exclusive with other os_version_* attributes.",
			},
			"os_version_lt": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices with an operating system version less than this value. Mutually exclusive with other os_version_* attributes.",
			},
			"os_version_lte": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices with an operating system version less than or equal to this value. Mutually exclusive with other os_version_* attributes.",
			},
			"model": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices by model.",
			},
			"device_capacity": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices by exact storage capacity (for example, `512GB`). Range operators are not supported by the API.",
			},
			"enrollment_type": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices by enrollment type. Possible values: " + strings.Join(mdmDevicesEnrollmentTypeValues, ", ") + ".",
				Validators:  []validator.String{stringvalidator.OneOf(mdmDevicesEnrollmentTypeValues...)},
			},
			"is_supervised": schema.BoolAttribute{
				Optional:    true,
				Description: "Filter devices by supervision status.",
			},
			"is_apple_silicon": schema.BoolAttribute{
				Optional:    true,
				Description: "Filter devices by Apple silicon status.",
			},
			"product_family": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices by product family. Possible values: " + strings.Join(mdmDevicesProductFamilyValues, ", ") + ".",
				Validators:  []validator.String{stringvalidator.OneOf(mdmDevicesProductFamilyValues...)},
			},
			"bundle_id": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices by installed app bundle identifier. Best-effort on Apple Business API 2.9; Apple errors are surfaced.",
			},
			"app_name": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices by installed app name. Best-effort on Apple Business API 2.9; Apple errors are surfaced.",
			},
			"app_version": schema.StringAttribute{
				Optional:    true,
				Description: "Filter devices by installed app version. Best-effort on Apple Business API 2.9; Apple errors are surfaced.",
			},
			"fields": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Fields to return for each MDM device. If omitted, all supported fields are requested. Possible values: " + strings.Join(mdmDevicesFieldValues, ", ") + ".",
				Validators: []validator.List{
					listvalidator.ValueStringsAre(stringvalidator.OneOf(mdmDevicesFieldValues...)),
				},
			},
			"devices": schema.ListNestedAttribute{
				Description: "List of MDM-enrolled devices.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Required:    true,
							Description: "The opaque resource ID that uniquely identifies the resource.",
						},
						"type": schema.StringAttribute{
							Computed:    true,
							Description: "The type of the resource.",
						},
						"device_name": schema.StringAttribute{
							Computed:    true,
							Description: "The name of the device.",
						},
						"enrolled_user_id": schema.StringAttribute{
							Computed:    true,
							Description: "The unique identifier of the user enrolled with the device.",
						},
						"product_family": schema.StringAttribute{
							Computed:    true,
							Description: "The product family of the device.",
						},
						"serial_number": schema.StringAttribute{
							Computed:    true,
							Description: "The serial number of the device.",
						},
						"model": schema.StringAttribute{
							Computed:    true,
							Description: "The model of the device.",
						},
						"device_capacity": schema.StringAttribute{
							Computed:    true,
							Description: "The storage capacity of the device.",
						},
						"installed_app_count": schema.Int64Attribute{
							Computed:    true,
							Description: "The number of apps installed on the device.",
						},
					},
				},
			},
		},
	}
}

func (d *AppleDeviceManagementDevicesDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	c, diags := common.ConfigureClient(req.ProviderData, "Data Source")
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !common.RequireBusinessScope(c, &resp.Diagnostics, "axm_apple_device_management_devices") {
		return
	}

	d.client = c
}

func (d *AppleDeviceManagementDevicesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data AppleDeviceManagementDevicesDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	readCtx, cancel, timeoutDiags := common.ResolveReadTimeout(ctx, data.Timeouts, common.DefaultReadTimeout)
	resp.Diagnostics.Append(timeoutDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	defer cancel()

	queryParams, diags := buildMdmDevicesQueryParams(data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	devices, err := d.client.GetMdmDevices(readCtx, queryParams)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read Apple Device Management Devices",
			err.Error(),
		)
		return
	}

	data.Devices = make([]AppleDeviceManagementDeviceModel, 0, len(devices))
	for _, device := range devices {
		deviceModel := AppleDeviceManagementDeviceModel{
			ID:                types.StringValue(device.ID),
			Type:              types.StringValue(device.Type),
			DeviceName:        types.StringValue(device.Attributes.DeviceName),
			EnrolledUserID:    types.StringValue(device.Attributes.EnrolledUserID),
			ProductFamily:     types.StringValue(device.Attributes.ProductFamily),
			SerialNumber:      types.StringValue(device.Attributes.SerialNumber),
			Model:             types.StringValue(device.Attributes.Model),
			DeviceCapacity:    types.StringValue(device.Attributes.DeviceCapacity),
			InstalledAppCount: types.Int64PointerValue(device.Attributes.InstalledAppCount),
		}

		data.Devices = append(data.Devices, deviceModel)
	}

	data.ID = types.StringValue(time.Now().UTC().String())

	tflog.Debug(ctx, "Read apple device management devices", map[string]any{
		"device_count": len(data.Devices),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func buildMdmDevicesQueryParams(data AppleDeviceManagementDevicesDataSourceModel) (url.Values, diag.Diagnostics) {
	var diags diag.Diagnostics
	params := url.Values{}

	setStringFilter(params, "filter[serialNumber]", data.SerialNumber)
	setStringFilter(params, "filter[deviceName]", data.DeviceName)
	setStringFilter(params, "filter[platform]", data.Platform)
	setStringFilter(params, "filter[osVersion]", data.OSVersion)

	osVersionOperators := []struct {
		name  string
		value types.String
		key   string
	}{
		{"os_version_gt", data.OSVersionGT, "filter[osVersion][GT]"},
		{"os_version_gte", data.OSVersionGTE, "filter[osVersion][GTE]"},
		{"os_version_lt", data.OSVersionLT, "filter[osVersion][LT]"},
		{"os_version_lte", data.OSVersionLTE, "filter[osVersion][LTE]"},
	}
	setCount := 0
	for _, op := range osVersionOperators {
		if !op.value.IsNull() && !op.value.IsUnknown() && op.value.ValueString() != "" {
			setCount++
			params.Set(op.key, op.value.ValueString())
		}
	}
	if setCount > 1 {
		diags.AddError("Invalid os_version filter configuration", "Only one of os_version_gt, os_version_gte, os_version_lt, or os_version_lte may be set.")
	}

	setStringFilter(params, "filter[model]", data.Model)
	setStringFilter(params, "filter[deviceCapacity]", data.DeviceCapacity)
	setStringFilter(params, "filter[enrollmentType]", data.EnrollmentType)
	setBoolFilter(params, "filter[isSupervised]", data.IsSupervised)
	setBoolFilter(params, "filter[isAppleSilicon]", data.IsAppleSilicon)
	setStringFilter(params, "filter[productFamily]", data.ProductFamily)
	setStringFilter(params, "filter[bundleId]", data.BundleID)
	setStringFilter(params, "filter[appName]", data.AppName)
	setStringFilter(params, "filter[appVersion]", data.AppVersion)

	fieldValues := make([]string, 0, len(mdmDevicesFieldValues))
	if len(data.Fields) > 0 {
		fieldValues = fieldValues[:0]
		seen := map[string]struct{}{}
		for _, field := range data.Fields {
			if field.IsNull() || field.IsUnknown() {
				continue
			}
			v := field.ValueString()
			if v == "" {
				continue
			}
			if _, ok := seen[v]; ok {
				continue
			}
			seen[v] = struct{}{}
			fieldValues = append(fieldValues, v)
		}
	} else {
		fieldValues = append(fieldValues, mdmDevicesFieldValues...)
	}
	if len(fieldValues) > 0 {
		params.Set("fields[mdmDevices]", strings.Join(fieldValues, ","))
	}

	return params, diags
}

func setStringFilter(params url.Values, key string, value types.String) {
	if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
		return
	}
	params.Set(key, value.ValueString())
}

func setBoolFilter(params url.Values, key string, value types.Bool) {
	if value.IsNull() || value.IsUnknown() {
		return
	}
	params.Set(key, fmt.Sprintf("%t", value.ValueBool()))
}
