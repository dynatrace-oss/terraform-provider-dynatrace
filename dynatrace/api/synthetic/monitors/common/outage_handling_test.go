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

func TestOutageHandling_HandlePreconditions_ValidConfigurations(t *testing.T) {
	cases := []struct {
		name string
		oh   OutageHandling
	}{
		{name: "no outages", oh: OutageHandling{}},
		{name: "global", oh: OutageHandling{GlobalOutages: true, GlobalConsecutiveOutageCountThreshold: new(1)}},
		{name: "local", oh: OutageHandling{LocalOutages: true, LocalConsecutiveOutageCountThreshold: new(3), LocalLocationOutageCountThreshold: new(1)}},
		{name: "global and local", oh: OutageHandling{
			GlobalOutages:                         true,
			GlobalConsecutiveOutageCountThreshold: new(2),
			LocalOutages:                          true,
			LocalConsecutiveOutageCountThreshold:  new(5),
			LocalLocationOutageCountThreshold:     new(0),
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.NoError(t, tc.oh.HandlePreconditions())
		})
	}
}

func TestOutageHandling_HandlePreconditions_DoesNotSetDefaults(t *testing.T) {
	oh := OutageHandling{}

	assert.NoError(t, oh.HandlePreconditions())
	assert.Nil(t, oh.GlobalConsecutiveOutageCountThreshold)
	assert.Nil(t, oh.LocalConsecutiveOutageCountThreshold)
	assert.Nil(t, oh.LocalLocationOutageCountThreshold)
}

func TestOutageHandling_HandlePreconditions_ThresholdWithoutOutages_Error(t *testing.T) {
	cases := []struct {
		name string
		oh   OutageHandling
	}{
		{name: "global", oh: OutageHandling{GlobalConsecutiveOutageCountThreshold: new(3)}},
		{name: "local consecutive", oh: OutageHandling{LocalConsecutiveOutageCountThreshold: new(3)}},
		{name: "local location", oh: OutageHandling{LocalLocationOutageCountThreshold: new(3)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.ErrorContains(t, tc.oh.HandlePreconditions(), "must not be specified unless")
		})
	}
}

func TestOutageHandling_HandlePreconditions_OutagesWithoutThreshold_Error(t *testing.T) {
	cases := []struct {
		name     string
		oh       OutageHandling
		expected string
	}{
		{name: "global", oh: OutageHandling{GlobalOutages: true}, expected: "'global_consecutive_outage_count_threshold' must be specified"},
		{name: "local consecutive", oh: OutageHandling{LocalOutages: true, LocalLocationOutageCountThreshold: new(1)}, expected: "'local_consecutive_outage_count_threshold' must be specified"},
		{name: "local location", oh: OutageHandling{LocalOutages: true, LocalConsecutiveOutageCountThreshold: new(3)}, expected: "'local_location_outage_count_threshold' must be specified"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.ErrorContains(t, tc.oh.HandlePreconditions(), tc.expected)
		})
	}
}
