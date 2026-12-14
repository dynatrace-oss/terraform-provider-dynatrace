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

package nodes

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
		Description: "Retrieves all synthetic nodes.",
		ReadContext: logging.EnableDSCtx(DataSourceMultipleRead),
		Schema: map[string]*schema.Schema{
			"nodes": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "All synthetic nodes",
				Elem:        &schema.Resource{Schema: nodeSchema()},
			},
		},
	}
}

func nodeSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"active_gate_version": {
			Type:        schema.TypeString,
			Description: "The version of the ActiveGate",
			Computed:    true,
		},
		"auto_update_enabled": {
			Type:        schema.TypeBool,
			Description: "The ActiveGate has the auto update option enabled (`true`) or not (`false`)",
			Computed:    true,
		},
		"browser_monitors_enabled": {
			Type:        schema.TypeBool,
			Description: "The synthetic node is able to execute browser monitors (`true`) or not (`false`)",
			Computed:    true,
		},
		"capabilities": {
			Type:        schema.TypeSet,
			Description: "The capabilities of the synthetic node",
			Computed:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"health_check_status": {
			Type:        schema.TypeString,
			Description: "The health check status of the synthetic node",
			Computed:    true,
		},
		"hostname": {
			Type:        schema.TypeString,
			Description: "The hostname of the synthetic node",
			Computed:    true,
		},
		"id": {
			Type:        schema.TypeString,
			Description: "The ID of the synthetic node",
			Computed:    true,
		},
		"ips": {
			Type:        schema.TypeSet,
			Description: "The IP addresses of the synthetic node",
			Computed:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"one_agent_routing_enabled": {
			Type:        schema.TypeBool,
			Description: "The ActiveGate has OneAgent routing enabled (`true`) or not (`false`)",
			Computed:    true,
		},
		"operating_system": {
			Type:        schema.TypeString,
			Description: "The ActiveGate's host operating system",
			Computed:    true,
		},
		"player_version": {
			Type:        schema.TypeString,
			Description: "The version of the synthetic player",
			Computed:    true,
		},
		"status": {
			Type:        schema.TypeString,
			Description: "The status of the synthetic node",
			Computed:    true,
		},
		"version": {
			Type:        schema.TypeString,
			Description: "The version of the synthetic node",
			Computed:    true,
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
func DataSourceMultipleReadWithClient(ctx context.Context, d *schema.ResourceData, client NodesClient) diag.Diagnostics {
	listed, err := listNodes(ctx, client)
	if err != nil {
		return diag.FromErr(err)
	}

	nodes := make([]any, 0, len(listed))
	for _, n := range listed {
		properties := hcl.Properties{}
		if err := n.MarshalHCL(properties); err != nil {
			return diag.FromErr(err)
		}
		nodes = append(nodes, properties)
	}

	if err := d.Set("nodes", nodes); err != nil {
		return diag.FromErr(err)
	}
	d.SetId("synthetic-v2-nodes")
	return diag.Diagnostics{}
}
