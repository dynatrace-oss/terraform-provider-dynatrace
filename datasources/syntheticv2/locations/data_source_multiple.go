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
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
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
				Elem:        &schema.Resource{Schema: locationCollectionElementSchema()},
			},
		},
	}
}

func locationCollectionElementSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"capabilities": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "The capabilities of the location",
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"cloud_platform": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The cloud provider where the location is hosted. Possible values: `ALIBABA`, `AMAZON_EC2`, `AZURE`, `DYNATRACE_CLOUD`, `GOOGLE_CLOUD`, `INTEROUTE`, `OTHER`, `UNDEFINED`",
		},
		"deployment_type": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The deployment type of the location. Possible values: `KUBERNETES`, `OPENSHIFT`, `STANDARD`, `UNKNOWN`",
		},
		"geo_city": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The city of the location",
		},
		"geo_continent": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The continent of the location",
		},
		"geo_country": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The country of the location",
		},
		"geo_latitude": {
			Type:        schema.TypeFloat,
			Computed:    true,
			Description: "The latitude of the location in DDD.dddd format",
		},
		"geo_location_id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The Dynatrace GeoLocation ID of the location",
		},
		"geo_longitude": {
			Type:        schema.TypeFloat,
			Computed:    true,
			Description: "The longitude of the location in DDD.dddd format",
		},
		"id": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The Dynatrace entity ID of the location",
		},
		"ips": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "The IP addresses assigned to the location",
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"last_modification_time_millis": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "The time of the last modification of the location, in milliseconds since the epoch",
		},
		"name": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The name of the location",
		},
		"nodes": {
			Type:        schema.TypeList,
			Computed:    true,
			Description: "The IDs of the synthetic nodes assigned to the location",
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"stage": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The release stage of the location. Possible values: `BETA`, `COMING_SOON`, `DELETED`, `GA`",
		},
		"status": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The status of the location. Possible values: `DISABLED`, `ENABLED`, `HIDDEN`",
		},
		"type": {
			Type:        schema.TypeString,
			Computed:    true,
			Description: "The type of the location. Possible values: `CLUSTER`, `PRIVATE`, `PUBLIC`",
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
func DataSourceMultipleReadWithClient(ctx context.Context, d *schema.ResourceData, client locationsClient) diag.Diagnostics {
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
		properties := hcl.Properties{}
		if err := summary.MarshalHCL(properties); err != nil {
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
