//go:build integration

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
	"testing"
	"time"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing/api"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
)

// The API is eventually consistent (e.g. tags and thresholds show up late). As the read after create/update is skipped, the state holds the
// configured values, so a fixed duration is waited before the plan after apply is checked (the legacy network monitor needed more than 50s)
var eventualConsistencyTime = 70 * time.Second

func TestAccSyntheticNetworkMonitors(t *testing.T) {
	t.Skip()
	api.TestAcc(t, api.TestAccOptions{Check: waitForConsistency(t)})
}

func TestAccTestCasesSyntheticNetworkMonitors(t *testing.T) {
	t.Skip()
	api.TestAccTestCases(t, api.TestCaseAccOptions{Check: waitForConsistency(t)})
}

func waitForConsistency(t *testing.T) func(s *terraform.State) error {
	return func(s *terraform.State) error {
		res := api.GetFirstResource(s)
		require.NotNil(t, res)
		for _, attribute := range []string{"tags.#", "performance_thresholds.#"} {
			if val, ok := res.Primary.Attributes[attribute]; ok && val != "" && val != "0" {
				time.Sleep(eventualConsistencyTime)
				break
			}
		}
		return nil
	}
}
