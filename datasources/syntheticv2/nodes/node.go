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
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	coreapi "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"
)

// NodesClient lists and gets synthetic nodes.
type NodesClient interface {
	ListNodes(ctx context.Context, opts synthetic.ListNodesOptions) (coreapi.ListResponse, error)
	GetNode(ctx context.Context, id string) (coreapi.Response, error)
}

// nodeSummary is the subset of a list element needed to identify a node.
type nodeSummary struct {
	ID string `json:"id"`
}

// node is a synthetic node as returned by GET /nodes/{id}.
type node struct {
	ID                     string   `json:"id"`
	Hostname               string   `json:"hostname"`
	IPs                    []string `json:"ips"`
	Version                string   `json:"version"`
	ActiveGateVersion      string   `json:"activeGateVersion"`
	PlayerVersion          string   `json:"playerVersion"`
	OperatingSystem        string   `json:"operatingSystem"`
	Status                 string   `json:"status"`
	HealthCheckStatus      string   `json:"healthCheckStatus"`
	BrowserType            string   `json:"browserType"`
	BrowserVersion         string   `json:"browserVersion"`
	Capabilities           []string `json:"capabilities"`
	AutoUpdateEnabled      bool     `json:"autoUpdateEnabled"`
	BrowserMonitorsEnabled bool     `json:"browserMonitorsEnabled"`
	OneAgentRoutingEnabled bool     `json:"oneAgentRoutingEnabled"`
}

func nodeSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"id": {
			Type:        schema.TypeString,
			Description: "The ID of the synthetic node, for use in `nodes` of `dynatrace_synthetic_v2_location`",
			Computed:    true,
		},
		"hostname": {
			Type:        schema.TypeString,
			Description: "The hostname of the synthetic node",
			Computed:    true,
		},
		"ips": {
			Type:        schema.TypeList,
			Description: "The IP addresses of the synthetic node",
			Computed:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		},
		"version": {
			Type:        schema.TypeString,
			Description: "The version of the synthetic node",
			Computed:    true,
		},
		"active_gate_version": {
			Type:        schema.TypeString,
			Description: "The version of the ActiveGate",
			Computed:    true,
		},
		"player_version": {
			Type:        schema.TypeString,
			Description: "The version of the synthetic player",
			Computed:    true,
		},
		"operating_system": {
			Type:        schema.TypeString,
			Description: "The ActiveGate's host operating system",
			Computed:    true,
		},
		"status": {
			Type:        schema.TypeString,
			Description: "The status of the synthetic node",
			Computed:    true,
		},
		"health_check_status": {
			Type:        schema.TypeString,
			Description: "The health check status of the synthetic node",
			Computed:    true,
		},
		"browser_type": {
			Type:        schema.TypeString,
			Description: "The browser type",
			Computed:    true,
		},
		"browser_version": {
			Type:        schema.TypeString,
			Description: "The browser version",
			Computed:    true,
		},
		"capabilities": {
			Type:        schema.TypeList,
			Description: "The capabilities of the synthetic node",
			Computed:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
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
		"one_agent_routing_enabled": {
			Type:        schema.TypeBool,
			Description: "The ActiveGate has OneAgent routing enabled (`true`) or not (`false`)",
			Computed:    true,
		},
	}
}

func (me *node) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"id":                        me.ID,
		"hostname":                  me.Hostname,
		"ips":                       me.IPs,
		"version":                   me.Version,
		"active_gate_version":       me.ActiveGateVersion,
		"player_version":            me.PlayerVersion,
		"operating_system":          me.OperatingSystem,
		"status":                    me.Status,
		"health_check_status":       me.HealthCheckStatus,
		"browser_type":              me.BrowserType,
		"browser_version":           me.BrowserVersion,
		"capabilities":              me.Capabilities,
		"auto_update_enabled":       me.AutoUpdateEnabled,
		"browser_monitors_enabled":  me.BrowserMonitorsEnabled,
		"one_agent_routing_enabled": me.OneAgentRoutingEnabled,
	})
}

// getNode fetches the node with the given ID and returns its HCL properties.
func getNode(ctx context.Context, client NodesClient, id string) (hcl.Properties, error) {
	response, err := client.GetNode(ctx, id)
	if err != nil {
		if apiErr, ok := errors.AsType[coreapi.APIError](err); ok && apiErr.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("no synthetic node found with id %q", id)
		}
		return nil, err
	}

	var n node
	if err := json.Unmarshal(response.Data, &n); err != nil {
		return nil, err
	}

	properties := hcl.Properties{}
	if err := n.MarshalHCL(properties); err != nil {
		return nil, err
	}
	return properties, nil
}

// listNodeIDs lists all nodes and returns their IDs.
func listNodeIDs(ctx context.Context, client NodesClient) ([]string, error) {
	response, err := client.ListNodes(ctx, synthetic.ListNodesOptions{})
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(response.Objects))
	for _, object := range response.Objects {
		var summary nodeSummary
		if err := json.Unmarshal(object, &summary); err != nil {
			return nil, err
		}
		ids = append(ids, summary.ID)
	}
	return ids, nil
}
