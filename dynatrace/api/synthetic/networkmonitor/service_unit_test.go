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
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/networkmonitor"
	monitor "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/networkmonitor/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/rest"
	testing2 "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const monitorsPath = "/platform/synthetic/v1/monitors"

func clientSet(t *testing.T, serverURL string) *testing2.MockClientSet {
	platformClient, err := rest.CreatePlatformClient(t.Context(), serverURL, &rest.Credentials{
		Platform: rest.PlatformCredentials{EnvironmentURL: serverURL, PlatformToken: "token"},
	})
	require.NoError(t, err)
	return &testing2.MockClientSet{PlatformClientValue: platformClient}
}

func TestServiceCreationFailsIfClientUnavailable(t *testing.T) {
	service, err := networkmonitor.Service(&testing2.MockClientSet{PlatformClientErr: assert.AnError})
	require.Nil(t, service)
	require.ErrorIs(t, err, assert.AnError)
}

func TestGet(t *testing.T) {
	t.Run("Maps the response and drops tags that are not set by the user", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodGet, r.Method)
			require.Equal(t, monitorsPath+"/NETWORK-AVAILABILITY-MONITOR-1", r.URL.Path)
			w.Write([]byte(`{
				"id": "NETWORK-AVAILABILITY-MONITOR-1",
				"name": "my monitor",
				"type": "NETWORK_AVAILABILITY",
				"enabled": true,
				"externalId": "my-external-id",
				"locations": ["SYNTHETIC_LOCATION-1"],
				"securityContext": ["ctx"],
				"primaryGrailTags": [{"key": "team", "value": "synthetic"}],
				"outageHandling": {"globalOutages": true, "globalConsecutiveOutageCountThreshold": 1, "localOutages": false},
				"tags": [
					{"key": "user-tag", "value": "v", "context": "CONTEXTLESS", "source": "USER"},
					{"key": "rule-tag", "value": "v", "context": "CONTEXTLESS", "source": "RULE_BASED"},
					{"key": "auto-tag", "source": "AUTO"}
				],
				"steps": [{"name": "s", "requestType": "ICMP", "properties": {}, "constraints": [], "requestConfigurations": []}]
			}`))
		}))
		defer server.Close()

		service, err := networkmonitor.Service(clientSet(t, server.URL))
		require.NoError(t, err)

		var result monitor.Settings
		require.NoError(t, service.Get(t.Context(), "NETWORK-AVAILABILITY-MONITOR-1", &result))

		assert.Equal(t, "my monitor", result.Name)
		assert.Equal(t, "my-external-id", *result.ExternalID)
		assert.Equal(t, []string{"ctx"}, result.SecurityContext)
		assert.Equal(t, []string{"SYNTHETIC_LOCATION-1"}, result.Locations)
		require.Len(t, result.PrimaryGrailTags, 1)
		assert.Equal(t, "team", result.PrimaryGrailTags[0].Key)
		require.NotNil(t, result.OutageHandling)
		assert.True(t, result.OutageHandling.GlobalOutages)
		require.Len(t, result.Tags, 1)
		assert.Equal(t, "user-tag", result.Tags[0].Key)
	})
}

func TestList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, monitorsPath, r.URL.Path)
		require.Equal(t, "type(NETWORK_AVAILABILITY)", r.URL.Query().Get("monitor-selector"))
		w.Write([]byte(`{"monitors": [
			{"id": "NETWORK-AVAILABILITY-MONITOR-1", "name": "one", "type": "NETWORK_AVAILABILITY", "enabled": true},
			{"id": "NETWORK-AVAILABILITY-MONITOR-2", "name": "two", "type": "NETWORK_AVAILABILITY", "enabled": false}
		]}`))
	}))
	defer server.Close()

	service, err := networkmonitor.Service(clientSet(t, server.URL))
	require.NoError(t, err)

	stubs, err := service.List(t.Context())
	require.NoError(t, err)
	require.Len(t, stubs, 2)
	assert.Equal(t, "NETWORK-AVAILABILITY-MONITOR-1", stubs[0].ID)
	assert.Equal(t, "one", stubs[0].Name)
}

func TestCreateWaitsUntilMonitorIsAvailable(t *testing.T) {
	var posts, gets atomic.Int32
	var body []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			posts.Add(1)
			body, _ = io.ReadAll(r.Body)
			w.Write([]byte(`{"id": "NETWORK-AVAILABILITY-MONITOR-1"}`))
		case http.MethodGet:
			// The first GET is not yet consistent.
			if gets.Add(1) == 1 {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Write([]byte(`{"id": "NETWORK-AVAILABILITY-MONITOR-1"}`))
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	}))
	defer server.Close()

	service, err := networkmonitor.Service(clientSet(t, server.URL))
	require.NoError(t, err)

	stub, err := service.Create(t.Context(), &monitor.Settings{Name: "my monitor", Type: monitor.MonitorTypes.NetworkAvailability, Locations: []string{"SYNTHETIC_LOCATION-1"}})
	require.NoError(t, err)

	assert.Equal(t, "NETWORK-AVAILABILITY-MONITOR-1", stub.ID)
	assert.Equal(t, "my monitor", stub.Name)
	assert.EqualValues(t, 1, posts.Load())
	assert.GreaterOrEqual(t, gets.Load(), int32(5), "must wait for several successful GETs")

	var sent map[string]any
	require.NoError(t, json.Unmarshal(body, &sent))
	assert.Equal(t, "NETWORK_AVAILABILITY", sent["type"])
}

func TestUpdateAndDelete(t *testing.T) {
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method+" "+r.URL.Path)
		if r.Method == http.MethodPut {
			w.Write([]byte(`{"id": "NETWORK-AVAILABILITY-MONITOR-1"}`))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	service, err := networkmonitor.Service(clientSet(t, server.URL))
	require.NoError(t, err)

	require.NoError(t, service.Update(t.Context(), "NETWORK-AVAILABILITY-MONITOR-1", &monitor.Settings{Name: "n", Type: monitor.MonitorTypes.NetworkAvailability}))
	require.NoError(t, service.Delete(t.Context(), "NETWORK-AVAILABILITY-MONITOR-1"))

	assert.Equal(t, []string{
		"PUT " + monitorsPath + "/NETWORK-AVAILABILITY-MONITOR-1",
		"DELETE " + monitorsPath + "/NETWORK-AVAILABILITY-MONITOR-1",
	}, methods)
}
