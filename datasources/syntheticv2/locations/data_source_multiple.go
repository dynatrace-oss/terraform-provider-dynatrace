/**
* @license
* Copyright 2026 Dynatrace LLC
*
* Licensed under the Apache License, Version 2.0 (the "License");
* you may not use this file except in compliance with the License.
* You may obtain a copy of the License at
*
*     http://www.apache.org/licenses/LICENSE-2.0
*
* Unless required by applicable law or agreed to in writing, software
* distributed under the License is distributed on an "AS IS" BASIS,
* WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
* See the License for the specific language governing permissions and
* limitations under the License.
 */

package locations

import (
	"context"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider/config"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider/logging"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"
)

func DataSourceMultiple() *schema.Resource {
	return &schema.Resource{
		Description: "Retrieves public and private synthetic locations, optionally filtered by cloud platform, type, capability and name.",
		ReadContext: logging.EnableDSCtx(DataSourceMultipleRead),
		Schema: map[string]*schema.Schema{
			"cloud_platform": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Only locations hosted on this cloud platform are returned. Possible values: `AWS`, `AZURE`, `ALIBABA`, `GOOGLE_CLOUD`, `OTHER`. If not specified, all cloud platforms match",
			},
			"type": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Only locations of this type are returned. Possible values: `PUBLIC`, `PRIVATE`. If not specified, all types match",
			},
			"capability": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Only locations supporting this capability are returned. Possible values: `BROWSER`, `HTTP`, `HTTP_HIGH_RESOURCE`, `ICMP`, `TCP`, `DNS`. If not specified, all capabilities match",
			},
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Only locations with exactly this name are returned. If not specified, all names match",
			},
			"locations": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "The locations matching the filters",
				Elem:        &schema.Resource{Schema: locationSchema()},
			},
		},
	}
}

func DataSourceMultipleRead(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	clientSet, err := config.ClientSet(m, config.CredValPlatform)
	if err != nil {
		return diag.FromErr(err)
	}
	platformClient, err := clientSet.PlatformClient()
	if err != nil {
		return diag.FromErr(err)
	}
	return DataSourceMultipleReadWithClient(ctx, d, synthetic.NewClient(platformClient))
}

// DataSourceMultipleReadWithClient reads the data source using the given client.
func DataSourceMultipleReadWithClient(ctx context.Context, d *schema.ResourceData, client LocationsClient) diag.Diagnostics {
	summaries, err := listLocations(ctx, client, synthetic.ListLocationsOptions{
		CloudPlatform: d.Get("cloud_platform").(string),
		Type:          d.Get("type").(string),
		Capability:    d.Get("capability").(string),
	})
	if err != nil {
		return diag.FromErr(err)
	}

	name := d.Get("name").(string)
	locations := make([]any, 0, len(summaries))
	for _, summary := range summaries {
		if name != "" && summary.Name != name {
			continue
		}
		properties, err := getLocation(ctx, client, summary.ID)
		if err != nil {
			return diag.FromErr(err)
		}
		locations = append(locations, properties)
	}

	if err := d.Set("locations", locations); err != nil {
		return diag.FromErr(err)
	}
	d.SetId("synthetic-v2-locations")
	return diag.Diagnostics{}
}
