//go:build integration && classic

/**
* @license
* Copyright 2020 Dynatrace LLC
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
	"testing"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/v1/config/synthetic/locations"
	locsettings "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/v1/config/synthetic/locations/settings"
	testingapi "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing/api"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSyntheticLocations(t *testing.T) {
	pc := config.ProviderConfigureGeneric(t.Context(), testingapi.EnvironmentGetter(t))
	service, err := locations.Service(pc)
	require.NoError(t, err)

	stubs, err := service.List(context.Background())
	require.NoError(t, err)

	foundPublic := false
	foundPrivate := false
	for _, stub := range stubs {
		if stub.Value != nil {
			loc := stub.Value.(*locsettings.SyntheticLocation)
			if loc.Type == locsettings.LocationTypes.Public {
				foundPublic = true
			} else if loc.Type == locsettings.LocationTypes.Private {
				foundPrivate = true
			}
		}

		require.NotNil(t, stub.Value, "Stub value should not be nil")
		require.Equal(t, stub.ID, stub.Value.(*locsettings.SyntheticLocation).ID, "Stub ID and value ID should match.\nstub: %+v\nvalue: %+v", stub, stub.Value)
	}

	assert.True(t, foundPublic, "Expected to find public synthetic locations - found none")
	assert.True(t, foundPrivate, "Expected to find private synthetic locations - found none")
}
