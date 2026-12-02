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

package publiclocationstatus_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/publiclocationstatus"
	settings "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/publiclocationstatus/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/rest"
	testing2 "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const statusPath = "/platform/synthetic/v1/locations/status"

func clientSet(t *testing.T, serverURL string) *testing2.MockClientSet {
	platformClient, err := rest.CreatePlatformClient(t.Context(), serverURL, &rest.Credentials{
		Platform: rest.PlatformCredentials{EnvironmentURL: serverURL, PlatformToken: "token"},
	})
	require.NoError(t, err)
	return &testing2.MockClientSet{PlatformClientValue: platformClient}
}

func TestServiceCreationFailsIfClientUnavailable(t *testing.T) {
	service, err := publiclocationstatus.Service(&testing2.MockClientSet{PlatformClientErr: assert.AnError})
	require.Nil(t, service)
	require.ErrorIs(t, err, assert.AnError)
}

func TestGet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, statusPath, r.URL.Path)
		w.Write([]byte(`{"enabled": false}`))
	}))
	defer server.Close()

	service, err := publiclocationstatus.Service(clientSet(t, server.URL))
	require.NoError(t, err)

	var result settings.PublicLocationStatus
	require.NoError(t, service.Get(t.Context(), publiclocationstatus.ID, &result))
	assert.False(t, result.Enabled)
}

func TestListReturnsSingleton(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	service, err := publiclocationstatus.Service(clientSet(t, server.URL))
	require.NoError(t, err)

	stubs, err := service.List(t.Context())
	require.NoError(t, err)
	require.Len(t, stubs, 1)
	assert.Equal(t, publiclocationstatus.ID, stubs[0].ID)
}

func TestCreateAndUpdateSendStatus(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		require.Equal(t, statusPath, r.URL.Path)
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	service, err := publiclocationstatus.Service(clientSet(t, server.URL))
	require.NoError(t, err)

	stub, err := service.Create(t.Context(), &settings.PublicLocationStatus{Enabled: false})
	require.NoError(t, err)
	assert.Equal(t, publiclocationstatus.ID, stub.ID)
	assert.JSONEq(t, `{"enabled": false}`, body)

	require.NoError(t, service.Update(t.Context(), publiclocationstatus.ID, &settings.PublicLocationStatus{Enabled: true}))
	assert.JSONEq(t, `{"enabled": true}`, body)
}

func TestUpdateConflictListsAssignedMonitors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`{"message":"Public locations could not be disabled since there are monitors assigned to them.","conflictingEntityIds":["SYNTHETIC_TEST-1","SYNTHETIC_TEST-2"]}`))
	}))
	defer server.Close()

	service, err := publiclocationstatus.Service(clientSet(t, server.URL))
	require.NoError(t, err)

	err = service.Update(t.Context(), publiclocationstatus.ID, &settings.PublicLocationStatus{Enabled: false})
	require.EqualError(t, err, "public locations can't be disabled because monitors are still assigned to them: SYNTHETIC_TEST-1, SYNTHETIC_TEST-2")
}

func TestDeleteResetsToEnabled(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	service, err := publiclocationstatus.Service(clientSet(t, server.URL))
	require.NoError(t, err)

	require.NoError(t, service.Delete(t.Context(), publiclocationstatus.ID))
	assert.JSONEq(t, `{"enabled": true}`, body)
}

func TestUpdateConflictWithoutMonitorIDsReturnsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`{"message":"conflict"}`))
	}))
	defer server.Close()

	service, err := publiclocationstatus.Service(clientSet(t, server.URL))
	require.NoError(t, err)

	err = service.Update(t.Context(), publiclocationstatus.ID, &settings.PublicLocationStatus{Enabled: false})
	require.ErrorContains(t, err, `"message":"conflict"`)
}
