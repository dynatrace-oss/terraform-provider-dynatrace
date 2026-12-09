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

package locations_test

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

	"github.com/dynatrace-oss/terraform-provider-dynatrace/datasources/syntheticv2/locations"
)

func newMultipleResourceData(t *testing.T, raw map[string]any) *schema.ResourceData {
	t.Helper()
	return schema.TestResourceDataRaw(t, locations.DataSourceMultiple().Schema, raw)
}

var bothSummaries = []string{
	summary("SYNTHETIC_LOCATION-0000000000000001", "Linz Location"),
	summary("SYNTHETIC_LOCATION-0000000000000002", "Amazon US East"),
}

func TestDataSourceMultiple_SchemaIsValid(t *testing.T) {
	assert.NoError(t, locations.DataSourceMultiple().InternalValidate(nil, false))
}

func TestDataSourceMultipleReadWithClient_PassesFiltersToTheClient(t *testing.T) {
	tests := []struct {
		name     string
		raw      map[string]any
		expected synthetic.ListLocationsOptions
	}{
		{name: "no filter", raw: map[string]any{}, expected: synthetic.ListLocationsOptions{}},
		{name: "cloud platform", raw: map[string]any{"cloud_platform": "AWS"}, expected: synthetic.ListLocationsOptions{CloudPlatform: "AWS"}},
		{name: "type", raw: map[string]any{"type": "PUBLIC"}, expected: synthetic.ListLocationsOptions{Type: "PUBLIC"}},
		{name: "capability", raw: map[string]any{"capability": "BROWSER"}, expected: synthetic.ListLocationsOptions{Capability: "BROWSER"}},
		{name: "name is not passed", raw: map[string]any{"name": "Linz Location"}, expected: synthetic.ListLocationsOptions{}},
		{
			name:     "all filters",
			raw:      map[string]any{"cloud_platform": "AZURE", "type": "PRIVATE", "capability": "HTTP", "name": "x"},
			expected: synthetic.ListLocationsOptions{CloudPlatform: "AZURE", Type: "PRIVATE", Capability: "HTTP"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var gotOpts synthetic.ListLocationsOptions

			diagnostics := locations.DataSourceMultipleReadWithClient(t.Context(), newMultipleResourceData(t, test.raw), newMockClient(nil, nil, &gotOpts, nil))

			require.Empty(t, diagnostics)
			assert.Equal(t, test.expected, gotOpts)
		})
	}
}

func TestDataSourceMultipleReadWithClient_GetsEveryLocation(t *testing.T) {
	d := newMultipleResourceData(t, map[string]any{})
	var gotIDs []string

	diagnostics := locations.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient(bothSummaries, allDetails, nil, &gotIDs))

	require.Empty(t, diagnostics)
	assert.Equal(t, "synthetic-v2-locations", d.Id())
	assert.Equal(t, []string{"SYNTHETIC_LOCATION-0000000000000001", "SYNTHETIC_LOCATION-0000000000000002"}, gotIDs)
	assert.Equal(t, 2, d.Get("locations.#"))

	assert.Equal(t, "SYNTHETIC_LOCATION-0000000000000001", d.Get("locations.0.id"))
	assert.Equal(t, "PRIVATE", d.Get("locations.0.type"))
	assert.Equal(t, "KUBERNETES", d.Get("locations.0.deployment_type"))
	assert.Equal(t, map[string]any{"93302281": "node-a"}, d.Get("locations.0.node_names"))
	assert.Equal(t, []any{"93302281"}, d.Get("locations.0.nodes").(*schema.Set).List())

	assert.Equal(t, "SYNTHETIC_LOCATION-0000000000000002", d.Get("locations.1.id"))
	assert.Equal(t, "PUBLIC", d.Get("locations.1.type"))
	assert.Equal(t, "Chrome", d.Get("locations.1.browser_type"))
	assert.Equal(t, "AMAZON_EC2", d.Get("locations.1.cloud_platform"))
	assert.Equal(t, []any{"BROWSER", "HTTP"}, d.Get("locations.1.capabilities"))
	assert.Equal(t, []any{"134.189.153.97", "134.189.153.98"}, d.Get("locations.1.ips"))
	assert.Equal(t, -77.4875, d.Get("locations.1.longitude"))
}

func TestDataSourceMultipleReadWithClient_FiltersByExactName(t *testing.T) {
	d := newMultipleResourceData(t, map[string]any{"name": "Amazon US East"})
	var gotIDs []string
	summaries := append(slices.Clone(bothSummaries), summary("SYNTHETIC_LOCATION-0000000000000003", "amazon us east"))

	diagnostics := locations.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient(summaries, allDetails, nil, &gotIDs))

	require.Empty(t, diagnostics)
	assert.Equal(t, []string{"SYNTHETIC_LOCATION-0000000000000002"}, gotIDs)
	assert.Equal(t, 1, d.Get("locations.#"))
	assert.Equal(t, "SYNTHETIC_LOCATION-0000000000000002", d.Get("locations.0.id"))
}

func TestDataSourceMultipleReadWithClient_ReturnsEmptyListWhenNothingMatches(t *testing.T) {
	d := newMultipleResourceData(t, map[string]any{"name": "missing"})

	diagnostics := locations.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient(bothSummaries, allDetails, nil, nil))

	require.Empty(t, diagnostics)
	assert.Equal(t, "synthetic-v2-locations", d.Id())
	assert.Equal(t, []any{}, d.Get("locations"))
}

func TestDataSourceMultipleReadWithClient_PropagatesListError(t *testing.T) {
	d := newMultipleResourceData(t, map[string]any{})
	client := newMockClient(nil, nil, nil, nil)
	client.ListLocationsFn = func(context.Context, synthetic.ListLocationsOptions) (coreapi.ListResponse, error) {
		return coreapi.ListResponse{}, assert.AnError
	}

	assert.Equal(t, diag.FromErr(assert.AnError), locations.DataSourceMultipleReadWithClient(t.Context(), d, client))
	assert.Empty(t, d.Id())
}

func TestDataSourceMultipleReadWithClient_FailsWhenAListedLocationIsGone(t *testing.T) {
	d := newMultipleResourceData(t, map[string]any{})
	summaries := []string{summary("SYNTHETIC_LOCATION-GONE", "gone")}

	diagnostics := locations.DataSourceMultipleReadWithClient(t.Context(), d, newMockClient(summaries, allDetails, nil, nil))

	assert.Equal(t, diag.Errorf(`no synthetic location found with id "SYNTHETIC_LOCATION-GONE"`), diagnostics)
	assert.Empty(t, d.Id())
}
