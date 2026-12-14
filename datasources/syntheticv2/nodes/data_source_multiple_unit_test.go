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

package nodes_test

import (
	"context"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coreapi "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/datasources/syntheticv2/nodes"
	testing2 "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing"
)

const node1JSON = `{
	"activeGateVersion": "1.172.2.20190607-040913",
	"autoUpdateEnabled": true,
	"browserMonitorsEnabled": true,
	"capabilities": ["HTTP_HIGH_RESOURCE", "HTTP"],
	"healthCheckStatus": "Ok",
	"hostname": "gdn.dyna.trace",
	"id": "SYNTHETIC_ENGINE-00000000161F2B3F",
	"ips": ["238.245.160.14", "238.245.160.15"],
	"oneAgentRoutingEnabled": true,
	"operatingSystem": "Linux",
	"playerVersion": "1.179.0.20190920-145430",
	"status": "Running",
	"version": "1.161.0.20181210-173639"
}`

const node2JSON = `{
	"activeGateVersion": "1.300.0",
	"autoUpdateEnabled": false,
	"browserMonitorsEnabled": false,
	"capabilities": ["HTTP"],
	"healthCheckStatus": "Offline",
	"hostname": "other.dyna.trace",
	"id": "SYNTHETIC_ENGINE-0000000000000002",
	"ips": ["10.0.0.1"],
	"oneAgentRoutingEnabled": false,
	"operatingSystem": "Windows",
	"playerVersion": "1.300.1",
	"status": "Offline",
	"version": "1.300.2"
}`

// newMockClient returns a client listing the given node JSON objects; list options are recorded.
func newMockClient(objects []string, gotOpts *synthetic.ListNodesOptions) *testing2.MockSyntheticNodesClient {
	return &testing2.MockSyntheticNodesClient{
		ListNodesFn: func(_ context.Context, opts synthetic.ListNodesOptions) (coreapi.ListResponse, error) {
			if gotOpts != nil {
				*gotOpts = opts
			}
			response := coreapi.ListResponse{}
			for _, object := range objects {
				response.Objects = append(response.Objects, []byte(object))
			}
			return response, nil
		},
	}
}

func newResourceData(t *testing.T) *schema.ResourceData {
	t.Helper()
	return schema.TestResourceDataRaw(t, nodes.DataSourceMultiple().Schema, map[string]any{})
}

// nodesWithSortedSets returns the "nodes" attribute with its set attributes replaced by sorted string lists.
func nodesWithSortedSets(t *testing.T, d *schema.ResourceData) []any {
	t.Helper()
	got := d.Get("nodes").([]any)
	for _, element := range got {
		properties := element.(map[string]any)
		for _, key := range []string{"ips", "capabilities"} {
			values := properties[key].(*schema.Set).List()
			strs := make([]string, 0, len(values))
			for _, value := range values {
				strs = append(strs, value.(string))
			}
			slices.Sort(strs)
			sorted := make([]any, 0, len(strs))
			for _, s := range strs {
				sorted = append(sorted, s)
			}
			properties[key] = sorted
		}
	}
	return got
}

func TestDataSourceMultiple_SchemaIsValid(t *testing.T) {
	assert.NoError(t, nodes.DataSourceMultiple().InternalValidate(nil, false))
}

func TestDataSourceMultipleReadWithClient_SendsNoFilters(t *testing.T) {
	gotOpts := synthetic.ListNodesOptions{AssignedToLocation: new(true)}

	diagnostics := nodes.DataSourceMultipleReadWithClient(t.Context(), newResourceData(t), newMockClient(nil, &gotOpts))

	require.Empty(t, diagnostics)
	assert.Equal(t, synthetic.ListNodesOptions{}, gotOpts)
}

func TestDataSourceMultipleReadWithClient_MapsAllFieldsFromList(t *testing.T) {
	d := newResourceData(t)

	diagnostics := nodes.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient([]string{node1JSON, node2JSON}, nil))

	require.Empty(t, diagnostics)
	assert.Equal(t, "synthetic-v2-nodes", d.Id())
	assert.Equal(t, []any{
		map[string]any{
			"id":                        "SYNTHETIC_ENGINE-00000000161F2B3F",
			"hostname":                  "gdn.dyna.trace",
			"ips":                       []any{"238.245.160.14", "238.245.160.15"},
			"version":                   "1.161.0.20181210-173639",
			"active_gate_version":       "1.172.2.20190607-040913",
			"player_version":            "1.179.0.20190920-145430",
			"operating_system":          "Linux",
			"status":                    "Running",
			"health_check_status":       "Ok",
			"capabilities":              []any{"HTTP", "HTTP_HIGH_RESOURCE"},
			"auto_update_enabled":       true,
			"browser_monitors_enabled":  true,
			"one_agent_routing_enabled": true,
		},
		map[string]any{
			"id":                        "SYNTHETIC_ENGINE-0000000000000002",
			"hostname":                  "other.dyna.trace",
			"ips":                       []any{"10.0.0.1"},
			"version":                   "1.300.2",
			"active_gate_version":       "1.300.0",
			"player_version":            "1.300.1",
			"operating_system":          "Windows",
			"status":                    "Offline",
			"health_check_status":       "Offline",
			"capabilities":              []any{"HTTP"},
			"auto_update_enabled":       false,
			"browser_monitors_enabled":  false,
			"one_agent_routing_enabled": false,
		},
	}, nodesWithSortedSets(t, d))
}

func TestDataSourceMultipleReadWithClient_ReturnsEmptyListWithoutNodes(t *testing.T) {
	d := newResourceData(t)

	diagnostics := nodes.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient(nil, nil))

	require.Empty(t, diagnostics)
	assert.Equal(t, "synthetic-v2-nodes", d.Id())
	assert.Equal(t, []any{}, d.Get("nodes"))
}

func TestDataSourceMultipleReadWithClient_PropagatesListError(t *testing.T) {
	d := newResourceData(t)
	client := newMockClient(nil, nil)
	client.ListNodesFn = func(context.Context, synthetic.ListNodesOptions) (coreapi.ListResponse, error) {
		return coreapi.ListResponse{}, assert.AnError
	}

	assert.Equal(t, diag.FromErr(assert.AnError), nodes.DataSourceMultipleReadWithClient(t.Context(), d, client))
	assert.Empty(t, d.Id())
}

func TestDataSourceMultipleReadWithClient_FailsOnInvalidJSON(t *testing.T) {
	d := newResourceData(t)

	diagnostics := nodes.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient([]string{"{"}, nil))

	assert.True(t, diagnostics.HasError())
	assert.Empty(t, d.Id())
}
