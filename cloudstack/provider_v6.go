// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package cloudstack

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/providervalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CloudstackProvider struct{}

type CloudstackProviderModel struct {
	CA          types.String `tfsdk:"ca_cert_file"`
	Insecure    types.Bool   `tfsdk:"insecure_skip_verify"`
	ApiUrl      types.String `tfsdk:"api_url"`
	ApiKey      types.String `tfsdk:"api_key"`
	SecretKey   types.String `tfsdk:"secret_key"`
	Config      types.String `tfsdk:"config"`
	Profile     types.String `tfsdk:"profile"`
	HttpGetOnly types.Bool   `tfsdk:"http_get_only"`
	Timeout     types.Int64  `tfsdk:"timeout"`
}

var _ provider.Provider = (*CloudstackProvider)(nil)

func New() provider.Provider {
	return &CloudstackProvider{}
}

func (p *CloudstackProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "cloudstack"
}

func (p *CloudstackProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"ca_cert_file":         schema.StringAttribute{Optional: true},
			"insecure_skip_verify": schema.BoolAttribute{Optional: true},
			"api_url": schema.StringAttribute{
				Optional: true,
			},
			"api_key": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
			},
			"secret_key": schema.StringAttribute{
				Optional:  true,
				Sensitive: true,
			},
			"config": schema.StringAttribute{
				Optional: true,
			},
			"profile": schema.StringAttribute{
				Optional: true,
			},
			"http_get_only": schema.BoolAttribute{
				Optional: true,
			},
			"timeout": schema.Int64Attribute{
				Optional: true,
			},
		},
	}
}

func (p *CloudstackProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data CloudstackProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	s := providerSettings{
		url:      data.ApiUrl.ValueString(),
		key:      data.ApiKey.ValueString(),
		secret:   data.SecretKey.ValueString(),
		file:     data.Config.ValueString(),
		profile:  data.Profile.ValueString(),
		ca:       data.CA.ValueString(),
		getOnly:  data.HttpGetOnly.ValueBoolPointer(),
		timeout:  data.Timeout.ValueInt64Pointer(),
		insecure: data.Insecure.ValueBoolPointer(),
	}
	client, err := s.client()
	if err != nil {
		resp.Diagnostics.AddError("Invalid ABLESTACK Mold configuration", err.Error())
		return
	}
	resp.ResourceData = client
	resp.DataSourceData = client
}

func (p *CloudstackProvider) ConfigValidators(ctx context.Context) []provider.ConfigValidator {
	return []provider.ConfigValidator{
		providervalidator.Conflicting(
			path.MatchRoot("api_url"),
			path.MatchRoot("config"),
		),
		providervalidator.Conflicting(
			path.MatchRoot("api_url"),
			path.MatchRoot("profile"),
		),
		providervalidator.Conflicting(
			path.MatchRoot("api_key"),
			path.MatchRoot("config"),
		),
		providervalidator.Conflicting(
			path.MatchRoot("api_key"),
			path.MatchRoot("profile"),
		),
		providervalidator.Conflicting(
			path.MatchRoot("secret_key"),
			path.MatchRoot("config"),
		),
		providervalidator.Conflicting(
			path.MatchRoot("secret_key"),
			path.MatchRoot("profile"),
		),
	}
}

func (p *CloudstackProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewserviceOfferingUnconstrainedResource,
		NewserviceOfferingConstrainedResource,
		NewserviceOfferingFixedResource,
	}
}

func (p *CloudstackProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}
