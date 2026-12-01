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
	"errors"
	"os"
	"path"
	"regexp"
	"strings"
	"testing"

	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider"
	"github.com/dynatrace-oss/terraform-provider-dynatrace/provider/envutils"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/require"
)

type TestCaseAccOptions struct {
	ExternalProviders map[string]resource.ExternalProvider
	// optional Check function that can be provided to run additional checks on the configuration
	Check func(s *terraform.State) error
}
type TestAccOptions struct {
	ExpectNonEmptyPlan bool
	ExternalProviders  map[string]resource.ExternalProvider
	// preset identifier to replace "#name#" and "${randomize}" in the config, if empty a random string will be generated
	Identifier string
	// optional Check function that can be provided to run additional checks on the configuration
	Check func(s *terraform.State) error
}

// TimeProvider for using artificial sleeps for eventual consistency issues
var TimeProvider = map[string]resource.ExternalProvider{"time": {Source: "hashicorp/time"}}

// AccEnvsGiven requires that the environment variables TF_ACC and DYNATRACE_ENV_URL are set for acceptance tests.
// If either of these environment variables is not set, the test will be skipped and the function will not return.
func AccEnvsGiven(t *testing.T) {
	t.Helper()
	if v := envutils.TFAcc.Get(); v == "" {
		t.Skip("TF_ACC has not been set for acceptance tests")
	}
	if v := envutils.DynatraceEnvURL.Get(); v == "" {
		t.Skip("DYNATRACE_ENV_URL has not been set for acceptance tests")
	}
}

// replaceWithIdentifier replaces "#name#" and "${randomize}" with a given identifier
func replaceWithIdentifier(config string, identifier string) string {
	config = strings.ReplaceAll(config, "#name#", identifier)
	return strings.ReplaceAll(config, "${randomize}", identifier)
}

// ReadTfConfig reads a config and replaces "#name#" and "${randomize}" with a random string
// Returns:
//   - The replaced config
//   - The random string that was used
func ReadTfConfig(t *testing.T, file string) (config string, identifier string) {
	identifier = acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	return ReadTfConfigWithIdentifier(t, file, identifier), identifier
}

// ReadTfConfigWithIdentifier reads a config and replaces "#name#" and "${randomize}" with a given identifier
func ReadTfConfigWithIdentifier(t *testing.T, file string, identifier string) string {
	t.Helper()
	content, err := os.ReadFile(file)
	require.NoError(t, err)

	return replaceWithIdentifier(string(content), identifier)
}

func readTestData(t *testing.T) []string {
	t.Helper()
	testDataFolders, _ := os.ReadDir("testdata")
	allFiles := make([]string, 0)

	for _, entry := range testDataFolders {
		if !entry.IsDir() {
			continue
		}
		folder := path.Join("testdata", entry.Name())

		entries, err := os.ReadDir(folder)
		require.NoError(t, err)

		for _, entry := range entries {
			if !strings.HasSuffix(entry.Name(), ".tf") || strings.HasSuffix(entry.Name(), "__providers__.tf") {
				continue
			}
			allFiles = append(allFiles, path.Join(folder, entry.Name()))
		}
	}
	return allFiles
}

// TestAcc executes all test files in the `testdata` folder ("testdata/*/*.tf")
// and validates all defined "output" to not be empty.
// Fail conditions could be
// - API errors during create and cleanup (GET, POST, DELETE)
// - Inconsistencies (GET after apply)
// - Non-empty plan after create
func TestAcc(t *testing.T, opts ...TestAccOptions) {
	t.Helper()

	AccEnvsGiven(t)

	allFiles := readTestData(t)

	for _, file := range allFiles {
		subTestName := strings.TrimPrefix(file, "testdata/")

		t.Run(subTestName, func(t *testing.T) {
			t.Helper()

			var config string
			if len(opts) > 0 && opts[0].Identifier != "" {
				// if an identifier is provided, use it to replace "#name#" and "${randomize}"
				config = ReadTfConfigWithIdentifier(t, file, opts[0].Identifier)
			} else {
				// otherwise, generate a random identifier
				config, _ = ReadTfConfig(t, file)
			}

			testCase := createTestCaseWithOptions(t, config, opts)
			resource.Test(t, testCase)
		})
	}
}

// TestAccClassicHybrid executes all test files in the `testdata` with classic credentials and platform credentials.
// Disables the envs set in the GitHub pipeline to ensure that the tests are executed with both credentials.
func TestAccClassicHybrid(t *testing.T, opts ...TestAccOptions) {
	TestAccClassic(t, opts...)
	TestAccPlatform(t, opts...)
}

// TestAccClassic executes all test files in the `testdata` with classic credentials.
func TestAccClassic(t *testing.T, opts ...TestAccOptions) {
	t.Run("Classic", func(t *testing.T) {
		t.Setenv("DT_CLIENT_SECRET", "")
		t.Setenv("DYNATRACE_WIF_AUDIENCE", "")
		TestAcc(t, opts...)
	})
}

// TestAccPlatform executes all test files in the `testdata` with platform credentials.
func TestAccPlatform(t *testing.T, opts ...TestAccOptions) {
	t.Run("Platform", func(t *testing.T) {
		t.Setenv("DYNATRACE_API_TOKEN", "")
		TestAcc(t, opts...)
	})
}

