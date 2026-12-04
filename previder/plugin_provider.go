package previder

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/previder/terraform-provider-previder/internal/kubernetes_cluster"
	"github.com/previder/terraform-provider-previder/internal/secure_vault"
	"github.com/previder/terraform-provider-previder/internal/staas_environment"
	"github.com/previder/terraform-provider-previder/internal/virtual_firewall"
	"github.com/previder/terraform-provider-previder/internal/virtual_network"
	"github.com/previder/terraform-provider-previder/internal/virtual_server"
)

type PreviderProvider struct{}

var _ provider.Provider = &PreviderProvider{}
var version = provider.MetadataResponse{Version: "not built yet"}

func NewPreviderProvider() provider.Provider {
	return &PreviderProvider{}
}

// Metadata should return the metadata for the provider, such as
// a type name and version data.
//
// Implementing the MetadataResponse.TypeName will populate the
// datasource.MetadataRequest.ProviderTypeName and
// resource.MetadataRequest.ProviderTypeName fields automatically.
func (p *PreviderProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "previder"
	resp.Version = version.Version
}

// Schema should return the schema for this provider.
func (p *PreviderProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The Previder provider is used to interact with resources in the Previder IaaS environment. " +
			"The provider needs to be configured with an API token that is provided by Previder.",
		Attributes: map[string]schema.Attribute{
			"token": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "API token for accessing resources in the Previder IaaS environment. Can also be set with the `PREVIDER_TOKEN` environment variable.",
			},
			"url": schema.StringAttribute{
				Optional:    true,
				Description: "The API endpoint URL. Can also be set with the `PREVIDER_URL` environment variable.",
			},
			"customer": schema.StringAttribute{
				Optional:    true,
				Description: "Object ID of a sub customer to perform actions in by default.",
			},
		},
	}
}

func (p *PreviderProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {

	var data Config

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	config := Config{
		Token:      data.Token,
		Url:        data.Url,
		CustomerId: data.CustomerId,
	}

	baseClient, err := config.Client()
	if err != nil {
		resp.Diagnostics.AddError("Error initialing Previder Provider", err.Error())
		return
	}
	resp.DataSourceData = baseClient
	resp.ResourceData = baseClient

	tflog.Info(ctx, "Previder Client configured", map[string]any{"url": config.Url.ValueString(), "customer": config.CustomerId.ValueString()})
	tflog.Info(ctx, "terraform-provider-previder info", map[string]any{"version": version.Version})
}

// DataSources returns a slice of functions to instantiate each DataSource
// implementation.
//
// The data source type name is determined by the DataSource implementing
// the Metadata method. All data sources must have unique names.
func (p *PreviderProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}

// Resources returns a slice of functions to instantiate each Resource
// implementation.
//
// The resource type name is determined by the Resource implementing
// the Metadata method. All resources must have unique names.
func (p *PreviderProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		virtual_server.NewResource,
		virtual_network.NewResource,
		virtual_firewall.NewResource,
		kubernetes_cluster.NewResource,
		secure_vault.NewResource,
		staas_environment.NewResource,
	}
}
