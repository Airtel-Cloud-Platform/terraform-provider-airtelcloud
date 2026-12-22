package provider

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/client"
)

const (
	defaultAPIEndpoint = "https://iam-dev.cloud.airtel.in:8081/cmp-api"
	defaultSTSEndpoint = "https://cloud-console-iam-qa.apps.n1cs1ocp-prod-01.airteluat.cloud/iam-qa/iam/role/AssumeRoleWithAccessKey/?api-version=2026-06-02"
)

// Ensure AirtelCloudProvider satisfies various provider interfaces.
var _ provider.Provider = &AirtelCloudProvider{}

// AirtelCloudProvider defines the provider implementation.
type AirtelCloudProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// AirtelCloudProviderModel describes the provider data model.
type AirtelCloudProviderModel struct {
	APIEndpoint          types.String `tfsdk:"api_endpoint"`
	APIKey               types.String `tfsdk:"api_key"`
	APISecret            types.String `tfsdk:"api_secret"`
	Region               types.String `tfsdk:"region"`
	Organization         types.String `tfsdk:"organization"`
	ProjectName          types.String `tfsdk:"project_name"`
	SubnetID             types.String `tfsdk:"subnet_id"`
	STSEndpoint          types.String `tfsdk:"sts_endpoint"`
	RoleACR              types.String `tfsdk:"role_acr"`
	SessionToken         types.String `tfsdk:"session_token"`
	CredentialExpiration types.String `tfsdk:"credential_expiration"`
	CellID               types.String `tfsdk:"cell_id"`
	AuthRegion           types.String `tfsdk:"auth_region"`
	AuthService          types.String `tfsdk:"auth_service"`
	AllowHTTP            types.Bool   `tfsdk:"allow_http"`
	InsecureSkipVerify   types.Bool   `tfsdk:"insecure_skip_verify"`
}

func (p *AirtelCloudProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "airtelcloud"
	resp.Version = p.version
}

func (p *AirtelCloudProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"api_endpoint": schema.StringAttribute{
				MarkdownDescription: "Airtel Cloud IAM API gateway endpoint URL. Defaults to `https://iam-dev.cloud.airtel.in:8081/cmp-api`. Can also be set via `AIRTEL_API_ENDPOINT`.",
				Optional:            true,
			},
			"api_key": schema.StringAttribute{
				MarkdownDescription: "Cloud IAM long-term access key (with `role_acr`, default STS AssumeRole mode) or temporary STS `access_key_id` (with `session_token`). Can also be set via `AIRTEL_API_KEY`.",
				Sensitive:           true,
				Optional:            true,
			},
			"api_secret": schema.StringAttribute{
				MarkdownDescription: "Cloud IAM long-term secret key (with `role_acr`, default STS AssumeRole mode) or temporary STS `secret_access_key` (with `session_token`). Can also be set via `AIRTEL_API_SECRET`.",
				Sensitive:           true,
				Optional:            true,
			},
			"region": schema.StringAttribute{
				MarkdownDescription: "Airtel Cloud region. Can also be set via `AIRTEL_REGION`.",
				Optional:            true,
			},
			"organization": schema.StringAttribute{
				MarkdownDescription: "Organization name or domain for Airtel Cloud. Can also be set via `AIRTEL_ORGANIZATION`.",
				Optional:            true,
			},
			"project_name": schema.StringAttribute{
				MarkdownDescription: "Project name for Airtel Cloud API calls. Can also be set via `AIRTEL_PROJECT_NAME`.",
				Optional:            true,
			},
			"subnet_id": schema.StringAttribute{
				MarkdownDescription: "Default subnet ID used for volume API provider lookup. Can also be set via `AIRTEL_SUBNET_ID`.",
				Optional:            true,
			},
			"sts_endpoint": schema.StringAttribute{
				MarkdownDescription: "Cloud IAM STS `AssumeRoleWithAccessKey` endpoint URL. Defaults to `https://cloud-console-iam-qa.apps.n1cs1ocp-prod-01.airteluat.cloud/iam-qa/iam/role/AssumeRoleWithAccessKey/?api-version=2026-06-02` in STS AssumeRole mode. Can also be set via `AIRTEL_STS_ENDPOINT`.",
				Optional:            true,
			},
			"role_acr": schema.StringAttribute{
				MarkdownDescription: "Cloud IAM role ACR to assume via STS (required for the default STS AssumeRole mode unless authenticating with a direct STS `session_token`). Can also be set via `AIRTEL_ROLE_ACR`.",
				Optional:            true,
			},
			"session_token": schema.StringAttribute{
				MarkdownDescription: "Temporary Cloud IAM STS session token (direct STS mode when `role_acr` is omitted, or optional parent session token when assuming a role). Can also be set via `AIRTEL_SESSION_TOKEN`.",
				Sensitive:           true,
				Optional:            true,
			},
			"credential_expiration": schema.StringAttribute{
				MarkdownDescription: "Optional RFC3339 UTC expiration timestamp for pre-issued direct STS credentials (e.g. `2026-11-06T18:00:00Z`). Can also be set via `AIRTEL_CREDENTIAL_EXPIRATION`.",
				Sensitive:           true,
				Optional:            true,
			},
			"cell_id": schema.StringAttribute{
				MarkdownDescription: "Cell ID sent in the `Cellid` header when using Cloud IAM authentication. Defaults to `project_name` when omitted. Can also be set via `AIRTEL_CELL_ID`.",
				Optional:            true,
			},
			"auth_region": schema.StringAttribute{
				MarkdownDescription: "APC SigV4 signing scope region for Cloud IAM authentication. Defaults to `us-east-1`. Can also be set via `AIRTEL_AUTH_REGION`.",
				Optional:            true,
			},
			"auth_service": schema.StringAttribute{
				MarkdownDescription: "APC SigV4 signing service name for Cloud IAM authentication (e.g. `cmp-api`, `iam`, `orgs`). Defaults to `cmp-api`. Can also be set via `AIRTEL_AUTH_SERVICE`.",
				Optional:            true,
			},
			"allow_http": schema.BoolAttribute{
				MarkdownDescription: "Allow plain HTTP endpoints for Cloud IAM authentication on trusted QA networks only. Defaults to `false`. Can also be set via `AIRTEL_ALLOW_HTTP`.",
				Optional:            true,
			},
			"insecure_skip_verify": schema.BoolAttribute{
				MarkdownDescription: "Skip TLS certificate verification for Cloud IAM authentication on QA endpoints only. Defaults to `false`. Can also be set via `AIRTEL_INSECURE_SKIP_VERIFY`.",
				Optional:            true,
			},
		},
	}
}

