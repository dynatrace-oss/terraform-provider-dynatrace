/**
* @license
* Copyright 2025 Dynatrace LLC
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

package buckets

import (
	"github.com/dynatrace-oss/terraform-provider-dynatrace/terraform/hcl"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type Bucket struct {
	Name                   string  `json:"bucketName"`                       // The name / id of the bucket definition
	DisplayName            string  `json:"displayName"`                      // The name of the bucket definition when visualized within the UI
	BucketClass            *string `json:"bucketClass,omitempty"`            // Classification of the bucket. Determines the ingest mode. Allowed values: live, historic. Defaults to live if not specified. Historic buckets are only supported for table 'logs'.
	Table                  Table   `json:"table"`                            // The table the bucket definition applies to. Possible values are `logs`, `events`, `bizevents`, `spans`, `security.events`, `user.sessions`, `user.events`, `user.live_sessions`, `metrics`.
	IncludedQueryLimitDays *int    `json:"includedQueryLimitDays,omitempty"` // The period in days in which queries from the bucket are included in the pricing model.
	MetricInterval         *string `json:"metricInterval,omitempty"`         // Interval of aggregated metric data. Only applies to metric buckets. Only PT1M is currently supported for custom metric buckets.
	RetentionDays          int     `json:"retentionDays"`                    // The retention in days
	Status                 Status  `json:"status,omitempty"`                 // The current status of the bucket definition. Possible values are `creating`, `active`, `updating` and `deleting`
	Version                int     `json:"version"`                          // The REST API keeps track of changes by increasing that value with every update
}

func (me *Bucket) Schema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"name": {
			Type:        schema.TypeString,
			Description: "The name / id of the bucket definition",
			Required:    true,
			ForceNew:    true,
		},
		"bucket_class": {
			Type:        schema.TypeString,
			Description: "Classification of the bucket. Determines the ingest mode. Allowed values: live, historic. Defaults to live if not specified. Historic buckets are only supported for table 'logs'.",
			Optional:    true,
			// API returned default
			Default: "live",
		},
		"table": {
			Type:        schema.TypeString,
			Description: "The table the bucket definition applies to. Possible values are `logs`, `events`, `bizevents`, `spans`, `security.events`, `user.sessions`, `user.events`, `user.live_sessions`, `metrics`. Changing this attribute will result in deleting and re-creating the bucket definition",
			Required:    true,
			ForceNew:    true,
		},
		"display_name": {
			Type:        schema.TypeString,
			Description: "The name of the bucket definition when visualized within the UI",
			Optional:    true,
		},
		"retention": {
			Type:        schema.TypeInt,
			Description: "The retention of stored data in days",
			Required:    true,
		},
		"included_query_limit_days": {
			Type:        schema.TypeInt,
			Description: "The period in days in which queries from the bucket are included in the pricing model",
			Optional:    true,
		},
		"metric_interval": {
			Type:        schema.TypeString,
			Description: "Interval of aggregated metric data. Only applies to metric buckets. Only `PT1M` is currently supported for custom metric buckets",
			Optional:    true,
		},
		"status": {
			Type:        schema.TypeString,
			Description: "The status of the bucket definition. Usually has the value `active` unless an update or delete is currently happening",
			Computed:    true,
		},
	}
}

func (me *Bucket) ForUpdate() *BucketUpdate {
	return &BucketUpdate{
		DisplayName:   me.DisplayName,
		RetentionDays: me.RetentionDays,
	}
}

func (me *Bucket) MarshalHCL(properties hcl.Properties) error {
	return properties.EncodeAll(map[string]any{
		"name":                      me.Name,
		"bucket_class":              me.BucketClass,
		"table":                     me.Table,
		"display_name":              me.DisplayName,
		"retention":                 me.RetentionDays,
		"included_query_limit_days": me.IncludedQueryLimitDays,
		"metric_interval":           me.MetricInterval,
		"status":                    me.Status,
	})
}

func (me *Bucket) UnmarshalHCL(decoder hcl.Decoder) error {
	return decoder.DecodeAll(map[string]any{
		"name":                      &me.Name,
		"bucket_class":              &me.BucketClass,
		"table":                     &me.Table,
		"display_name":              &me.DisplayName,
		"retention":                 &me.RetentionDays,
		"included_query_limit_days": &me.IncludedQueryLimitDays,
		"metric_interval":           &me.MetricInterval,
		"status":                    &me.Status,
	})
}

type BucketUpdate struct {
	DisplayName   string `json:"displayName"`   // TODO
	RetentionDays int    `json:"retentionDays"` // TODO
}

type Status string

var Statuses = struct {
	Creating Status
	Active   Status
	Updating Status
	Deleting Status
}{
	"creating",
	"active",
	"updating",
	"deleting",
}

type Table string

var Tables = struct {
	Logs      Table
	Spans     Table
	Events    Table
	BizEvents Table
}{
	"logs",
	"spans",
	"events",
	"bizevents",
}
