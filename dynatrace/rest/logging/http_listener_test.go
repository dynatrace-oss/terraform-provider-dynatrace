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

package logging_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/rest/logging"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider/envutils"
	crest "github.com/dynatrace/dynatrace-configuration-as-code-core/api/rest"
	"github.com/stretchr/testify/assert"
)

func logPayloads(t *testing.T) string {
	t.Helper()
	t.Setenv("DYNATRACE_HTTP_RESPONSE", "true")
	builder := newTestLogger(t)

	const payload = `{"token":"request-token","name":"request-name"}`
	request := httptest.NewRequest(http.MethodPost, "https://example.com", strings.NewReader(payload))
	response := &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(strings.ReplaceAll(payload, "request", "response"))),
	}
	logging.HTTPListener("test").Callback(crest.RequestResponse{ID: "1", Request: request, Response: response})
	return builder.String()
}

func TestHTTPListener_Masking(t *testing.T) {
	t.Run("masks default keys if not set", func(t *testing.T) {
		output := logPayloads(t)
		assert.NotContains(t, output, "request-token")
		assert.NotContains(t, output, "response-token")
		assert.Contains(t, output, "request-name")
		assert.Contains(t, output, "response-name")
	})

	t.Run("masks keys from env with spaces trimmed", func(t *testing.T) {
		t.Setenv(envutils.DynatraceLogHTTPMaskedKeys.Key, " name , ")
		output := logPayloads(t)
		assert.Contains(t, output, "request-token")
		assert.Contains(t, output, "response-token")
		assert.NotContains(t, output, "request-name")
		assert.NotContains(t, output, "response-name")
	})

	t.Run("masks nothing if empty", func(t *testing.T) {
		t.Setenv(envutils.DynatraceLogHTTPMaskedKeys.Key, "")
		output := logPayloads(t)
		assert.Contains(t, output, "request-token")
		assert.Contains(t, output, "response-token")
	})
}
