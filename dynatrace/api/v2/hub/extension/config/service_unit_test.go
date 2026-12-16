//go:build unit

/*
 * @license
 * Copyright 2026 Dynatrace LLC
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package extension_config_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	extension_config "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/v2/hub/extension/config"
	settings "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/v2/hub/extension/config/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/rest"
	testing2 "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing"
)

func TestService_Create_CustomExtension(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v2/extensions/custom:x/1.0.0", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") == "" {
			w.WriteHeader(http.StatusNotAcceptable)
			_, _ = w.Write([]byte(`{"error":{"code":406,"message":"Unsupported accept header: null"}}`))
			return
		}
		_, _ = w.Write([]byte(`{}`))
	})
	mux.HandleFunc("POST /api/v2/extensions/custom:x/monitoringConfigurations", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"objectId":"cfg-1"}]`))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := rest.CreateAPITokenClient(t.Context(), server.URL, "token")
	require.NoError(t, err)

	service, err := extension_config.Service(&testing2.MockClientSet{APITokenClientValue: client})
	require.NoError(t, err)

	stub, err := service.Create(t.Context(), &settings.Settings{Name: "custom:x", Value: `{"version":"1.0.0"}`})
	require.NoError(t, err)
	assert.Equal(t, "custom:x#-#cfg-1", stub.ID)
}