// TestAccSingle executes a single test/example file.  e.g., "testdata/terraform/example.tf"
// Fail conditions could be
// - API errors during create and cleanup (GET, POST, DELETE)
// - Inconsistencies (GET after apply)
// - Non-empty plan after create
func TestAccSingle(t *testing.T, file string, opts ...TestAccOptions) {
	t.Helper()

	AccEnvsGiven(t)

	config, _ := ReadTfConfig(t, file)

	testCase := createTestCaseWithOptions(t, config, opts)
	resource.Test(t, testCase)
}

type testCaseExecution struct {
	TestCases []resource.TestStep
	Name      string
}

func getTestCase(t *testing.T, folder string, testName string, opts TestCaseAccOptions) testCaseExecution {
	configCreate, identifier := ReadTfConfig(t, path.Join(folder, "create.tf"))
	configUpdate := ReadTfConfigWithIdentifier(t, path.Join(folder, "update.tf"), identifier)

	return testCaseExecution{
		TestCases: []resource.TestStep{
			{
				Config: configCreate,
				Check:  opts.Check,
			},
			{
				Config: configUpdate,
				Check:  opts.Check,
			},
		},
		Name: testName,
	}
}

func getTestCases(t *testing.T, opts TestCaseAccOptions) []testCaseExecution {
	testDataFolders, _ := os.ReadDir("testcases")
	testCases := make([]testCaseExecution, 0)

	for _, entry := range testDataFolders {
		if !entry.IsDir() {
			continue
		}
		folder := path.Join("testcases", entry.Name())

		testCases = append(testCases, getTestCase(t, folder, entry.Name(), opts))
	}
	return testCases
}

// TestAccTestCases reads the `testcases` folder and executes every create.tf and update.tf file per testcase folder inside
// Fail conditions could be
// - API errors during create, update, and cleanup (GET, POST, PUT, DELETE)
// - Inconsistencies (GET after apply)
// - Non-empty plan after create and update
func TestAccTestCases(t *testing.T, opts ...TestCaseAccOptions) {
	t.Helper()
	AccEnvsGiven(t)

	var options TestCaseAccOptions
	if len(opts) > 0 {
		options = opts[0]
	}

	for _, testCase := range getTestCases(t, options) {
		t.Run(testCase.Name, func(t *testing.T) {
			t.Helper()

			resource.Test(t, resource.TestCase{
				ProviderFactories: GetProviderFactories(),
				ExternalProviders: options.ExternalProviders,
				Steps:             testCase.TestCases,
			})
		})
	}
}

// TestAccTestCase executes a single test case. e.g., "testcases/update-sets" (containing create.tf and update.tf)
// useful different testcase setups or debugging
// Fail conditions could be
// - API errors during create, update, and cleanup (GET, POST, PUT, DELETE)
// - Inconsistencies (GET after apply)
// - Non-empty plan after create and update
func TestAccTestCase(t *testing.T, folder string, opts ...TestCaseAccOptions) {
	t.Helper()
	AccEnvsGiven(t)

	var options TestCaseAccOptions
	if len(opts) > 0 {
		options = opts[0]
	}

	resource.Test(t, resource.TestCase{
		ProviderFactories: GetProviderFactories(),
		ExternalProviders: options.ExternalProviders,
		Steps:             getTestCase(t, folder, "", options).TestCases,
	})
}

// TestAccParallel runs all tests in parallel by concatenating all configs into one and running them together.
// Make sure that the tests do not interfere with each other, e.g. by using unique names for resources.
func TestAccParallel(t *testing.T, opts ...TestAccOptions) {
	t.Helper()
	AccEnvsGiven(t)

	allFiles := readTestData(t)

	// concatenate all configs into one, so that they can be run in parallel
	var configs strings.Builder
	for _, file := range allFiles {
		config, _ := ReadTfConfig(t, file)
		configs.WriteString(config)
		configs.WriteByte('\n')
	}

	testCase := createTestCaseWithOptions(t, configs.String(), opts)
	resource.Test(t, testCase)
}

func createTestCaseWithOptions(t *testing.T, config string, opts []TestAccOptions) resource.TestCase {
	t.Helper()
	var options TestAccOptions
	if len(opts) > 0 {
		options = opts[0]
	}

	return resource.TestCase{
		ProviderFactories: GetProviderFactories(),
		ExternalProviders: options.ExternalProviders,
		Steps: []resource.TestStep{{
			Config: config, ExpectNonEmptyPlan: options.ExpectNonEmptyPlan,
			Check: func(s *terraform.State) error {
				var errs []error
				for key := range s.RootModule().Outputs {
					err := resource.TestMatchOutput(key, regexp.MustCompile(`.+`))(s)
					errs = append(errs, err)
				}
				if options.Check != nil {
					err := options.Check(s)
					errs = append(errs, err)
				}
				return errors.Join(errs...)
			},
		}},
	}
}

// GetProviderFactories returns our provider factory for use in resource.TestCase.
func GetProviderFactories() map[string]func() (*schema.Provider, error) {
	return map[string]func() (*schema.Provider, error){
		"dynatrace": func() (*schema.Provider, error) {
			return provider.Provider(), nil
		},
	}
}

// GetFirstResource returns the first "resource" of the state value
func GetFirstResource(s *terraform.State) *terraform.ResourceState {
	for name, res := range s.RootModule().Resources {
		if !strings.HasPrefix(name, "data.") {
			return res
		}
	}
	return nil
}
