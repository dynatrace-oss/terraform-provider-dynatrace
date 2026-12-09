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
	"fmt"
	"net/http"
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
	"browserType": "Chrome",
	"browserVersion": "69.0.3497.81",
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
	"browserType": "",
	"browserVersion": "",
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

var allDetails = map[string]string{
	"SYNTHETIC_ENGINE-00000000161F2B3F": node1JSON,
	"SYNTHETIC_ENGINE-0000000000000002": node2JSON,
}

// newMockClient returns a client listing the given IDs and returning the given details by ID; list options and the IDs requested via GET are recorded.
func newMockClient(ids []string, details map[string]string, gotOpts *synthetic.ListNodesOptions, gotIDs *[]string) *testing2.MockSyntheticNodesClient {
	return &testing2.MockSyntheticNodesClient{
		ListNodesFn: func(_ context.Context, opts synthetic.ListNodesOptions) (coreapi.ListResponse, error) {
			if gotOpts != nil {
				*gotOpts = opts
			}
			response := coreapi.ListResponse{}
			for _, id := range ids {
				response.Objects = append(response.Objects, fmt.Appendf(nil, `{"id": %q, "hostname": "list-only"}`, id))
			}
			return response, nil
		},
		GetNodeFn: func(_ context.Context, id string) (coreapi.Response, error) {
			if gotIDs != nil {
				*gotIDs = append(*gotIDs, id)
			}
			detail, ok := details[id]
			if !ok {
				return coreapi.Response{}, coreapi.APIError{StatusCode: http.StatusNotFound}
			}
			return coreapi.Response{StatusCode: http.StatusOK, Data: []byte(detail)}, nil
		},
	}
}

func newResourceData(t *testing.T) *schema.ResourceData {
	t.Helper()
	return schema.TestResourceDataRaw(t, nodes.DataSourceMultiple().Schema, map[string]any{})
}

func TestDataSourceMultiple_SchemaIsValid(t *testing.T) {
	assert.NoError(t, nodes.DataSourceMultiple().InternalValidate(nil, false))
}

func TestDataSourceMultipleReadWithClient_SendsNoFilters(t *testing.T) {
	gotOpts := synthetic.ListNodesOptions{AssignedToLocation: new(true)}

	diagnostics := nodes.DataSourceMultipleReadWithClient(t.Context(), newResourceData(t), newMockClient(nil, nil, &gotOpts, nil))

	require.Empty(t, diagnostics)
	assert.Equal(t, synthetic.ListNodesOptions{}, gotOpts)
}

func TestDataSourceMultipleReadWithClient_GetsEveryNodeAndMapsAllFields(t *testing.T) {
	d := newResourceData(t)
	var gotIDs []string
	ids := []string{"SYNTHETIC_ENGINE-00000000161F2B3F", "SYNTHETIC_ENGINE-0000000000000002"}

	diagnostics := nodes.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient(ids, allDetails, nil, &gotIDs))

	require.Empty(t, diagnostics)
	assert.Equal(t, "synthetic-v2-nodes", d.Id())
	assert.Equal(t, ids, gotIDs)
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
			"browser_type":              "Chrome",
			"browser_version":           "69.0.3497.81",
			"capabilities":              []any{"HTTP_HIGH_RESOURCE", "HTTP"},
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
			"browser_type":              "",
			"browser_version":           "",
			"capabilities":              []any{"HTTP"},
			"auto_update_enabled":       false,
			"browser_monitors_enabled":  false,
			"one_agent_routing_enabled": false,
		},
	}, d.Get("nodes"))
}

func TestDataSourceMultipleReadWithClient_ReturnsEmptyListWithoutNodes(t *testing.T) {
	d := newResourceData(t)

	diagnostics := nodes.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient(nil, nil, nil, nil))

	require.Empty(t, diagnostics)
	assert.Equal(t, "synthetic-v2-nodes", d.Id())
	assert.Equal(t, []any{}, d.Get("nodes"))
}

func TestDataSourceMultipleReadWithClient_PropagatesListError(t *testing.T) {
	d := newResourceData(t)
	client := newMockClient(nil, nil, nil, nil)
	client.ListNodesFn = func(context.Context, synthetic.ListNodesOptions) (coreapi.ListResponse, error) {
		return coreapi.ListResponse{}, assert.AnError
	}

	assert.Equal(t, diag.FromErr(assert.AnError), nodes.DataSourceMultipleReadWithClient(t.Context(), d, client))
	assert.Empty(t, d.Id())
}

func TestDataSourceMultipleReadWithClient_PropagatesGetError(t *testing.T) {
	d := newResourceData(t)
	client := newMockClient([]string{"SYNTHETIC_ENGINE-00000000161F2B3F"}, allDetails, nil, nil)
	client.GetNodeFn = func(context.Context, string) (coreapi.Response, error) {
		return coreapi.Response{}, assert.AnError
	}

	assert.Equal(t, diag.FromErr(assert.AnError), nodes.DataSourceMultipleReadWithClient(t.Context(), d, client))
	assert.Empty(t, d.Id())
}

func TestDataSourceMultipleReadWithClient_FailsWhenAListedNodeIsGone(t *testing.T) {
	d := newResourceData(t)

	diagnostics := nodes.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient([]string{"SYNTHETIC_ENGINE-GONE"}, allDetails, nil, nil))

	assert.Equal(t, diag.Errorf(`no synthetic node found with id "SYNTHETIC_ENGINE-GONE"`), diagnostics)
	assert.Empty(t, d.Id())
}

func TestDataSourceMultipleReadWithClient_FailsOnInvalidJSON(t *testing.T) {
	d := newResourceData(t)
	details := map[string]string{"SYNTHETIC_ENGINE-X": "{"}

	diagnostics := nodes.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient([]string{"SYNTHETIC_ENGINE-X"}, details, nil, nil))

	assert.True(t, diagnostics.HasError())
	assert.Empty(t, d.Id())
}
