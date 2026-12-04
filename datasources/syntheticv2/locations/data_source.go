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

	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider/config"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider/logging"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"
)

func DataSource() *schema.Resource {
	s := locationSchema()
	s["id"].Optional = true
	s["id"].ExactlyOneOf = []string{"id", "name"}
	s["id"].Description = "The Dynatrace Location ID. Exactly one of `id` or `name` must be specified"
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
func DataSourceReadWithClient(ctx context.Context, d *schema.ResourceData, client LocationsClient) diag.Diagnostics {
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
		switch len(ids) {
		case 0:
			return diag.Errorf("no synthetic location found with name %q", name)
		case 1:
			id = ids[0]
		default:
			return diag.Errorf("found %d synthetic locations named %q (ids: %s); use id instead", len(ids), name, strings.Join(ids, ", "))
		}
	}

	properties, err := getLocation(ctx, client, id)
	if err != nil {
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
