package provider

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/client"
	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/models"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &SubnetResource{}
var _ resource.ResourceWithImportState = &SubnetResource{}
var _ resource.ResourceWithValidateConfig = &SubnetResource{}

func NewSubnetResource() resource.Resource {
	return &SubnetResource{}
}

// Console subnet roles accepted in Terraform.
const (
	subnetSubRolePrivate     = "Private"
	subnetSubRoleZonalVIP    = "Zonal VIP"
	subnetSubRoleRegionalVIP = "Regional VIP"
)

// API subnetSubRole values used by network-manager.
const (
	apiSubnetSubRolePrivate     = "Private"
	apiSubnetSubRoleZonalVIP    = "Vip"
	apiSubnetSubRoleRegionalVIP = "Regional_vip"
)

// SubnetResource defines the resource implementation.
type SubnetResource struct {
	client *client.Client
}

// SubnetResourceModel describes the resource data model.
type SubnetResourceModel struct {
	ID               types.String   `tfsdk:"id"`
	VPCName          types.String   `tfsdk:"vpc_name"`
	Name             types.String   `tfsdk:"name"`
	Description      types.String   `tfsdk:"description"`
	AvailabilityZone types.String   `tfsdk:"availability_zone"`
	IPv4AddressSpace types.String   `tfsdk:"ipv4_address_space"`
	SubnetSubRole    types.String   `tfsdk:"subnet_sub_role"`
	Region           types.String   `tfsdk:"region"`
	Labels           types.List     `tfsdk:"labels"`
	Timeouts         timeouts.Value `tfsdk:"timeouts"`
	// Computed fields from API response
	State            types.String `tfsdk:"state"`
	IPv6AddressSpace types.String `tfsdk:"ipv6_address_space"`
	CreatedBy        types.String `tfsdk:"created_by"`
	CreateTime       types.String `tfsdk:"create_time"`
}

func (r *SubnetResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_subnet"
}

func (r *SubnetResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an Airtel Cloud VPC subnet. Set `vpc_name` to the VPC name. The other arguments match the console form: name, description, subnet role, availability zone, IPv4 CIDR, and labels.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The unique identifier of the subnet.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"vpc_name": schema.StringAttribute{
				MarkdownDescription: "Name of the VPC that will contain the subnet. The provider looks up the VPC ID. Changing it creates a new subnet.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Subnet name. Changing it creates a new subnet.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description. You can change this later without creating a new subnet.",
				Optional:            true,
			},
			"availability_zone": schema.StringAttribute{
				MarkdownDescription: "Availability zone from the console, such as `S1` or `S2`. Required for `Private` and `Zonal VIP` subnets; omit for `Regional VIP` subnets. Changing it creates a new subnet.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"ipv4_address_space": schema.StringAttribute{
				MarkdownDescription: "IPv4 CIDR for the subnet, such as `10.1.14.0/24`. Changing it creates a new subnet.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"subnet_sub_role": schema.StringAttribute{
				MarkdownDescription: "Subnet role from the console. One of `Private`, `Zonal VIP`, or `Regional VIP`. Changing it creates a new subnet.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf(subnetSubRolePrivate, subnetSubRoleZonalVIP, subnetSubRoleRegionalVIP),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"region": schema.StringAttribute{
				MarkdownDescription: "Region returned after the subnet is created.",
				Computed:            true,
			},
			"labels": schema.ListAttribute{
				ElementType:         types.StringType,
				MarkdownDescription: "Optional labels. Sent when the subnet is created.",
				Optional:            true,
			},
			// Computed fields from API response
			"state": schema.StringAttribute{
				MarkdownDescription: "The current state of the subnet.",
				Computed:            true,
			},
			"ipv6_address_space": schema.StringAttribute{
				MarkdownDescription: "The IPv6 address space.",
				Computed:            true,
			},
			"created_by": schema.StringAttribute{
				MarkdownDescription: "The user who created the subnet.",
				Computed:            true,
			},
			"create_time": schema.StringAttribute{
				MarkdownDescription: "The creation time of the subnet.",
				Computed:            true,
			},
		},
		Blocks: map[string]schema.Block{
			"timeouts": timeouts.Block(ctx, timeouts.Opts{
				Create: true,
				Delete: true,
			}),
		},
	}
}

