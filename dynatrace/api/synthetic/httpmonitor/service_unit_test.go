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

package httpmonitor_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/httpmonitor"
	monitor "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/httpmonitor/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/monitors/common"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/rest"
	testing2 "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	monitorsPath = "/platform/synthetic/v1/monitors"
	monitorID    = "HTTP_MONITOR-1"
)

const monitorResponse = `{
	"id": "HTTP_MONITOR-1",
	"name": "my monitor",
	"type": "HTTP",
	"enabled": true,
	"locations": ["SYNTHETIC_LOCATION-1"],
	"outageHandling": {"globalOutages": true, "globalConsecutiveOutageCountThreshold": 1, "localOutages": false},
	"advancedSettings": {"connectTimeout": 10000},
	"cookies": [{"domain": "example.com", "name": "c", "value": "v", "path": "/"}],
	"tags": [
		{"key": "user-tag", "value": "v", "context": "CONTEXTLESS", "source": "USER"},
		{"key": "rule-tag", "value": "v", "context": "CONTEXTLESS", "source": "RULE_BASED"}
	],
	"steps": [{
		"id": "HTTP_MONITOR_STEP-1",
		"name": "s",
		"url": "https://example.com",
		"methodType": "GET",
		"requestTimeout": 30,
		"authentication": {"type": "BASIC_AUTHENTICATION", "credentials": "CREDENTIALS_VAULT-1"},
		"configuration": {"acceptAnyCertificate": false, "followRedirects": true, "headers": [{"name": "User-Agent", "value": "ua"}], "sslCertificateExpirationDaysToAlert": 14},
		"constraints": [{"type": "HTTP_STATUSES", "properties": {"operator": "<", "value": "400"}}]
	}]
}`

func clientSet(t *testing.T, serverURL string) *testing2.MockClientSet {
	platformClient, err := rest.CreatePlatformClient(t.Context(), serverURL, &rest.Credentials{
		Platform: rest.PlatformCredentials{EnvironmentURL: serverURL, PlatformToken: "token"},
	})
	require.NoError(t, err)
	return &testing2.MockClientSet{PlatformClientValue: platformClient}
}

func TestServiceCreationFailsIfClientUnavailable(t *testing.T) {
	service, err := httpmonitor.Service(&testing2.MockClientSet{PlatformClientErr: assert.AnError})
	require.Nil(t, service)
	require.ErrorIs(t, err, assert.AnError)
}

func TestGet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, monitorsPath+"/"+monitorID, r.URL.Path)
		w.Write([]byte(monitorResponse))
	}))
	defer server.Close()

	service, err := httpmonitor.Service(clientSet(t, server.URL))
	require.NoError(t, err)

	var result monitor.Settings
	require.NoError(t, service.Get(t.Context(), monitorID, &result))

	assert.Equal(t, "my monitor", result.Name)
	assert.Equal(t, []string{"SYNTHETIC_LOCATION-1"}, result.Locations)
	require.NotNil(t, result.OutageHandling)
	assert.True(t, result.OutageHandling.GlobalOutages)
	require.NotNil(t, result.AdvancedSettings)
	assert.EqualValues(t, 10000, *result.AdvancedSettings.ConnectTimeout)
	require.Len(t, result.Cookies, 1)
	assert.Equal(t, "c", result.Cookies[0].Name)
	require.Len(t, result.Tags, 1, "tags that are not set by the user are dropped")
	assert.Equal(t, "user-tag", result.Tags[0].Key)

	require.Len(t, result.Steps, 1)
	step := result.Steps[0]
	assert.Equal(t, "HTTP_MONITOR_STEP-1", step.ID)
	assert.Equal(t, monitor.MethodTypes.Get, step.MethodType)
	assert.EqualValues(t, 30, *step.RequestTimeout)
	assert.Equal(t, "CREDENTIALS_VAULT-1", step.Authentication.Credentials)
	assert.False(t, step.Configuration.AcceptAnyCertificate)
	assert.True(t, step.Configuration.FollowRedirects)
	require.Len(t, step.Configuration.Headers, 1)
	assert.Equal(t, "User-Agent", step.Configuration.Headers[0].Name)
	require.Len(t, step.Constraints, 1)
	assert.Equal(t, "HTTP_STATUSES", step.Constraints[0].Type)
}

func TestList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, monitorsPath, r.URL.Path)
		require.Equal(t, "type(HTTP)", r.URL.Query().Get("monitor-selector"))
		w.Write([]byte(`{"monitors": [
			{"id": "HTTP_MONITOR-1", "name": "one", "type": "HTTP", "enabled": true},
			{"id": "HTTP_MONITOR-2", "name": "two", "type": "HTTP", "enabled": false}
		]}`))
	}))
	defer server.Close()

	service, err := httpmonitor.Service(clientSet(t, server.URL))
	require.NoError(t, err)

	stubs, err := service.List(t.Context())
	require.NoError(t, err)
	require.Len(t, stubs, 2)
	assert.Equal(t, "HTTP_MONITOR-1", stubs[0].ID)
	assert.Equal(t, "one", stubs[0].Name)
}

// The ID of a step is sent on update, otherwise the API would assign a new one.
func TestUpdateSendsStepID(t *testing.T) {
	var putBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			putBody, _ = io.ReadAll(r.Body)
			w.Write([]byte(`{"id": "HTTP_MONITOR-1"}`))
			return
		}
		w.Write([]byte(monitorResponse))
	}))
	defer server.Close()

	service, err := httpmonitor.Service(clientSet(t, server.URL))
	require.NoError(t, err)

	timeout := int64(30)
	source, tagContext, tagValue := common.TagSources.User, "CONTEXTLESS", "v"
	require.NoError(t, service.Update(t.Context(), monitorID, &monitor.Settings{
		Name: "my monitor",
		Type: monitor.MonitorTypes.HTTP,
		Tags: common.TagsWithSourceInfo{{Key: "user-tag", Value: &tagValue, Source: &source, Context: &tagContext}},
		Steps: monitor.Steps{{
			ID:             "HTTP_MONITOR_STEP-1",
			Name:           "s",
			URL:            "https://example.com",
			MethodType:     monitor.MethodTypes.Get,
			RequestTimeout: &timeout,
		}},
	}))

	assert.JSONEq(t, `{"id": "HTTP_MONITOR_STEP-1", "name": "s", "url": "https://example.com", "methodType": "GET", "requestTimeout": 30, "constraints": null}`,
		stepJSON(t, putBody))
}

func TestDelete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodDelete, r.Method)
		require.Equal(t, monitorsPath+"/"+monitorID, r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	service, err := httpmonitor.Service(clientSet(t, server.URL))
	require.NoError(t, err)
	require.NoError(t, service.Delete(t.Context(), monitorID))
}

func stepJSON(t *testing.T, body []byte) string {
	var payload struct {
		Steps []json.RawMessage `json:"steps"`
	}
	require.NoError(t, json.Unmarshal(body, &payload))
	require.Len(t, payload.Steps, 1)
	return string(payload.Steps[0])
}
