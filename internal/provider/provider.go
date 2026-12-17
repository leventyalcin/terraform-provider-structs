package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var (
	_ provider.Provider              = &StructsProvider{}
	_ provider.ProviderWithFunctions = &StructsProvider{}
)

type StructsProvider struct {
	version string
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &StructsProvider{version: version}
	}
}

func (p *StructsProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "structs"
	resp.Version = p.version
}

func (p *StructsProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{}
}

func (p *StructsProvider) Configure(_ context.Context, _ provider.ConfigureRequest, _ *provider.ConfigureResponse) {
}

func (p *StructsProvider) Resources(_ context.Context) []func() resource.Resource {
	return nil
}

func (p *StructsProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return nil
}

func (p *StructsProvider) Functions(_ context.Context) []func() function.Function {
	return providerFunctions()
}