func (p *AirtelCloudProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data AirtelCloudProviderModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Configuration values are now available.
	// Each value falls back to an environment variable if not set in config.
	apiEndpoint := stringValueOrEnv(data.APIEndpoint, "AIRTEL_API_ENDPOINT", defaultAPIEndpoint)
	region := stringValueOrEnv(data.Region, "AIRTEL_REGION", "south")
	organization := stringValueOrEnv(data.Organization, "AIRTEL_ORGANIZATION", "")
	projectName := stringValueOrEnv(data.ProjectName, "AIRTEL_PROJECT_NAME", "")
	subnetID := stringValueOrEnv(data.SubnetID, "AIRTEL_SUBNET_ID", "")

	stsEndpointExplicit := stringValueOrEnv(data.STSEndpoint, "AIRTEL_STS_ENDPOINT", "")
	roleACR := stringValueOrEnv(data.RoleACR, "AIRTEL_ROLE_ACR", "")
	sessionToken := stringValueOrEnv(data.SessionToken, "AIRTEL_SESSION_TOKEN", "")
	credExpirationStr := stringValueOrEnv(data.CredentialExpiration, "AIRTEL_CREDENTIAL_EXPIRATION", "")
	cellID := stringValueOrEnv(data.CellID, "AIRTEL_CELL_ID", "")
	authRegion := stringValueOrEnv(data.AuthRegion, "AIRTEL_AUTH_REGION", "")
	authService := stringValueOrEnv(data.AuthService, "AIRTEL_AUTH_SERVICE", "")

	allowHTTP, err := boolValueOrEnv(data.AllowHTTP, "AIRTEL_ALLOW_HTTP", false)
	if err != nil {
		resp.Diagnostics.AddError("Invalid allow_http Value", err.Error())
	}
	insecureSkipVerify, err := boolValueOrEnv(data.InsecureSkipVerify, "AIRTEL_INSECURE_SKIP_VERIFY", false)
	if err != nil {
		resp.Diagnostics.AddError("Invalid insecure_skip_verify Value", err.Error())
	}

	apiKey := stringValueOrEnv(data.APIKey, "AIRTEL_API_KEY", "")
	if apiKey == "" {
		resp.Diagnostics.AddError(
			"Missing Airtel Cloud API Key",
			"The provider requires an API key. Set it in the provider configuration or via the AIRTEL_API_KEY environment variable.",
		)
	}

	apiSecret := stringValueOrEnv(data.APISecret, "AIRTEL_API_SECRET", "")
	if apiSecret == "" {
		resp.Diagnostics.AddError(
			"Missing Airtel Cloud API Secret",
			"The provider requires an API secret. Set it in the provider configuration or via the AIRTEL_API_SECRET environment variable.",
		)
	}

	var stsEndpoint string
	var authMode string
	switch {
	case roleACR != "":
		authMode = "iam-sts-assume-role"
		stsEndpoint = stsEndpointExplicit
		if stsEndpoint == "" {
			stsEndpoint = defaultSTSEndpoint
		}
	case stsEndpointExplicit != "":
		resp.Diagnostics.AddError(
			"Missing Cloud IAM Role ACR",
			"role_acr (AIRTEL_ROLE_ACR) must be set when sts_endpoint (AIRTEL_STS_ENDPOINT) is configured for Cloud IAM STS AssumeRole authentication.",
		)
	case sessionToken != "":
		authMode = "iam-sts-direct"
	default:
		resp.Diagnostics.AddError(
			"Missing Cloud IAM Role ACR",
			"Cloud IAM authentication is required. Set role_acr (AIRTEL_ROLE_ACR) to authenticate via STS AssumeRole (default STS endpoint: "+defaultSTSEndpoint+"), or set session_token (AIRTEL_SESSION_TOKEN) for pre-issued temporary STS credentials.",
		)
	}

	var credExpiration time.Time
	if credExpirationStr != "" {
		if authMode != "iam-sts-direct" {
			resp.Diagnostics.AddError(
				"Invalid credential_expiration Configuration",
				"credential_expiration is only valid when authenticating with a direct STS session_token without role_acr/sts_endpoint.",
			)
		} else {
			parsed, parseErr := time.Parse(time.RFC3339, credExpirationStr)
			if parseErr != nil {
				resp.Diagnostics.AddError(
					"Invalid credential_expiration Format",
					fmt.Sprintf("credential_expiration must be an RFC3339 timestamp (e.g. 2026-11-06T18:00:00Z): %v", parseErr),
				)
			} else {
				credExpiration = parsed
			}
		}
	}

	if resp.Diagnostics.HasError() {
		return
	}

	iamCfg := &client.IAMAuthConfig{
		STSEndpoint:          stsEndpoint,
		RoleACR:              roleACR,
		SessionToken:         sessionToken,
		CredentialExpiration: credExpiration,
		AuthRegion:           authRegion,
		AuthService:          authService,
		CellID:               cellID,
		AllowHTTP:            allowHTTP,
		InsecureSkipVerify:   insecureSkipVerify,
	}
	if allowHTTP {
		tflog.Warn(ctx, "Cloud IAM allow_http is enabled; credentials may be exposed in transit (trusted QA only)")
	}
	if insecureSkipVerify {
		tflog.Warn(ctx, "Cloud IAM insecure_skip_verify is enabled; TLS certificate verification is disabled (QA only)")
	}

	c, err := client.NewClientWithIAM(apiEndpoint, apiKey, apiSecret, region, organization, projectName, subnetID, iamCfg)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Airtel Cloud API Client",
			"An unexpected error occurred when creating the Airtel Cloud API client. "+
				"If the error is not clear, please contact the provider developers.\n\n"+
				"Airtel Cloud Client Error: "+err.Error(),
		)
		return
	}

	resp.DataSourceData = c
	resp.ResourceData = c

	tflog.Info(ctx, "Configured Airtel Cloud client", map[string]any{
		"api_endpoint": apiEndpoint,
		"region":       region,
		"auth_mode":    authMode,
	})
}

