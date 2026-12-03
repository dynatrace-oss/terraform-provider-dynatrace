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

package locations_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing/api"
)

const location = "dynatrace_synthetic_v2_location.example"

func TestAccDataSourceSyntheticV2Locations_Private(t *testing.T) {
	api.TestAccSingle(t, "testdata/terraform/private.tf", api.TestAccOptions{
		Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttrPair("data.dynatrace_synthetic_v2_location.by_id", "id", location, "id"),
			resource.TestCheckResourceAttrPair("data.dynatrace_synthetic_v2_location.by_id", "name", location, "name"),
			resource.TestCheckResourceAttrPair("data.dynatrace_synthetic_v2_location.by_id", "latitude", location, "latitude"),
			resource.TestCheckResourceAttrPair("data.dynatrace_synthetic_v2_location.by_id", "max_active_gate_count", location, "max_active_gate_count"),
			resource.TestCheckResourceAttr("data.dynatrace_synthetic_v2_location.by_id", "type", "PRIVATE"),
			resource.TestCheckResourceAttrPair("data.dynatrace_synthetic_v2_location.by_name", "id", location, "id"),
			resource.TestCheckResourceAttrPair("data.dynatrace_synthetic_v2_location.by_name", "city", location, "city"),
			resource.TestCheckResourceAttr("data.dynatrace_synthetic_v2_locations.private_by_name", "locations.#", "1"),
			resource.TestCheckResourceAttrPair("data.dynatrace_synthetic_v2_locations.private_by_name", "locations.0.id", location, "id"),
			resource.TestCheckResourceAttr("data.dynatrace_synthetic_v2_locations.private_by_name", "locations.0.type", "PRIVATE"),
		),
	})
}

func TestAccDataSourceSyntheticV2Locations_Public(t *testing.T) {
	api.TestAccSingle(t, "testdata/terraform/public.tf", api.TestAccOptions{
		Check: resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttrWith("data.dynatrace_synthetic_v2_locations.public", "locations.#", func(value string) error {
				if n, err := strconv.Atoi(value); err != nil || n == 0 {
					return fmt.Errorf("expected at least one public location, got %q", value)
				}
				return nil
			}),
			resource.TestCheckResourceAttr("data.dynatrace_synthetic_v2_locations.public", "locations.0.type", "PUBLIC"),
			resource.TestCheckResourceAttrSet("data.dynatrace_synthetic_v2_locations.public", "locations.0.cloud_platform"),
		),
	})
}
