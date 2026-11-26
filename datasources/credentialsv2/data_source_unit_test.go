//go:build unit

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

package credentialsv2_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	coreapi "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/credentialvault"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/datasources/credentialsv2"
	testing2 "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing"
)

func newMockClient(receivedOptions *credentialvault.ListOptions, response coreapi.PagedListResponse, err error) *testing2.MockCredentialsClient {
	return &testing2.MockCredentialsClient{
		ListFn: func(_ context.Context, options credentialvault.ListOptions) (coreapi.PagedListResponse, error) {
			if receivedOptions != nil {
				*receivedOptions = options
			}
			return response, err
		},
	}
}

func pagedResponse(objects ...string) coreapi.PagedListResponse {
	page := coreapi.ListResponse{StatusCode: 200}
	for _, object := range objects {
		page.Objects = append(page.Objects, []byte(object))
	}
	return coreapi.PagedListResponse{page}
}

func newResourceData(t *testing.T, raw map[string]any) *schema.ResourceData {
	t.Helper()
	return schema.TestResourceDataRaw(t, credentialsv2.DataSource().Schema, raw)
}

func TestDataSourceReadWithClient_PassesFiltersToTheClient(t *testing.T) {
	tests := []struct {
		name     string
		raw      map[string]any
		expected credentialvault.ListOptions
	}{
		{
			name:     "no filter",
			raw:      map[string]any{},
			expected: credentialvault.ListOptions{},
		},
		{
			name:     "name",
			raw:      map[string]any{"name": "my name"},
			expected: credentialvault.ListOptions{Name: "my name"},
		},
		{
			name:     "user",
			raw:      map[string]any{"user": "my-user"},
			expected: credentialvault.ListOptions{User: "my-user"},
		},
		{
			name:     "type",
			raw:      map[string]any{"type": "TOKEN"},
			expected: credentialvault.ListOptions{Type: "TOKEN"},
		},
		{
			name:     "scope",
			raw:      map[string]any{"scope": "SYNTHETIC"},
			expected: credentialvault.ListOptions{Scope: "SYNTHETIC"},
		},
		{
			name: "all filters",
			raw: map[string]any{
				"name":  "my name",
				"user":  "my-user",
				"type":  "TOKEN",
				"scope": "SYNTHETIC",
			},
			expected: credentialvault.ListOptions{
				Name:  "my name",
				User:  "my-user",
				Type:  "TOKEN",
				Scope: "SYNTHETIC",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var received credentialvault.ListOptions

			diagnostics := credentialsv2.DataSourceReadWithClient(t.Context(), newResourceData(t, test.raw), newMockClient(&received, nil, nil))

			require.Empty(t, diagnostics)
			assert.Equal(t, test.expected, received)
		})
	}
}

func TestDataSourceReadWithClient_ReturnsAllCredentialsSharingTheName(t *testing.T) {
	resourceData := newResourceData(t, map[string]any{"name": "shared"})
	client := newMockClient(nil, pagedResponse(
		`{"id": "first-id", "name": "shared", "type": "TOKEN", "description": "the first", "scopes": ["SYNTHETIC", "APP_ENGINE"], "ownerAccessOnly": true}`,
		`{"id": "second-id", "name": "shared", "type": "USERNAME_PASSWORD", "scopes": ["EXTENSION_AUTHENTICATION"], "ownerAccessOnly": false}`,
	), nil)

	diagnostics := credentialsv2.DataSourceReadWithClient(t.Context(), resourceData, client)

	require.Empty(t, diagnostics)
	assert.Equal(t, "credentials-v2", resourceData.Id())
	assert.Equal(t, []any{
		map[string]any{
			"id":                "first-id",
			"name":              "shared",
			"type":              "TOKEN",
			"description":       "the first",
			"scopes":            []any{"SYNTHETIC", "APP_ENGINE"},
			"owner_access_only": true,
		},
		map[string]any{
			"id":                "second-id",
			"name":              "shared",
			"type":              "USERNAME_PASSWORD",
			"description":       "",
			"scopes":            []any{"EXTENSION_AUTHENTICATION"},
			"owner_access_only": false,
		},
	}, resourceData.Get("items"))
}

func TestDataSourceReadWithClient_KeepsNamesDifferingOnlyInCase(t *testing.T) {
	resourceData := newResourceData(t, map[string]any{"name": "Shared"})
	client := newMockClient(nil, pagedResponse(
		`{"id": "same-case-id", "name": "Shared"}`,
		`{"id": "other-case-id", "name": "shared"}`,
	), nil)

	diagnostics := credentialsv2.DataSourceReadWithClient(t.Context(), resourceData, client)

	require.Empty(t, diagnostics)
	items := resourceData.Get("items").([]any)
	require.Len(t, items, 2)
	assert.Equal(t, "same-case-id", items[0].(map[string]any)["id"])
	assert.Equal(t, "other-case-id", items[1].(map[string]any)["id"])
}

func TestDataSourceReadWithClient_ReturnsEmptyItemsWhenNothingMatches(t *testing.T) {
	resourceData := newResourceData(t, map[string]any{"type": "TOKEN"})

	diagnostics := credentialsv2.DataSourceReadWithClient(t.Context(), resourceData, newMockClient(nil, coreapi.PagedListResponse{}, nil))

	require.Empty(t, diagnostics)
	assert.Equal(t, []any{}, resourceData.Get("items"))
}

func TestDataSourceReadWithClient_PropagatesListError(t *testing.T) {
	resourceData := newResourceData(t, map[string]any{"type": "TOKEN"})

	diagnostics := credentialsv2.DataSourceReadWithClient(t.Context(), resourceData, newMockClient(nil, nil, assert.AnError))

	assert.Equal(t, diag.FromErr(assert.AnError), diagnostics)
	assert.Empty(t, resourceData.Id())
}

func TestDataSourceReadWithClient_FailsOnInvalidJSON(t *testing.T) {
	resourceData := newResourceData(t, map[string]any{})

	diagnostics := credentialsv2.DataSourceReadWithClient(t.Context(), resourceData, newMockClient(nil, pagedResponse(`not-valid-json`), nil))

	assert.True(t, diagnostics.HasError())
}