func (p *AirtelCloudProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewVMResource,
		NewVolumeResource,
		NewVPCResource,
		NewSubnetResource,
		NewObjectStorageBucketResource,
		NewObjectStorageAccessKeyResource,
		NewFileStorageResource,
		NewFileStorageExportPathResource,
		NewDNSZoneResource,
		NewDNSRecordResource,
		NewSecurityGroupResource,
		NewSecurityGroupRuleResource,
		NewVPCPeeringResource,
		NewLBServiceResource,
		NewLBVipResource,
		NewLBCertificateResource,
		NewLBVirtualServerResource,
		NewComputeSnapshotResource,
		NewProtectionResource,
		NewProtectionPlanResource,
		NewBaremetalResource,
		NewBaremetalStorageResource,
		NewPublicIPResource,
		NewPublicIPAttachmentResource,
		NewPublicIPPolicyRuleResource,
		NewPostgresResource,
		NewMSSQLResource,
		NewMariaDBResource,
		NewAlertResource,
		NewKubernetesResource,
		NewASGResource,
	}
}

func (p *AirtelCloudProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		// Data sources will be implemented later
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &AirtelCloudProvider{
			version: version,
		}
	}
}

// stringValueOrEnv returns the Terraform config value if set, otherwise falls back
// to the named environment variable, and finally to the provided default.
func stringValueOrEnv(val types.String, envVar, defaultVal string) string {
	if !val.IsNull() && !val.IsUnknown() {
		return val.ValueString()
	}
	if v := os.Getenv(envVar); v != "" {
		return v
	}
	return defaultVal
}

// boolValueOrEnv returns the Terraform config bool value if set, otherwise falls
// back to parsing the named environment variable, and finally to defaultVal.
func boolValueOrEnv(val types.Bool, envVar string, defaultVal bool) (bool, error) {
	if !val.IsNull() && !val.IsUnknown() {
		return val.ValueBool(), nil
	}
	if v := os.Getenv(envVar); v != "" {
		parsed, err := strconv.ParseBool(v)
		if err != nil {
			return false, fmt.Errorf("environment variable %s=%q is not a valid boolean: %w", envVar, v, err)
		}
		return parsed, nil
	}
	return defaultVal, nil
}
