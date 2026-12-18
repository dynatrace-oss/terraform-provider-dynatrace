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

package networkmonitor_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/monitors/common"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/networkmonitor"
	monitor "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/networkmonitor/settings"
	testing2 "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing"
	coreapi "github.com/dynatrace/dynatrace-configuration-as-code-core/api"
	corerest "github.com/dynatrace/dynatrace-configuration-as-code-core/api/rest"
	"github.com/dynatrace/dynatrace-configuration-as-code-core/clients/synthetic"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const monitorID = "NETWORK-AVAILABILITY-MONITOR-1"

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	require.NoError(t, err)
	return data
}

func TestServiceCreationFailsIfClientUnavailable(t *testing.T) {
	service, err := networkmonitor.Service(&testing2.MockClientSet{PlatformClientErr: assert.AnError})
	require.Nil(t, service)
	require.ErrorIs(t, err, assert.AnError)
}

func TestGet(t *testing.T) {
	t.Run("Maps the response and drops tags that are not set by the user", func(t *testing.T) {
		response := monitor.Settings{
			Name:             "my monitor",
			Type:             monitor.MonitorTypes.NetworkAvailability,
			Enabled:          true,
			Locations:        []string{"SYNTHETIC_LOCATION-1"},
			SecurityContext:  []string{"ctx"},
			PrimaryGrailTags: common.PrimaryGrailTags{{Key: "team", Value: "synthetic"}},
			OutageHandling:   &common.OutageHandling{GlobalOutages: true, GlobalConsecutiveOutageCountThreshold: new(1)},
			Tags: common.TagsWithSourceInfo{
				{Key: "user-tag", Value: new("v"), Context: new("CONTEXTLESS"), Source: &common.TagSources.User},
				{Key: "rule-tag", Value: new("v"), Context: new("CONTEXTLESS"), Source: &common.TagSources.RuleBased},
				{Key: "auto-tag", Source: &common.TagSources.Auto},
			},
			Steps: monitor.Steps{{Name: "s", RequestType: monitor.RequestTypes.ICMP}},
		}
		client := &testing2.MockSyntheticMonitorsClient{
			GetMonitorFn: func(_ context.Context, id string) (coreapi.Response, error) {
				require.Equal(t, monitorID, id)
				return coreapi.Response{Data: mustMarshal(t, response)}, nil
			},
		}

		var result monitor.Settings
		require.NoError(t, networkmonitor.ServiceWithClient(client).Get(t.Context(), monitorID, &result))

		assert.Equal(t, "my monitor", result.Name)
		assert.Equal(t, []string{"ctx"}, result.SecurityContext)
		assert.Equal(t, []string{"SYNTHETIC_LOCATION-1"}, result.Locations)
		require.Len(t, result.PrimaryGrailTags, 1)
		assert.Equal(t, "team", result.PrimaryGrailTags[0].Key)
		require.NotNil(t, result.OutageHandling)
		assert.True(t, result.OutageHandling.GlobalOutages)
		require.Len(t, result.Tags, 1)
		assert.Equal(t, "user-tag", result.Tags[0].Key)
	})

	t.Run("Returns the client error", func(t *testing.T) {
		client := &testing2.MockSyntheticMonitorsClient{
			GetMonitorFn: func(context.Context, string) (coreapi.Response, error) {
				return coreapi.Response{}, assert.AnError
			},
		}
		err := networkmonitor.ServiceWithClient(client).Get(t.Context(), monitorID, &monitor.Settings{})
		require.ErrorIs(t, err, assert.AnError)
	})
}

func TestList(t *testing.T) {
	var gotOpts synthetic.ListMonitorsOptions
	client := &testing2.MockSyntheticMonitorsClient{
		ListMonitorsFn: func(_ context.Context, opts synthetic.ListMonitorsOptions) (coreapi.ListResponse, error) {
			gotOpts = opts
			return coreapi.ListResponse{Objects: [][]byte{
				mustMarshal(t, map[string]any{"id": "NETWORK-AVAILABILITY-MONITOR-1", "name": "one"}),
				mustMarshal(t, map[string]any{"id": "NETWORK-AVAILABILITY-MONITOR-2", "name": "two"}),
			}}, nil
		},
	}

	stubs, err := networkmonitor.ServiceWithClient(client).List(t.Context())
	require.NoError(t, err)

	assert.Equal(t, "type(NETWORK_AVAILABILITY)", gotOpts.MonitorSelector)
	require.Len(t, stubs, 2)
	assert.Equal(t, "NETWORK-AVAILABILITY-MONITOR-1", stubs[0].ID)
	assert.Equal(t, "one", stubs[0].Name)
}

