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

package credentialsv2_test

import (
	"testing"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/dynatrace/testing/api"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestAccDataSourceCredentialsV2_Example(t *testing.T) {
	t.Skip("Test is skipped until the dynatrace_credentials_v2 resource, which the examples create credentials with, is enabled again")

	api.TestAccSingle(t, "testdata/terraform/example.tf", api.TestAccOptions{
		Check: onlyItemIs("data.dynatrace_credentials_v2.office365", "dynatrace_credentials_v2.office365"),
	})
}

func TestAccDataSourceCredentialsV2_AllFilters(t *testing.T) {
	t.Skip("Test is skipped until the dynatrace_credentials_v2 resource, which the examples create credentials with, is enabled again")

	api.TestAccSingle(t, "testdata/terraform/example-all-filters.tf", api.TestAccOptions{
		Check: onlyItemIs("data.dynatrace_credentials_v2.by_name_type_and_scope", "dynatrace_credentials_v2.token"),
	})
}

func onlyItemIs(dataSource string, credential string) resource.TestCheckFunc {
	return resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(dataSource, "items.#", "1"),
		resource.TestCheckResourceAttrPair(dataSource, "items.0.id", credential, "id"),
	)
}
