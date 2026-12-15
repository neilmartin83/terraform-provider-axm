// Copyright Neil Martin 2026
// SPDX-License-Identifier: MPL-2.0

package organization_device_activation_lock_status

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/neilmartin83/terraform-provider-axm/internal/client"
	"github.com/neilmartin83/terraform-provider-axm/internal/common"
)

var _ datasource.DataSource = &OrganizationDeviceActivationLockStatusDataSource{}

// NewOrganizationDeviceActivationLockStatusDataSource returns a new data source
// for an organization device's activation lock status.
func NewOrganizationDeviceActivationLockStatusDataSource() datasource.DataSource {
	return &OrganizationDeviceActivationLockStatusDataSource{}
}

// OrganizationDeviceActivationLockStatusDataSource defines the data source implementation.
type OrganizationDeviceActivationLockStatusDataSource struct {
	client *client.Client
}

// OrganizationDeviceActivationLockStatusDataSourceModel describes the data source data model.
type OrganizationDeviceActivationLockStatusDataSourceModel struct {
	ID       types.String   `tfsdk:"id"`
	Timeouts timeouts.Value `tfsdk:"timeouts"`
	DeviceID types.String   `tfsdk:"device_id"`
	IsLocked types.Bool     `tfsdk:"is_locked"`
	LockType types.String   `tfsdk:"lock_type"`
}

func (d *OrganizationDeviceActivationLockStatusDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization_device_activation_lock_status"
}

func (d *OrganizationDeviceActivationLockStatusDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Retrieves the activation lock status for a specific organization device.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "The opaque resource ID that uniquely identifies the resource.",
				Computed:    true,
			},
			"timeouts": timeouts.Attributes(ctx),
			"device_id": schema.StringAttribute{
				Description: "The opaque resource ID that uniquely identifies the device.",
				Required:    true,
			},
			"is_locked": schema.BoolAttribute{
				Description: "A Boolean value indicating whether activation lock is enabled for the device.",
				Computed:    true,
			},
			"lock_type": schema.StringAttribute{
				Description: "The type of activation lock. Possible values are `MDM`, `USER`, or `NONE`.",
				Computed:    true,
			},
		},
	}
}

func (d *OrganizationDeviceActivationLockStatusDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	c, diags := common.ConfigureClient(req.ProviderData, "Data Source")
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !common.RequireBusinessScope(c, &resp.Diagnostics, "axm_organization_device_activation_lock_status") {
		return
	}

	d.client = c
}

func (d *OrganizationDeviceActivationLockStatusDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data OrganizationDeviceActivationLockStatusDataSourceModel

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

	status, err := d.client.GetOrgDeviceActivationLockStatus(readCtx, data.DeviceID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Read Organization Device Activation Lock Status",
			err.Error(),
		)
		return
	}

	data.ID = data.DeviceID
	data.IsLocked = types.BoolPointerValue(status.Attributes.IsLocked)
	data.LockType = types.StringValue(status.Attributes.LockType)

	tflog.Debug(ctx, "Read organization device activation lock status", map[string]any{
		"device_id": data.DeviceID.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