func (r *SubnetResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = client
}

func (r *SubnetResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data SubnetResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if data.SubnetSubRole.IsNull() || data.SubnetSubRole.IsUnknown() || data.AvailabilityZone.IsUnknown() {
		return
	}

	hasAZ := !data.AvailabilityZone.IsNull() && strings.TrimSpace(data.AvailabilityZone.ValueString()) != ""
	switch data.SubnetSubRole.ValueString() {
	case subnetSubRoleRegionalVIP:
		if hasAZ {
			resp.Diagnostics.AddAttributeError(
				path.Root("availability_zone"),
				"Availability Zone Not Allowed for Regional VIP",
				"Omit availability_zone when subnet_sub_role is \"Regional VIP\". Regional VIP subnets span the provider region.",
			)
		}
	case subnetSubRolePrivate, subnetSubRoleZonalVIP:
		if !hasAZ {
			resp.Diagnostics.AddAttributeError(
				path.Root("availability_zone"),
				"Missing Availability Zone",
				"availability_zone is required when subnet_sub_role is \"Private\" or \"Zonal VIP\".",
			)
		}
	}
}

func (r *SubnetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data SubnetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get create timeout (default: 10 minutes)
	createTimeout, diags := data.Timeouts.Create(ctx, 10*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Convert labels list to string slice
	var labels []string
	if !data.Labels.IsNull() {
		resp.Diagnostics.Append(data.Labels.ElementsAs(ctx, &labels, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	if data.SubnetSubRole.ValueString() == subnetSubRoleRegionalVIP && strings.TrimSpace(r.client.Region) == "" {
		resp.Diagnostics.AddError(
			"Missing region",
			"Set the provider region (such as \"south\" or \"north\") when creating a Regional VIP subnet.",
		)
		return
	}

	createReq := buildCreateSubnetRequest(data, labels, r.client.Region)

	networkID, networkDiags := r.resolveVPCID(ctx, data.VPCName.ValueString())
	resp.Diagnostics.Append(networkDiags...)
	if resp.Diagnostics.HasError() {
		return
	}

	subnet, err := r.client.CreateSubnetWithTimeout(ctx, networkID, createReq, createTimeout)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create subnet, got error: %s", err))
		return
	}

	// Update the model with the created subnet data
	mapSubnetToModel(ctx, subnet, &data, &resp.Diagnostics)

	tflog.Trace(ctx, "created a subnet resource")

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SubnetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data SubnetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	networkID, networkDiags := r.resolveVPCID(ctx, data.VPCName.ValueString())
	resp.Diagnostics.Append(networkDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	subnetID := data.ID.ValueString()

	subnet, err := r.client.GetSubnet(ctx, networkID, subnetID)
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read subnet, got error: %s", err))
		return
	}

	// Update the model with the current subnet data
	mapSubnetToModel(ctx, subnet, &data, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SubnetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data SubnetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	updateReq := &models.UpdateSubnetRequest{
		Description: data.Description.ValueString(),
	}

	networkID, networkDiags := r.resolveVPCID(ctx, data.VPCName.ValueString())
	resp.Diagnostics.Append(networkDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	subnetID := data.ID.ValueString()

	subnet, err := r.client.UpdateSubnet(ctx, networkID, subnetID, updateReq)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update subnet, got error: %s", err))
		return
	}

	// Update the model with the updated subnet data
	mapSubnetToModel(ctx, subnet, &data, &resp.Diagnostics)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SubnetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data SubnetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Get delete timeout (default: 10 minutes)
	deleteTimeout, diags := data.Timeouts.Delete(ctx, 10*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	networkID, networkDiags := r.resolveVPCID(ctx, data.VPCName.ValueString())
	resp.Diagnostics.Append(networkDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	subnetID := data.ID.ValueString()

	err := r.client.DeleteSubnetWithTimeout(ctx, networkID, subnetID, deleteTimeout)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete subnet, got error: %s", err))
		return
	}
}

func (r *SubnetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Import ID format: vpc_name/subnet_id
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf("Expected import ID format: vpc_name/subnet_id, got: %s", req.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("vpc_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func (r *SubnetResource) resolveVPCID(ctx context.Context, vpcName string) (string, diag.Diagnostics) {
	var diags diag.Diagnostics
	networkID, err := r.client.ResolveVPCID(ctx, vpcName)
	if err != nil {
		diags.AddError("VPC Resolution Error", fmt.Sprintf("Unable to resolve VPC name %q: %s", vpcName, err))
		return "", diags
	}
	return networkID, diags
}

// mapSubnetToModel maps the API subnet response to the Terraform model
func mapSubnetToModel(ctx context.Context, subnet *models.Subnet, data *SubnetResourceModel, diags *diag.Diagnostics) {
	data.ID = types.StringValue(subnet.SubnetID)
	data.Name = types.StringValue(subnet.Name)
	if subnet.Description != "" {
		data.Description = types.StringValue(subnet.Description)
	} else if data.Description.IsNull() {
		data.Description = types.StringNull()
	}
	if subnet.AvailabilityZone != "" {
		data.AvailabilityZone = types.StringValue(subnet.AvailabilityZone)
	} else {
		data.AvailabilityZone = types.StringNull()
	}
	data.IPv4AddressSpace = types.StringValue(subnet.IPv4AddressSpace)
	data.SubnetSubRole = types.StringValue(terraformSubnetSubRole(subnet.SubnetSubRole, subnet.AvailabilityZone))
	data.Region = types.StringValue(subnet.Region)
	// Computed fields
	data.State = types.StringValue(subnet.State)
	data.IPv6AddressSpace = types.StringValue(subnet.IPv6AddressSpace)
	data.CreatedBy = types.StringValue(subnet.CreatedBy)
	data.CreateTime = types.StringValue(subnet.CreateTime)

	// Convert Labels slice to Terraform list
	if len(subnet.Labels) > 0 {
		labelsValue, d := types.ListValueFrom(ctx, types.StringType, subnet.Labels)
		diags.Append(d...)
		data.Labels = labelsValue
	} else {
		data.Labels = types.ListNull(types.StringType)
	}
}

func buildCreateSubnetRequest(data SubnetResourceModel, labels []string, region string) *models.CreateSubnetRequest {
	role := data.SubnetSubRole.ValueString()
	req := &models.CreateSubnetRequest{
		Name:             data.Name.ValueString(),
		Description:      data.Description.ValueString(),
		IPv4AddressSpace: data.IPv4AddressSpace.ValueString(),
		SubnetSubRole:    apiSubnetSubRole(role),
		Labels:           labels,
	}
	if role == subnetSubRoleRegionalVIP {
		isOnboarded := true
		req.SubnetRole = "Tenant"
		req.DeploymentType = "Dynamic"
		req.IsOnboarded = &isOnboarded
		req.Region = strings.TrimSpace(region)
	} else {
		req.AvailabilityZone = data.AvailabilityZone.ValueString()
	}
	return req
}

func apiSubnetSubRole(tfRole string) string {
	switch tfRole {
	case subnetSubRolePrivate:
		return apiSubnetSubRolePrivate
	case subnetSubRoleZonalVIP:
		return apiSubnetSubRoleZonalVIP
	case subnetSubRoleRegionalVIP:
		return apiSubnetSubRoleRegionalVIP
	default:
		return tfRole
	}
}

func terraformSubnetSubRole(apiRole, az string) string {
	trimmed := strings.TrimSpace(apiRole)
	switch {
	case strings.EqualFold(trimmed, apiSubnetSubRolePrivate):
		return subnetSubRolePrivate
	case strings.EqualFold(trimmed, apiSubnetSubRoleRegionalVIP), strings.EqualFold(trimmed, subnetSubRoleRegionalVIP):
		return subnetSubRoleRegionalVIP
	case strings.EqualFold(trimmed, apiSubnetSubRoleZonalVIP), strings.EqualFold(trimmed, subnetSubRoleZonalVIP):
		if strings.TrimSpace(az) == "" {
			return subnetSubRoleRegionalVIP
		}
		return subnetSubRoleZonalVIP
	default:
		return trimmed
	}
}
