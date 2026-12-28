//go:build integration || sequential_integration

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

package api

import (
	"fmt"
	"testing"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider/config"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider/envutils"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/require"
)

var _ config.Getter = &environmentGetter{}

type environmentGetter struct {
	t              *testing.T
	providerSchema map[string]*schema.Schema
}

// EnvironmentGetter returns a config.Getter that resolves every provider attribute from the environment variables the provider itself reads.
func EnvironmentGetter(t *testing.T) config.Getter {
	getter := &environmentGetter{t: t, providerSchema: provider.Provider().Schema}
	require.NotEmpty(t, getter.Get("dt_env_url"), fmt.Sprintf("Environment variable %s must be specified", envutils.DynatraceEnvURL.Key))
	return getter
}

// Unlike config.ConfigGetter, this ignores the DYNATRACE_SOURCE_* export variables, which CI sets to different credentials.
func (g *environmentGetter) Get(key string) any {
	attribute, found := g.providerSchema[key]
	if !found {
		return ""
	}
	value, err := attribute.DefaultValue()
	require.NoError(g.t, err, fmt.Sprintf("Failed to read the default value of provider attribute %s", key))
	if value == nil {
		return ""
	}
	return value
}
