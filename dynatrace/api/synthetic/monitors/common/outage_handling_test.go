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

package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOutageHandling_HandlePreconditions_DoesNotSetDefaults(t *testing.T) {
	oh := OutageHandling{GlobalOutages: true}

	assert.NoError(t, oh.HandlePreconditions())
	assert.Nil(t, oh.GlobalConsecutiveOutageCountThreshold)
}

func TestOutageHandling_HandlePreconditions_ThresholdWithoutOutages_Error(t *testing.T) {
	cases := []struct {
		name string
		oh   OutageHandling
	}{
		{name: "global", oh: OutageHandling{GlobalConsecutiveOutageCountThreshold: new(3)}},
		{name: "local consecutive", oh: OutageHandling{GlobalOutages: true, LocalConsecutiveOutageCountThreshold: new(3)}},
		{name: "local location", oh: OutageHandling{GlobalOutages: true, LocalLocationOutageCountThreshold: new(3)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Error(t, tc.oh.HandlePreconditions())
		})
	}
}
