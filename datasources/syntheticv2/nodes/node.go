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

	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"

	coreapi "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"
)

// NodesClient lists synthetic nodes.
type NodesClient interface {
	ListNodes(ctx context.Context, opts synthetic.ListNodesOptions) (coreapi.ListResponse, error)
}

// node is a synthetic node as returned by GET /nodes.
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
	Capabilities           []string `json:"capabilities"`
	AutoUpdateEnabled      bool     `json:"autoUpdateEnabled"`
	BrowserMonitorsEnabled bool     `json:"browserMonitorsEnabled"`
	OneAgentRoutingEnabled bool     `json:"oneAgentRoutingEnabled"`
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
		"capabilities":              me.Capabilities,
		"auto_update_enabled":       me.AutoUpdateEnabled,
		"browser_monitors_enabled":  me.BrowserMonitorsEnabled,
		"one_agent_routing_enabled": me.OneAgentRoutingEnabled,
	})
}

// listNodes lists all nodes.
func listNodes(ctx context.Context, client NodesClient) ([]node, error) {
	response, err := client.ListNodes(ctx, synthetic.ListNodesOptions{})
	if err != nil {
		return nil, err
	}

	nodes := make([]node, 0, len(response.Objects))
	for _, object := range response.Objects {
		var n node
		if err := json.Unmarshal(object, &n); err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}
