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
	"fmt"
	"strings"

	location "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/location/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider/config"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider/logging"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	coreapi "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"
)

func DataSource() *schema.Resource {
	s := hcl.SetComputedSchema(new(location.PrivateSyntheticLocation).Schema())

	// add the fields only public locations have
	s["browser_type"] = &schema.Schema{
		Type:        schema.TypeString,
		Description: "Public location property. The type of the browser the location is using to execute browser monitors",
		Computed:    true,
	}
	s["browser_version"] = &schema.Schema{
		Type:        schema.TypeString,
		Description: "Public location property. The version of the browser the location is using to execute browser monitors",
		Computed:    true,
	}
	s["capabilities"] = &schema.Schema{
		Type:        schema.TypeList,
		Description: "Public location property. A list of location capabilities",
		Computed:    true,
		Elem:        &schema.Schema{Type: schema.TypeString},
	}
	s["cloud_platform"] = &schema.Schema{
		Type:        schema.TypeString,
		Description: "Public location property. The cloud provider where the location is hosted. Possible values: `ALIBABA`, `AMAZON_EC2`, `AZURE`, `DYNATRACE_CLOUD`, `GOOGLE_CLOUD`, `INTEROUTE`, `OTHER`, `UNDEFINED`",
		Computed:    true,
	}
	s["ips"] = &schema.Schema{
		Type:        schema.TypeList,
		Description: "Public location property. The list of IP addresses assigned to the location",
		Computed:    true,
		Elem:        &schema.Schema{Type: schema.TypeString},
	}
	s["stage"] = &schema.Schema{
		Type:        schema.TypeString,
		Description: "Public location property. The stage of the location. Possible values: `BETA`, `COMING_SOON`, `DELETED`, `GA`",
		Computed:    true,
	}

	// type is normally not exposed
	s["type"] = &schema.Schema{
		Type:        schema.TypeString,
		Description: "The type of the location. Possible values: `CLUSTER`, `PRIVATE`, `PUBLIC`",
		Computed:    true,
	}

	// customize the ID and name fields for the data source
	s["id"] = &schema.Schema{
		Type:         schema.TypeString,
		Description:  "The Dynatrace Location ID. Exactly one of `id` or `name` must be specified",
		Computed:     true,
		Optional:     true,
		ExactlyOneOf: []string{"id", "name"},
	}

	s["name"].Optional = true
	s["name"].ExactlyOneOf = []string{"id", "name"}
	s["name"].Description = "The name of the location, matched exactly. Exactly one of `id` or `name` must be specified"

	return &schema.Resource{
		Description: "Retrieves a single public or private synthetic location by ID or name.",
		ReadContext: logging.EnableDSCtx(DataSourceRead),
		Schema:      s,
	}
}

func DataSourceRead(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	clientSet, err := config.ClientSet(m, config.CredValPlatform)
	if err != nil {
		return diag.FromErr(err)
	}
	platformClient, err := clientSet.PlatformClient()
	if err != nil {
		return diag.FromErr(err)
	}
	return DataSourceReadWithClient(ctx, d, synthetic.NewClient(platformClient))
}

// DataSourceReadWithClient reads the data source using the given client.
func DataSourceReadWithClient(ctx context.Context, d *schema.ResourceData, client locationsClient) diag.Diagnostics {
	id := d.Get("id").(string)
	if id == "" {
		name := d.Get("name").(string)
		summaries, err := listLocations(ctx, client, synthetic.ListLocationsOptions{})
		if err != nil {
			return diag.FromErr(err)
		}

		var ids []string
		for _, summary := range summaries {
			if summary.Name == name {
				ids = append(ids, summary.ID)
			}
		}

		if len(ids) == 0 {
			d.SetId("")
			return diag.Diagnostics{}
		}

		if len(ids) > 1 {
			return diag.Errorf("found %d synthetic locations named %q (ids: %s); use id instead", len(ids), name, strings.Join(ids, ", "))
		}

		id = ids[0]
	}

	detail, err := getLocation(ctx, client, id)
	if err != nil {
		if coreapi.IsNotFoundError(err) {
			d.SetId("")
			return diag.Diagnostics{}
		}
		return diag.FromErr(err)
	}

	properties := hcl.Properties{}
	if err := detail.MarshalHCL(properties); err != nil {
		return diag.FromErr(err)
	}

	delete(properties, "id")
	for k, v := range properties {
		if err := d.Set(k, v); err != nil {
			return diag.FromErr(fmt.Errorf("failed to set %q: %w", k, err))
		}
	}
	d.SetId(id)
	return diag.Diagnostics{}
}