func TestCreate(t *testing.T) {
	var gotBody []byte
	client := &testing2.MockSyntheticMonitorsClient{
		CreateMonitorFn: func(_ context.Context, body []byte) (coreapi.Response, error) {
			gotBody = body
			return coreapi.Response{Data: mustMarshal(t, map[string]any{"id": monitorID})}, nil
		},
	}
	settings := &monitor.Settings{Name: "n", Type: monitor.MonitorTypes.NetworkAvailability}

	stub, err := networkmonitor.ServiceWithClient(client).Create(t.Context(), settings)
	require.NoError(t, err)

	assert.Equal(t, monitorID, stub.ID)
	assert.Equal(t, "n", stub.Name)
	assert.JSONEq(t, string(mustMarshal(t, settings)), string(gotBody))
}

func TestUpdateAndDelete(t *testing.T) {
	var calls []string
	client := &testing2.MockSyntheticMonitorsClient{
		UpdateMonitorFn: func(_ context.Context, id string, _ []byte) (coreapi.Response, error) {
			calls = append(calls, "update "+id)
			return coreapi.Response{}, nil
		},
		DeleteMonitorFn: func(_ context.Context, id string) error {
			calls = append(calls, "delete "+id)
			return nil
		},
	}
	service := networkmonitor.ServiceWithClient(client)

	require.NoError(t, service.Update(t.Context(), monitorID, &monitor.Settings{Name: "n", Type: monitor.MonitorTypes.NetworkAvailability}))
	require.NoError(t, service.Delete(t.Context(), monitorID))

	assert.Equal(t, []string{"update " + monitorID, "delete " + monitorID}, calls)
}

func TestSchemaIDAndSkipReadAfterWrite(t *testing.T) {
	service := networkmonitor.ServiceWithClient(&testing2.MockSyntheticMonitorsClient{})

	assert.Equal(t, "platform:synthetic:monitors:network", service.SchemaID())
	skipper, ok := service.(interface{ SkipReadAfterWrite() bool })
	require.True(t, ok)
	assert.True(t, skipper.SkipReadAfterWrite())
}

func TestService_Success(t *testing.T) {
	service, err := networkmonitor.Service(&testing2.MockClientSet{PlatformClientValue: &corerest.Client{}})
	require.NoError(t, err)
	assert.NotNil(t, service)
}

func TestListErrors(t *testing.T) {
	t.Run("Returns the client error", func(t *testing.T) {
		client := &testing2.MockSyntheticMonitorsClient{
			ListMonitorsFn: func(context.Context, synthetic.ListMonitorsOptions) (coreapi.ListResponse, error) {
				return coreapi.ListResponse{}, assert.AnError
			},
		}
		_, err := networkmonitor.ServiceWithClient(client).List(t.Context())
		require.ErrorIs(t, err, assert.AnError)
	})

	t.Run("Fails on an invalid list entry", func(t *testing.T) {
		client := &testing2.MockSyntheticMonitorsClient{
			ListMonitorsFn: func(context.Context, synthetic.ListMonitorsOptions) (coreapi.ListResponse, error) {
				return coreapi.ListResponse{Objects: [][]byte{[]byte("not json")}}, nil
			},
		}
		_, err := networkmonitor.ServiceWithClient(client).List(t.Context())
		require.Error(t, err)
	})
}

func TestGet_InvalidJSON(t *testing.T) {
	client := &testing2.MockSyntheticMonitorsClient{
		GetMonitorFn: func(context.Context, string) (coreapi.Response, error) {
			return coreapi.Response{Data: []byte("not json")}, nil
		},
	}
	err := networkmonitor.ServiceWithClient(client).Get(t.Context(), monitorID, &monitor.Settings{})
	require.Error(t, err)
}

func TestCreateErrors(t *testing.T) {
	settings := &monitor.Settings{Name: "n", Type: monitor.MonitorTypes.NetworkAvailability}

	t.Run("Returns the client error", func(t *testing.T) {
		client := &testing2.MockSyntheticMonitorsClient{
			CreateMonitorFn: func(context.Context, []byte) (coreapi.Response, error) {
				return coreapi.Response{}, assert.AnError
			},
		}
		stub, err := networkmonitor.ServiceWithClient(client).Create(t.Context(), settings)
		require.ErrorIs(t, err, assert.AnError)
		assert.Nil(t, stub)
	})

	t.Run("Fails on an invalid response", func(t *testing.T) {
		client := &testing2.MockSyntheticMonitorsClient{
			CreateMonitorFn: func(context.Context, []byte) (coreapi.Response, error) {
				return coreapi.Response{Data: []byte("not json")}, nil
			},
		}
		_, err := networkmonitor.ServiceWithClient(client).Create(t.Context(), settings)
		require.Error(t, err)
	})
}

func TestUpdateAndDeleteErrors(t *testing.T) {
	client := &testing2.MockSyntheticMonitorsClient{
		UpdateMonitorFn: func(context.Context, string, []byte) (coreapi.Response, error) {
			return coreapi.Response{}, assert.AnError
		},
		DeleteMonitorFn: func(context.Context, string) error { return assert.AnError },
	}
	service := networkmonitor.ServiceWithClient(client)

	require.ErrorIs(t, service.Update(t.Context(), monitorID, &monitor.Settings{}), assert.AnError)
	require.ErrorIs(t, service.Delete(t.Context(), monitorID), assert.AnError)
}
