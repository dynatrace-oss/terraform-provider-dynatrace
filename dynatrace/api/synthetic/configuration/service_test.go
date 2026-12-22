//go:build sequential_integration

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

package configuration_test

import (
	"testing"
	"time"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/configuration"
	configurationSettings "github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/api/synthetic/configuration/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/settings"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing/api"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Note: Eventual consistency was still seen with 50s
var eventualConsistencyTime = 50 * time.Second

func TestAccSyntheticV2Configuration(t *testing.T) {
	t.Skip()
	api.AccEnvsGiven(t)

	pc := config.ProviderConfigureGeneric(t.Context(), &config.ConfigGetter{Provider: provider.Provider()})
	service, err := configuration.Service(pc)
	require.NoError(t, err)

	api.TestAcc(t, api.TestAccOptions{Check: checkSyntheticV2Configuration(t, service, 120000, 60000, true)})
}

func TestAccSyntheticV2ConfigurationCreateUpdate(t *testing.T) {
	t.Skip()
	api.AccEnvsGiven(t)

	pc := config.ProviderConfigureGeneric(t.Context(), &config.ConfigGetter{Provider: provider.Provider()})
	service, err := configuration.Service(pc)
	require.NoError(t, err)

	const resourceName = "dynatrace_synthetic_v2_configuration.configuration"
	configCreate, _ := api.ReadTfConfig(t, "testcases/update/create.tf")
	configUpdate, _ := api.ReadTfConfig(t, "testcases/update/update.tf")

	providerFactories := map[string]func() (*schema.Provider, error){
		"dynatrace": func() (*schema.Provider, error) {
			return provider.Provider(), nil
		},
	}

	testCase := resource.TestCase{
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: configCreate,
				Check:  checkSyntheticV2Configuration(t, service, 120000, 60000, true),
			},
			{
				Config: configUpdate,
				Check:  checkSyntheticV2Configuration(t, service, 180000, 90000, false),
			},
		},
	}
	resource.Test(t, testCase)
}

func checkSyntheticV2Configuration(t *testing.T, service settings.CRUDService[*configurationSettings.Configuration], bmMonitorTimeout int64, bmStepTimeout int64, maintenanceWindowsExcludedFromAvailability bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		t.Helper()
		for range 5 {
			assert.Eventually(t, func() bool {
				conf := configurationSettings.Configuration{}
				err := service.Get(t.Context(), "", &conf)
				require.NoError(t, err)
				return conf.BmMonitorTimeout == bmMonitorTimeout &&
					conf.BmStepTimeout == bmStepTimeout &&
					conf.MaintenanceWindowsExcludedFromAvailability == maintenanceWindowsExcludedFromAvailability
			}, eventualConsistencyTime, time.Second)
		}
		return nil
	}
}
