---
layout: ""
page_title: "dynatrace_openpipeline_v2_application_snapshots_pipelines Resource - terraform-provider-dynatrace"
subcategory: "OpenPipeline V2"
description: |-
  The resource `dynatrace_openpipeline_v2_application_snapshots_pipelines` covers configuration of OpenPipeline for application snapshots pipelines
---

# dynatrace_openpipeline_v2_application_snapshots_pipelines (Resource)

-> This resource requires the API token scopes **Read settings** (`settings.read`) and **Write settings** (`settings.write`)

-> This resource requires the OAuth scopes **Read settings** (`settings:objects:read`) and **Write settings** (`settings:objects:write`)

## Limitations
~> **Warning** If a resource is created using an API token or without setting `DYNATRACE_HTTP_OAUTH_PREFERENCE=true` (when both are used), the settings object's owner will remain empty.

An empty owner implies:
- The settings object becomes public, allowing other users with settings permissions to read and modify it.
- Changing the settings object's permissions will have no effect, meaning the `dynatrace_settings_permissions` resource can't alter its access.

When a settings object is created using platform credentials:
- The owner is set to the owner of the OAuth client or platform token.
- By default, the settings object is private; only the owner can read and modify it.
- Access modifiers can be managed using the `dynatrace_settings_permissions` resource.

We recommend using platform credentials to ensure a correct setup.
In case an API token is needed, we recommend setting `DYNATRACE_HTTP_OAUTH_PREFERENCE=true`.

## Dynatrace Documentation

- OpenPipeline - https://docs.dynatrace.com/docs/platform/openpipeline

## Export Example Usage

- `terraform-provider-dynatrace -export dynatrace_openpipeline_v2_application_snapshots_pipelines` downloads all existing OpenPipeline definitions for application snapshots pipelines

The full documentation of the export feature is available [here](https://dt-url.net/h203qmc).

## Resource Example Usage

```terraform
resource "dynatrace_openpipeline_v2_application_snapshots_pipelines" "example1" {
  display_name = "#name#"
  custom_id    = "#name#"
  group_role   = "compositionPipeline"
  routing      = "notRoutable"
  processing {
    processors {
      processor {
        type        = "drop"
        id          = "processor_Drop_unnecessary_records_3802"
        description = "Drop unnecessary records"
        matcher     = "not matchesPhrase(record.name, \"Warning\")"
        enabled     = true
      }
      processor {
        type        = "fieldsAdd"
        id          = "processor_Add_warning_flag_5434"
        description = "Add warning flag"
        matcher     = "matchesPhrase(record.name, \"Warning\")"
        sample_data = "{\n  \"record.name\": \"Warning record\" \n}"
        fields_add {
          fields {
            field {
              name       = "primary_tags.example"
              value      = "primary_tags.example"
              value_type = "string"
            }
          }
        }
        enabled = true
      }
      processor {
        type        = "fieldsRemove"
        id          = "processor_Remove_details_field_8539"
        description = "Remove details field"
        sample_data = "{\n  \"record.name\": \"Warning\",\n  \"record.details\": \"some record details\"\n}"
        matcher     = "isNotNull(record.details)"
        fields_remove {
          fields = ["primary_tags.example"]
        }
        enabled = true
      }
      processor {
        type        = "fieldsRename"
        id          = "processor_Rename_name_to_title_8530"
        description = "Rename name to title"
        sample_data = "{\n  \"record.name\": \"Warning\"\n}"
        matcher     = "true"
        fields_rename {
          fields {
            field {
              from_name = "primary_tags.example1"
              to_name   = "primary_tags.example2"
            }
          }
        }
        enabled = true
      }
      processor {
        type        = "dql"
        id          = "processor_Combine_title_and_summary_to_name_8808"
        description = "Combine title and summary to name"
        sample_data = "{\n  \"primary_tags.example\": \"Warning\",\n  \"primary_tags.example_summary\": \"Request failed\"\n}"
        matcher     = "true"
        dql {
          script = "fieldsAdd primary_tags.example_sanitized = concat(primary_tags.example, \" - \", primary_tags.example_summary)"
        }
        enabled = true
      }
    }
  }
  security_context {
    processors {
      processor {
        type        = "securityContext"
        id          = "processor_Use_dt.security_context_if_set_1080"
        description = "Use dt.security_context if set"
        matcher     = "isNotNull(dt.security_context)"
        security_context {
          value {
            type = "field"
            field {
              source_field_name = "dt.security_context"
            }
          }
        }
        enabled = true
      }
      processor {
        type        = "securityContext"
        id          = "processor_Assign_warnings_to_ACME_teams_if_no_context_set_5465"
        description = "Assign warnings to ACME teams if no context set"
        matcher     = "isNull(dt.security_context)"
        security_context {
          value {
            type                 = "multiValueConstant"
            multi_value_constant = ["ACME1", "ACME2"]
          }
        }
        enabled = true
      }
    }
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `custom_id` (String) Custom pipeline id
- `display_name` (String) Display name

### Optional

- `cost_allocation` (Block List, Max: 1) Cost allocation stage (see [below for nested schema](#nestedblock--cost_allocation))
- `data_extraction` (Block List, Max: 1) Data extraction stage (see [below for nested schema](#nestedblock--data_extraction))
- `davis` (Block List, Max: 1) Davis event extraction stage (see [below for nested schema](#nestedblock--davis))
- `group_role` (String) Group role. Possible values: `basePipeline`, `compositionPipeline`, `memberPipeline`
- `metadata_list` (Block List, Max: 1) Pipeline metadata list (see [below for nested schema](#nestedblock--metadata_list))
- `metric_extraction` (Block List, Max: 1) Metrics extraction stage (see [below for nested schema](#nestedblock--metric_extraction))
- `processing` (Block List, Max: 1) Processing stage (see [below for nested schema](#nestedblock--processing))
- `product_allocation` (Block List, Max: 1) Product allocation stage (see [below for nested schema](#nestedblock--product_allocation))
- `routing` (String) Routing. Possible values: `notRoutable`, `routable`
- `security` (Block List, Max: 1) Security stage (see [below for nested schema](#nestedblock--security))
- `security_context` (Block List, Max: 1) Security context stage (see [below for nested schema](#nestedblock--security_context))
- `smartscape_edge_extraction` (Block List, Max: 1) Smartscape edge extraction stage (see [below for nested schema](#nestedblock--smartscape_edge_extraction))
- `smartscape_node_extraction` (Block List, Max: 1) Smartscape node extraction stage (see [below for nested schema](#nestedblock--smartscape_node_extraction))
- `storage` (Block List, Max: 1) Storage stage (see [below for nested schema](#nestedblock--storage))

### Read-Only

- `id` (String) The ID of this resource.

<a id="nestedblock--cost_allocation"></a>
### Nested Schema for `cost_allocation`

Optional:

- `processors` (Block List, Max: 1) Processors of stage (see [below for nested schema](#nestedblock--cost_allocation--processors))

<a id="nestedblock--cost_allocation--processors"></a>
### Nested Schema for `cost_allocation.processors`

Required:

- `processor` (Block List, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor))

<a id="nestedblock--cost_allocation--processors--processor"></a>
### Nested Schema for `cost_allocation.processors.processor`

Required:

- `description` (String) No documentation available
- `enabled` (Boolean) This setting is enabled (`true`) or disabled (`false`)
- `id` (String) Processor identifier
- `type` (String) Processor type. Possible values: `azureLogForwarding`, `bizevent`, `bucketAssignment`, `costAllocation`, `counterMetric`, `dataMasking`, `davis`, `dql`, `drop`, `fieldsAdd`, `fieldsRemove`, `fieldsRename`, `geoLookup`, `histogramMetric`, `inlineLookup`, `jsonExtraction`, `noStorage`, `productAllocation`, `samplingAwareCounterMetric`, `samplingAwareHistogramMetric`, `samplingAwareValueMetric`, `sdlcEvent`, `securityContext`, `securityEvent`, `securityProblemExtraction`, `smartscapeEdge`, `smartscapeNode`, `technology`, `valueMetric`, `vulnerabilitySecurityProblem`

Optional:

- `azure_log_forwarding` (Block List, Max: 1) Azure log forwarding processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--azure_log_forwarding))
- `bizevent` (Block List, Max: 1) Bizevent extraction processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--bizevent))
- `bucket_assignment` (Block List, Max: 1) Bucket assignment processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--bucket_assignment))
- `cost_allocation` (Block List, Max: 1) Cost allocation processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--cost_allocation))
- `counter_metric` (Block List, Max: 1) Counter metric processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--counter_metric))
- `data_masking` (Block List, Max: 1) Data masking processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--data_masking))
- `davis` (Block List, Max: 1) Davis event extraction processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--davis))
- `dql` (Block List, Max: 1) DQL processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--dql))
- `fields_add` (Block List, Max: 1) Fields add processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--fields_add))
- `fields_remove` (Block List, Max: 1) Fields remove processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--fields_remove))
- `fields_rename` (Block List, Max: 1) Fields rename processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--fields_rename))
- `geo_lookup` (Block List, Max: 1) Geo lookup processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--geo_lookup))
- `histogram_metric` (Block List, Max: 1) Histogram metric processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--histogram_metric))
- `inline_lookup` (Block List, Max: 1) Inline lookup processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--inline_lookup))
- `json_extraction` (Block List, Max: 1) JSON extraction processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--json_extraction))
- `matcher` (String) [See our documentation](https://dt-url.net/bp234rv)
- `product_allocation` (Block List, Max: 1) Product allocation processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--product_allocation))
- `sample_data` (String) Sample data
- `sampling_aware_counter_metric` (Block List, Max: 1) Sampling-aware counter metric processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sampling_aware_counter_metric))
- `sampling_aware_histogram_metric` (Block List, Max: 1) Sampling aware histogram metric processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sampling_aware_histogram_metric))
- `sampling_aware_value_metric` (Block List, Max: 1) Sampling aware value metric processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sampling_aware_value_metric))
- `sdlc_event` (Block List, Max: 1) SdlcEvent extraction processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sdlc_event))
- `security_context` (Block List, Max: 1) Security context processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--security_context))
- `security_event` (Block List, Max: 1) Security event extraction processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--security_event))
- `security_problem_extraction` (Block List, Max: 1) Security problem extraction processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--security_problem_extraction))
- `smartscape_edge` (Block List, Max: 1) Smartscape edge extraction processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--smartscape_edge))
- `smartscape_node` (Block List, Max: 1) Smartscape node extraction processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--smartscape_node))
- `technology` (Block List, Max: 1) Technology processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--technology))
- `value_metric` (Block List, Max: 1) Value metric processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--value_metric))
- `vulnerability_security_problem` (Block List, Max: 1) Vulnerability security problem processor attributes (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--vulnerability_security_problem))

<a id="nestedblock--cost_allocation--processors--processor--azure_log_forwarding"></a>
### Nested Schema for `cost_allocation.processors.processor.azure_log_forwarding`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--azure_log_forwarding--field_extraction))
- `forwarder_config_id` (String) No documentation available

<a id="nestedblock--cost_allocation--processors--processor--azure_log_forwarding--field_extraction"></a>
### Nested Schema for `cost_allocation.processors.processor.azure_log_forwarding.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--azure_log_forwarding--field_extraction--include))

<a id="nestedblock--cost_allocation--processors--processor--azure_log_forwarding--field_extraction--include"></a>
### Nested Schema for `cost_allocation.processors.processor.azure_log_forwarding.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry))

<a id="nestedblock--cost_allocation--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `cost_allocation.processors.processor.azure_log_forwarding.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--cost_allocation--processors--processor--bizevent"></a>
### Nested Schema for `cost_allocation.processors.processor.bizevent`

Required:

- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--bizevent--event_provider))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--bizevent--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--bizevent--field_extraction))

<a id="nestedblock--cost_allocation--processors--processor--bizevent--event_provider"></a>
### Nested Schema for `cost_allocation.processors.processor.bizevent.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--bizevent--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--cost_allocation--processors--processor--bizevent--event_provider--field"></a>
### Nested Schema for `cost_allocation.processors.processor.bizevent.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--cost_allocation--processors--processor--bizevent--event_type"></a>
### Nested Schema for `cost_allocation.processors.processor.bizevent.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--bizevent--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--cost_allocation--processors--processor--bizevent--event_type--field"></a>
### Nested Schema for `cost_allocation.processors.processor.bizevent.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--cost_allocation--processors--processor--bizevent--field_extraction"></a>
### Nested Schema for `cost_allocation.processors.processor.bizevent.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--bizevent--field_extraction--include))

<a id="nestedblock--cost_allocation--processors--processor--bizevent--field_extraction--include"></a>
### Nested Schema for `cost_allocation.processors.processor.bizevent.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--bizevent--field_extraction--include--field_extraction_entry))

<a id="nestedblock--cost_allocation--processors--processor--bizevent--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `cost_allocation.processors.processor.bizevent.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--cost_allocation--processors--processor--bucket_assignment"></a>
### Nested Schema for `cost_allocation.processors.processor.bucket_assignment`

Required:

- `bucket_name` (String) Bucket name


<a id="nestedblock--cost_allocation--processors--processor--cost_allocation"></a>
### Nested Schema for `cost_allocation.processors.processor.cost_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set the cost allocation field (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--cost_allocation--value))

<a id="nestedblock--cost_allocation--processors--processor--cost_allocation--value"></a>
### Nested Schema for `cost_allocation.processors.processor.cost_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--cost_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--cost_allocation--processors--processor--cost_allocation--value--field"></a>
### Nested Schema for `cost_allocation.processors.processor.cost_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--cost_allocation--processors--processor--counter_metric"></a>
### Nested Schema for `cost_allocation.processors.processor.counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--counter_metric--dimensions))

<a id="nestedblock--cost_allocation--processors--processor--counter_metric--dimensions"></a>
### Nested Schema for `cost_allocation.processors.processor.counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--cost_allocation--processors--processor--counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `cost_allocation.processors.processor.counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--cost_allocation--processors--processor--data_masking"></a>
### Nested Schema for `cost_allocation.processors.processor.data_masking`

Required:

- `data_masking_fields` (List of String) Data masking fields
- `masking_rules` (Block List, Min: 1, Max: 1) Masking rules (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--data_masking--masking_rules))

<a id="nestedblock--cost_allocation--processors--processor--data_masking--masking_rules"></a>
### Nested Schema for `cost_allocation.processors.processor.data_masking.masking_rules`

Required:

- `masking_rule` (Block List, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--data_masking--masking_rules--masking_rule))

<a id="nestedblock--cost_allocation--processors--processor--data_masking--masking_rules--masking_rule"></a>
### Nested Schema for `cost_allocation.processors.processor.data_masking.masking_rules.masking_rule`

Required:

- `data_type` (String) Data type
- `masked_output` (String) Masked output
- `masking_strategy` (String) Masking strategy




<a id="nestedblock--cost_allocation--processors--processor--davis"></a>
### Nested Schema for `cost_allocation.processors.processor.davis`

Required:

- `properties` (Block List, Min: 1, Max: 1) No documentation available (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--davis--properties))

<a id="nestedblock--cost_allocation--processors--processor--davis--properties"></a>
### Nested Schema for `cost_allocation.processors.processor.davis.properties`

Required:

- `property` (Block List, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--davis--properties--property))

<a id="nestedblock--cost_allocation--processors--processor--davis--properties--property"></a>
### Nested Schema for `cost_allocation.processors.processor.davis.properties.property`

Required:

- `key` (String) No documentation available

Optional:

- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`
- `value` (String) No documentation available




<a id="nestedblock--cost_allocation--processors--processor--dql"></a>
### Nested Schema for `cost_allocation.processors.processor.dql`

Required:

- `script` (String) DQL script


<a id="nestedblock--cost_allocation--processors--processor--fields_add"></a>
### Nested Schema for `cost_allocation.processors.processor.fields_add`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to Add (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--fields_add--fields))

<a id="nestedblock--cost_allocation--processors--processor--fields_add--fields"></a>
### Nested Schema for `cost_allocation.processors.processor.fields_add.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--fields_add--fields--field))

<a id="nestedblock--cost_allocation--processors--processor--fields_add--fields--field"></a>
### Nested Schema for `cost_allocation.processors.processor.fields_add.fields.field`

Required:

- `name` (String) Fields's name

Optional:

- `multi_value` (List of String) Multi value
- `value` (String) Field's value
- `value_type` (String) Field value type. Possible values: `arrayString`, `boolean`, `double`, `long`, `string`




<a id="nestedblock--cost_allocation--processors--processor--fields_remove"></a>
### Nested Schema for `cost_allocation.processors.processor.fields_remove`

Required:

- `fields` (Set of String) Fields to remove


<a id="nestedblock--cost_allocation--processors--processor--fields_rename"></a>
### Nested Schema for `cost_allocation.processors.processor.fields_rename`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to rename (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--fields_rename--fields))

<a id="nestedblock--cost_allocation--processors--processor--fields_rename--fields"></a>
### Nested Schema for `cost_allocation.processors.processor.fields_rename.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--fields_rename--fields--field))

<a id="nestedblock--cost_allocation--processors--processor--fields_rename--fields--field"></a>
### Nested Schema for `cost_allocation.processors.processor.fields_rename.fields.field`

Required:

- `from_name` (String) Fields's name
- `to_name` (String) New field's name




<a id="nestedblock--cost_allocation--processors--processor--geo_lookup"></a>
### Nested Schema for `cost_allocation.processors.processor.geo_lookup`

Required:

- `ip_field_key` (String) The field key that contains the IP address to be resolved to a geo location.

Optional:

- `geo_field_prefix` (String) Optional prefix for all output geo fields. If specified, output fields will be prefixed as <prefix>.geo.<field>. If omitted, output fields will be geo.<field>.
- `output_fields` (Set of String) The geo fields to enrich the record with. If empty or not specified, the default fields (city name, country ISO code, country name, location) are used. Possible values: `cityName`, `continentIsoCode`, `continentName`, `countryIsoCode`, `countryName`, `location`, `postalCode`, `regionIsoCode`, `regionName`, `subdivisionIsoCodes`


<a id="nestedblock--cost_allocation--processors--processor--histogram_metric"></a>
### Nested Schema for `cost_allocation.processors.processor.histogram_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--histogram_metric--dimensions))

<a id="nestedblock--cost_allocation--processors--processor--histogram_metric--dimensions"></a>
### Nested Schema for `cost_allocation.processors.processor.histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--cost_allocation--processors--processor--histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `cost_allocation.processors.processor.histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--cost_allocation--processors--processor--inline_lookup"></a>
### Nested Schema for `cost_allocation.processors.processor.inline_lookup`

Required:

- `destination_field` (String) The field key to write the matched lookup value to.
- `inline_lookup_table` (String) The key-value pairs of the inline lookup table, encoded as a compact JSON string: [[["key1","key2"],"value1"],[["key3"],"value2"]].
- `source_field` (String) The field key whose value is looked up in the lookup table.

Optional:

- `default_value` (String) The value to write to the destination field when no lookup key matches. If absent, the destination field is left unchanged when no key matches.


<a id="nestedblock--cost_allocation--processors--processor--json_extraction"></a>
### Nested Schema for `cost_allocation.processors.processor.json_extraction`

Required:

- `max_nesting_depth` (Number) Maximum depth of nested JSON that is unwrapped.
- `max_objects_to_unwrap` (Number) Maximum number of JSON objects that are unwrapped.


<a id="nestedblock--cost_allocation--processors--processor--product_allocation"></a>
### Nested Schema for `cost_allocation.processors.processor.product_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set product allocation field (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--product_allocation--value))

<a id="nestedblock--cost_allocation--processors--processor--product_allocation--value"></a>
### Nested Schema for `cost_allocation.processors.processor.product_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--product_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--cost_allocation--processors--processor--product_allocation--value--field"></a>
### Nested Schema for `cost_allocation.processors.processor.product_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--cost_allocation--processors--processor--sampling_aware_counter_metric"></a>
### Nested Schema for `cost_allocation.processors.processor.sampling_aware_counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sampling_aware_counter_metric--dimensions))
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--cost_allocation--processors--processor--sampling_aware_counter_metric--dimensions"></a>
### Nested Schema for `cost_allocation.processors.processor.sampling_aware_counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--cost_allocation--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `cost_allocation.processors.processor.sampling_aware_counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--cost_allocation--processors--processor--sampling_aware_histogram_metric"></a>
### Nested Schema for `cost_allocation.processors.processor.sampling_aware_histogram_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sampling_aware_histogram_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--cost_allocation--processors--processor--sampling_aware_histogram_metric--dimensions"></a>
### Nested Schema for `cost_allocation.processors.processor.sampling_aware_histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--cost_allocation--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `cost_allocation.processors.processor.sampling_aware_histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--cost_allocation--processors--processor--sampling_aware_value_metric"></a>
### Nested Schema for `cost_allocation.processors.processor.sampling_aware_value_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sampling_aware_value_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--cost_allocation--processors--processor--sampling_aware_value_metric--dimensions"></a>
### Nested Schema for `cost_allocation.processors.processor.sampling_aware_value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--cost_allocation--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `cost_allocation.processors.processor.sampling_aware_value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--cost_allocation--processors--processor--sdlc_event"></a>
### Nested Schema for `cost_allocation.processors.processor.sdlc_event`

Required:

- `event_category` (Block List, Min: 1, Max: 1) Event category (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sdlc_event--event_category))
- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sdlc_event--event_provider))
- `event_status` (Block List, Min: 1, Max: 1) Event status (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sdlc_event--event_status))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sdlc_event--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sdlc_event--field_extraction))

<a id="nestedblock--cost_allocation--processors--processor--sdlc_event--event_category"></a>
### Nested Schema for `cost_allocation.processors.processor.sdlc_event.event_category`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sdlc_event--event_category--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--cost_allocation--processors--processor--sdlc_event--event_category--field"></a>
### Nested Schema for `cost_allocation.processors.processor.sdlc_event.event_category.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--cost_allocation--processors--processor--sdlc_event--event_provider"></a>
### Nested Schema for `cost_allocation.processors.processor.sdlc_event.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sdlc_event--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--cost_allocation--processors--processor--sdlc_event--event_provider--field"></a>
### Nested Schema for `cost_allocation.processors.processor.sdlc_event.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--cost_allocation--processors--processor--sdlc_event--event_status"></a>
### Nested Schema for `cost_allocation.processors.processor.sdlc_event.event_status`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sdlc_event--event_status--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--cost_allocation--processors--processor--sdlc_event--event_status--field"></a>
### Nested Schema for `cost_allocation.processors.processor.sdlc_event.event_status.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--cost_allocation--processors--processor--sdlc_event--event_type"></a>
### Nested Schema for `cost_allocation.processors.processor.sdlc_event.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sdlc_event--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--cost_allocation--processors--processor--sdlc_event--event_type--field"></a>
### Nested Schema for `cost_allocation.processors.processor.sdlc_event.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--cost_allocation--processors--processor--sdlc_event--field_extraction"></a>
### Nested Schema for `cost_allocation.processors.processor.sdlc_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sdlc_event--field_extraction--include))

<a id="nestedblock--cost_allocation--processors--processor--sdlc_event--field_extraction--include"></a>
### Nested Schema for `cost_allocation.processors.processor.sdlc_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--cost_allocation--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `cost_allocation.processors.processor.sdlc_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--cost_allocation--processors--processor--security_context"></a>
### Nested Schema for `cost_allocation.processors.processor.security_context`

Required:

- `value` (Block List, Min: 1, Max: 1) Security context value assignment (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--security_context--value))

<a id="nestedblock--cost_allocation--processors--processor--security_context--value"></a>
### Nested Schema for `cost_allocation.processors.processor.security_context.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--security_context--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--cost_allocation--processors--processor--security_context--value--field"></a>
### Nested Schema for `cost_allocation.processors.processor.security_context.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--cost_allocation--processors--processor--security_event"></a>
### Nested Schema for `cost_allocation.processors.processor.security_event`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--security_event--field_extraction))

<a id="nestedblock--cost_allocation--processors--processor--security_event--field_extraction"></a>
### Nested Schema for `cost_allocation.processors.processor.security_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--security_event--field_extraction--include))

<a id="nestedblock--cost_allocation--processors--processor--security_event--field_extraction--include"></a>
### Nested Schema for `cost_allocation.processors.processor.security_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--security_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--cost_allocation--processors--processor--security_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `cost_allocation.processors.processor.security_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--cost_allocation--processors--processor--security_problem_extraction"></a>
### Nested Schema for `cost_allocation.processors.processor.security_problem_extraction`

Required:

- `category` (String) No documentation available
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--security_problem_extraction--id_components))

Optional:

- `fields_copied_from_record` (List of String) Record fields copied verbatim onto the extracted security problem.
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--security_problem_extraction--node_name))
- `security_context` (Block List, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. If not set, no security context is written. (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--security_problem_extraction--security_context))

<a id="nestedblock--cost_allocation--processors--processor--security_problem_extraction--id_components"></a>
### Nested Schema for `cost_allocation.processors.processor.security_problem_extraction.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--security_problem_extraction--id_components--id_component))

<a id="nestedblock--cost_allocation--processors--processor--security_problem_extraction--id_components--id_component"></a>
### Nested Schema for `cost_allocation.processors.processor.security_problem_extraction.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--cost_allocation--processors--processor--security_problem_extraction--node_name"></a>
### Nested Schema for `cost_allocation.processors.processor.security_problem_extraction.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--security_problem_extraction--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--cost_allocation--processors--processor--security_problem_extraction--node_name--field"></a>
### Nested Schema for `cost_allocation.processors.processor.security_problem_extraction.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--cost_allocation--processors--processor--security_problem_extraction--security_context"></a>
### Nested Schema for `cost_allocation.processors.processor.security_problem_extraction.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context



<a id="nestedblock--cost_allocation--processors--processor--smartscape_edge"></a>
### Nested Schema for `cost_allocation.processors.processor.smartscape_edge`

Required:

- `edge_type` (String) Edge type
- `source_id_field_name` (String) Source ID field name
- `source_type` (String) Source type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type


<a id="nestedblock--cost_allocation--processors--processor--smartscape_node"></a>
### Nested Schema for `cost_allocation.processors.processor.smartscape_node`

Required:

- `extract_node` (Boolean) Extract node
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--smartscape_node--id_components))
- `node_id_field_name` (String) Node ID field name
- `node_type` (String) Node type

Optional:

- `fields_to_extract` (Block List, Max: 1) Fields to extract (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--smartscape_node--fields_to_extract))
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--smartscape_node--node_name))
- `node_validity_duration_minutes` (Number) Node validity duration
- `static_edges_to_extract` (Block List, Max: 1) Static edges to extract (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--smartscape_node--static_edges_to_extract))

<a id="nestedblock--cost_allocation--processors--processor--smartscape_node--id_components"></a>
### Nested Schema for `cost_allocation.processors.processor.smartscape_node.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--smartscape_node--id_components--id_component))

<a id="nestedblock--cost_allocation--processors--processor--smartscape_node--id_components--id_component"></a>
### Nested Schema for `cost_allocation.processors.processor.smartscape_node.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--cost_allocation--processors--processor--smartscape_node--fields_to_extract"></a>
### Nested Schema for `cost_allocation.processors.processor.smartscape_node.fields_to_extract`

Required:

- `smartscape_field_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry))

<a id="nestedblock--cost_allocation--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry"></a>
### Nested Schema for `cost_allocation.processors.processor.smartscape_node.fields_to_extract.smartscape_field_extraction_entry`

Required:

- `referenced_field_name` (String) Referenced field name

Optional:

- `field_name` (String) Field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`



<a id="nestedblock--cost_allocation--processors--processor--smartscape_node--node_name"></a>
### Nested Schema for `cost_allocation.processors.processor.smartscape_node.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--smartscape_node--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--cost_allocation--processors--processor--smartscape_node--node_name--field"></a>
### Nested Schema for `cost_allocation.processors.processor.smartscape_node.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--cost_allocation--processors--processor--smartscape_node--static_edges_to_extract"></a>
### Nested Schema for `cost_allocation.processors.processor.smartscape_node.static_edges_to_extract`

Required:

- `smartscape_static_edge_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry))

<a id="nestedblock--cost_allocation--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry"></a>
### Nested Schema for `cost_allocation.processors.processor.smartscape_node.static_edges_to_extract.smartscape_static_edge_extraction_entry`

Required:

- `edge_type` (String) Edge type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type




<a id="nestedblock--cost_allocation--processors--processor--technology"></a>
### Nested Schema for `cost_allocation.processors.processor.technology`

Required:

- `technology_id` (String) Technology ID

Optional:

- `custom_matcher` (String) Custom matching condition which should be used instead of technology matcher.


<a id="nestedblock--cost_allocation--processors--processor--value_metric"></a>
### Nested Schema for `cost_allocation.processors.processor.value_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--value_metric--dimensions))

<a id="nestedblock--cost_allocation--processors--processor--value_metric--dimensions"></a>
### Nested Schema for `cost_allocation.processors.processor.value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--cost_allocation--processors--processor--value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `cost_allocation.processors.processor.value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--cost_allocation--processors--processor--vulnerability_security_problem"></a>
### Nested Schema for `cost_allocation.processors.processor.vulnerability_security_problem`

Required:

- `security_context` (Block List, Min: 1, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. (see [below for nested schema](#nestedblock--cost_allocation--processors--processor--vulnerability_security_problem--security_context))

<a id="nestedblock--cost_allocation--processors--processor--vulnerability_security_problem--security_context"></a>
### Nested Schema for `cost_allocation.processors.processor.vulnerability_security_problem.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context






<a id="nestedblock--data_extraction"></a>
### Nested Schema for `data_extraction`

Optional:

- `processors` (Block List, Max: 1) Processors of stage (see [below for nested schema](#nestedblock--data_extraction--processors))

<a id="nestedblock--data_extraction--processors"></a>
### Nested Schema for `data_extraction.processors`

Required:

- `processor` (Block List, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor))

<a id="nestedblock--data_extraction--processors--processor"></a>
### Nested Schema for `data_extraction.processors.processor`

Required:

- `description` (String) No documentation available
- `enabled` (Boolean) This setting is enabled (`true`) or disabled (`false`)
- `id` (String) Processor identifier
- `type` (String) Processor type. Possible values: `azureLogForwarding`, `bizevent`, `bucketAssignment`, `costAllocation`, `counterMetric`, `dataMasking`, `davis`, `dql`, `drop`, `fieldsAdd`, `fieldsRemove`, `fieldsRename`, `geoLookup`, `histogramMetric`, `inlineLookup`, `jsonExtraction`, `noStorage`, `productAllocation`, `samplingAwareCounterMetric`, `samplingAwareHistogramMetric`, `samplingAwareValueMetric`, `sdlcEvent`, `securityContext`, `securityEvent`, `securityProblemExtraction`, `smartscapeEdge`, `smartscapeNode`, `technology`, `valueMetric`, `vulnerabilitySecurityProblem`

Optional:

- `azure_log_forwarding` (Block List, Max: 1) Azure log forwarding processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--azure_log_forwarding))
- `bizevent` (Block List, Max: 1) Bizevent extraction processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--bizevent))
- `bucket_assignment` (Block List, Max: 1) Bucket assignment processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--bucket_assignment))
- `cost_allocation` (Block List, Max: 1) Cost allocation processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--cost_allocation))
- `counter_metric` (Block List, Max: 1) Counter metric processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--counter_metric))
- `data_masking` (Block List, Max: 1) Data masking processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--data_masking))
- `davis` (Block List, Max: 1) Davis event extraction processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--davis))
- `dql` (Block List, Max: 1) DQL processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--dql))
- `fields_add` (Block List, Max: 1) Fields add processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--fields_add))
- `fields_remove` (Block List, Max: 1) Fields remove processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--fields_remove))
- `fields_rename` (Block List, Max: 1) Fields rename processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--fields_rename))
- `geo_lookup` (Block List, Max: 1) Geo lookup processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--geo_lookup))
- `histogram_metric` (Block List, Max: 1) Histogram metric processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--histogram_metric))
- `inline_lookup` (Block List, Max: 1) Inline lookup processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--inline_lookup))
- `json_extraction` (Block List, Max: 1) JSON extraction processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--json_extraction))
- `matcher` (String) [See our documentation](https://dt-url.net/bp234rv)
- `product_allocation` (Block List, Max: 1) Product allocation processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--product_allocation))
- `sample_data` (String) Sample data
- `sampling_aware_counter_metric` (Block List, Max: 1) Sampling-aware counter metric processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sampling_aware_counter_metric))
- `sampling_aware_histogram_metric` (Block List, Max: 1) Sampling aware histogram metric processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sampling_aware_histogram_metric))
- `sampling_aware_value_metric` (Block List, Max: 1) Sampling aware value metric processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sampling_aware_value_metric))
- `sdlc_event` (Block List, Max: 1) SdlcEvent extraction processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sdlc_event))
- `security_context` (Block List, Max: 1) Security context processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--security_context))
- `security_event` (Block List, Max: 1) Security event extraction processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--security_event))
- `security_problem_extraction` (Block List, Max: 1) Security problem extraction processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--security_problem_extraction))
- `smartscape_edge` (Block List, Max: 1) Smartscape edge extraction processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--smartscape_edge))
- `smartscape_node` (Block List, Max: 1) Smartscape node extraction processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--smartscape_node))
- `technology` (Block List, Max: 1) Technology processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--technology))
- `value_metric` (Block List, Max: 1) Value metric processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--value_metric))
- `vulnerability_security_problem` (Block List, Max: 1) Vulnerability security problem processor attributes (see [below for nested schema](#nestedblock--data_extraction--processors--processor--vulnerability_security_problem))

<a id="nestedblock--data_extraction--processors--processor--azure_log_forwarding"></a>
### Nested Schema for `data_extraction.processors.processor.azure_log_forwarding`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--data_extraction--processors--processor--azure_log_forwarding--field_extraction))
- `forwarder_config_id` (String) No documentation available

<a id="nestedblock--data_extraction--processors--processor--azure_log_forwarding--field_extraction"></a>
### Nested Schema for `data_extraction.processors.processor.azure_log_forwarding.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--data_extraction--processors--processor--azure_log_forwarding--field_extraction--include))

<a id="nestedblock--data_extraction--processors--processor--azure_log_forwarding--field_extraction--include"></a>
### Nested Schema for `data_extraction.processors.processor.azure_log_forwarding.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry))

<a id="nestedblock--data_extraction--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `data_extraction.processors.processor.azure_log_forwarding.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--data_extraction--processors--processor--bizevent"></a>
### Nested Schema for `data_extraction.processors.processor.bizevent`

Required:

- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--data_extraction--processors--processor--bizevent--event_provider))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--data_extraction--processors--processor--bizevent--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--data_extraction--processors--processor--bizevent--field_extraction))

<a id="nestedblock--data_extraction--processors--processor--bizevent--event_provider"></a>
### Nested Schema for `data_extraction.processors.processor.bizevent.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--data_extraction--processors--processor--bizevent--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--data_extraction--processors--processor--bizevent--event_provider--field"></a>
### Nested Schema for `data_extraction.processors.processor.bizevent.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--data_extraction--processors--processor--bizevent--event_type"></a>
### Nested Schema for `data_extraction.processors.processor.bizevent.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--data_extraction--processors--processor--bizevent--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--data_extraction--processors--processor--bizevent--event_type--field"></a>
### Nested Schema for `data_extraction.processors.processor.bizevent.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--data_extraction--processors--processor--bizevent--field_extraction"></a>
### Nested Schema for `data_extraction.processors.processor.bizevent.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--data_extraction--processors--processor--bizevent--field_extraction--include))

<a id="nestedblock--data_extraction--processors--processor--bizevent--field_extraction--include"></a>
### Nested Schema for `data_extraction.processors.processor.bizevent.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--bizevent--field_extraction--include--field_extraction_entry))

<a id="nestedblock--data_extraction--processors--processor--bizevent--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `data_extraction.processors.processor.bizevent.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--data_extraction--processors--processor--bucket_assignment"></a>
### Nested Schema for `data_extraction.processors.processor.bucket_assignment`

Required:

- `bucket_name` (String) Bucket name


<a id="nestedblock--data_extraction--processors--processor--cost_allocation"></a>
### Nested Schema for `data_extraction.processors.processor.cost_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set the cost allocation field (see [below for nested schema](#nestedblock--data_extraction--processors--processor--cost_allocation--value))

<a id="nestedblock--data_extraction--processors--processor--cost_allocation--value"></a>
### Nested Schema for `data_extraction.processors.processor.cost_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--data_extraction--processors--processor--cost_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--data_extraction--processors--processor--cost_allocation--value--field"></a>
### Nested Schema for `data_extraction.processors.processor.cost_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--data_extraction--processors--processor--counter_metric"></a>
### Nested Schema for `data_extraction.processors.processor.counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--data_extraction--processors--processor--counter_metric--dimensions))

<a id="nestedblock--data_extraction--processors--processor--counter_metric--dimensions"></a>
### Nested Schema for `data_extraction.processors.processor.counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--data_extraction--processors--processor--counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `data_extraction.processors.processor.counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--data_extraction--processors--processor--data_masking"></a>
### Nested Schema for `data_extraction.processors.processor.data_masking`

Required:

- `data_masking_fields` (List of String) Data masking fields
- `masking_rules` (Block List, Min: 1, Max: 1) Masking rules (see [below for nested schema](#nestedblock--data_extraction--processors--processor--data_masking--masking_rules))

<a id="nestedblock--data_extraction--processors--processor--data_masking--masking_rules"></a>
### Nested Schema for `data_extraction.processors.processor.data_masking.masking_rules`

Required:

- `masking_rule` (Block List, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--data_masking--masking_rules--masking_rule))

<a id="nestedblock--data_extraction--processors--processor--data_masking--masking_rules--masking_rule"></a>
### Nested Schema for `data_extraction.processors.processor.data_masking.masking_rules.masking_rule`

Required:

- `data_type` (String) Data type
- `masked_output` (String) Masked output
- `masking_strategy` (String) Masking strategy




<a id="nestedblock--data_extraction--processors--processor--davis"></a>
### Nested Schema for `data_extraction.processors.processor.davis`

Required:

- `properties` (Block List, Min: 1, Max: 1) No documentation available (see [below for nested schema](#nestedblock--data_extraction--processors--processor--davis--properties))

<a id="nestedblock--data_extraction--processors--processor--davis--properties"></a>
### Nested Schema for `data_extraction.processors.processor.davis.properties`

Required:

- `property` (Block List, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--davis--properties--property))

<a id="nestedblock--data_extraction--processors--processor--davis--properties--property"></a>
### Nested Schema for `data_extraction.processors.processor.davis.properties.property`

Required:

- `key` (String) No documentation available

Optional:

- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`
- `value` (String) No documentation available




<a id="nestedblock--data_extraction--processors--processor--dql"></a>
### Nested Schema for `data_extraction.processors.processor.dql`

Required:

- `script` (String) DQL script


<a id="nestedblock--data_extraction--processors--processor--fields_add"></a>
### Nested Schema for `data_extraction.processors.processor.fields_add`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to Add (see [below for nested schema](#nestedblock--data_extraction--processors--processor--fields_add--fields))

<a id="nestedblock--data_extraction--processors--processor--fields_add--fields"></a>
### Nested Schema for `data_extraction.processors.processor.fields_add.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--fields_add--fields--field))

<a id="nestedblock--data_extraction--processors--processor--fields_add--fields--field"></a>
### Nested Schema for `data_extraction.processors.processor.fields_add.fields.field`

Required:

- `name` (String) Fields's name

Optional:

- `multi_value` (List of String) Multi value
- `value` (String) Field's value
- `value_type` (String) Field value type. Possible values: `arrayString`, `boolean`, `double`, `long`, `string`




<a id="nestedblock--data_extraction--processors--processor--fields_remove"></a>
### Nested Schema for `data_extraction.processors.processor.fields_remove`

Required:

- `fields` (Set of String) Fields to remove


<a id="nestedblock--data_extraction--processors--processor--fields_rename"></a>
### Nested Schema for `data_extraction.processors.processor.fields_rename`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to rename (see [below for nested schema](#nestedblock--data_extraction--processors--processor--fields_rename--fields))

<a id="nestedblock--data_extraction--processors--processor--fields_rename--fields"></a>
### Nested Schema for `data_extraction.processors.processor.fields_rename.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--fields_rename--fields--field))

<a id="nestedblock--data_extraction--processors--processor--fields_rename--fields--field"></a>
### Nested Schema for `data_extraction.processors.processor.fields_rename.fields.field`

Required:

- `from_name` (String) Fields's name
- `to_name` (String) New field's name




<a id="nestedblock--data_extraction--processors--processor--geo_lookup"></a>
### Nested Schema for `data_extraction.processors.processor.geo_lookup`

Required:

- `ip_field_key` (String) The field key that contains the IP address to be resolved to a geo location.

Optional:

- `geo_field_prefix` (String) Optional prefix for all output geo fields. If specified, output fields will be prefixed as <prefix>.geo.<field>. If omitted, output fields will be geo.<field>.
- `output_fields` (Set of String) The geo fields to enrich the record with. If empty or not specified, the default fields (city name, country ISO code, country name, location) are used. Possible values: `cityName`, `continentIsoCode`, `continentName`, `countryIsoCode`, `countryName`, `location`, `postalCode`, `regionIsoCode`, `regionName`, `subdivisionIsoCodes`


<a id="nestedblock--data_extraction--processors--processor--histogram_metric"></a>
### Nested Schema for `data_extraction.processors.processor.histogram_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--data_extraction--processors--processor--histogram_metric--dimensions))

<a id="nestedblock--data_extraction--processors--processor--histogram_metric--dimensions"></a>
### Nested Schema for `data_extraction.processors.processor.histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--data_extraction--processors--processor--histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `data_extraction.processors.processor.histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--data_extraction--processors--processor--inline_lookup"></a>
### Nested Schema for `data_extraction.processors.processor.inline_lookup`

Required:

- `destination_field` (String) The field key to write the matched lookup value to.
- `inline_lookup_table` (String) The key-value pairs of the inline lookup table, encoded as a compact JSON string: [[["key1","key2"],"value1"],[["key3"],"value2"]].
- `source_field` (String) The field key whose value is looked up in the lookup table.

Optional:

- `default_value` (String) The value to write to the destination field when no lookup key matches. If absent, the destination field is left unchanged when no key matches.


<a id="nestedblock--data_extraction--processors--processor--json_extraction"></a>
### Nested Schema for `data_extraction.processors.processor.json_extraction`

Required:

- `max_nesting_depth` (Number) Maximum depth of nested JSON that is unwrapped.
- `max_objects_to_unwrap` (Number) Maximum number of JSON objects that are unwrapped.


<a id="nestedblock--data_extraction--processors--processor--product_allocation"></a>
### Nested Schema for `data_extraction.processors.processor.product_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set product allocation field (see [below for nested schema](#nestedblock--data_extraction--processors--processor--product_allocation--value))

<a id="nestedblock--data_extraction--processors--processor--product_allocation--value"></a>
### Nested Schema for `data_extraction.processors.processor.product_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--data_extraction--processors--processor--product_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--data_extraction--processors--processor--product_allocation--value--field"></a>
### Nested Schema for `data_extraction.processors.processor.product_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--data_extraction--processors--processor--sampling_aware_counter_metric"></a>
### Nested Schema for `data_extraction.processors.processor.sampling_aware_counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sampling_aware_counter_metric--dimensions))
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--data_extraction--processors--processor--sampling_aware_counter_metric--dimensions"></a>
### Nested Schema for `data_extraction.processors.processor.sampling_aware_counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--data_extraction--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `data_extraction.processors.processor.sampling_aware_counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--data_extraction--processors--processor--sampling_aware_histogram_metric"></a>
### Nested Schema for `data_extraction.processors.processor.sampling_aware_histogram_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sampling_aware_histogram_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--data_extraction--processors--processor--sampling_aware_histogram_metric--dimensions"></a>
### Nested Schema for `data_extraction.processors.processor.sampling_aware_histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--data_extraction--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `data_extraction.processors.processor.sampling_aware_histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--data_extraction--processors--processor--sampling_aware_value_metric"></a>
### Nested Schema for `data_extraction.processors.processor.sampling_aware_value_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sampling_aware_value_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--data_extraction--processors--processor--sampling_aware_value_metric--dimensions"></a>
### Nested Schema for `data_extraction.processors.processor.sampling_aware_value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--data_extraction--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `data_extraction.processors.processor.sampling_aware_value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--data_extraction--processors--processor--sdlc_event"></a>
### Nested Schema for `data_extraction.processors.processor.sdlc_event`

Required:

- `event_category` (Block List, Min: 1, Max: 1) Event category (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sdlc_event--event_category))
- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sdlc_event--event_provider))
- `event_status` (Block List, Min: 1, Max: 1) Event status (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sdlc_event--event_status))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sdlc_event--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sdlc_event--field_extraction))

<a id="nestedblock--data_extraction--processors--processor--sdlc_event--event_category"></a>
### Nested Schema for `data_extraction.processors.processor.sdlc_event.event_category`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sdlc_event--event_category--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--data_extraction--processors--processor--sdlc_event--event_category--field"></a>
### Nested Schema for `data_extraction.processors.processor.sdlc_event.event_category.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--data_extraction--processors--processor--sdlc_event--event_provider"></a>
### Nested Schema for `data_extraction.processors.processor.sdlc_event.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sdlc_event--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--data_extraction--processors--processor--sdlc_event--event_provider--field"></a>
### Nested Schema for `data_extraction.processors.processor.sdlc_event.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--data_extraction--processors--processor--sdlc_event--event_status"></a>
### Nested Schema for `data_extraction.processors.processor.sdlc_event.event_status`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sdlc_event--event_status--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--data_extraction--processors--processor--sdlc_event--event_status--field"></a>
### Nested Schema for `data_extraction.processors.processor.sdlc_event.event_status.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--data_extraction--processors--processor--sdlc_event--event_type"></a>
### Nested Schema for `data_extraction.processors.processor.sdlc_event.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sdlc_event--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--data_extraction--processors--processor--sdlc_event--event_type--field"></a>
### Nested Schema for `data_extraction.processors.processor.sdlc_event.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--data_extraction--processors--processor--sdlc_event--field_extraction"></a>
### Nested Schema for `data_extraction.processors.processor.sdlc_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sdlc_event--field_extraction--include))

<a id="nestedblock--data_extraction--processors--processor--sdlc_event--field_extraction--include"></a>
### Nested Schema for `data_extraction.processors.processor.sdlc_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--data_extraction--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `data_extraction.processors.processor.sdlc_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--data_extraction--processors--processor--security_context"></a>
### Nested Schema for `data_extraction.processors.processor.security_context`

Required:

- `value` (Block List, Min: 1, Max: 1) Security context value assignment (see [below for nested schema](#nestedblock--data_extraction--processors--processor--security_context--value))

<a id="nestedblock--data_extraction--processors--processor--security_context--value"></a>
### Nested Schema for `data_extraction.processors.processor.security_context.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--data_extraction--processors--processor--security_context--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--data_extraction--processors--processor--security_context--value--field"></a>
### Nested Schema for `data_extraction.processors.processor.security_context.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--data_extraction--processors--processor--security_event"></a>
### Nested Schema for `data_extraction.processors.processor.security_event`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--data_extraction--processors--processor--security_event--field_extraction))

<a id="nestedblock--data_extraction--processors--processor--security_event--field_extraction"></a>
### Nested Schema for `data_extraction.processors.processor.security_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--data_extraction--processors--processor--security_event--field_extraction--include))

<a id="nestedblock--data_extraction--processors--processor--security_event--field_extraction--include"></a>
### Nested Schema for `data_extraction.processors.processor.security_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--security_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--data_extraction--processors--processor--security_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `data_extraction.processors.processor.security_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--data_extraction--processors--processor--security_problem_extraction"></a>
### Nested Schema for `data_extraction.processors.processor.security_problem_extraction`

Required:

- `category` (String) No documentation available
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--data_extraction--processors--processor--security_problem_extraction--id_components))

Optional:

- `fields_copied_from_record` (List of String) Record fields copied verbatim onto the extracted security problem.
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--data_extraction--processors--processor--security_problem_extraction--node_name))
- `security_context` (Block List, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. If not set, no security context is written. (see [below for nested schema](#nestedblock--data_extraction--processors--processor--security_problem_extraction--security_context))

<a id="nestedblock--data_extraction--processors--processor--security_problem_extraction--id_components"></a>
### Nested Schema for `data_extraction.processors.processor.security_problem_extraction.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--security_problem_extraction--id_components--id_component))

<a id="nestedblock--data_extraction--processors--processor--security_problem_extraction--id_components--id_component"></a>
### Nested Schema for `data_extraction.processors.processor.security_problem_extraction.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--data_extraction--processors--processor--security_problem_extraction--node_name"></a>
### Nested Schema for `data_extraction.processors.processor.security_problem_extraction.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--data_extraction--processors--processor--security_problem_extraction--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--data_extraction--processors--processor--security_problem_extraction--node_name--field"></a>
### Nested Schema for `data_extraction.processors.processor.security_problem_extraction.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--data_extraction--processors--processor--security_problem_extraction--security_context"></a>
### Nested Schema for `data_extraction.processors.processor.security_problem_extraction.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context



<a id="nestedblock--data_extraction--processors--processor--smartscape_edge"></a>
### Nested Schema for `data_extraction.processors.processor.smartscape_edge`

Required:

- `edge_type` (String) Edge type
- `source_id_field_name` (String) Source ID field name
- `source_type` (String) Source type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type


<a id="nestedblock--data_extraction--processors--processor--smartscape_node"></a>
### Nested Schema for `data_extraction.processors.processor.smartscape_node`

Required:

- `extract_node` (Boolean) Extract node
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--data_extraction--processors--processor--smartscape_node--id_components))
- `node_id_field_name` (String) Node ID field name
- `node_type` (String) Node type

Optional:

- `fields_to_extract` (Block List, Max: 1) Fields to extract (see [below for nested schema](#nestedblock--data_extraction--processors--processor--smartscape_node--fields_to_extract))
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--data_extraction--processors--processor--smartscape_node--node_name))
- `node_validity_duration_minutes` (Number) Node validity duration
- `static_edges_to_extract` (Block List, Max: 1) Static edges to extract (see [below for nested schema](#nestedblock--data_extraction--processors--processor--smartscape_node--static_edges_to_extract))

<a id="nestedblock--data_extraction--processors--processor--smartscape_node--id_components"></a>
### Nested Schema for `data_extraction.processors.processor.smartscape_node.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--smartscape_node--id_components--id_component))

<a id="nestedblock--data_extraction--processors--processor--smartscape_node--id_components--id_component"></a>
### Nested Schema for `data_extraction.processors.processor.smartscape_node.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--data_extraction--processors--processor--smartscape_node--fields_to_extract"></a>
### Nested Schema for `data_extraction.processors.processor.smartscape_node.fields_to_extract`

Required:

- `smartscape_field_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry))

<a id="nestedblock--data_extraction--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry"></a>
### Nested Schema for `data_extraction.processors.processor.smartscape_node.fields_to_extract.smartscape_field_extraction_entry`

Required:

- `referenced_field_name` (String) Referenced field name

Optional:

- `field_name` (String) Field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`



<a id="nestedblock--data_extraction--processors--processor--smartscape_node--node_name"></a>
### Nested Schema for `data_extraction.processors.processor.smartscape_node.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--data_extraction--processors--processor--smartscape_node--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--data_extraction--processors--processor--smartscape_node--node_name--field"></a>
### Nested Schema for `data_extraction.processors.processor.smartscape_node.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--data_extraction--processors--processor--smartscape_node--static_edges_to_extract"></a>
### Nested Schema for `data_extraction.processors.processor.smartscape_node.static_edges_to_extract`

Required:

- `smartscape_static_edge_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry))

<a id="nestedblock--data_extraction--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry"></a>
### Nested Schema for `data_extraction.processors.processor.smartscape_node.static_edges_to_extract.smartscape_static_edge_extraction_entry`

Required:

- `edge_type` (String) Edge type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type




<a id="nestedblock--data_extraction--processors--processor--technology"></a>
### Nested Schema for `data_extraction.processors.processor.technology`

Required:

- `technology_id` (String) Technology ID

Optional:

- `custom_matcher` (String) Custom matching condition which should be used instead of technology matcher.


<a id="nestedblock--data_extraction--processors--processor--value_metric"></a>
### Nested Schema for `data_extraction.processors.processor.value_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--data_extraction--processors--processor--value_metric--dimensions))

<a id="nestedblock--data_extraction--processors--processor--value_metric--dimensions"></a>
### Nested Schema for `data_extraction.processors.processor.value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--data_extraction--processors--processor--value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--data_extraction--processors--processor--value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `data_extraction.processors.processor.value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--data_extraction--processors--processor--vulnerability_security_problem"></a>
### Nested Schema for `data_extraction.processors.processor.vulnerability_security_problem`

Required:

- `security_context` (Block List, Min: 1, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. (see [below for nested schema](#nestedblock--data_extraction--processors--processor--vulnerability_security_problem--security_context))

<a id="nestedblock--data_extraction--processors--processor--vulnerability_security_problem--security_context"></a>
### Nested Schema for `data_extraction.processors.processor.vulnerability_security_problem.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context






<a id="nestedblock--davis"></a>
### Nested Schema for `davis`

Optional:

- `processors` (Block List, Max: 1) Processors of stage (see [below for nested schema](#nestedblock--davis--processors))

<a id="nestedblock--davis--processors"></a>
### Nested Schema for `davis.processors`

Required:

- `processor` (Block List, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor))

<a id="nestedblock--davis--processors--processor"></a>
### Nested Schema for `davis.processors.processor`

Required:

- `description` (String) No documentation available
- `enabled` (Boolean) This setting is enabled (`true`) or disabled (`false`)
- `id` (String) Processor identifier
- `type` (String) Processor type. Possible values: `azureLogForwarding`, `bizevent`, `bucketAssignment`, `costAllocation`, `counterMetric`, `dataMasking`, `davis`, `dql`, `drop`, `fieldsAdd`, `fieldsRemove`, `fieldsRename`, `geoLookup`, `histogramMetric`, `inlineLookup`, `jsonExtraction`, `noStorage`, `productAllocation`, `samplingAwareCounterMetric`, `samplingAwareHistogramMetric`, `samplingAwareValueMetric`, `sdlcEvent`, `securityContext`, `securityEvent`, `securityProblemExtraction`, `smartscapeEdge`, `smartscapeNode`, `technology`, `valueMetric`, `vulnerabilitySecurityProblem`

Optional:

- `azure_log_forwarding` (Block List, Max: 1) Azure log forwarding processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--azure_log_forwarding))
- `bizevent` (Block List, Max: 1) Bizevent extraction processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--bizevent))
- `bucket_assignment` (Block List, Max: 1) Bucket assignment processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--bucket_assignment))
- `cost_allocation` (Block List, Max: 1) Cost allocation processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--cost_allocation))
- `counter_metric` (Block List, Max: 1) Counter metric processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--counter_metric))
- `data_masking` (Block List, Max: 1) Data masking processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--data_masking))
- `davis` (Block List, Max: 1) Davis event extraction processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--davis))
- `dql` (Block List, Max: 1) DQL processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--dql))
- `fields_add` (Block List, Max: 1) Fields add processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--fields_add))
- `fields_remove` (Block List, Max: 1) Fields remove processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--fields_remove))
- `fields_rename` (Block List, Max: 1) Fields rename processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--fields_rename))
- `geo_lookup` (Block List, Max: 1) Geo lookup processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--geo_lookup))
- `histogram_metric` (Block List, Max: 1) Histogram metric processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--histogram_metric))
- `inline_lookup` (Block List, Max: 1) Inline lookup processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--inline_lookup))
- `json_extraction` (Block List, Max: 1) JSON extraction processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--json_extraction))
- `matcher` (String) [See our documentation](https://dt-url.net/bp234rv)
- `product_allocation` (Block List, Max: 1) Product allocation processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--product_allocation))
- `sample_data` (String) Sample data
- `sampling_aware_counter_metric` (Block List, Max: 1) Sampling-aware counter metric processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--sampling_aware_counter_metric))
- `sampling_aware_histogram_metric` (Block List, Max: 1) Sampling aware histogram metric processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--sampling_aware_histogram_metric))
- `sampling_aware_value_metric` (Block List, Max: 1) Sampling aware value metric processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--sampling_aware_value_metric))
- `sdlc_event` (Block List, Max: 1) SdlcEvent extraction processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--sdlc_event))
- `security_context` (Block List, Max: 1) Security context processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--security_context))
- `security_event` (Block List, Max: 1) Security event extraction processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--security_event))
- `security_problem_extraction` (Block List, Max: 1) Security problem extraction processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--security_problem_extraction))
- `smartscape_edge` (Block List, Max: 1) Smartscape edge extraction processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--smartscape_edge))
- `smartscape_node` (Block List, Max: 1) Smartscape node extraction processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--smartscape_node))
- `technology` (Block List, Max: 1) Technology processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--technology))
- `value_metric` (Block List, Max: 1) Value metric processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--value_metric))
- `vulnerability_security_problem` (Block List, Max: 1) Vulnerability security problem processor attributes (see [below for nested schema](#nestedblock--davis--processors--processor--vulnerability_security_problem))

<a id="nestedblock--davis--processors--processor--azure_log_forwarding"></a>
### Nested Schema for `davis.processors.processor.azure_log_forwarding`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--davis--processors--processor--azure_log_forwarding--field_extraction))
- `forwarder_config_id` (String) No documentation available

<a id="nestedblock--davis--processors--processor--azure_log_forwarding--field_extraction"></a>
### Nested Schema for `davis.processors.processor.azure_log_forwarding.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--davis--processors--processor--azure_log_forwarding--field_extraction--include))

<a id="nestedblock--davis--processors--processor--azure_log_forwarding--field_extraction--include"></a>
### Nested Schema for `davis.processors.processor.azure_log_forwarding.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry))

<a id="nestedblock--davis--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `davis.processors.processor.azure_log_forwarding.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--davis--processors--processor--bizevent"></a>
### Nested Schema for `davis.processors.processor.bizevent`

Required:

- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--davis--processors--processor--bizevent--event_provider))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--davis--processors--processor--bizevent--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--davis--processors--processor--bizevent--field_extraction))

<a id="nestedblock--davis--processors--processor--bizevent--event_provider"></a>
### Nested Schema for `davis.processors.processor.bizevent.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--davis--processors--processor--bizevent--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--davis--processors--processor--bizevent--event_provider--field"></a>
### Nested Schema for `davis.processors.processor.bizevent.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--davis--processors--processor--bizevent--event_type"></a>
### Nested Schema for `davis.processors.processor.bizevent.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--davis--processors--processor--bizevent--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--davis--processors--processor--bizevent--event_type--field"></a>
### Nested Schema for `davis.processors.processor.bizevent.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--davis--processors--processor--bizevent--field_extraction"></a>
### Nested Schema for `davis.processors.processor.bizevent.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--davis--processors--processor--bizevent--field_extraction--include))

<a id="nestedblock--davis--processors--processor--bizevent--field_extraction--include"></a>
### Nested Schema for `davis.processors.processor.bizevent.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--bizevent--field_extraction--include--field_extraction_entry))

<a id="nestedblock--davis--processors--processor--bizevent--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `davis.processors.processor.bizevent.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--davis--processors--processor--bucket_assignment"></a>
### Nested Schema for `davis.processors.processor.bucket_assignment`

Required:

- `bucket_name` (String) Bucket name


<a id="nestedblock--davis--processors--processor--cost_allocation"></a>
### Nested Schema for `davis.processors.processor.cost_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set the cost allocation field (see [below for nested schema](#nestedblock--davis--processors--processor--cost_allocation--value))

<a id="nestedblock--davis--processors--processor--cost_allocation--value"></a>
### Nested Schema for `davis.processors.processor.cost_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--davis--processors--processor--cost_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--davis--processors--processor--cost_allocation--value--field"></a>
### Nested Schema for `davis.processors.processor.cost_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--davis--processors--processor--counter_metric"></a>
### Nested Schema for `davis.processors.processor.counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--davis--processors--processor--counter_metric--dimensions))

<a id="nestedblock--davis--processors--processor--counter_metric--dimensions"></a>
### Nested Schema for `davis.processors.processor.counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--davis--processors--processor--counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `davis.processors.processor.counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--davis--processors--processor--data_masking"></a>
### Nested Schema for `davis.processors.processor.data_masking`

Required:

- `data_masking_fields` (List of String) Data masking fields
- `masking_rules` (Block List, Min: 1, Max: 1) Masking rules (see [below for nested schema](#nestedblock--davis--processors--processor--data_masking--masking_rules))

<a id="nestedblock--davis--processors--processor--data_masking--masking_rules"></a>
### Nested Schema for `davis.processors.processor.data_masking.masking_rules`

Required:

- `masking_rule` (Block List, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--data_masking--masking_rules--masking_rule))

<a id="nestedblock--davis--processors--processor--data_masking--masking_rules--masking_rule"></a>
### Nested Schema for `davis.processors.processor.data_masking.masking_rules.masking_rule`

Required:

- `data_type` (String) Data type
- `masked_output` (String) Masked output
- `masking_strategy` (String) Masking strategy




<a id="nestedblock--davis--processors--processor--davis"></a>
### Nested Schema for `davis.processors.processor.davis`

Required:

- `properties` (Block List, Min: 1, Max: 1) No documentation available (see [below for nested schema](#nestedblock--davis--processors--processor--davis--properties))

<a id="nestedblock--davis--processors--processor--davis--properties"></a>
### Nested Schema for `davis.processors.processor.davis.properties`

Required:

- `property` (Block List, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--davis--properties--property))

<a id="nestedblock--davis--processors--processor--davis--properties--property"></a>
### Nested Schema for `davis.processors.processor.davis.properties.property`

Required:

- `key` (String) No documentation available

Optional:

- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`
- `value` (String) No documentation available




<a id="nestedblock--davis--processors--processor--dql"></a>
### Nested Schema for `davis.processors.processor.dql`

Required:

- `script` (String) DQL script


<a id="nestedblock--davis--processors--processor--fields_add"></a>
### Nested Schema for `davis.processors.processor.fields_add`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to Add (see [below for nested schema](#nestedblock--davis--processors--processor--fields_add--fields))

<a id="nestedblock--davis--processors--processor--fields_add--fields"></a>
### Nested Schema for `davis.processors.processor.fields_add.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--fields_add--fields--field))

<a id="nestedblock--davis--processors--processor--fields_add--fields--field"></a>
### Nested Schema for `davis.processors.processor.fields_add.fields.field`

Required:

- `name` (String) Fields's name

Optional:

- `multi_value` (List of String) Multi value
- `value` (String) Field's value
- `value_type` (String) Field value type. Possible values: `arrayString`, `boolean`, `double`, `long`, `string`




<a id="nestedblock--davis--processors--processor--fields_remove"></a>
### Nested Schema for `davis.processors.processor.fields_remove`

Required:

- `fields` (Set of String) Fields to remove


<a id="nestedblock--davis--processors--processor--fields_rename"></a>
### Nested Schema for `davis.processors.processor.fields_rename`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to rename (see [below for nested schema](#nestedblock--davis--processors--processor--fields_rename--fields))

<a id="nestedblock--davis--processors--processor--fields_rename--fields"></a>
### Nested Schema for `davis.processors.processor.fields_rename.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--fields_rename--fields--field))

<a id="nestedblock--davis--processors--processor--fields_rename--fields--field"></a>
### Nested Schema for `davis.processors.processor.fields_rename.fields.field`

Required:

- `from_name` (String) Fields's name
- `to_name` (String) New field's name




<a id="nestedblock--davis--processors--processor--geo_lookup"></a>
### Nested Schema for `davis.processors.processor.geo_lookup`

Required:

- `ip_field_key` (String) The field key that contains the IP address to be resolved to a geo location.

Optional:

- `geo_field_prefix` (String) Optional prefix for all output geo fields. If specified, output fields will be prefixed as <prefix>.geo.<field>. If omitted, output fields will be geo.<field>.
- `output_fields` (Set of String) The geo fields to enrich the record with. If empty or not specified, the default fields (city name, country ISO code, country name, location) are used. Possible values: `cityName`, `continentIsoCode`, `continentName`, `countryIsoCode`, `countryName`, `location`, `postalCode`, `regionIsoCode`, `regionName`, `subdivisionIsoCodes`


<a id="nestedblock--davis--processors--processor--histogram_metric"></a>
### Nested Schema for `davis.processors.processor.histogram_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--davis--processors--processor--histogram_metric--dimensions))

<a id="nestedblock--davis--processors--processor--histogram_metric--dimensions"></a>
### Nested Schema for `davis.processors.processor.histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--davis--processors--processor--histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `davis.processors.processor.histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--davis--processors--processor--inline_lookup"></a>
### Nested Schema for `davis.processors.processor.inline_lookup`

Required:

- `destination_field` (String) The field key to write the matched lookup value to.
- `inline_lookup_table` (String) The key-value pairs of the inline lookup table, encoded as a compact JSON string: [[["key1","key2"],"value1"],[["key3"],"value2"]].
- `source_field` (String) The field key whose value is looked up in the lookup table.

Optional:

- `default_value` (String) The value to write to the destination field when no lookup key matches. If absent, the destination field is left unchanged when no key matches.


<a id="nestedblock--davis--processors--processor--json_extraction"></a>
### Nested Schema for `davis.processors.processor.json_extraction`

Required:

- `max_nesting_depth` (Number) Maximum depth of nested JSON that is unwrapped.
- `max_objects_to_unwrap` (Number) Maximum number of JSON objects that are unwrapped.


<a id="nestedblock--davis--processors--processor--product_allocation"></a>
### Nested Schema for `davis.processors.processor.product_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set product allocation field (see [below for nested schema](#nestedblock--davis--processors--processor--product_allocation--value))

<a id="nestedblock--davis--processors--processor--product_allocation--value"></a>
### Nested Schema for `davis.processors.processor.product_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--davis--processors--processor--product_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--davis--processors--processor--product_allocation--value--field"></a>
### Nested Schema for `davis.processors.processor.product_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--davis--processors--processor--sampling_aware_counter_metric"></a>
### Nested Schema for `davis.processors.processor.sampling_aware_counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--davis--processors--processor--sampling_aware_counter_metric--dimensions))
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--davis--processors--processor--sampling_aware_counter_metric--dimensions"></a>
### Nested Schema for `davis.processors.processor.sampling_aware_counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--davis--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `davis.processors.processor.sampling_aware_counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--davis--processors--processor--sampling_aware_histogram_metric"></a>
### Nested Schema for `davis.processors.processor.sampling_aware_histogram_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--davis--processors--processor--sampling_aware_histogram_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--davis--processors--processor--sampling_aware_histogram_metric--dimensions"></a>
### Nested Schema for `davis.processors.processor.sampling_aware_histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--davis--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `davis.processors.processor.sampling_aware_histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--davis--processors--processor--sampling_aware_value_metric"></a>
### Nested Schema for `davis.processors.processor.sampling_aware_value_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--davis--processors--processor--sampling_aware_value_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--davis--processors--processor--sampling_aware_value_metric--dimensions"></a>
### Nested Schema for `davis.processors.processor.sampling_aware_value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--davis--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `davis.processors.processor.sampling_aware_value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--davis--processors--processor--sdlc_event"></a>
### Nested Schema for `davis.processors.processor.sdlc_event`

Required:

- `event_category` (Block List, Min: 1, Max: 1) Event category (see [below for nested schema](#nestedblock--davis--processors--processor--sdlc_event--event_category))
- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--davis--processors--processor--sdlc_event--event_provider))
- `event_status` (Block List, Min: 1, Max: 1) Event status (see [below for nested schema](#nestedblock--davis--processors--processor--sdlc_event--event_status))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--davis--processors--processor--sdlc_event--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--davis--processors--processor--sdlc_event--field_extraction))

<a id="nestedblock--davis--processors--processor--sdlc_event--event_category"></a>
### Nested Schema for `davis.processors.processor.sdlc_event.event_category`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--davis--processors--processor--sdlc_event--event_category--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--davis--processors--processor--sdlc_event--event_category--field"></a>
### Nested Schema for `davis.processors.processor.sdlc_event.event_category.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--davis--processors--processor--sdlc_event--event_provider"></a>
### Nested Schema for `davis.processors.processor.sdlc_event.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--davis--processors--processor--sdlc_event--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--davis--processors--processor--sdlc_event--event_provider--field"></a>
### Nested Schema for `davis.processors.processor.sdlc_event.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--davis--processors--processor--sdlc_event--event_status"></a>
### Nested Schema for `davis.processors.processor.sdlc_event.event_status`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--davis--processors--processor--sdlc_event--event_status--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--davis--processors--processor--sdlc_event--event_status--field"></a>
### Nested Schema for `davis.processors.processor.sdlc_event.event_status.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--davis--processors--processor--sdlc_event--event_type"></a>
### Nested Schema for `davis.processors.processor.sdlc_event.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--davis--processors--processor--sdlc_event--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--davis--processors--processor--sdlc_event--event_type--field"></a>
### Nested Schema for `davis.processors.processor.sdlc_event.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--davis--processors--processor--sdlc_event--field_extraction"></a>
### Nested Schema for `davis.processors.processor.sdlc_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--davis--processors--processor--sdlc_event--field_extraction--include))

<a id="nestedblock--davis--processors--processor--sdlc_event--field_extraction--include"></a>
### Nested Schema for `davis.processors.processor.sdlc_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--davis--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `davis.processors.processor.sdlc_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--davis--processors--processor--security_context"></a>
### Nested Schema for `davis.processors.processor.security_context`

Required:

- `value` (Block List, Min: 1, Max: 1) Security context value assignment (see [below for nested schema](#nestedblock--davis--processors--processor--security_context--value))

<a id="nestedblock--davis--processors--processor--security_context--value"></a>
### Nested Schema for `davis.processors.processor.security_context.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--davis--processors--processor--security_context--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--davis--processors--processor--security_context--value--field"></a>
### Nested Schema for `davis.processors.processor.security_context.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--davis--processors--processor--security_event"></a>
### Nested Schema for `davis.processors.processor.security_event`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--davis--processors--processor--security_event--field_extraction))

<a id="nestedblock--davis--processors--processor--security_event--field_extraction"></a>
### Nested Schema for `davis.processors.processor.security_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--davis--processors--processor--security_event--field_extraction--include))

<a id="nestedblock--davis--processors--processor--security_event--field_extraction--include"></a>
### Nested Schema for `davis.processors.processor.security_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--security_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--davis--processors--processor--security_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `davis.processors.processor.security_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--davis--processors--processor--security_problem_extraction"></a>
### Nested Schema for `davis.processors.processor.security_problem_extraction`

Required:

- `category` (String) No documentation available
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--davis--processors--processor--security_problem_extraction--id_components))

Optional:

- `fields_copied_from_record` (List of String) Record fields copied verbatim onto the extracted security problem.
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--davis--processors--processor--security_problem_extraction--node_name))
- `security_context` (Block List, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. If not set, no security context is written. (see [below for nested schema](#nestedblock--davis--processors--processor--security_problem_extraction--security_context))

<a id="nestedblock--davis--processors--processor--security_problem_extraction--id_components"></a>
### Nested Schema for `davis.processors.processor.security_problem_extraction.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--security_problem_extraction--id_components--id_component))

<a id="nestedblock--davis--processors--processor--security_problem_extraction--id_components--id_component"></a>
### Nested Schema for `davis.processors.processor.security_problem_extraction.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--davis--processors--processor--security_problem_extraction--node_name"></a>
### Nested Schema for `davis.processors.processor.security_problem_extraction.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--davis--processors--processor--security_problem_extraction--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--davis--processors--processor--security_problem_extraction--node_name--field"></a>
### Nested Schema for `davis.processors.processor.security_problem_extraction.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--davis--processors--processor--security_problem_extraction--security_context"></a>
### Nested Schema for `davis.processors.processor.security_problem_extraction.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context



<a id="nestedblock--davis--processors--processor--smartscape_edge"></a>
### Nested Schema for `davis.processors.processor.smartscape_edge`

Required:

- `edge_type` (String) Edge type
- `source_id_field_name` (String) Source ID field name
- `source_type` (String) Source type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type


<a id="nestedblock--davis--processors--processor--smartscape_node"></a>
### Nested Schema for `davis.processors.processor.smartscape_node`

Required:

- `extract_node` (Boolean) Extract node
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--davis--processors--processor--smartscape_node--id_components))
- `node_id_field_name` (String) Node ID field name
- `node_type` (String) Node type

Optional:

- `fields_to_extract` (Block List, Max: 1) Fields to extract (see [below for nested schema](#nestedblock--davis--processors--processor--smartscape_node--fields_to_extract))
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--davis--processors--processor--smartscape_node--node_name))
- `node_validity_duration_minutes` (Number) Node validity duration
- `static_edges_to_extract` (Block List, Max: 1) Static edges to extract (see [below for nested schema](#nestedblock--davis--processors--processor--smartscape_node--static_edges_to_extract))

<a id="nestedblock--davis--processors--processor--smartscape_node--id_components"></a>
### Nested Schema for `davis.processors.processor.smartscape_node.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--smartscape_node--id_components--id_component))

<a id="nestedblock--davis--processors--processor--smartscape_node--id_components--id_component"></a>
### Nested Schema for `davis.processors.processor.smartscape_node.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--davis--processors--processor--smartscape_node--fields_to_extract"></a>
### Nested Schema for `davis.processors.processor.smartscape_node.fields_to_extract`

Required:

- `smartscape_field_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry))

<a id="nestedblock--davis--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry"></a>
### Nested Schema for `davis.processors.processor.smartscape_node.fields_to_extract.smartscape_field_extraction_entry`

Required:

- `referenced_field_name` (String) Referenced field name

Optional:

- `field_name` (String) Field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`



<a id="nestedblock--davis--processors--processor--smartscape_node--node_name"></a>
### Nested Schema for `davis.processors.processor.smartscape_node.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--davis--processors--processor--smartscape_node--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--davis--processors--processor--smartscape_node--node_name--field"></a>
### Nested Schema for `davis.processors.processor.smartscape_node.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--davis--processors--processor--smartscape_node--static_edges_to_extract"></a>
### Nested Schema for `davis.processors.processor.smartscape_node.static_edges_to_extract`

Required:

- `smartscape_static_edge_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry))

<a id="nestedblock--davis--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry"></a>
### Nested Schema for `davis.processors.processor.smartscape_node.static_edges_to_extract.smartscape_static_edge_extraction_entry`

Required:

- `edge_type` (String) Edge type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type




<a id="nestedblock--davis--processors--processor--technology"></a>
### Nested Schema for `davis.processors.processor.technology`

Required:

- `technology_id` (String) Technology ID

Optional:

- `custom_matcher` (String) Custom matching condition which should be used instead of technology matcher.


<a id="nestedblock--davis--processors--processor--value_metric"></a>
### Nested Schema for `davis.processors.processor.value_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--davis--processors--processor--value_metric--dimensions))

<a id="nestedblock--davis--processors--processor--value_metric--dimensions"></a>
### Nested Schema for `davis.processors.processor.value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--davis--processors--processor--value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--davis--processors--processor--value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `davis.processors.processor.value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--davis--processors--processor--vulnerability_security_problem"></a>
### Nested Schema for `davis.processors.processor.vulnerability_security_problem`

Required:

- `security_context` (Block List, Min: 1, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. (see [below for nested schema](#nestedblock--davis--processors--processor--vulnerability_security_problem--security_context))

<a id="nestedblock--davis--processors--processor--vulnerability_security_problem--security_context"></a>
### Nested Schema for `davis.processors.processor.vulnerability_security_problem.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context






<a id="nestedblock--metadata_list"></a>
### Nested Schema for `metadata_list`

Required:

- `metadata` (Block List, Min: 1) (see [below for nested schema](#nestedblock--metadata_list--metadata))

<a id="nestedblock--metadata_list--metadata"></a>
### Nested Schema for `metadata_list.metadata`

Required:

- `entry_key` (String) Metadata entry key

Optional:

- `entry_value` (String) Metadata entry value



<a id="nestedblock--metric_extraction"></a>
### Nested Schema for `metric_extraction`

Optional:

- `processors` (Block List, Max: 1) Processors of stage (see [below for nested schema](#nestedblock--metric_extraction--processors))

<a id="nestedblock--metric_extraction--processors"></a>
### Nested Schema for `metric_extraction.processors`

Required:

- `processor` (Block List, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor))

<a id="nestedblock--metric_extraction--processors--processor"></a>
### Nested Schema for `metric_extraction.processors.processor`

Required:

- `description` (String) No documentation available
- `enabled` (Boolean) This setting is enabled (`true`) or disabled (`false`)
- `id` (String) Processor identifier
- `type` (String) Processor type. Possible values: `azureLogForwarding`, `bizevent`, `bucketAssignment`, `costAllocation`, `counterMetric`, `dataMasking`, `davis`, `dql`, `drop`, `fieldsAdd`, `fieldsRemove`, `fieldsRename`, `geoLookup`, `histogramMetric`, `inlineLookup`, `jsonExtraction`, `noStorage`, `productAllocation`, `samplingAwareCounterMetric`, `samplingAwareHistogramMetric`, `samplingAwareValueMetric`, `sdlcEvent`, `securityContext`, `securityEvent`, `securityProblemExtraction`, `smartscapeEdge`, `smartscapeNode`, `technology`, `valueMetric`, `vulnerabilitySecurityProblem`

Optional:

- `azure_log_forwarding` (Block List, Max: 1) Azure log forwarding processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--azure_log_forwarding))
- `bizevent` (Block List, Max: 1) Bizevent extraction processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--bizevent))
- `bucket_assignment` (Block List, Max: 1) Bucket assignment processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--bucket_assignment))
- `cost_allocation` (Block List, Max: 1) Cost allocation processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--cost_allocation))
- `counter_metric` (Block List, Max: 1) Counter metric processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--counter_metric))
- `data_masking` (Block List, Max: 1) Data masking processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--data_masking))
- `davis` (Block List, Max: 1) Davis event extraction processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--davis))
- `dql` (Block List, Max: 1) DQL processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--dql))
- `fields_add` (Block List, Max: 1) Fields add processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--fields_add))
- `fields_remove` (Block List, Max: 1) Fields remove processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--fields_remove))
- `fields_rename` (Block List, Max: 1) Fields rename processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--fields_rename))
- `geo_lookup` (Block List, Max: 1) Geo lookup processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--geo_lookup))
- `histogram_metric` (Block List, Max: 1) Histogram metric processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--histogram_metric))
- `inline_lookup` (Block List, Max: 1) Inline lookup processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--inline_lookup))
- `json_extraction` (Block List, Max: 1) JSON extraction processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--json_extraction))
- `matcher` (String) [See our documentation](https://dt-url.net/bp234rv)
- `product_allocation` (Block List, Max: 1) Product allocation processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--product_allocation))
- `sample_data` (String) Sample data
- `sampling_aware_counter_metric` (Block List, Max: 1) Sampling-aware counter metric processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sampling_aware_counter_metric))
- `sampling_aware_histogram_metric` (Block List, Max: 1) Sampling aware histogram metric processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sampling_aware_histogram_metric))
- `sampling_aware_value_metric` (Block List, Max: 1) Sampling aware value metric processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sampling_aware_value_metric))
- `sdlc_event` (Block List, Max: 1) SdlcEvent extraction processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sdlc_event))
- `security_context` (Block List, Max: 1) Security context processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--security_context))
- `security_event` (Block List, Max: 1) Security event extraction processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--security_event))
- `security_problem_extraction` (Block List, Max: 1) Security problem extraction processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--security_problem_extraction))
- `smartscape_edge` (Block List, Max: 1) Smartscape edge extraction processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--smartscape_edge))
- `smartscape_node` (Block List, Max: 1) Smartscape node extraction processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--smartscape_node))
- `technology` (Block List, Max: 1) Technology processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--technology))
- `value_metric` (Block List, Max: 1) Value metric processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--value_metric))
- `vulnerability_security_problem` (Block List, Max: 1) Vulnerability security problem processor attributes (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--vulnerability_security_problem))

<a id="nestedblock--metric_extraction--processors--processor--azure_log_forwarding"></a>
### Nested Schema for `metric_extraction.processors.processor.azure_log_forwarding`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--azure_log_forwarding--field_extraction))
- `forwarder_config_id` (String) No documentation available

<a id="nestedblock--metric_extraction--processors--processor--azure_log_forwarding--field_extraction"></a>
### Nested Schema for `metric_extraction.processors.processor.azure_log_forwarding.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--azure_log_forwarding--field_extraction--include))

<a id="nestedblock--metric_extraction--processors--processor--azure_log_forwarding--field_extraction--include"></a>
### Nested Schema for `metric_extraction.processors.processor.azure_log_forwarding.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry))

<a id="nestedblock--metric_extraction--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `metric_extraction.processors.processor.azure_log_forwarding.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--metric_extraction--processors--processor--bizevent"></a>
### Nested Schema for `metric_extraction.processors.processor.bizevent`

Required:

- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--bizevent--event_provider))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--bizevent--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--bizevent--field_extraction))

<a id="nestedblock--metric_extraction--processors--processor--bizevent--event_provider"></a>
### Nested Schema for `metric_extraction.processors.processor.bizevent.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--bizevent--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--metric_extraction--processors--processor--bizevent--event_provider--field"></a>
### Nested Schema for `metric_extraction.processors.processor.bizevent.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--metric_extraction--processors--processor--bizevent--event_type"></a>
### Nested Schema for `metric_extraction.processors.processor.bizevent.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--bizevent--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--metric_extraction--processors--processor--bizevent--event_type--field"></a>
### Nested Schema for `metric_extraction.processors.processor.bizevent.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--metric_extraction--processors--processor--bizevent--field_extraction"></a>
### Nested Schema for `metric_extraction.processors.processor.bizevent.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--bizevent--field_extraction--include))

<a id="nestedblock--metric_extraction--processors--processor--bizevent--field_extraction--include"></a>
### Nested Schema for `metric_extraction.processors.processor.bizevent.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--bizevent--field_extraction--include--field_extraction_entry))

<a id="nestedblock--metric_extraction--processors--processor--bizevent--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `metric_extraction.processors.processor.bizevent.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--metric_extraction--processors--processor--bucket_assignment"></a>
### Nested Schema for `metric_extraction.processors.processor.bucket_assignment`

Required:

- `bucket_name` (String) Bucket name


<a id="nestedblock--metric_extraction--processors--processor--cost_allocation"></a>
### Nested Schema for `metric_extraction.processors.processor.cost_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set the cost allocation field (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--cost_allocation--value))

<a id="nestedblock--metric_extraction--processors--processor--cost_allocation--value"></a>
### Nested Schema for `metric_extraction.processors.processor.cost_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--cost_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--metric_extraction--processors--processor--cost_allocation--value--field"></a>
### Nested Schema for `metric_extraction.processors.processor.cost_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--metric_extraction--processors--processor--counter_metric"></a>
### Nested Schema for `metric_extraction.processors.processor.counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--counter_metric--dimensions))

<a id="nestedblock--metric_extraction--processors--processor--counter_metric--dimensions"></a>
### Nested Schema for `metric_extraction.processors.processor.counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--metric_extraction--processors--processor--counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `metric_extraction.processors.processor.counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--metric_extraction--processors--processor--data_masking"></a>
### Nested Schema for `metric_extraction.processors.processor.data_masking`

Required:

- `data_masking_fields` (List of String) Data masking fields
- `masking_rules` (Block List, Min: 1, Max: 1) Masking rules (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--data_masking--masking_rules))

<a id="nestedblock--metric_extraction--processors--processor--data_masking--masking_rules"></a>
### Nested Schema for `metric_extraction.processors.processor.data_masking.masking_rules`

Required:

- `masking_rule` (Block List, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--data_masking--masking_rules--masking_rule))

<a id="nestedblock--metric_extraction--processors--processor--data_masking--masking_rules--masking_rule"></a>
### Nested Schema for `metric_extraction.processors.processor.data_masking.masking_rules.masking_rule`

Required:

- `data_type` (String) Data type
- `masked_output` (String) Masked output
- `masking_strategy` (String) Masking strategy




<a id="nestedblock--metric_extraction--processors--processor--davis"></a>
### Nested Schema for `metric_extraction.processors.processor.davis`

Required:

- `properties` (Block List, Min: 1, Max: 1) No documentation available (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--davis--properties))

<a id="nestedblock--metric_extraction--processors--processor--davis--properties"></a>
### Nested Schema for `metric_extraction.processors.processor.davis.properties`

Required:

- `property` (Block List, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--davis--properties--property))

<a id="nestedblock--metric_extraction--processors--processor--davis--properties--property"></a>
### Nested Schema for `metric_extraction.processors.processor.davis.properties.property`

Required:

- `key` (String) No documentation available

Optional:

- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`
- `value` (String) No documentation available




<a id="nestedblock--metric_extraction--processors--processor--dql"></a>
### Nested Schema for `metric_extraction.processors.processor.dql`

Required:

- `script` (String) DQL script


<a id="nestedblock--metric_extraction--processors--processor--fields_add"></a>
### Nested Schema for `metric_extraction.processors.processor.fields_add`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to Add (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--fields_add--fields))

<a id="nestedblock--metric_extraction--processors--processor--fields_add--fields"></a>
### Nested Schema for `metric_extraction.processors.processor.fields_add.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--fields_add--fields--field))

<a id="nestedblock--metric_extraction--processors--processor--fields_add--fields--field"></a>
### Nested Schema for `metric_extraction.processors.processor.fields_add.fields.field`

Required:

- `name` (String) Fields's name

Optional:

- `multi_value` (List of String) Multi value
- `value` (String) Field's value
- `value_type` (String) Field value type. Possible values: `arrayString`, `boolean`, `double`, `long`, `string`




<a id="nestedblock--metric_extraction--processors--processor--fields_remove"></a>
### Nested Schema for `metric_extraction.processors.processor.fields_remove`

Required:

- `fields` (Set of String) Fields to remove


<a id="nestedblock--metric_extraction--processors--processor--fields_rename"></a>
### Nested Schema for `metric_extraction.processors.processor.fields_rename`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to rename (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--fields_rename--fields))

<a id="nestedblock--metric_extraction--processors--processor--fields_rename--fields"></a>
### Nested Schema for `metric_extraction.processors.processor.fields_rename.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--fields_rename--fields--field))

<a id="nestedblock--metric_extraction--processors--processor--fields_rename--fields--field"></a>
### Nested Schema for `metric_extraction.processors.processor.fields_rename.fields.field`

Required:

- `from_name` (String) Fields's name
- `to_name` (String) New field's name




<a id="nestedblock--metric_extraction--processors--processor--geo_lookup"></a>
### Nested Schema for `metric_extraction.processors.processor.geo_lookup`

Required:

- `ip_field_key` (String) The field key that contains the IP address to be resolved to a geo location.

Optional:

- `geo_field_prefix` (String) Optional prefix for all output geo fields. If specified, output fields will be prefixed as <prefix>.geo.<field>. If omitted, output fields will be geo.<field>.
- `output_fields` (Set of String) The geo fields to enrich the record with. If empty or not specified, the default fields (city name, country ISO code, country name, location) are used. Possible values: `cityName`, `continentIsoCode`, `continentName`, `countryIsoCode`, `countryName`, `location`, `postalCode`, `regionIsoCode`, `regionName`, `subdivisionIsoCodes`


<a id="nestedblock--metric_extraction--processors--processor--histogram_metric"></a>
### Nested Schema for `metric_extraction.processors.processor.histogram_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--histogram_metric--dimensions))

<a id="nestedblock--metric_extraction--processors--processor--histogram_metric--dimensions"></a>
### Nested Schema for `metric_extraction.processors.processor.histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--metric_extraction--processors--processor--histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `metric_extraction.processors.processor.histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--metric_extraction--processors--processor--inline_lookup"></a>
### Nested Schema for `metric_extraction.processors.processor.inline_lookup`

Required:

- `destination_field` (String) The field key to write the matched lookup value to.
- `inline_lookup_table` (String) The key-value pairs of the inline lookup table, encoded as a compact JSON string: [[["key1","key2"],"value1"],[["key3"],"value2"]].
- `source_field` (String) The field key whose value is looked up in the lookup table.

Optional:

- `default_value` (String) The value to write to the destination field when no lookup key matches. If absent, the destination field is left unchanged when no key matches.


<a id="nestedblock--metric_extraction--processors--processor--json_extraction"></a>
### Nested Schema for `metric_extraction.processors.processor.json_extraction`

Required:

- `max_nesting_depth` (Number) Maximum depth of nested JSON that is unwrapped.
- `max_objects_to_unwrap` (Number) Maximum number of JSON objects that are unwrapped.


<a id="nestedblock--metric_extraction--processors--processor--product_allocation"></a>
### Nested Schema for `metric_extraction.processors.processor.product_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set product allocation field (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--product_allocation--value))

<a id="nestedblock--metric_extraction--processors--processor--product_allocation--value"></a>
### Nested Schema for `metric_extraction.processors.processor.product_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--product_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--metric_extraction--processors--processor--product_allocation--value--field"></a>
### Nested Schema for `metric_extraction.processors.processor.product_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--metric_extraction--processors--processor--sampling_aware_counter_metric"></a>
### Nested Schema for `metric_extraction.processors.processor.sampling_aware_counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sampling_aware_counter_metric--dimensions))
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--metric_extraction--processors--processor--sampling_aware_counter_metric--dimensions"></a>
### Nested Schema for `metric_extraction.processors.processor.sampling_aware_counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--metric_extraction--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `metric_extraction.processors.processor.sampling_aware_counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--metric_extraction--processors--processor--sampling_aware_histogram_metric"></a>
### Nested Schema for `metric_extraction.processors.processor.sampling_aware_histogram_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sampling_aware_histogram_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--metric_extraction--processors--processor--sampling_aware_histogram_metric--dimensions"></a>
### Nested Schema for `metric_extraction.processors.processor.sampling_aware_histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--metric_extraction--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `metric_extraction.processors.processor.sampling_aware_histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--metric_extraction--processors--processor--sampling_aware_value_metric"></a>
### Nested Schema for `metric_extraction.processors.processor.sampling_aware_value_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sampling_aware_value_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--metric_extraction--processors--processor--sampling_aware_value_metric--dimensions"></a>
### Nested Schema for `metric_extraction.processors.processor.sampling_aware_value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--metric_extraction--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `metric_extraction.processors.processor.sampling_aware_value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--metric_extraction--processors--processor--sdlc_event"></a>
### Nested Schema for `metric_extraction.processors.processor.sdlc_event`

Required:

- `event_category` (Block List, Min: 1, Max: 1) Event category (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sdlc_event--event_category))
- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sdlc_event--event_provider))
- `event_status` (Block List, Min: 1, Max: 1) Event status (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sdlc_event--event_status))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sdlc_event--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sdlc_event--field_extraction))

<a id="nestedblock--metric_extraction--processors--processor--sdlc_event--event_category"></a>
### Nested Schema for `metric_extraction.processors.processor.sdlc_event.event_category`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sdlc_event--event_category--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--metric_extraction--processors--processor--sdlc_event--event_category--field"></a>
### Nested Schema for `metric_extraction.processors.processor.sdlc_event.event_category.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--metric_extraction--processors--processor--sdlc_event--event_provider"></a>
### Nested Schema for `metric_extraction.processors.processor.sdlc_event.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sdlc_event--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--metric_extraction--processors--processor--sdlc_event--event_provider--field"></a>
### Nested Schema for `metric_extraction.processors.processor.sdlc_event.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--metric_extraction--processors--processor--sdlc_event--event_status"></a>
### Nested Schema for `metric_extraction.processors.processor.sdlc_event.event_status`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sdlc_event--event_status--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--metric_extraction--processors--processor--sdlc_event--event_status--field"></a>
### Nested Schema for `metric_extraction.processors.processor.sdlc_event.event_status.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--metric_extraction--processors--processor--sdlc_event--event_type"></a>
### Nested Schema for `metric_extraction.processors.processor.sdlc_event.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sdlc_event--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--metric_extraction--processors--processor--sdlc_event--event_type--field"></a>
### Nested Schema for `metric_extraction.processors.processor.sdlc_event.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--metric_extraction--processors--processor--sdlc_event--field_extraction"></a>
### Nested Schema for `metric_extraction.processors.processor.sdlc_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sdlc_event--field_extraction--include))

<a id="nestedblock--metric_extraction--processors--processor--sdlc_event--field_extraction--include"></a>
### Nested Schema for `metric_extraction.processors.processor.sdlc_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--metric_extraction--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `metric_extraction.processors.processor.sdlc_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--metric_extraction--processors--processor--security_context"></a>
### Nested Schema for `metric_extraction.processors.processor.security_context`

Required:

- `value` (Block List, Min: 1, Max: 1) Security context value assignment (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--security_context--value))

<a id="nestedblock--metric_extraction--processors--processor--security_context--value"></a>
### Nested Schema for `metric_extraction.processors.processor.security_context.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--security_context--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--metric_extraction--processors--processor--security_context--value--field"></a>
### Nested Schema for `metric_extraction.processors.processor.security_context.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--metric_extraction--processors--processor--security_event"></a>
### Nested Schema for `metric_extraction.processors.processor.security_event`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--security_event--field_extraction))

<a id="nestedblock--metric_extraction--processors--processor--security_event--field_extraction"></a>
### Nested Schema for `metric_extraction.processors.processor.security_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--security_event--field_extraction--include))

<a id="nestedblock--metric_extraction--processors--processor--security_event--field_extraction--include"></a>
### Nested Schema for `metric_extraction.processors.processor.security_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--security_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--metric_extraction--processors--processor--security_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `metric_extraction.processors.processor.security_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--metric_extraction--processors--processor--security_problem_extraction"></a>
### Nested Schema for `metric_extraction.processors.processor.security_problem_extraction`

Required:

- `category` (String) No documentation available
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--security_problem_extraction--id_components))

Optional:

- `fields_copied_from_record` (List of String) Record fields copied verbatim onto the extracted security problem.
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--security_problem_extraction--node_name))
- `security_context` (Block List, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. If not set, no security context is written. (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--security_problem_extraction--security_context))

<a id="nestedblock--metric_extraction--processors--processor--security_problem_extraction--id_components"></a>
### Nested Schema for `metric_extraction.processors.processor.security_problem_extraction.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--security_problem_extraction--id_components--id_component))

<a id="nestedblock--metric_extraction--processors--processor--security_problem_extraction--id_components--id_component"></a>
### Nested Schema for `metric_extraction.processors.processor.security_problem_extraction.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--metric_extraction--processors--processor--security_problem_extraction--node_name"></a>
### Nested Schema for `metric_extraction.processors.processor.security_problem_extraction.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--security_problem_extraction--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--metric_extraction--processors--processor--security_problem_extraction--node_name--field"></a>
### Nested Schema for `metric_extraction.processors.processor.security_problem_extraction.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--metric_extraction--processors--processor--security_problem_extraction--security_context"></a>
### Nested Schema for `metric_extraction.processors.processor.security_problem_extraction.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context



<a id="nestedblock--metric_extraction--processors--processor--smartscape_edge"></a>
### Nested Schema for `metric_extraction.processors.processor.smartscape_edge`

Required:

- `edge_type` (String) Edge type
- `source_id_field_name` (String) Source ID field name
- `source_type` (String) Source type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type


<a id="nestedblock--metric_extraction--processors--processor--smartscape_node"></a>
### Nested Schema for `metric_extraction.processors.processor.smartscape_node`

Required:

- `extract_node` (Boolean) Extract node
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--smartscape_node--id_components))
- `node_id_field_name` (String) Node ID field name
- `node_type` (String) Node type

Optional:

- `fields_to_extract` (Block List, Max: 1) Fields to extract (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--smartscape_node--fields_to_extract))
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--smartscape_node--node_name))
- `node_validity_duration_minutes` (Number) Node validity duration
- `static_edges_to_extract` (Block List, Max: 1) Static edges to extract (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--smartscape_node--static_edges_to_extract))

<a id="nestedblock--metric_extraction--processors--processor--smartscape_node--id_components"></a>
### Nested Schema for `metric_extraction.processors.processor.smartscape_node.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--smartscape_node--id_components--id_component))

<a id="nestedblock--metric_extraction--processors--processor--smartscape_node--id_components--id_component"></a>
### Nested Schema for `metric_extraction.processors.processor.smartscape_node.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--metric_extraction--processors--processor--smartscape_node--fields_to_extract"></a>
### Nested Schema for `metric_extraction.processors.processor.smartscape_node.fields_to_extract`

Required:

- `smartscape_field_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry))

<a id="nestedblock--metric_extraction--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry"></a>
### Nested Schema for `metric_extraction.processors.processor.smartscape_node.fields_to_extract.smartscape_field_extraction_entry`

Required:

- `referenced_field_name` (String) Referenced field name

Optional:

- `field_name` (String) Field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`



<a id="nestedblock--metric_extraction--processors--processor--smartscape_node--node_name"></a>
### Nested Schema for `metric_extraction.processors.processor.smartscape_node.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--smartscape_node--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--metric_extraction--processors--processor--smartscape_node--node_name--field"></a>
### Nested Schema for `metric_extraction.processors.processor.smartscape_node.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--metric_extraction--processors--processor--smartscape_node--static_edges_to_extract"></a>
### Nested Schema for `metric_extraction.processors.processor.smartscape_node.static_edges_to_extract`

Required:

- `smartscape_static_edge_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry))

<a id="nestedblock--metric_extraction--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry"></a>
### Nested Schema for `metric_extraction.processors.processor.smartscape_node.static_edges_to_extract.smartscape_static_edge_extraction_entry`

Required:

- `edge_type` (String) Edge type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type




<a id="nestedblock--metric_extraction--processors--processor--technology"></a>
### Nested Schema for `metric_extraction.processors.processor.technology`

Required:

- `technology_id` (String) Technology ID

Optional:

- `custom_matcher` (String) Custom matching condition which should be used instead of technology matcher.


<a id="nestedblock--metric_extraction--processors--processor--value_metric"></a>
### Nested Schema for `metric_extraction.processors.processor.value_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--value_metric--dimensions))

<a id="nestedblock--metric_extraction--processors--processor--value_metric--dimensions"></a>
### Nested Schema for `metric_extraction.processors.processor.value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--metric_extraction--processors--processor--value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `metric_extraction.processors.processor.value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--metric_extraction--processors--processor--vulnerability_security_problem"></a>
### Nested Schema for `metric_extraction.processors.processor.vulnerability_security_problem`

Required:

- `security_context` (Block List, Min: 1, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. (see [below for nested schema](#nestedblock--metric_extraction--processors--processor--vulnerability_security_problem--security_context))

<a id="nestedblock--metric_extraction--processors--processor--vulnerability_security_problem--security_context"></a>
### Nested Schema for `metric_extraction.processors.processor.vulnerability_security_problem.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context






<a id="nestedblock--processing"></a>
### Nested Schema for `processing`

Optional:

- `processors` (Block List, Max: 1) Processors of stage (see [below for nested schema](#nestedblock--processing--processors))

<a id="nestedblock--processing--processors"></a>
### Nested Schema for `processing.processors`

Required:

- `processor` (Block List, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor))

<a id="nestedblock--processing--processors--processor"></a>
### Nested Schema for `processing.processors.processor`

Required:

- `description` (String) No documentation available
- `enabled` (Boolean) This setting is enabled (`true`) or disabled (`false`)
- `id` (String) Processor identifier
- `type` (String) Processor type. Possible values: `azureLogForwarding`, `bizevent`, `bucketAssignment`, `costAllocation`, `counterMetric`, `dataMasking`, `davis`, `dql`, `drop`, `fieldsAdd`, `fieldsRemove`, `fieldsRename`, `geoLookup`, `histogramMetric`, `inlineLookup`, `jsonExtraction`, `noStorage`, `productAllocation`, `samplingAwareCounterMetric`, `samplingAwareHistogramMetric`, `samplingAwareValueMetric`, `sdlcEvent`, `securityContext`, `securityEvent`, `securityProblemExtraction`, `smartscapeEdge`, `smartscapeNode`, `technology`, `valueMetric`, `vulnerabilitySecurityProblem`

Optional:

- `azure_log_forwarding` (Block List, Max: 1) Azure log forwarding processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--azure_log_forwarding))
- `bizevent` (Block List, Max: 1) Bizevent extraction processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--bizevent))
- `bucket_assignment` (Block List, Max: 1) Bucket assignment processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--bucket_assignment))
- `cost_allocation` (Block List, Max: 1) Cost allocation processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--cost_allocation))
- `counter_metric` (Block List, Max: 1) Counter metric processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--counter_metric))
- `data_masking` (Block List, Max: 1) Data masking processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--data_masking))
- `davis` (Block List, Max: 1) Davis event extraction processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--davis))
- `dql` (Block List, Max: 1) DQL processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--dql))
- `fields_add` (Block List, Max: 1) Fields add processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--fields_add))
- `fields_remove` (Block List, Max: 1) Fields remove processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--fields_remove))
- `fields_rename` (Block List, Max: 1) Fields rename processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--fields_rename))
- `geo_lookup` (Block List, Max: 1) Geo lookup processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--geo_lookup))
- `histogram_metric` (Block List, Max: 1) Histogram metric processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--histogram_metric))
- `inline_lookup` (Block List, Max: 1) Inline lookup processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--inline_lookup))
- `json_extraction` (Block List, Max: 1) JSON extraction processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--json_extraction))
- `matcher` (String) [See our documentation](https://dt-url.net/bp234rv)
- `product_allocation` (Block List, Max: 1) Product allocation processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--product_allocation))
- `sample_data` (String) Sample data
- `sampling_aware_counter_metric` (Block List, Max: 1) Sampling-aware counter metric processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--sampling_aware_counter_metric))
- `sampling_aware_histogram_metric` (Block List, Max: 1) Sampling aware histogram metric processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--sampling_aware_histogram_metric))
- `sampling_aware_value_metric` (Block List, Max: 1) Sampling aware value metric processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--sampling_aware_value_metric))
- `sdlc_event` (Block List, Max: 1) SdlcEvent extraction processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--sdlc_event))
- `security_context` (Block List, Max: 1) Security context processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--security_context))
- `security_event` (Block List, Max: 1) Security event extraction processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--security_event))
- `security_problem_extraction` (Block List, Max: 1) Security problem extraction processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--security_problem_extraction))
- `smartscape_edge` (Block List, Max: 1) Smartscape edge extraction processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--smartscape_edge))
- `smartscape_node` (Block List, Max: 1) Smartscape node extraction processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--smartscape_node))
- `technology` (Block List, Max: 1) Technology processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--technology))
- `value_metric` (Block List, Max: 1) Value metric processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--value_metric))
- `vulnerability_security_problem` (Block List, Max: 1) Vulnerability security problem processor attributes (see [below for nested schema](#nestedblock--processing--processors--processor--vulnerability_security_problem))

<a id="nestedblock--processing--processors--processor--azure_log_forwarding"></a>
### Nested Schema for `processing.processors.processor.azure_log_forwarding`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--processing--processors--processor--azure_log_forwarding--field_extraction))
- `forwarder_config_id` (String) No documentation available

<a id="nestedblock--processing--processors--processor--azure_log_forwarding--field_extraction"></a>
### Nested Schema for `processing.processors.processor.azure_log_forwarding.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--processing--processors--processor--azure_log_forwarding--field_extraction--include))

<a id="nestedblock--processing--processors--processor--azure_log_forwarding--field_extraction--include"></a>
### Nested Schema for `processing.processors.processor.azure_log_forwarding.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry))

<a id="nestedblock--processing--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `processing.processors.processor.azure_log_forwarding.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--processing--processors--processor--bizevent"></a>
### Nested Schema for `processing.processors.processor.bizevent`

Required:

- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--processing--processors--processor--bizevent--event_provider))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--processing--processors--processor--bizevent--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--processing--processors--processor--bizevent--field_extraction))

<a id="nestedblock--processing--processors--processor--bizevent--event_provider"></a>
### Nested Schema for `processing.processors.processor.bizevent.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--processing--processors--processor--bizevent--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--processing--processors--processor--bizevent--event_provider--field"></a>
### Nested Schema for `processing.processors.processor.bizevent.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--processing--processors--processor--bizevent--event_type"></a>
### Nested Schema for `processing.processors.processor.bizevent.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--processing--processors--processor--bizevent--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--processing--processors--processor--bizevent--event_type--field"></a>
### Nested Schema for `processing.processors.processor.bizevent.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--processing--processors--processor--bizevent--field_extraction"></a>
### Nested Schema for `processing.processors.processor.bizevent.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--processing--processors--processor--bizevent--field_extraction--include))

<a id="nestedblock--processing--processors--processor--bizevent--field_extraction--include"></a>
### Nested Schema for `processing.processors.processor.bizevent.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--bizevent--field_extraction--include--field_extraction_entry))

<a id="nestedblock--processing--processors--processor--bizevent--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `processing.processors.processor.bizevent.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--processing--processors--processor--bucket_assignment"></a>
### Nested Schema for `processing.processors.processor.bucket_assignment`

Required:

- `bucket_name` (String) Bucket name


<a id="nestedblock--processing--processors--processor--cost_allocation"></a>
### Nested Schema for `processing.processors.processor.cost_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set the cost allocation field (see [below for nested schema](#nestedblock--processing--processors--processor--cost_allocation--value))

<a id="nestedblock--processing--processors--processor--cost_allocation--value"></a>
### Nested Schema for `processing.processors.processor.cost_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--processing--processors--processor--cost_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--processing--processors--processor--cost_allocation--value--field"></a>
### Nested Schema for `processing.processors.processor.cost_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--processing--processors--processor--counter_metric"></a>
### Nested Schema for `processing.processors.processor.counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--processing--processors--processor--counter_metric--dimensions))

<a id="nestedblock--processing--processors--processor--counter_metric--dimensions"></a>
### Nested Schema for `processing.processors.processor.counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--processing--processors--processor--counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `processing.processors.processor.counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--processing--processors--processor--data_masking"></a>
### Nested Schema for `processing.processors.processor.data_masking`

Required:

- `data_masking_fields` (List of String) Data masking fields
- `masking_rules` (Block List, Min: 1, Max: 1) Masking rules (see [below for nested schema](#nestedblock--processing--processors--processor--data_masking--masking_rules))

<a id="nestedblock--processing--processors--processor--data_masking--masking_rules"></a>
### Nested Schema for `processing.processors.processor.data_masking.masking_rules`

Required:

- `masking_rule` (Block List, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--data_masking--masking_rules--masking_rule))

<a id="nestedblock--processing--processors--processor--data_masking--masking_rules--masking_rule"></a>
### Nested Schema for `processing.processors.processor.data_masking.masking_rules.masking_rule`

Required:

- `data_type` (String) Data type
- `masked_output` (String) Masked output
- `masking_strategy` (String) Masking strategy




<a id="nestedblock--processing--processors--processor--davis"></a>
### Nested Schema for `processing.processors.processor.davis`

Required:

- `properties` (Block List, Min: 1, Max: 1) No documentation available (see [below for nested schema](#nestedblock--processing--processors--processor--davis--properties))

<a id="nestedblock--processing--processors--processor--davis--properties"></a>
### Nested Schema for `processing.processors.processor.davis.properties`

Required:

- `property` (Block List, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--davis--properties--property))

<a id="nestedblock--processing--processors--processor--davis--properties--property"></a>
### Nested Schema for `processing.processors.processor.davis.properties.property`

Required:

- `key` (String) No documentation available

Optional:

- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`
- `value` (String) No documentation available




<a id="nestedblock--processing--processors--processor--dql"></a>
### Nested Schema for `processing.processors.processor.dql`

Required:

- `script` (String) DQL script


<a id="nestedblock--processing--processors--processor--fields_add"></a>
### Nested Schema for `processing.processors.processor.fields_add`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to Add (see [below for nested schema](#nestedblock--processing--processors--processor--fields_add--fields))

<a id="nestedblock--processing--processors--processor--fields_add--fields"></a>
### Nested Schema for `processing.processors.processor.fields_add.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--fields_add--fields--field))

<a id="nestedblock--processing--processors--processor--fields_add--fields--field"></a>
### Nested Schema for `processing.processors.processor.fields_add.fields.field`

Required:

- `name` (String) Fields's name

Optional:

- `multi_value` (List of String) Multi value
- `value` (String) Field's value
- `value_type` (String) Field value type. Possible values: `arrayString`, `boolean`, `double`, `long`, `string`




<a id="nestedblock--processing--processors--processor--fields_remove"></a>
### Nested Schema for `processing.processors.processor.fields_remove`

Required:

- `fields` (Set of String) Fields to remove


<a id="nestedblock--processing--processors--processor--fields_rename"></a>
### Nested Schema for `processing.processors.processor.fields_rename`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to rename (see [below for nested schema](#nestedblock--processing--processors--processor--fields_rename--fields))

<a id="nestedblock--processing--processors--processor--fields_rename--fields"></a>
### Nested Schema for `processing.processors.processor.fields_rename.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--fields_rename--fields--field))

<a id="nestedblock--processing--processors--processor--fields_rename--fields--field"></a>
### Nested Schema for `processing.processors.processor.fields_rename.fields.field`

Required:

- `from_name` (String) Fields's name
- `to_name` (String) New field's name




<a id="nestedblock--processing--processors--processor--geo_lookup"></a>
### Nested Schema for `processing.processors.processor.geo_lookup`

Required:

- `ip_field_key` (String) The field key that contains the IP address to be resolved to a geo location.

Optional:

- `geo_field_prefix` (String) Optional prefix for all output geo fields. If specified, output fields will be prefixed as <prefix>.geo.<field>. If omitted, output fields will be geo.<field>.
- `output_fields` (Set of String) The geo fields to enrich the record with. If empty or not specified, the default fields (city name, country ISO code, country name, location) are used. Possible values: `cityName`, `continentIsoCode`, `continentName`, `countryIsoCode`, `countryName`, `location`, `postalCode`, `regionIsoCode`, `regionName`, `subdivisionIsoCodes`


<a id="nestedblock--processing--processors--processor--histogram_metric"></a>
### Nested Schema for `processing.processors.processor.histogram_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--processing--processors--processor--histogram_metric--dimensions))

<a id="nestedblock--processing--processors--processor--histogram_metric--dimensions"></a>
### Nested Schema for `processing.processors.processor.histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--processing--processors--processor--histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `processing.processors.processor.histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--processing--processors--processor--inline_lookup"></a>
### Nested Schema for `processing.processors.processor.inline_lookup`

Required:

- `destination_field` (String) The field key to write the matched lookup value to.
- `inline_lookup_table` (String) The key-value pairs of the inline lookup table, encoded as a compact JSON string: [[["key1","key2"],"value1"],[["key3"],"value2"]].
- `source_field` (String) The field key whose value is looked up in the lookup table.

Optional:

- `default_value` (String) The value to write to the destination field when no lookup key matches. If absent, the destination field is left unchanged when no key matches.


<a id="nestedblock--processing--processors--processor--json_extraction"></a>
### Nested Schema for `processing.processors.processor.json_extraction`

Required:

- `max_nesting_depth` (Number) Maximum depth of nested JSON that is unwrapped.
- `max_objects_to_unwrap` (Number) Maximum number of JSON objects that are unwrapped.


<a id="nestedblock--processing--processors--processor--product_allocation"></a>
### Nested Schema for `processing.processors.processor.product_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set product allocation field (see [below for nested schema](#nestedblock--processing--processors--processor--product_allocation--value))

<a id="nestedblock--processing--processors--processor--product_allocation--value"></a>
### Nested Schema for `processing.processors.processor.product_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--processing--processors--processor--product_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--processing--processors--processor--product_allocation--value--field"></a>
### Nested Schema for `processing.processors.processor.product_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--processing--processors--processor--sampling_aware_counter_metric"></a>
### Nested Schema for `processing.processors.processor.sampling_aware_counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--processing--processors--processor--sampling_aware_counter_metric--dimensions))
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--processing--processors--processor--sampling_aware_counter_metric--dimensions"></a>
### Nested Schema for `processing.processors.processor.sampling_aware_counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--processing--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `processing.processors.processor.sampling_aware_counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--processing--processors--processor--sampling_aware_histogram_metric"></a>
### Nested Schema for `processing.processors.processor.sampling_aware_histogram_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--processing--processors--processor--sampling_aware_histogram_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--processing--processors--processor--sampling_aware_histogram_metric--dimensions"></a>
### Nested Schema for `processing.processors.processor.sampling_aware_histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--processing--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `processing.processors.processor.sampling_aware_histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--processing--processors--processor--sampling_aware_value_metric"></a>
### Nested Schema for `processing.processors.processor.sampling_aware_value_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--processing--processors--processor--sampling_aware_value_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--processing--processors--processor--sampling_aware_value_metric--dimensions"></a>
### Nested Schema for `processing.processors.processor.sampling_aware_value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--processing--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `processing.processors.processor.sampling_aware_value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--processing--processors--processor--sdlc_event"></a>
### Nested Schema for `processing.processors.processor.sdlc_event`

Required:

- `event_category` (Block List, Min: 1, Max: 1) Event category (see [below for nested schema](#nestedblock--processing--processors--processor--sdlc_event--event_category))
- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--processing--processors--processor--sdlc_event--event_provider))
- `event_status` (Block List, Min: 1, Max: 1) Event status (see [below for nested schema](#nestedblock--processing--processors--processor--sdlc_event--event_status))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--processing--processors--processor--sdlc_event--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--processing--processors--processor--sdlc_event--field_extraction))

<a id="nestedblock--processing--processors--processor--sdlc_event--event_category"></a>
### Nested Schema for `processing.processors.processor.sdlc_event.event_category`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--processing--processors--processor--sdlc_event--event_category--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--processing--processors--processor--sdlc_event--event_category--field"></a>
### Nested Schema for `processing.processors.processor.sdlc_event.event_category.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--processing--processors--processor--sdlc_event--event_provider"></a>
### Nested Schema for `processing.processors.processor.sdlc_event.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--processing--processors--processor--sdlc_event--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--processing--processors--processor--sdlc_event--event_provider--field"></a>
### Nested Schema for `processing.processors.processor.sdlc_event.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--processing--processors--processor--sdlc_event--event_status"></a>
### Nested Schema for `processing.processors.processor.sdlc_event.event_status`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--processing--processors--processor--sdlc_event--event_status--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--processing--processors--processor--sdlc_event--event_status--field"></a>
### Nested Schema for `processing.processors.processor.sdlc_event.event_status.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--processing--processors--processor--sdlc_event--event_type"></a>
### Nested Schema for `processing.processors.processor.sdlc_event.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--processing--processors--processor--sdlc_event--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--processing--processors--processor--sdlc_event--event_type--field"></a>
### Nested Schema for `processing.processors.processor.sdlc_event.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--processing--processors--processor--sdlc_event--field_extraction"></a>
### Nested Schema for `processing.processors.processor.sdlc_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--processing--processors--processor--sdlc_event--field_extraction--include))

<a id="nestedblock--processing--processors--processor--sdlc_event--field_extraction--include"></a>
### Nested Schema for `processing.processors.processor.sdlc_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--processing--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `processing.processors.processor.sdlc_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--processing--processors--processor--security_context"></a>
### Nested Schema for `processing.processors.processor.security_context`

Required:

- `value` (Block List, Min: 1, Max: 1) Security context value assignment (see [below for nested schema](#nestedblock--processing--processors--processor--security_context--value))

<a id="nestedblock--processing--processors--processor--security_context--value"></a>
### Nested Schema for `processing.processors.processor.security_context.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--processing--processors--processor--security_context--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--processing--processors--processor--security_context--value--field"></a>
### Nested Schema for `processing.processors.processor.security_context.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--processing--processors--processor--security_event"></a>
### Nested Schema for `processing.processors.processor.security_event`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--processing--processors--processor--security_event--field_extraction))

<a id="nestedblock--processing--processors--processor--security_event--field_extraction"></a>
### Nested Schema for `processing.processors.processor.security_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--processing--processors--processor--security_event--field_extraction--include))

<a id="nestedblock--processing--processors--processor--security_event--field_extraction--include"></a>
### Nested Schema for `processing.processors.processor.security_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--security_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--processing--processors--processor--security_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `processing.processors.processor.security_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--processing--processors--processor--security_problem_extraction"></a>
### Nested Schema for `processing.processors.processor.security_problem_extraction`

Required:

- `category` (String) No documentation available
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--processing--processors--processor--security_problem_extraction--id_components))

Optional:

- `fields_copied_from_record` (List of String) Record fields copied verbatim onto the extracted security problem.
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--processing--processors--processor--security_problem_extraction--node_name))
- `security_context` (Block List, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. If not set, no security context is written. (see [below for nested schema](#nestedblock--processing--processors--processor--security_problem_extraction--security_context))

<a id="nestedblock--processing--processors--processor--security_problem_extraction--id_components"></a>
### Nested Schema for `processing.processors.processor.security_problem_extraction.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--security_problem_extraction--id_components--id_component))

<a id="nestedblock--processing--processors--processor--security_problem_extraction--id_components--id_component"></a>
### Nested Schema for `processing.processors.processor.security_problem_extraction.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--processing--processors--processor--security_problem_extraction--node_name"></a>
### Nested Schema for `processing.processors.processor.security_problem_extraction.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--processing--processors--processor--security_problem_extraction--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--processing--processors--processor--security_problem_extraction--node_name--field"></a>
### Nested Schema for `processing.processors.processor.security_problem_extraction.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--processing--processors--processor--security_problem_extraction--security_context"></a>
### Nested Schema for `processing.processors.processor.security_problem_extraction.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context



<a id="nestedblock--processing--processors--processor--smartscape_edge"></a>
### Nested Schema for `processing.processors.processor.smartscape_edge`

Required:

- `edge_type` (String) Edge type
- `source_id_field_name` (String) Source ID field name
- `source_type` (String) Source type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type


<a id="nestedblock--processing--processors--processor--smartscape_node"></a>
### Nested Schema for `processing.processors.processor.smartscape_node`

Required:

- `extract_node` (Boolean) Extract node
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--processing--processors--processor--smartscape_node--id_components))
- `node_id_field_name` (String) Node ID field name
- `node_type` (String) Node type

Optional:

- `fields_to_extract` (Block List, Max: 1) Fields to extract (see [below for nested schema](#nestedblock--processing--processors--processor--smartscape_node--fields_to_extract))
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--processing--processors--processor--smartscape_node--node_name))
- `node_validity_duration_minutes` (Number) Node validity duration
- `static_edges_to_extract` (Block List, Max: 1) Static edges to extract (see [below for nested schema](#nestedblock--processing--processors--processor--smartscape_node--static_edges_to_extract))

<a id="nestedblock--processing--processors--processor--smartscape_node--id_components"></a>
### Nested Schema for `processing.processors.processor.smartscape_node.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--smartscape_node--id_components--id_component))

<a id="nestedblock--processing--processors--processor--smartscape_node--id_components--id_component"></a>
### Nested Schema for `processing.processors.processor.smartscape_node.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--processing--processors--processor--smartscape_node--fields_to_extract"></a>
### Nested Schema for `processing.processors.processor.smartscape_node.fields_to_extract`

Required:

- `smartscape_field_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry))

<a id="nestedblock--processing--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry"></a>
### Nested Schema for `processing.processors.processor.smartscape_node.fields_to_extract.smartscape_field_extraction_entry`

Required:

- `referenced_field_name` (String) Referenced field name

Optional:

- `field_name` (String) Field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`



<a id="nestedblock--processing--processors--processor--smartscape_node--node_name"></a>
### Nested Schema for `processing.processors.processor.smartscape_node.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--processing--processors--processor--smartscape_node--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--processing--processors--processor--smartscape_node--node_name--field"></a>
### Nested Schema for `processing.processors.processor.smartscape_node.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--processing--processors--processor--smartscape_node--static_edges_to_extract"></a>
### Nested Schema for `processing.processors.processor.smartscape_node.static_edges_to_extract`

Required:

- `smartscape_static_edge_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry))

<a id="nestedblock--processing--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry"></a>
### Nested Schema for `processing.processors.processor.smartscape_node.static_edges_to_extract.smartscape_static_edge_extraction_entry`

Required:

- `edge_type` (String) Edge type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type




<a id="nestedblock--processing--processors--processor--technology"></a>
### Nested Schema for `processing.processors.processor.technology`

Required:

- `technology_id` (String) Technology ID

Optional:

- `custom_matcher` (String) Custom matching condition which should be used instead of technology matcher.


<a id="nestedblock--processing--processors--processor--value_metric"></a>
### Nested Schema for `processing.processors.processor.value_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--processing--processors--processor--value_metric--dimensions))

<a id="nestedblock--processing--processors--processor--value_metric--dimensions"></a>
### Nested Schema for `processing.processors.processor.value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--processing--processors--processor--value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--processing--processors--processor--value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `processing.processors.processor.value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--processing--processors--processor--vulnerability_security_problem"></a>
### Nested Schema for `processing.processors.processor.vulnerability_security_problem`

Required:

- `security_context` (Block List, Min: 1, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. (see [below for nested schema](#nestedblock--processing--processors--processor--vulnerability_security_problem--security_context))

<a id="nestedblock--processing--processors--processor--vulnerability_security_problem--security_context"></a>
### Nested Schema for `processing.processors.processor.vulnerability_security_problem.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context






<a id="nestedblock--product_allocation"></a>
### Nested Schema for `product_allocation`

Optional:

- `processors` (Block List, Max: 1) Processors of stage (see [below for nested schema](#nestedblock--product_allocation--processors))

<a id="nestedblock--product_allocation--processors"></a>
### Nested Schema for `product_allocation.processors`

Required:

- `processor` (Block List, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor))

<a id="nestedblock--product_allocation--processors--processor"></a>
### Nested Schema for `product_allocation.processors.processor`

Required:

- `description` (String) No documentation available
- `enabled` (Boolean) This setting is enabled (`true`) or disabled (`false`)
- `id` (String) Processor identifier
- `type` (String) Processor type. Possible values: `azureLogForwarding`, `bizevent`, `bucketAssignment`, `costAllocation`, `counterMetric`, `dataMasking`, `davis`, `dql`, `drop`, `fieldsAdd`, `fieldsRemove`, `fieldsRename`, `geoLookup`, `histogramMetric`, `inlineLookup`, `jsonExtraction`, `noStorage`, `productAllocation`, `samplingAwareCounterMetric`, `samplingAwareHistogramMetric`, `samplingAwareValueMetric`, `sdlcEvent`, `securityContext`, `securityEvent`, `securityProblemExtraction`, `smartscapeEdge`, `smartscapeNode`, `technology`, `valueMetric`, `vulnerabilitySecurityProblem`

Optional:

- `azure_log_forwarding` (Block List, Max: 1) Azure log forwarding processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--azure_log_forwarding))
- `bizevent` (Block List, Max: 1) Bizevent extraction processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--bizevent))
- `bucket_assignment` (Block List, Max: 1) Bucket assignment processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--bucket_assignment))
- `cost_allocation` (Block List, Max: 1) Cost allocation processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--cost_allocation))
- `counter_metric` (Block List, Max: 1) Counter metric processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--counter_metric))
- `data_masking` (Block List, Max: 1) Data masking processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--data_masking))
- `davis` (Block List, Max: 1) Davis event extraction processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--davis))
- `dql` (Block List, Max: 1) DQL processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--dql))
- `fields_add` (Block List, Max: 1) Fields add processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--fields_add))
- `fields_remove` (Block List, Max: 1) Fields remove processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--fields_remove))
- `fields_rename` (Block List, Max: 1) Fields rename processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--fields_rename))
- `geo_lookup` (Block List, Max: 1) Geo lookup processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--geo_lookup))
- `histogram_metric` (Block List, Max: 1) Histogram metric processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--histogram_metric))
- `inline_lookup` (Block List, Max: 1) Inline lookup processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--inline_lookup))
- `json_extraction` (Block List, Max: 1) JSON extraction processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--json_extraction))
- `matcher` (String) [See our documentation](https://dt-url.net/bp234rv)
- `product_allocation` (Block List, Max: 1) Product allocation processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--product_allocation))
- `sample_data` (String) Sample data
- `sampling_aware_counter_metric` (Block List, Max: 1) Sampling-aware counter metric processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sampling_aware_counter_metric))
- `sampling_aware_histogram_metric` (Block List, Max: 1) Sampling aware histogram metric processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sampling_aware_histogram_metric))
- `sampling_aware_value_metric` (Block List, Max: 1) Sampling aware value metric processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sampling_aware_value_metric))
- `sdlc_event` (Block List, Max: 1) SdlcEvent extraction processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sdlc_event))
- `security_context` (Block List, Max: 1) Security context processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--security_context))
- `security_event` (Block List, Max: 1) Security event extraction processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--security_event))
- `security_problem_extraction` (Block List, Max: 1) Security problem extraction processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--security_problem_extraction))
- `smartscape_edge` (Block List, Max: 1) Smartscape edge extraction processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--smartscape_edge))
- `smartscape_node` (Block List, Max: 1) Smartscape node extraction processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--smartscape_node))
- `technology` (Block List, Max: 1) Technology processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--technology))
- `value_metric` (Block List, Max: 1) Value metric processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--value_metric))
- `vulnerability_security_problem` (Block List, Max: 1) Vulnerability security problem processor attributes (see [below for nested schema](#nestedblock--product_allocation--processors--processor--vulnerability_security_problem))

<a id="nestedblock--product_allocation--processors--processor--azure_log_forwarding"></a>
### Nested Schema for `product_allocation.processors.processor.azure_log_forwarding`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--product_allocation--processors--processor--azure_log_forwarding--field_extraction))
- `forwarder_config_id` (String) No documentation available

<a id="nestedblock--product_allocation--processors--processor--azure_log_forwarding--field_extraction"></a>
### Nested Schema for `product_allocation.processors.processor.azure_log_forwarding.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--product_allocation--processors--processor--azure_log_forwarding--field_extraction--include))

<a id="nestedblock--product_allocation--processors--processor--azure_log_forwarding--field_extraction--include"></a>
### Nested Schema for `product_allocation.processors.processor.azure_log_forwarding.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry))

<a id="nestedblock--product_allocation--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `product_allocation.processors.processor.azure_log_forwarding.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--product_allocation--processors--processor--bizevent"></a>
### Nested Schema for `product_allocation.processors.processor.bizevent`

Required:

- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--product_allocation--processors--processor--bizevent--event_provider))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--product_allocation--processors--processor--bizevent--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--product_allocation--processors--processor--bizevent--field_extraction))

<a id="nestedblock--product_allocation--processors--processor--bizevent--event_provider"></a>
### Nested Schema for `product_allocation.processors.processor.bizevent.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--product_allocation--processors--processor--bizevent--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--product_allocation--processors--processor--bizevent--event_provider--field"></a>
### Nested Schema for `product_allocation.processors.processor.bizevent.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--product_allocation--processors--processor--bizevent--event_type"></a>
### Nested Schema for `product_allocation.processors.processor.bizevent.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--product_allocation--processors--processor--bizevent--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--product_allocation--processors--processor--bizevent--event_type--field"></a>
### Nested Schema for `product_allocation.processors.processor.bizevent.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--product_allocation--processors--processor--bizevent--field_extraction"></a>
### Nested Schema for `product_allocation.processors.processor.bizevent.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--product_allocation--processors--processor--bizevent--field_extraction--include))

<a id="nestedblock--product_allocation--processors--processor--bizevent--field_extraction--include"></a>
### Nested Schema for `product_allocation.processors.processor.bizevent.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--bizevent--field_extraction--include--field_extraction_entry))

<a id="nestedblock--product_allocation--processors--processor--bizevent--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `product_allocation.processors.processor.bizevent.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--product_allocation--processors--processor--bucket_assignment"></a>
### Nested Schema for `product_allocation.processors.processor.bucket_assignment`

Required:

- `bucket_name` (String) Bucket name


<a id="nestedblock--product_allocation--processors--processor--cost_allocation"></a>
### Nested Schema for `product_allocation.processors.processor.cost_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set the cost allocation field (see [below for nested schema](#nestedblock--product_allocation--processors--processor--cost_allocation--value))

<a id="nestedblock--product_allocation--processors--processor--cost_allocation--value"></a>
### Nested Schema for `product_allocation.processors.processor.cost_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--product_allocation--processors--processor--cost_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--product_allocation--processors--processor--cost_allocation--value--field"></a>
### Nested Schema for `product_allocation.processors.processor.cost_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--product_allocation--processors--processor--counter_metric"></a>
### Nested Schema for `product_allocation.processors.processor.counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--product_allocation--processors--processor--counter_metric--dimensions))

<a id="nestedblock--product_allocation--processors--processor--counter_metric--dimensions"></a>
### Nested Schema for `product_allocation.processors.processor.counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--product_allocation--processors--processor--counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `product_allocation.processors.processor.counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--product_allocation--processors--processor--data_masking"></a>
### Nested Schema for `product_allocation.processors.processor.data_masking`

Required:

- `data_masking_fields` (List of String) Data masking fields
- `masking_rules` (Block List, Min: 1, Max: 1) Masking rules (see [below for nested schema](#nestedblock--product_allocation--processors--processor--data_masking--masking_rules))

<a id="nestedblock--product_allocation--processors--processor--data_masking--masking_rules"></a>
### Nested Schema for `product_allocation.processors.processor.data_masking.masking_rules`

Required:

- `masking_rule` (Block List, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--data_masking--masking_rules--masking_rule))

<a id="nestedblock--product_allocation--processors--processor--data_masking--masking_rules--masking_rule"></a>
### Nested Schema for `product_allocation.processors.processor.data_masking.masking_rules.masking_rule`

Required:

- `data_type` (String) Data type
- `masked_output` (String) Masked output
- `masking_strategy` (String) Masking strategy




<a id="nestedblock--product_allocation--processors--processor--davis"></a>
### Nested Schema for `product_allocation.processors.processor.davis`

Required:

- `properties` (Block List, Min: 1, Max: 1) No documentation available (see [below for nested schema](#nestedblock--product_allocation--processors--processor--davis--properties))

<a id="nestedblock--product_allocation--processors--processor--davis--properties"></a>
### Nested Schema for `product_allocation.processors.processor.davis.properties`

Required:

- `property` (Block List, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--davis--properties--property))

<a id="nestedblock--product_allocation--processors--processor--davis--properties--property"></a>
### Nested Schema for `product_allocation.processors.processor.davis.properties.property`

Required:

- `key` (String) No documentation available

Optional:

- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`
- `value` (String) No documentation available




<a id="nestedblock--product_allocation--processors--processor--dql"></a>
### Nested Schema for `product_allocation.processors.processor.dql`

Required:

- `script` (String) DQL script


<a id="nestedblock--product_allocation--processors--processor--fields_add"></a>
### Nested Schema for `product_allocation.processors.processor.fields_add`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to Add (see [below for nested schema](#nestedblock--product_allocation--processors--processor--fields_add--fields))

<a id="nestedblock--product_allocation--processors--processor--fields_add--fields"></a>
### Nested Schema for `product_allocation.processors.processor.fields_add.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--fields_add--fields--field))

<a id="nestedblock--product_allocation--processors--processor--fields_add--fields--field"></a>
### Nested Schema for `product_allocation.processors.processor.fields_add.fields.field`

Required:

- `name` (String) Fields's name

Optional:

- `multi_value` (List of String) Multi value
- `value` (String) Field's value
- `value_type` (String) Field value type. Possible values: `arrayString`, `boolean`, `double`, `long`, `string`




<a id="nestedblock--product_allocation--processors--processor--fields_remove"></a>
### Nested Schema for `product_allocation.processors.processor.fields_remove`

Required:

- `fields` (Set of String) Fields to remove


<a id="nestedblock--product_allocation--processors--processor--fields_rename"></a>
### Nested Schema for `product_allocation.processors.processor.fields_rename`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to rename (see [below for nested schema](#nestedblock--product_allocation--processors--processor--fields_rename--fields))

<a id="nestedblock--product_allocation--processors--processor--fields_rename--fields"></a>
### Nested Schema for `product_allocation.processors.processor.fields_rename.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--fields_rename--fields--field))

<a id="nestedblock--product_allocation--processors--processor--fields_rename--fields--field"></a>
### Nested Schema for `product_allocation.processors.processor.fields_rename.fields.field`

Required:

- `from_name` (String) Fields's name
- `to_name` (String) New field's name




<a id="nestedblock--product_allocation--processors--processor--geo_lookup"></a>
### Nested Schema for `product_allocation.processors.processor.geo_lookup`

Required:

- `ip_field_key` (String) The field key that contains the IP address to be resolved to a geo location.

Optional:

- `geo_field_prefix` (String) Optional prefix for all output geo fields. If specified, output fields will be prefixed as <prefix>.geo.<field>. If omitted, output fields will be geo.<field>.
- `output_fields` (Set of String) The geo fields to enrich the record with. If empty or not specified, the default fields (city name, country ISO code, country name, location) are used. Possible values: `cityName`, `continentIsoCode`, `continentName`, `countryIsoCode`, `countryName`, `location`, `postalCode`, `regionIsoCode`, `regionName`, `subdivisionIsoCodes`


<a id="nestedblock--product_allocation--processors--processor--histogram_metric"></a>
### Nested Schema for `product_allocation.processors.processor.histogram_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--product_allocation--processors--processor--histogram_metric--dimensions))

<a id="nestedblock--product_allocation--processors--processor--histogram_metric--dimensions"></a>
### Nested Schema for `product_allocation.processors.processor.histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--product_allocation--processors--processor--histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `product_allocation.processors.processor.histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--product_allocation--processors--processor--inline_lookup"></a>
### Nested Schema for `product_allocation.processors.processor.inline_lookup`

Required:

- `destination_field` (String) The field key to write the matched lookup value to.
- `inline_lookup_table` (String) The key-value pairs of the inline lookup table, encoded as a compact JSON string: [[["key1","key2"],"value1"],[["key3"],"value2"]].
- `source_field` (String) The field key whose value is looked up in the lookup table.

Optional:

- `default_value` (String) The value to write to the destination field when no lookup key matches. If absent, the destination field is left unchanged when no key matches.


<a id="nestedblock--product_allocation--processors--processor--json_extraction"></a>
### Nested Schema for `product_allocation.processors.processor.json_extraction`

Required:

- `max_nesting_depth` (Number) Maximum depth of nested JSON that is unwrapped.
- `max_objects_to_unwrap` (Number) Maximum number of JSON objects that are unwrapped.


<a id="nestedblock--product_allocation--processors--processor--product_allocation"></a>
### Nested Schema for `product_allocation.processors.processor.product_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set product allocation field (see [below for nested schema](#nestedblock--product_allocation--processors--processor--product_allocation--value))

<a id="nestedblock--product_allocation--processors--processor--product_allocation--value"></a>
### Nested Schema for `product_allocation.processors.processor.product_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--product_allocation--processors--processor--product_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--product_allocation--processors--processor--product_allocation--value--field"></a>
### Nested Schema for `product_allocation.processors.processor.product_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--product_allocation--processors--processor--sampling_aware_counter_metric"></a>
### Nested Schema for `product_allocation.processors.processor.sampling_aware_counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sampling_aware_counter_metric--dimensions))
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--product_allocation--processors--processor--sampling_aware_counter_metric--dimensions"></a>
### Nested Schema for `product_allocation.processors.processor.sampling_aware_counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--product_allocation--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `product_allocation.processors.processor.sampling_aware_counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--product_allocation--processors--processor--sampling_aware_histogram_metric"></a>
### Nested Schema for `product_allocation.processors.processor.sampling_aware_histogram_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sampling_aware_histogram_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--product_allocation--processors--processor--sampling_aware_histogram_metric--dimensions"></a>
### Nested Schema for `product_allocation.processors.processor.sampling_aware_histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--product_allocation--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `product_allocation.processors.processor.sampling_aware_histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--product_allocation--processors--processor--sampling_aware_value_metric"></a>
### Nested Schema for `product_allocation.processors.processor.sampling_aware_value_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sampling_aware_value_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--product_allocation--processors--processor--sampling_aware_value_metric--dimensions"></a>
### Nested Schema for `product_allocation.processors.processor.sampling_aware_value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--product_allocation--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `product_allocation.processors.processor.sampling_aware_value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--product_allocation--processors--processor--sdlc_event"></a>
### Nested Schema for `product_allocation.processors.processor.sdlc_event`

Required:

- `event_category` (Block List, Min: 1, Max: 1) Event category (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sdlc_event--event_category))
- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sdlc_event--event_provider))
- `event_status` (Block List, Min: 1, Max: 1) Event status (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sdlc_event--event_status))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sdlc_event--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sdlc_event--field_extraction))

<a id="nestedblock--product_allocation--processors--processor--sdlc_event--event_category"></a>
### Nested Schema for `product_allocation.processors.processor.sdlc_event.event_category`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sdlc_event--event_category--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--product_allocation--processors--processor--sdlc_event--event_category--field"></a>
### Nested Schema for `product_allocation.processors.processor.sdlc_event.event_category.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--product_allocation--processors--processor--sdlc_event--event_provider"></a>
### Nested Schema for `product_allocation.processors.processor.sdlc_event.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sdlc_event--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--product_allocation--processors--processor--sdlc_event--event_provider--field"></a>
### Nested Schema for `product_allocation.processors.processor.sdlc_event.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--product_allocation--processors--processor--sdlc_event--event_status"></a>
### Nested Schema for `product_allocation.processors.processor.sdlc_event.event_status`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sdlc_event--event_status--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--product_allocation--processors--processor--sdlc_event--event_status--field"></a>
### Nested Schema for `product_allocation.processors.processor.sdlc_event.event_status.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--product_allocation--processors--processor--sdlc_event--event_type"></a>
### Nested Schema for `product_allocation.processors.processor.sdlc_event.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sdlc_event--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--product_allocation--processors--processor--sdlc_event--event_type--field"></a>
### Nested Schema for `product_allocation.processors.processor.sdlc_event.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--product_allocation--processors--processor--sdlc_event--field_extraction"></a>
### Nested Schema for `product_allocation.processors.processor.sdlc_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sdlc_event--field_extraction--include))

<a id="nestedblock--product_allocation--processors--processor--sdlc_event--field_extraction--include"></a>
### Nested Schema for `product_allocation.processors.processor.sdlc_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--product_allocation--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `product_allocation.processors.processor.sdlc_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--product_allocation--processors--processor--security_context"></a>
### Nested Schema for `product_allocation.processors.processor.security_context`

Required:

- `value` (Block List, Min: 1, Max: 1) Security context value assignment (see [below for nested schema](#nestedblock--product_allocation--processors--processor--security_context--value))

<a id="nestedblock--product_allocation--processors--processor--security_context--value"></a>
### Nested Schema for `product_allocation.processors.processor.security_context.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--product_allocation--processors--processor--security_context--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--product_allocation--processors--processor--security_context--value--field"></a>
### Nested Schema for `product_allocation.processors.processor.security_context.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--product_allocation--processors--processor--security_event"></a>
### Nested Schema for `product_allocation.processors.processor.security_event`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--product_allocation--processors--processor--security_event--field_extraction))

<a id="nestedblock--product_allocation--processors--processor--security_event--field_extraction"></a>
### Nested Schema for `product_allocation.processors.processor.security_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--product_allocation--processors--processor--security_event--field_extraction--include))

<a id="nestedblock--product_allocation--processors--processor--security_event--field_extraction--include"></a>
### Nested Schema for `product_allocation.processors.processor.security_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--security_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--product_allocation--processors--processor--security_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `product_allocation.processors.processor.security_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--product_allocation--processors--processor--security_problem_extraction"></a>
### Nested Schema for `product_allocation.processors.processor.security_problem_extraction`

Required:

- `category` (String) No documentation available
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--product_allocation--processors--processor--security_problem_extraction--id_components))

Optional:

- `fields_copied_from_record` (List of String) Record fields copied verbatim onto the extracted security problem.
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--product_allocation--processors--processor--security_problem_extraction--node_name))
- `security_context` (Block List, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. If not set, no security context is written. (see [below for nested schema](#nestedblock--product_allocation--processors--processor--security_problem_extraction--security_context))

<a id="nestedblock--product_allocation--processors--processor--security_problem_extraction--id_components"></a>
### Nested Schema for `product_allocation.processors.processor.security_problem_extraction.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--security_problem_extraction--id_components--id_component))

<a id="nestedblock--product_allocation--processors--processor--security_problem_extraction--id_components--id_component"></a>
### Nested Schema for `product_allocation.processors.processor.security_problem_extraction.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--product_allocation--processors--processor--security_problem_extraction--node_name"></a>
### Nested Schema for `product_allocation.processors.processor.security_problem_extraction.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--product_allocation--processors--processor--security_problem_extraction--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--product_allocation--processors--processor--security_problem_extraction--node_name--field"></a>
### Nested Schema for `product_allocation.processors.processor.security_problem_extraction.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--product_allocation--processors--processor--security_problem_extraction--security_context"></a>
### Nested Schema for `product_allocation.processors.processor.security_problem_extraction.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context



<a id="nestedblock--product_allocation--processors--processor--smartscape_edge"></a>
### Nested Schema for `product_allocation.processors.processor.smartscape_edge`

Required:

- `edge_type` (String) Edge type
- `source_id_field_name` (String) Source ID field name
- `source_type` (String) Source type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type


<a id="nestedblock--product_allocation--processors--processor--smartscape_node"></a>
### Nested Schema for `product_allocation.processors.processor.smartscape_node`

Required:

- `extract_node` (Boolean) Extract node
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--product_allocation--processors--processor--smartscape_node--id_components))
- `node_id_field_name` (String) Node ID field name
- `node_type` (String) Node type

Optional:

- `fields_to_extract` (Block List, Max: 1) Fields to extract (see [below for nested schema](#nestedblock--product_allocation--processors--processor--smartscape_node--fields_to_extract))
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--product_allocation--processors--processor--smartscape_node--node_name))
- `node_validity_duration_minutes` (Number) Node validity duration
- `static_edges_to_extract` (Block List, Max: 1) Static edges to extract (see [below for nested schema](#nestedblock--product_allocation--processors--processor--smartscape_node--static_edges_to_extract))

<a id="nestedblock--product_allocation--processors--processor--smartscape_node--id_components"></a>
### Nested Schema for `product_allocation.processors.processor.smartscape_node.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--smartscape_node--id_components--id_component))

<a id="nestedblock--product_allocation--processors--processor--smartscape_node--id_components--id_component"></a>
### Nested Schema for `product_allocation.processors.processor.smartscape_node.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--product_allocation--processors--processor--smartscape_node--fields_to_extract"></a>
### Nested Schema for `product_allocation.processors.processor.smartscape_node.fields_to_extract`

Required:

- `smartscape_field_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry))

<a id="nestedblock--product_allocation--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry"></a>
### Nested Schema for `product_allocation.processors.processor.smartscape_node.fields_to_extract.smartscape_field_extraction_entry`

Required:

- `referenced_field_name` (String) Referenced field name

Optional:

- `field_name` (String) Field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`



<a id="nestedblock--product_allocation--processors--processor--smartscape_node--node_name"></a>
### Nested Schema for `product_allocation.processors.processor.smartscape_node.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--product_allocation--processors--processor--smartscape_node--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--product_allocation--processors--processor--smartscape_node--node_name--field"></a>
### Nested Schema for `product_allocation.processors.processor.smartscape_node.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--product_allocation--processors--processor--smartscape_node--static_edges_to_extract"></a>
### Nested Schema for `product_allocation.processors.processor.smartscape_node.static_edges_to_extract`

Required:

- `smartscape_static_edge_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry))

<a id="nestedblock--product_allocation--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry"></a>
### Nested Schema for `product_allocation.processors.processor.smartscape_node.static_edges_to_extract.smartscape_static_edge_extraction_entry`

Required:

- `edge_type` (String) Edge type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type




<a id="nestedblock--product_allocation--processors--processor--technology"></a>
### Nested Schema for `product_allocation.processors.processor.technology`

Required:

- `technology_id` (String) Technology ID

Optional:

- `custom_matcher` (String) Custom matching condition which should be used instead of technology matcher.


<a id="nestedblock--product_allocation--processors--processor--value_metric"></a>
### Nested Schema for `product_allocation.processors.processor.value_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--product_allocation--processors--processor--value_metric--dimensions))

<a id="nestedblock--product_allocation--processors--processor--value_metric--dimensions"></a>
### Nested Schema for `product_allocation.processors.processor.value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--product_allocation--processors--processor--value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--product_allocation--processors--processor--value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `product_allocation.processors.processor.value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--product_allocation--processors--processor--vulnerability_security_problem"></a>
### Nested Schema for `product_allocation.processors.processor.vulnerability_security_problem`

Required:

- `security_context` (Block List, Min: 1, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. (see [below for nested schema](#nestedblock--product_allocation--processors--processor--vulnerability_security_problem--security_context))

<a id="nestedblock--product_allocation--processors--processor--vulnerability_security_problem--security_context"></a>
### Nested Schema for `product_allocation.processors.processor.vulnerability_security_problem.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context






<a id="nestedblock--security"></a>
### Nested Schema for `security`

Optional:

- `processors` (Block List, Max: 1) Processors of stage (see [below for nested schema](#nestedblock--security--processors))

<a id="nestedblock--security--processors"></a>
### Nested Schema for `security.processors`

Required:

- `processor` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor))

<a id="nestedblock--security--processors--processor"></a>
### Nested Schema for `security.processors.processor`

Required:

- `description` (String) No documentation available
- `enabled` (Boolean) This setting is enabled (`true`) or disabled (`false`)
- `id` (String) Processor identifier
- `type` (String) Processor type. Possible values: `azureLogForwarding`, `bizevent`, `bucketAssignment`, `costAllocation`, `counterMetric`, `dataMasking`, `davis`, `dql`, `drop`, `fieldsAdd`, `fieldsRemove`, `fieldsRename`, `geoLookup`, `histogramMetric`, `inlineLookup`, `jsonExtraction`, `noStorage`, `productAllocation`, `samplingAwareCounterMetric`, `samplingAwareHistogramMetric`, `samplingAwareValueMetric`, `sdlcEvent`, `securityContext`, `securityEvent`, `securityProblemExtraction`, `smartscapeEdge`, `smartscapeNode`, `technology`, `valueMetric`, `vulnerabilitySecurityProblem`

Optional:

- `azure_log_forwarding` (Block List, Max: 1) Azure log forwarding processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--azure_log_forwarding))
- `bizevent` (Block List, Max: 1) Bizevent extraction processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--bizevent))
- `bucket_assignment` (Block List, Max: 1) Bucket assignment processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--bucket_assignment))
- `cost_allocation` (Block List, Max: 1) Cost allocation processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--cost_allocation))
- `counter_metric` (Block List, Max: 1) Counter metric processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--counter_metric))
- `data_masking` (Block List, Max: 1) Data masking processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--data_masking))
- `davis` (Block List, Max: 1) Davis event extraction processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--davis))
- `dql` (Block List, Max: 1) DQL processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--dql))
- `fields_add` (Block List, Max: 1) Fields add processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--fields_add))
- `fields_remove` (Block List, Max: 1) Fields remove processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--fields_remove))
- `fields_rename` (Block List, Max: 1) Fields rename processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--fields_rename))
- `geo_lookup` (Block List, Max: 1) Geo lookup processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--geo_lookup))
- `histogram_metric` (Block List, Max: 1) Histogram metric processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--histogram_metric))
- `inline_lookup` (Block List, Max: 1) Inline lookup processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--inline_lookup))
- `json_extraction` (Block List, Max: 1) JSON extraction processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--json_extraction))
- `matcher` (String) [See our documentation](https://dt-url.net/bp234rv)
- `product_allocation` (Block List, Max: 1) Product allocation processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--product_allocation))
- `sample_data` (String) Sample data
- `sampling_aware_counter_metric` (Block List, Max: 1) Sampling-aware counter metric processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--sampling_aware_counter_metric))
- `sampling_aware_histogram_metric` (Block List, Max: 1) Sampling aware histogram metric processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--sampling_aware_histogram_metric))
- `sampling_aware_value_metric` (Block List, Max: 1) Sampling aware value metric processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--sampling_aware_value_metric))
- `sdlc_event` (Block List, Max: 1) SdlcEvent extraction processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--sdlc_event))
- `security_context` (Block List, Max: 1) Security context processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--security_context))
- `security_event` (Block List, Max: 1) Security event extraction processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--security_event))
- `security_problem_extraction` (Block List, Max: 1) Security problem extraction processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--security_problem_extraction))
- `smartscape_edge` (Block List, Max: 1) Smartscape edge extraction processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--smartscape_edge))
- `smartscape_node` (Block List, Max: 1) Smartscape node extraction processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--smartscape_node))
- `technology` (Block List, Max: 1) Technology processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--technology))
- `value_metric` (Block List, Max: 1) Value metric processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--value_metric))
- `vulnerability_security_problem` (Block List, Max: 1) Vulnerability security problem processor attributes (see [below for nested schema](#nestedblock--security--processors--processor--vulnerability_security_problem))

<a id="nestedblock--security--processors--processor--azure_log_forwarding"></a>
### Nested Schema for `security.processors.processor.azure_log_forwarding`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--security--processors--processor--azure_log_forwarding--field_extraction))
- `forwarder_config_id` (String) No documentation available

<a id="nestedblock--security--processors--processor--azure_log_forwarding--field_extraction"></a>
### Nested Schema for `security.processors.processor.azure_log_forwarding.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--security--processors--processor--azure_log_forwarding--field_extraction--include))

<a id="nestedblock--security--processors--processor--azure_log_forwarding--field_extraction--include"></a>
### Nested Schema for `security.processors.processor.azure_log_forwarding.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry))

<a id="nestedblock--security--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `security.processors.processor.azure_log_forwarding.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--security--processors--processor--bizevent"></a>
### Nested Schema for `security.processors.processor.bizevent`

Required:

- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--security--processors--processor--bizevent--event_provider))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--security--processors--processor--bizevent--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--security--processors--processor--bizevent--field_extraction))

<a id="nestedblock--security--processors--processor--bizevent--event_provider"></a>
### Nested Schema for `security.processors.processor.bizevent.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security--processors--processor--bizevent--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security--processors--processor--bizevent--event_provider--field"></a>
### Nested Schema for `security.processors.processor.bizevent.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security--processors--processor--bizevent--event_type"></a>
### Nested Schema for `security.processors.processor.bizevent.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security--processors--processor--bizevent--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security--processors--processor--bizevent--event_type--field"></a>
### Nested Schema for `security.processors.processor.bizevent.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security--processors--processor--bizevent--field_extraction"></a>
### Nested Schema for `security.processors.processor.bizevent.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--security--processors--processor--bizevent--field_extraction--include))

<a id="nestedblock--security--processors--processor--bizevent--field_extraction--include"></a>
### Nested Schema for `security.processors.processor.bizevent.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--bizevent--field_extraction--include--field_extraction_entry))

<a id="nestedblock--security--processors--processor--bizevent--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `security.processors.processor.bizevent.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--security--processors--processor--bucket_assignment"></a>
### Nested Schema for `security.processors.processor.bucket_assignment`

Required:

- `bucket_name` (String) Bucket name


<a id="nestedblock--security--processors--processor--cost_allocation"></a>
### Nested Schema for `security.processors.processor.cost_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set the cost allocation field (see [below for nested schema](#nestedblock--security--processors--processor--cost_allocation--value))

<a id="nestedblock--security--processors--processor--cost_allocation--value"></a>
### Nested Schema for `security.processors.processor.cost_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security--processors--processor--cost_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security--processors--processor--cost_allocation--value--field"></a>
### Nested Schema for `security.processors.processor.cost_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--security--processors--processor--counter_metric"></a>
### Nested Schema for `security.processors.processor.counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--security--processors--processor--counter_metric--dimensions))

<a id="nestedblock--security--processors--processor--counter_metric--dimensions"></a>
### Nested Schema for `security.processors.processor.counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--security--processors--processor--counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `security.processors.processor.counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--security--processors--processor--data_masking"></a>
### Nested Schema for `security.processors.processor.data_masking`

Required:

- `data_masking_fields` (List of String) Data masking fields
- `masking_rules` (Block List, Min: 1, Max: 1) Masking rules (see [below for nested schema](#nestedblock--security--processors--processor--data_masking--masking_rules))

<a id="nestedblock--security--processors--processor--data_masking--masking_rules"></a>
### Nested Schema for `security.processors.processor.data_masking.masking_rules`

Required:

- `masking_rule` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--data_masking--masking_rules--masking_rule))

<a id="nestedblock--security--processors--processor--data_masking--masking_rules--masking_rule"></a>
### Nested Schema for `security.processors.processor.data_masking.masking_rules.masking_rule`

Required:

- `data_type` (String) Data type
- `masked_output` (String) Masked output
- `masking_strategy` (String) Masking strategy




<a id="nestedblock--security--processors--processor--davis"></a>
### Nested Schema for `security.processors.processor.davis`

Required:

- `properties` (Block List, Min: 1, Max: 1) No documentation available (see [below for nested schema](#nestedblock--security--processors--processor--davis--properties))

<a id="nestedblock--security--processors--processor--davis--properties"></a>
### Nested Schema for `security.processors.processor.davis.properties`

Required:

- `property` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--davis--properties--property))

<a id="nestedblock--security--processors--processor--davis--properties--property"></a>
### Nested Schema for `security.processors.processor.davis.properties.property`

Required:

- `key` (String) No documentation available

Optional:

- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`
- `value` (String) No documentation available




<a id="nestedblock--security--processors--processor--dql"></a>
### Nested Schema for `security.processors.processor.dql`

Required:

- `script` (String) DQL script


<a id="nestedblock--security--processors--processor--fields_add"></a>
### Nested Schema for `security.processors.processor.fields_add`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to Add (see [below for nested schema](#nestedblock--security--processors--processor--fields_add--fields))

<a id="nestedblock--security--processors--processor--fields_add--fields"></a>
### Nested Schema for `security.processors.processor.fields_add.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--fields_add--fields--field))

<a id="nestedblock--security--processors--processor--fields_add--fields--field"></a>
### Nested Schema for `security.processors.processor.fields_add.fields.field`

Required:

- `name` (String) Fields's name

Optional:

- `multi_value` (List of String) Multi value
- `value` (String) Field's value
- `value_type` (String) Field value type. Possible values: `arrayString`, `boolean`, `double`, `long`, `string`




<a id="nestedblock--security--processors--processor--fields_remove"></a>
### Nested Schema for `security.processors.processor.fields_remove`

Required:

- `fields` (Set of String) Fields to remove


<a id="nestedblock--security--processors--processor--fields_rename"></a>
### Nested Schema for `security.processors.processor.fields_rename`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to rename (see [below for nested schema](#nestedblock--security--processors--processor--fields_rename--fields))

<a id="nestedblock--security--processors--processor--fields_rename--fields"></a>
### Nested Schema for `security.processors.processor.fields_rename.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--fields_rename--fields--field))

<a id="nestedblock--security--processors--processor--fields_rename--fields--field"></a>
### Nested Schema for `security.processors.processor.fields_rename.fields.field`

Required:

- `from_name` (String) Fields's name
- `to_name` (String) New field's name




<a id="nestedblock--security--processors--processor--geo_lookup"></a>
### Nested Schema for `security.processors.processor.geo_lookup`

Required:

- `ip_field_key` (String) The field key that contains the IP address to be resolved to a geo location.

Optional:

- `geo_field_prefix` (String) Optional prefix for all output geo fields. If specified, output fields will be prefixed as <prefix>.geo.<field>. If omitted, output fields will be geo.<field>.
- `output_fields` (Set of String) The geo fields to enrich the record with. If empty or not specified, the default fields (city name, country ISO code, country name, location) are used. Possible values: `cityName`, `continentIsoCode`, `continentName`, `countryIsoCode`, `countryName`, `location`, `postalCode`, `regionIsoCode`, `regionName`, `subdivisionIsoCodes`


<a id="nestedblock--security--processors--processor--histogram_metric"></a>
### Nested Schema for `security.processors.processor.histogram_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--security--processors--processor--histogram_metric--dimensions))

<a id="nestedblock--security--processors--processor--histogram_metric--dimensions"></a>
### Nested Schema for `security.processors.processor.histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--security--processors--processor--histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `security.processors.processor.histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--security--processors--processor--inline_lookup"></a>
### Nested Schema for `security.processors.processor.inline_lookup`

Required:

- `destination_field` (String) The field key to write the matched lookup value to.
- `inline_lookup_table` (String) The key-value pairs of the inline lookup table, encoded as a compact JSON string: [[["key1","key2"],"value1"],[["key3"],"value2"]].
- `source_field` (String) The field key whose value is looked up in the lookup table.

Optional:

- `default_value` (String) The value to write to the destination field when no lookup key matches. If absent, the destination field is left unchanged when no key matches.


<a id="nestedblock--security--processors--processor--json_extraction"></a>
### Nested Schema for `security.processors.processor.json_extraction`

Required:

- `max_nesting_depth` (Number) Maximum depth of nested JSON that is unwrapped.
- `max_objects_to_unwrap` (Number) Maximum number of JSON objects that are unwrapped.


<a id="nestedblock--security--processors--processor--product_allocation"></a>
### Nested Schema for `security.processors.processor.product_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set product allocation field (see [below for nested schema](#nestedblock--security--processors--processor--product_allocation--value))

<a id="nestedblock--security--processors--processor--product_allocation--value"></a>
### Nested Schema for `security.processors.processor.product_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security--processors--processor--product_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security--processors--processor--product_allocation--value--field"></a>
### Nested Schema for `security.processors.processor.product_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--security--processors--processor--sampling_aware_counter_metric"></a>
### Nested Schema for `security.processors.processor.sampling_aware_counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--security--processors--processor--sampling_aware_counter_metric--dimensions))
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--security--processors--processor--sampling_aware_counter_metric--dimensions"></a>
### Nested Schema for `security.processors.processor.sampling_aware_counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--security--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `security.processors.processor.sampling_aware_counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--security--processors--processor--sampling_aware_histogram_metric"></a>
### Nested Schema for `security.processors.processor.sampling_aware_histogram_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--security--processors--processor--sampling_aware_histogram_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--security--processors--processor--sampling_aware_histogram_metric--dimensions"></a>
### Nested Schema for `security.processors.processor.sampling_aware_histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--security--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `security.processors.processor.sampling_aware_histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--security--processors--processor--sampling_aware_value_metric"></a>
### Nested Schema for `security.processors.processor.sampling_aware_value_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--security--processors--processor--sampling_aware_value_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--security--processors--processor--sampling_aware_value_metric--dimensions"></a>
### Nested Schema for `security.processors.processor.sampling_aware_value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--security--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `security.processors.processor.sampling_aware_value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--security--processors--processor--sdlc_event"></a>
### Nested Schema for `security.processors.processor.sdlc_event`

Required:

- `event_category` (Block List, Min: 1, Max: 1) Event category (see [below for nested schema](#nestedblock--security--processors--processor--sdlc_event--event_category))
- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--security--processors--processor--sdlc_event--event_provider))
- `event_status` (Block List, Min: 1, Max: 1) Event status (see [below for nested schema](#nestedblock--security--processors--processor--sdlc_event--event_status))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--security--processors--processor--sdlc_event--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--security--processors--processor--sdlc_event--field_extraction))

<a id="nestedblock--security--processors--processor--sdlc_event--event_category"></a>
### Nested Schema for `security.processors.processor.sdlc_event.event_category`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security--processors--processor--sdlc_event--event_category--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security--processors--processor--sdlc_event--event_category--field"></a>
### Nested Schema for `security.processors.processor.sdlc_event.event_category.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security--processors--processor--sdlc_event--event_provider"></a>
### Nested Schema for `security.processors.processor.sdlc_event.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security--processors--processor--sdlc_event--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security--processors--processor--sdlc_event--event_provider--field"></a>
### Nested Schema for `security.processors.processor.sdlc_event.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security--processors--processor--sdlc_event--event_status"></a>
### Nested Schema for `security.processors.processor.sdlc_event.event_status`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security--processors--processor--sdlc_event--event_status--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security--processors--processor--sdlc_event--event_status--field"></a>
### Nested Schema for `security.processors.processor.sdlc_event.event_status.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security--processors--processor--sdlc_event--event_type"></a>
### Nested Schema for `security.processors.processor.sdlc_event.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security--processors--processor--sdlc_event--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security--processors--processor--sdlc_event--event_type--field"></a>
### Nested Schema for `security.processors.processor.sdlc_event.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security--processors--processor--sdlc_event--field_extraction"></a>
### Nested Schema for `security.processors.processor.sdlc_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--security--processors--processor--sdlc_event--field_extraction--include))

<a id="nestedblock--security--processors--processor--sdlc_event--field_extraction--include"></a>
### Nested Schema for `security.processors.processor.sdlc_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--security--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `security.processors.processor.sdlc_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--security--processors--processor--security_context"></a>
### Nested Schema for `security.processors.processor.security_context`

Required:

- `value` (Block List, Min: 1, Max: 1) Security context value assignment (see [below for nested schema](#nestedblock--security--processors--processor--security_context--value))

<a id="nestedblock--security--processors--processor--security_context--value"></a>
### Nested Schema for `security.processors.processor.security_context.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security--processors--processor--security_context--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security--processors--processor--security_context--value--field"></a>
### Nested Schema for `security.processors.processor.security_context.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--security--processors--processor--security_event"></a>
### Nested Schema for `security.processors.processor.security_event`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--security--processors--processor--security_event--field_extraction))

<a id="nestedblock--security--processors--processor--security_event--field_extraction"></a>
### Nested Schema for `security.processors.processor.security_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--security--processors--processor--security_event--field_extraction--include))

<a id="nestedblock--security--processors--processor--security_event--field_extraction--include"></a>
### Nested Schema for `security.processors.processor.security_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--security_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--security--processors--processor--security_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `security.processors.processor.security_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--security--processors--processor--security_problem_extraction"></a>
### Nested Schema for `security.processors.processor.security_problem_extraction`

Required:

- `category` (String) No documentation available
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--security--processors--processor--security_problem_extraction--id_components))

Optional:

- `fields_copied_from_record` (List of String) Record fields copied verbatim onto the extracted security problem.
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--security--processors--processor--security_problem_extraction--node_name))
- `security_context` (Block List, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. If not set, no security context is written. (see [below for nested schema](#nestedblock--security--processors--processor--security_problem_extraction--security_context))

<a id="nestedblock--security--processors--processor--security_problem_extraction--id_components"></a>
### Nested Schema for `security.processors.processor.security_problem_extraction.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--security_problem_extraction--id_components--id_component))

<a id="nestedblock--security--processors--processor--security_problem_extraction--id_components--id_component"></a>
### Nested Schema for `security.processors.processor.security_problem_extraction.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--security--processors--processor--security_problem_extraction--node_name"></a>
### Nested Schema for `security.processors.processor.security_problem_extraction.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security--processors--processor--security_problem_extraction--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security--processors--processor--security_problem_extraction--node_name--field"></a>
### Nested Schema for `security.processors.processor.security_problem_extraction.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security--processors--processor--security_problem_extraction--security_context"></a>
### Nested Schema for `security.processors.processor.security_problem_extraction.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context



<a id="nestedblock--security--processors--processor--smartscape_edge"></a>
### Nested Schema for `security.processors.processor.smartscape_edge`

Required:

- `edge_type` (String) Edge type
- `source_id_field_name` (String) Source ID field name
- `source_type` (String) Source type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type


<a id="nestedblock--security--processors--processor--smartscape_node"></a>
### Nested Schema for `security.processors.processor.smartscape_node`

Required:

- `extract_node` (Boolean) Extract node
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--security--processors--processor--smartscape_node--id_components))
- `node_id_field_name` (String) Node ID field name
- `node_type` (String) Node type

Optional:

- `fields_to_extract` (Block List, Max: 1) Fields to extract (see [below for nested schema](#nestedblock--security--processors--processor--smartscape_node--fields_to_extract))
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--security--processors--processor--smartscape_node--node_name))
- `node_validity_duration_minutes` (Number) Node validity duration
- `static_edges_to_extract` (Block List, Max: 1) Static edges to extract (see [below for nested schema](#nestedblock--security--processors--processor--smartscape_node--static_edges_to_extract))

<a id="nestedblock--security--processors--processor--smartscape_node--id_components"></a>
### Nested Schema for `security.processors.processor.smartscape_node.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--smartscape_node--id_components--id_component))

<a id="nestedblock--security--processors--processor--smartscape_node--id_components--id_component"></a>
### Nested Schema for `security.processors.processor.smartscape_node.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--security--processors--processor--smartscape_node--fields_to_extract"></a>
### Nested Schema for `security.processors.processor.smartscape_node.fields_to_extract`

Required:

- `smartscape_field_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry))

<a id="nestedblock--security--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry"></a>
### Nested Schema for `security.processors.processor.smartscape_node.fields_to_extract.smartscape_field_extraction_entry`

Required:

- `referenced_field_name` (String) Referenced field name

Optional:

- `field_name` (String) Field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`



<a id="nestedblock--security--processors--processor--smartscape_node--node_name"></a>
### Nested Schema for `security.processors.processor.smartscape_node.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security--processors--processor--smartscape_node--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security--processors--processor--smartscape_node--node_name--field"></a>
### Nested Schema for `security.processors.processor.smartscape_node.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security--processors--processor--smartscape_node--static_edges_to_extract"></a>
### Nested Schema for `security.processors.processor.smartscape_node.static_edges_to_extract`

Required:

- `smartscape_static_edge_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry))

<a id="nestedblock--security--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry"></a>
### Nested Schema for `security.processors.processor.smartscape_node.static_edges_to_extract.smartscape_static_edge_extraction_entry`

Required:

- `edge_type` (String) Edge type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type




<a id="nestedblock--security--processors--processor--technology"></a>
### Nested Schema for `security.processors.processor.technology`

Required:

- `technology_id` (String) Technology ID

Optional:

- `custom_matcher` (String) Custom matching condition which should be used instead of technology matcher.


<a id="nestedblock--security--processors--processor--value_metric"></a>
### Nested Schema for `security.processors.processor.value_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--security--processors--processor--value_metric--dimensions))

<a id="nestedblock--security--processors--processor--value_metric--dimensions"></a>
### Nested Schema for `security.processors.processor.value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security--processors--processor--value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--security--processors--processor--value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `security.processors.processor.value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--security--processors--processor--vulnerability_security_problem"></a>
### Nested Schema for `security.processors.processor.vulnerability_security_problem`

Required:

- `security_context` (Block List, Min: 1, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. (see [below for nested schema](#nestedblock--security--processors--processor--vulnerability_security_problem--security_context))

<a id="nestedblock--security--processors--processor--vulnerability_security_problem--security_context"></a>
### Nested Schema for `security.processors.processor.vulnerability_security_problem.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context






<a id="nestedblock--security_context"></a>
### Nested Schema for `security_context`

Optional:

- `processors` (Block List, Max: 1) Processors of stage (see [below for nested schema](#nestedblock--security_context--processors))

<a id="nestedblock--security_context--processors"></a>
### Nested Schema for `security_context.processors`

Required:

- `processor` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor))

<a id="nestedblock--security_context--processors--processor"></a>
### Nested Schema for `security_context.processors.processor`

Required:

- `description` (String) No documentation available
- `enabled` (Boolean) This setting is enabled (`true`) or disabled (`false`)
- `id` (String) Processor identifier
- `type` (String) Processor type. Possible values: `azureLogForwarding`, `bizevent`, `bucketAssignment`, `costAllocation`, `counterMetric`, `dataMasking`, `davis`, `dql`, `drop`, `fieldsAdd`, `fieldsRemove`, `fieldsRename`, `geoLookup`, `histogramMetric`, `inlineLookup`, `jsonExtraction`, `noStorage`, `productAllocation`, `samplingAwareCounterMetric`, `samplingAwareHistogramMetric`, `samplingAwareValueMetric`, `sdlcEvent`, `securityContext`, `securityEvent`, `securityProblemExtraction`, `smartscapeEdge`, `smartscapeNode`, `technology`, `valueMetric`, `vulnerabilitySecurityProblem`

Optional:

- `azure_log_forwarding` (Block List, Max: 1) Azure log forwarding processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--azure_log_forwarding))
- `bizevent` (Block List, Max: 1) Bizevent extraction processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--bizevent))
- `bucket_assignment` (Block List, Max: 1) Bucket assignment processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--bucket_assignment))
- `cost_allocation` (Block List, Max: 1) Cost allocation processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--cost_allocation))
- `counter_metric` (Block List, Max: 1) Counter metric processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--counter_metric))
- `data_masking` (Block List, Max: 1) Data masking processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--data_masking))
- `davis` (Block List, Max: 1) Davis event extraction processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--davis))
- `dql` (Block List, Max: 1) DQL processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--dql))
- `fields_add` (Block List, Max: 1) Fields add processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--fields_add))
- `fields_remove` (Block List, Max: 1) Fields remove processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--fields_remove))
- `fields_rename` (Block List, Max: 1) Fields rename processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--fields_rename))
- `geo_lookup` (Block List, Max: 1) Geo lookup processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--geo_lookup))
- `histogram_metric` (Block List, Max: 1) Histogram metric processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--histogram_metric))
- `inline_lookup` (Block List, Max: 1) Inline lookup processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--inline_lookup))
- `json_extraction` (Block List, Max: 1) JSON extraction processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--json_extraction))
- `matcher` (String) [See our documentation](https://dt-url.net/bp234rv)
- `product_allocation` (Block List, Max: 1) Product allocation processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--product_allocation))
- `sample_data` (String) Sample data
- `sampling_aware_counter_metric` (Block List, Max: 1) Sampling-aware counter metric processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--sampling_aware_counter_metric))
- `sampling_aware_histogram_metric` (Block List, Max: 1) Sampling aware histogram metric processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--sampling_aware_histogram_metric))
- `sampling_aware_value_metric` (Block List, Max: 1) Sampling aware value metric processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--sampling_aware_value_metric))
- `sdlc_event` (Block List, Max: 1) SdlcEvent extraction processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--sdlc_event))
- `security_context` (Block List, Max: 1) Security context processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--security_context))
- `security_event` (Block List, Max: 1) Security event extraction processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--security_event))
- `security_problem_extraction` (Block List, Max: 1) Security problem extraction processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--security_problem_extraction))
- `smartscape_edge` (Block List, Max: 1) Smartscape edge extraction processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--smartscape_edge))
- `smartscape_node` (Block List, Max: 1) Smartscape node extraction processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--smartscape_node))
- `technology` (Block List, Max: 1) Technology processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--technology))
- `value_metric` (Block List, Max: 1) Value metric processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--value_metric))
- `vulnerability_security_problem` (Block List, Max: 1) Vulnerability security problem processor attributes (see [below for nested schema](#nestedblock--security_context--processors--processor--vulnerability_security_problem))

<a id="nestedblock--security_context--processors--processor--azure_log_forwarding"></a>
### Nested Schema for `security_context.processors.processor.azure_log_forwarding`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--security_context--processors--processor--azure_log_forwarding--field_extraction))
- `forwarder_config_id` (String) No documentation available

<a id="nestedblock--security_context--processors--processor--azure_log_forwarding--field_extraction"></a>
### Nested Schema for `security_context.processors.processor.azure_log_forwarding.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--security_context--processors--processor--azure_log_forwarding--field_extraction--include))

<a id="nestedblock--security_context--processors--processor--azure_log_forwarding--field_extraction--include"></a>
### Nested Schema for `security_context.processors.processor.azure_log_forwarding.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry))

<a id="nestedblock--security_context--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `security_context.processors.processor.azure_log_forwarding.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--security_context--processors--processor--bizevent"></a>
### Nested Schema for `security_context.processors.processor.bizevent`

Required:

- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--security_context--processors--processor--bizevent--event_provider))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--security_context--processors--processor--bizevent--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--security_context--processors--processor--bizevent--field_extraction))

<a id="nestedblock--security_context--processors--processor--bizevent--event_provider"></a>
### Nested Schema for `security_context.processors.processor.bizevent.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security_context--processors--processor--bizevent--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security_context--processors--processor--bizevent--event_provider--field"></a>
### Nested Schema for `security_context.processors.processor.bizevent.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security_context--processors--processor--bizevent--event_type"></a>
### Nested Schema for `security_context.processors.processor.bizevent.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security_context--processors--processor--bizevent--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security_context--processors--processor--bizevent--event_type--field"></a>
### Nested Schema for `security_context.processors.processor.bizevent.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security_context--processors--processor--bizevent--field_extraction"></a>
### Nested Schema for `security_context.processors.processor.bizevent.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--security_context--processors--processor--bizevent--field_extraction--include))

<a id="nestedblock--security_context--processors--processor--bizevent--field_extraction--include"></a>
### Nested Schema for `security_context.processors.processor.bizevent.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--bizevent--field_extraction--include--field_extraction_entry))

<a id="nestedblock--security_context--processors--processor--bizevent--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `security_context.processors.processor.bizevent.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--security_context--processors--processor--bucket_assignment"></a>
### Nested Schema for `security_context.processors.processor.bucket_assignment`

Required:

- `bucket_name` (String) Bucket name


<a id="nestedblock--security_context--processors--processor--cost_allocation"></a>
### Nested Schema for `security_context.processors.processor.cost_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set the cost allocation field (see [below for nested schema](#nestedblock--security_context--processors--processor--cost_allocation--value))

<a id="nestedblock--security_context--processors--processor--cost_allocation--value"></a>
### Nested Schema for `security_context.processors.processor.cost_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security_context--processors--processor--cost_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security_context--processors--processor--cost_allocation--value--field"></a>
### Nested Schema for `security_context.processors.processor.cost_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--security_context--processors--processor--counter_metric"></a>
### Nested Schema for `security_context.processors.processor.counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--security_context--processors--processor--counter_metric--dimensions))

<a id="nestedblock--security_context--processors--processor--counter_metric--dimensions"></a>
### Nested Schema for `security_context.processors.processor.counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--security_context--processors--processor--counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `security_context.processors.processor.counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--security_context--processors--processor--data_masking"></a>
### Nested Schema for `security_context.processors.processor.data_masking`

Required:

- `data_masking_fields` (List of String) Data masking fields
- `masking_rules` (Block List, Min: 1, Max: 1) Masking rules (see [below for nested schema](#nestedblock--security_context--processors--processor--data_masking--masking_rules))

<a id="nestedblock--security_context--processors--processor--data_masking--masking_rules"></a>
### Nested Schema for `security_context.processors.processor.data_masking.masking_rules`

Required:

- `masking_rule` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--data_masking--masking_rules--masking_rule))

<a id="nestedblock--security_context--processors--processor--data_masking--masking_rules--masking_rule"></a>
### Nested Schema for `security_context.processors.processor.data_masking.masking_rules.masking_rule`

Required:

- `data_type` (String) Data type
- `masked_output` (String) Masked output
- `masking_strategy` (String) Masking strategy




<a id="nestedblock--security_context--processors--processor--davis"></a>
### Nested Schema for `security_context.processors.processor.davis`

Required:

- `properties` (Block List, Min: 1, Max: 1) No documentation available (see [below for nested schema](#nestedblock--security_context--processors--processor--davis--properties))

<a id="nestedblock--security_context--processors--processor--davis--properties"></a>
### Nested Schema for `security_context.processors.processor.davis.properties`

Required:

- `property` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--davis--properties--property))

<a id="nestedblock--security_context--processors--processor--davis--properties--property"></a>
### Nested Schema for `security_context.processors.processor.davis.properties.property`

Required:

- `key` (String) No documentation available

Optional:

- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`
- `value` (String) No documentation available




<a id="nestedblock--security_context--processors--processor--dql"></a>
### Nested Schema for `security_context.processors.processor.dql`

Required:

- `script` (String) DQL script


<a id="nestedblock--security_context--processors--processor--fields_add"></a>
### Nested Schema for `security_context.processors.processor.fields_add`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to Add (see [below for nested schema](#nestedblock--security_context--processors--processor--fields_add--fields))

<a id="nestedblock--security_context--processors--processor--fields_add--fields"></a>
### Nested Schema for `security_context.processors.processor.fields_add.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--fields_add--fields--field))

<a id="nestedblock--security_context--processors--processor--fields_add--fields--field"></a>
### Nested Schema for `security_context.processors.processor.fields_add.fields.field`

Required:

- `name` (String) Fields's name

Optional:

- `multi_value` (List of String) Multi value
- `value` (String) Field's value
- `value_type` (String) Field value type. Possible values: `arrayString`, `boolean`, `double`, `long`, `string`




<a id="nestedblock--security_context--processors--processor--fields_remove"></a>
### Nested Schema for `security_context.processors.processor.fields_remove`

Required:

- `fields` (Set of String) Fields to remove


<a id="nestedblock--security_context--processors--processor--fields_rename"></a>
### Nested Schema for `security_context.processors.processor.fields_rename`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to rename (see [below for nested schema](#nestedblock--security_context--processors--processor--fields_rename--fields))

<a id="nestedblock--security_context--processors--processor--fields_rename--fields"></a>
### Nested Schema for `security_context.processors.processor.fields_rename.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--fields_rename--fields--field))

<a id="nestedblock--security_context--processors--processor--fields_rename--fields--field"></a>
### Nested Schema for `security_context.processors.processor.fields_rename.fields.field`

Required:

- `from_name` (String) Fields's name
- `to_name` (String) New field's name




<a id="nestedblock--security_context--processors--processor--geo_lookup"></a>
### Nested Schema for `security_context.processors.processor.geo_lookup`

Required:

- `ip_field_key` (String) The field key that contains the IP address to be resolved to a geo location.

Optional:

- `geo_field_prefix` (String) Optional prefix for all output geo fields. If specified, output fields will be prefixed as <prefix>.geo.<field>. If omitted, output fields will be geo.<field>.
- `output_fields` (Set of String) The geo fields to enrich the record with. If empty or not specified, the default fields (city name, country ISO code, country name, location) are used. Possible values: `cityName`, `continentIsoCode`, `continentName`, `countryIsoCode`, `countryName`, `location`, `postalCode`, `regionIsoCode`, `regionName`, `subdivisionIsoCodes`


<a id="nestedblock--security_context--processors--processor--histogram_metric"></a>
### Nested Schema for `security_context.processors.processor.histogram_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--security_context--processors--processor--histogram_metric--dimensions))

<a id="nestedblock--security_context--processors--processor--histogram_metric--dimensions"></a>
### Nested Schema for `security_context.processors.processor.histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--security_context--processors--processor--histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `security_context.processors.processor.histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--security_context--processors--processor--inline_lookup"></a>
### Nested Schema for `security_context.processors.processor.inline_lookup`

Required:

- `destination_field` (String) The field key to write the matched lookup value to.
- `inline_lookup_table` (String) The key-value pairs of the inline lookup table, encoded as a compact JSON string: [[["key1","key2"],"value1"],[["key3"],"value2"]].
- `source_field` (String) The field key whose value is looked up in the lookup table.

Optional:

- `default_value` (String) The value to write to the destination field when no lookup key matches. If absent, the destination field is left unchanged when no key matches.


<a id="nestedblock--security_context--processors--processor--json_extraction"></a>
### Nested Schema for `security_context.processors.processor.json_extraction`

Required:

- `max_nesting_depth` (Number) Maximum depth of nested JSON that is unwrapped.
- `max_objects_to_unwrap` (Number) Maximum number of JSON objects that are unwrapped.


<a id="nestedblock--security_context--processors--processor--product_allocation"></a>
### Nested Schema for `security_context.processors.processor.product_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set product allocation field (see [below for nested schema](#nestedblock--security_context--processors--processor--product_allocation--value))

<a id="nestedblock--security_context--processors--processor--product_allocation--value"></a>
### Nested Schema for `security_context.processors.processor.product_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security_context--processors--processor--product_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security_context--processors--processor--product_allocation--value--field"></a>
### Nested Schema for `security_context.processors.processor.product_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--security_context--processors--processor--sampling_aware_counter_metric"></a>
### Nested Schema for `security_context.processors.processor.sampling_aware_counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--security_context--processors--processor--sampling_aware_counter_metric--dimensions))
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--security_context--processors--processor--sampling_aware_counter_metric--dimensions"></a>
### Nested Schema for `security_context.processors.processor.sampling_aware_counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--security_context--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `security_context.processors.processor.sampling_aware_counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--security_context--processors--processor--sampling_aware_histogram_metric"></a>
### Nested Schema for `security_context.processors.processor.sampling_aware_histogram_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--security_context--processors--processor--sampling_aware_histogram_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--security_context--processors--processor--sampling_aware_histogram_metric--dimensions"></a>
### Nested Schema for `security_context.processors.processor.sampling_aware_histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--security_context--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `security_context.processors.processor.sampling_aware_histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--security_context--processors--processor--sampling_aware_value_metric"></a>
### Nested Schema for `security_context.processors.processor.sampling_aware_value_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--security_context--processors--processor--sampling_aware_value_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--security_context--processors--processor--sampling_aware_value_metric--dimensions"></a>
### Nested Schema for `security_context.processors.processor.sampling_aware_value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--security_context--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `security_context.processors.processor.sampling_aware_value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--security_context--processors--processor--sdlc_event"></a>
### Nested Schema for `security_context.processors.processor.sdlc_event`

Required:

- `event_category` (Block List, Min: 1, Max: 1) Event category (see [below for nested schema](#nestedblock--security_context--processors--processor--sdlc_event--event_category))
- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--security_context--processors--processor--sdlc_event--event_provider))
- `event_status` (Block List, Min: 1, Max: 1) Event status (see [below for nested schema](#nestedblock--security_context--processors--processor--sdlc_event--event_status))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--security_context--processors--processor--sdlc_event--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--security_context--processors--processor--sdlc_event--field_extraction))

<a id="nestedblock--security_context--processors--processor--sdlc_event--event_category"></a>
### Nested Schema for `security_context.processors.processor.sdlc_event.event_category`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security_context--processors--processor--sdlc_event--event_category--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security_context--processors--processor--sdlc_event--event_category--field"></a>
### Nested Schema for `security_context.processors.processor.sdlc_event.event_category.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security_context--processors--processor--sdlc_event--event_provider"></a>
### Nested Schema for `security_context.processors.processor.sdlc_event.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security_context--processors--processor--sdlc_event--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security_context--processors--processor--sdlc_event--event_provider--field"></a>
### Nested Schema for `security_context.processors.processor.sdlc_event.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security_context--processors--processor--sdlc_event--event_status"></a>
### Nested Schema for `security_context.processors.processor.sdlc_event.event_status`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security_context--processors--processor--sdlc_event--event_status--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security_context--processors--processor--sdlc_event--event_status--field"></a>
### Nested Schema for `security_context.processors.processor.sdlc_event.event_status.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security_context--processors--processor--sdlc_event--event_type"></a>
### Nested Schema for `security_context.processors.processor.sdlc_event.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security_context--processors--processor--sdlc_event--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security_context--processors--processor--sdlc_event--event_type--field"></a>
### Nested Schema for `security_context.processors.processor.sdlc_event.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security_context--processors--processor--sdlc_event--field_extraction"></a>
### Nested Schema for `security_context.processors.processor.sdlc_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--security_context--processors--processor--sdlc_event--field_extraction--include))

<a id="nestedblock--security_context--processors--processor--sdlc_event--field_extraction--include"></a>
### Nested Schema for `security_context.processors.processor.sdlc_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--security_context--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `security_context.processors.processor.sdlc_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--security_context--processors--processor--security_context"></a>
### Nested Schema for `security_context.processors.processor.security_context`

Required:

- `value` (Block List, Min: 1, Max: 1) Security context value assignment (see [below for nested schema](#nestedblock--security_context--processors--processor--security_context--value))

<a id="nestedblock--security_context--processors--processor--security_context--value"></a>
### Nested Schema for `security_context.processors.processor.security_context.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security_context--processors--processor--security_context--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security_context--processors--processor--security_context--value--field"></a>
### Nested Schema for `security_context.processors.processor.security_context.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--security_context--processors--processor--security_event"></a>
### Nested Schema for `security_context.processors.processor.security_event`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--security_context--processors--processor--security_event--field_extraction))

<a id="nestedblock--security_context--processors--processor--security_event--field_extraction"></a>
### Nested Schema for `security_context.processors.processor.security_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--security_context--processors--processor--security_event--field_extraction--include))

<a id="nestedblock--security_context--processors--processor--security_event--field_extraction--include"></a>
### Nested Schema for `security_context.processors.processor.security_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--security_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--security_context--processors--processor--security_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `security_context.processors.processor.security_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--security_context--processors--processor--security_problem_extraction"></a>
### Nested Schema for `security_context.processors.processor.security_problem_extraction`

Required:

- `category` (String) No documentation available
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--security_context--processors--processor--security_problem_extraction--id_components))

Optional:

- `fields_copied_from_record` (List of String) Record fields copied verbatim onto the extracted security problem.
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--security_context--processors--processor--security_problem_extraction--node_name))
- `security_context` (Block List, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. If not set, no security context is written. (see [below for nested schema](#nestedblock--security_context--processors--processor--security_problem_extraction--security_context))

<a id="nestedblock--security_context--processors--processor--security_problem_extraction--id_components"></a>
### Nested Schema for `security_context.processors.processor.security_problem_extraction.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--security_problem_extraction--id_components--id_component))

<a id="nestedblock--security_context--processors--processor--security_problem_extraction--id_components--id_component"></a>
### Nested Schema for `security_context.processors.processor.security_problem_extraction.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--security_context--processors--processor--security_problem_extraction--node_name"></a>
### Nested Schema for `security_context.processors.processor.security_problem_extraction.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security_context--processors--processor--security_problem_extraction--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security_context--processors--processor--security_problem_extraction--node_name--field"></a>
### Nested Schema for `security_context.processors.processor.security_problem_extraction.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security_context--processors--processor--security_problem_extraction--security_context"></a>
### Nested Schema for `security_context.processors.processor.security_problem_extraction.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context



<a id="nestedblock--security_context--processors--processor--smartscape_edge"></a>
### Nested Schema for `security_context.processors.processor.smartscape_edge`

Required:

- `edge_type` (String) Edge type
- `source_id_field_name` (String) Source ID field name
- `source_type` (String) Source type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type


<a id="nestedblock--security_context--processors--processor--smartscape_node"></a>
### Nested Schema for `security_context.processors.processor.smartscape_node`

Required:

- `extract_node` (Boolean) Extract node
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--security_context--processors--processor--smartscape_node--id_components))
- `node_id_field_name` (String) Node ID field name
- `node_type` (String) Node type

Optional:

- `fields_to_extract` (Block List, Max: 1) Fields to extract (see [below for nested schema](#nestedblock--security_context--processors--processor--smartscape_node--fields_to_extract))
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--security_context--processors--processor--smartscape_node--node_name))
- `node_validity_duration_minutes` (Number) Node validity duration
- `static_edges_to_extract` (Block List, Max: 1) Static edges to extract (see [below for nested schema](#nestedblock--security_context--processors--processor--smartscape_node--static_edges_to_extract))

<a id="nestedblock--security_context--processors--processor--smartscape_node--id_components"></a>
### Nested Schema for `security_context.processors.processor.smartscape_node.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--smartscape_node--id_components--id_component))

<a id="nestedblock--security_context--processors--processor--smartscape_node--id_components--id_component"></a>
### Nested Schema for `security_context.processors.processor.smartscape_node.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--security_context--processors--processor--smartscape_node--fields_to_extract"></a>
### Nested Schema for `security_context.processors.processor.smartscape_node.fields_to_extract`

Required:

- `smartscape_field_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry))

<a id="nestedblock--security_context--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry"></a>
### Nested Schema for `security_context.processors.processor.smartscape_node.fields_to_extract.smartscape_field_extraction_entry`

Required:

- `referenced_field_name` (String) Referenced field name

Optional:

- `field_name` (String) Field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`



<a id="nestedblock--security_context--processors--processor--smartscape_node--node_name"></a>
### Nested Schema for `security_context.processors.processor.smartscape_node.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--security_context--processors--processor--smartscape_node--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--security_context--processors--processor--smartscape_node--node_name--field"></a>
### Nested Schema for `security_context.processors.processor.smartscape_node.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--security_context--processors--processor--smartscape_node--static_edges_to_extract"></a>
### Nested Schema for `security_context.processors.processor.smartscape_node.static_edges_to_extract`

Required:

- `smartscape_static_edge_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry))

<a id="nestedblock--security_context--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry"></a>
### Nested Schema for `security_context.processors.processor.smartscape_node.static_edges_to_extract.smartscape_static_edge_extraction_entry`

Required:

- `edge_type` (String) Edge type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type




<a id="nestedblock--security_context--processors--processor--technology"></a>
### Nested Schema for `security_context.processors.processor.technology`

Required:

- `technology_id` (String) Technology ID

Optional:

- `custom_matcher` (String) Custom matching condition which should be used instead of technology matcher.


<a id="nestedblock--security_context--processors--processor--value_metric"></a>
### Nested Schema for `security_context.processors.processor.value_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--security_context--processors--processor--value_metric--dimensions))

<a id="nestedblock--security_context--processors--processor--value_metric--dimensions"></a>
### Nested Schema for `security_context.processors.processor.value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--security_context--processors--processor--value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--security_context--processors--processor--value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `security_context.processors.processor.value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--security_context--processors--processor--vulnerability_security_problem"></a>
### Nested Schema for `security_context.processors.processor.vulnerability_security_problem`

Required:

- `security_context` (Block List, Min: 1, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. (see [below for nested schema](#nestedblock--security_context--processors--processor--vulnerability_security_problem--security_context))

<a id="nestedblock--security_context--processors--processor--vulnerability_security_problem--security_context"></a>
### Nested Schema for `security_context.processors.processor.vulnerability_security_problem.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context






<a id="nestedblock--smartscape_edge_extraction"></a>
### Nested Schema for `smartscape_edge_extraction`

Optional:

- `processors` (Block List, Max: 1) Processors of stage (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors))

<a id="nestedblock--smartscape_edge_extraction--processors"></a>
### Nested Schema for `smartscape_edge_extraction.processors`

Required:

- `processor` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor))

<a id="nestedblock--smartscape_edge_extraction--processors--processor"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor`

Required:

- `description` (String) No documentation available
- `enabled` (Boolean) This setting is enabled (`true`) or disabled (`false`)
- `id` (String) Processor identifier
- `type` (String) Processor type. Possible values: `azureLogForwarding`, `bizevent`, `bucketAssignment`, `costAllocation`, `counterMetric`, `dataMasking`, `davis`, `dql`, `drop`, `fieldsAdd`, `fieldsRemove`, `fieldsRename`, `geoLookup`, `histogramMetric`, `inlineLookup`, `jsonExtraction`, `noStorage`, `productAllocation`, `samplingAwareCounterMetric`, `samplingAwareHistogramMetric`, `samplingAwareValueMetric`, `sdlcEvent`, `securityContext`, `securityEvent`, `securityProblemExtraction`, `smartscapeEdge`, `smartscapeNode`, `technology`, `valueMetric`, `vulnerabilitySecurityProblem`

Optional:

- `azure_log_forwarding` (Block List, Max: 1) Azure log forwarding processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--azure_log_forwarding))
- `bizevent` (Block List, Max: 1) Bizevent extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--bizevent))
- `bucket_assignment` (Block List, Max: 1) Bucket assignment processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--bucket_assignment))
- `cost_allocation` (Block List, Max: 1) Cost allocation processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--cost_allocation))
- `counter_metric` (Block List, Max: 1) Counter metric processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--counter_metric))
- `data_masking` (Block List, Max: 1) Data masking processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--data_masking))
- `davis` (Block List, Max: 1) Davis event extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--davis))
- `dql` (Block List, Max: 1) DQL processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--dql))
- `fields_add` (Block List, Max: 1) Fields add processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--fields_add))
- `fields_remove` (Block List, Max: 1) Fields remove processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--fields_remove))
- `fields_rename` (Block List, Max: 1) Fields rename processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--fields_rename))
- `geo_lookup` (Block List, Max: 1) Geo lookup processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--geo_lookup))
- `histogram_metric` (Block List, Max: 1) Histogram metric processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--histogram_metric))
- `inline_lookup` (Block List, Max: 1) Inline lookup processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--inline_lookup))
- `json_extraction` (Block List, Max: 1) JSON extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--json_extraction))
- `matcher` (String) [See our documentation](https://dt-url.net/bp234rv)
- `product_allocation` (Block List, Max: 1) Product allocation processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--product_allocation))
- `sample_data` (String) Sample data
- `sampling_aware_counter_metric` (Block List, Max: 1) Sampling-aware counter metric processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_counter_metric))
- `sampling_aware_histogram_metric` (Block List, Max: 1) Sampling aware histogram metric processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_histogram_metric))
- `sampling_aware_value_metric` (Block List, Max: 1) Sampling aware value metric processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_value_metric))
- `sdlc_event` (Block List, Max: 1) SdlcEvent extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event))
- `security_context` (Block List, Max: 1) Security context processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--security_context))
- `security_event` (Block List, Max: 1) Security event extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--security_event))
- `security_problem_extraction` (Block List, Max: 1) Security problem extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--security_problem_extraction))
- `smartscape_edge` (Block List, Max: 1) Smartscape edge extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--smartscape_edge))
- `smartscape_node` (Block List, Max: 1) Smartscape node extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node))
- `technology` (Block List, Max: 1) Technology processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--technology))
- `value_metric` (Block List, Max: 1) Value metric processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--value_metric))
- `vulnerability_security_problem` (Block List, Max: 1) Vulnerability security problem processor attributes (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--vulnerability_security_problem))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--azure_log_forwarding"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.azure_log_forwarding`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--azure_log_forwarding--field_extraction))
- `forwarder_config_id` (String) No documentation available

<a id="nestedblock--smartscape_edge_extraction--processors--processor--azure_log_forwarding--field_extraction"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.azure_log_forwarding.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--azure_log_forwarding--field_extraction--include))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--azure_log_forwarding--field_extraction--include"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.azure_log_forwarding.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.azure_log_forwarding.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--smartscape_edge_extraction--processors--processor--bizevent"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.bizevent`

Required:

- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--bizevent--event_provider))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--bizevent--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--bizevent--field_extraction))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--bizevent--event_provider"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.bizevent.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--bizevent--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_edge_extraction--processors--processor--bizevent--event_provider--field"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.bizevent.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_edge_extraction--processors--processor--bizevent--event_type"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.bizevent.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--bizevent--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_edge_extraction--processors--processor--bizevent--event_type--field"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.bizevent.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_edge_extraction--processors--processor--bizevent--field_extraction"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.bizevent.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--bizevent--field_extraction--include))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--bizevent--field_extraction--include"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.bizevent.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--bizevent--field_extraction--include--field_extraction_entry))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--bizevent--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.bizevent.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--smartscape_edge_extraction--processors--processor--bucket_assignment"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.bucket_assignment`

Required:

- `bucket_name` (String) Bucket name


<a id="nestedblock--smartscape_edge_extraction--processors--processor--cost_allocation"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.cost_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set the cost allocation field (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--cost_allocation--value))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--cost_allocation--value"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.cost_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--cost_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_edge_extraction--processors--processor--cost_allocation--value--field"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.cost_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--smartscape_edge_extraction--processors--processor--counter_metric"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--counter_metric--dimensions))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--counter_metric--dimensions"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--smartscape_edge_extraction--processors--processor--data_masking"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.data_masking`

Required:

- `data_masking_fields` (List of String) Data masking fields
- `masking_rules` (Block List, Min: 1, Max: 1) Masking rules (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--data_masking--masking_rules))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--data_masking--masking_rules"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.data_masking.masking_rules`

Required:

- `masking_rule` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--data_masking--masking_rules--masking_rule))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--data_masking--masking_rules--masking_rule"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.data_masking.masking_rules.masking_rule`

Required:

- `data_type` (String) Data type
- `masked_output` (String) Masked output
- `masking_strategy` (String) Masking strategy




<a id="nestedblock--smartscape_edge_extraction--processors--processor--davis"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.davis`

Required:

- `properties` (Block List, Min: 1, Max: 1) No documentation available (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--davis--properties))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--davis--properties"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.davis.properties`

Required:

- `property` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--davis--properties--property))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--davis--properties--property"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.davis.properties.property`

Required:

- `key` (String) No documentation available

Optional:

- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`
- `value` (String) No documentation available




<a id="nestedblock--smartscape_edge_extraction--processors--processor--dql"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.dql`

Required:

- `script` (String) DQL script


<a id="nestedblock--smartscape_edge_extraction--processors--processor--fields_add"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.fields_add`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to Add (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--fields_add--fields))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--fields_add--fields"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.fields_add.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--fields_add--fields--field))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--fields_add--fields--field"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.fields_add.fields.field`

Required:

- `name` (String) Fields's name

Optional:

- `multi_value` (List of String) Multi value
- `value` (String) Field's value
- `value_type` (String) Field value type. Possible values: `arrayString`, `boolean`, `double`, `long`, `string`




<a id="nestedblock--smartscape_edge_extraction--processors--processor--fields_remove"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.fields_remove`

Required:

- `fields` (Set of String) Fields to remove


<a id="nestedblock--smartscape_edge_extraction--processors--processor--fields_rename"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.fields_rename`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to rename (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--fields_rename--fields))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--fields_rename--fields"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.fields_rename.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--fields_rename--fields--field))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--fields_rename--fields--field"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.fields_rename.fields.field`

Required:

- `from_name` (String) Fields's name
- `to_name` (String) New field's name




<a id="nestedblock--smartscape_edge_extraction--processors--processor--geo_lookup"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.geo_lookup`

Required:

- `ip_field_key` (String) The field key that contains the IP address to be resolved to a geo location.

Optional:

- `geo_field_prefix` (String) Optional prefix for all output geo fields. If specified, output fields will be prefixed as <prefix>.geo.<field>. If omitted, output fields will be geo.<field>.
- `output_fields` (Set of String) The geo fields to enrich the record with. If empty or not specified, the default fields (city name, country ISO code, country name, location) are used. Possible values: `cityName`, `continentIsoCode`, `continentName`, `countryIsoCode`, `countryName`, `location`, `postalCode`, `regionIsoCode`, `regionName`, `subdivisionIsoCodes`


<a id="nestedblock--smartscape_edge_extraction--processors--processor--histogram_metric"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.histogram_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--histogram_metric--dimensions))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--histogram_metric--dimensions"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--smartscape_edge_extraction--processors--processor--inline_lookup"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.inline_lookup`

Required:

- `destination_field` (String) The field key to write the matched lookup value to.
- `inline_lookup_table` (String) The key-value pairs of the inline lookup table, encoded as a compact JSON string: [[["key1","key2"],"value1"],[["key3"],"value2"]].
- `source_field` (String) The field key whose value is looked up in the lookup table.

Optional:

- `default_value` (String) The value to write to the destination field when no lookup key matches. If absent, the destination field is left unchanged when no key matches.


<a id="nestedblock--smartscape_edge_extraction--processors--processor--json_extraction"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.json_extraction`

Required:

- `max_nesting_depth` (Number) Maximum depth of nested JSON that is unwrapped.
- `max_objects_to_unwrap` (Number) Maximum number of JSON objects that are unwrapped.


<a id="nestedblock--smartscape_edge_extraction--processors--processor--product_allocation"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.product_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set product allocation field (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--product_allocation--value))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--product_allocation--value"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.product_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--product_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_edge_extraction--processors--processor--product_allocation--value--field"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.product_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_counter_metric"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sampling_aware_counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_counter_metric--dimensions))
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_counter_metric--dimensions"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sampling_aware_counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sampling_aware_counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_histogram_metric"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sampling_aware_histogram_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_histogram_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_histogram_metric--dimensions"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sampling_aware_histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sampling_aware_histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_value_metric"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sampling_aware_value_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_value_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_value_metric--dimensions"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sampling_aware_value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sampling_aware_value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sdlc_event`

Required:

- `event_category` (Block List, Min: 1, Max: 1) Event category (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_category))
- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_provider))
- `event_status` (Block List, Min: 1, Max: 1) Event status (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_status))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--field_extraction))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_category"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sdlc_event.event_category`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_category--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_category--field"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sdlc_event.event_category.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_provider"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sdlc_event.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_provider--field"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sdlc_event.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_status"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sdlc_event.event_status`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_status--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_status--field"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sdlc_event.event_status.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_type"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sdlc_event.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--event_type--field"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sdlc_event.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--field_extraction"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sdlc_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--field_extraction--include))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--field_extraction--include"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sdlc_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.sdlc_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--smartscape_edge_extraction--processors--processor--security_context"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.security_context`

Required:

- `value` (Block List, Min: 1, Max: 1) Security context value assignment (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--security_context--value))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--security_context--value"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.security_context.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--security_context--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_edge_extraction--processors--processor--security_context--value--field"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.security_context.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--smartscape_edge_extraction--processors--processor--security_event"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.security_event`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--security_event--field_extraction))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--security_event--field_extraction"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.security_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--security_event--field_extraction--include))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--security_event--field_extraction--include"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.security_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--security_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--security_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.security_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--smartscape_edge_extraction--processors--processor--security_problem_extraction"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.security_problem_extraction`

Required:

- `category` (String) No documentation available
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--security_problem_extraction--id_components))

Optional:

- `fields_copied_from_record` (List of String) Record fields copied verbatim onto the extracted security problem.
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--security_problem_extraction--node_name))
- `security_context` (Block List, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. If not set, no security context is written. (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--security_problem_extraction--security_context))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--security_problem_extraction--id_components"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.security_problem_extraction.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--security_problem_extraction--id_components--id_component))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--security_problem_extraction--id_components--id_component"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.security_problem_extraction.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--smartscape_edge_extraction--processors--processor--security_problem_extraction--node_name"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.security_problem_extraction.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--security_problem_extraction--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_edge_extraction--processors--processor--security_problem_extraction--node_name--field"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.security_problem_extraction.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_edge_extraction--processors--processor--security_problem_extraction--security_context"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.security_problem_extraction.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context



<a id="nestedblock--smartscape_edge_extraction--processors--processor--smartscape_edge"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.smartscape_edge`

Required:

- `edge_type` (String) Edge type
- `source_id_field_name` (String) Source ID field name
- `source_type` (String) Source type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type


<a id="nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.smartscape_node`

Required:

- `extract_node` (Boolean) Extract node
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--id_components))
- `node_id_field_name` (String) Node ID field name
- `node_type` (String) Node type

Optional:

- `fields_to_extract` (Block List, Max: 1) Fields to extract (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--fields_to_extract))
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--node_name))
- `node_validity_duration_minutes` (Number) Node validity duration
- `static_edges_to_extract` (Block List, Max: 1) Static edges to extract (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--static_edges_to_extract))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--id_components"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.smartscape_node.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--id_components--id_component))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--id_components--id_component"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.smartscape_node.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--fields_to_extract"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.smartscape_node.fields_to_extract`

Required:

- `smartscape_field_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.smartscape_node.fields_to_extract.smartscape_field_extraction_entry`

Required:

- `referenced_field_name` (String) Referenced field name

Optional:

- `field_name` (String) Field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`



<a id="nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--node_name"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.smartscape_node.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--node_name--field"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.smartscape_node.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--static_edges_to_extract"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.smartscape_node.static_edges_to_extract`

Required:

- `smartscape_static_edge_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.smartscape_node.static_edges_to_extract.smartscape_static_edge_extraction_entry`

Required:

- `edge_type` (String) Edge type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type




<a id="nestedblock--smartscape_edge_extraction--processors--processor--technology"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.technology`

Required:

- `technology_id` (String) Technology ID

Optional:

- `custom_matcher` (String) Custom matching condition which should be used instead of technology matcher.


<a id="nestedblock--smartscape_edge_extraction--processors--processor--value_metric"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.value_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--value_metric--dimensions))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--value_metric--dimensions"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--smartscape_edge_extraction--processors--processor--vulnerability_security_problem"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.vulnerability_security_problem`

Required:

- `security_context` (Block List, Min: 1, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. (see [below for nested schema](#nestedblock--smartscape_edge_extraction--processors--processor--vulnerability_security_problem--security_context))

<a id="nestedblock--smartscape_edge_extraction--processors--processor--vulnerability_security_problem--security_context"></a>
### Nested Schema for `smartscape_edge_extraction.processors.processor.vulnerability_security_problem.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context






<a id="nestedblock--smartscape_node_extraction"></a>
### Nested Schema for `smartscape_node_extraction`

Optional:

- `processors` (Block List, Max: 1) Processors of stage (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors))

<a id="nestedblock--smartscape_node_extraction--processors"></a>
### Nested Schema for `smartscape_node_extraction.processors`

Required:

- `processor` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor))

<a id="nestedblock--smartscape_node_extraction--processors--processor"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor`

Required:

- `description` (String) No documentation available
- `enabled` (Boolean) This setting is enabled (`true`) or disabled (`false`)
- `id` (String) Processor identifier
- `type` (String) Processor type. Possible values: `azureLogForwarding`, `bizevent`, `bucketAssignment`, `costAllocation`, `counterMetric`, `dataMasking`, `davis`, `dql`, `drop`, `fieldsAdd`, `fieldsRemove`, `fieldsRename`, `geoLookup`, `histogramMetric`, `inlineLookup`, `jsonExtraction`, `noStorage`, `productAllocation`, `samplingAwareCounterMetric`, `samplingAwareHistogramMetric`, `samplingAwareValueMetric`, `sdlcEvent`, `securityContext`, `securityEvent`, `securityProblemExtraction`, `smartscapeEdge`, `smartscapeNode`, `technology`, `valueMetric`, `vulnerabilitySecurityProblem`

Optional:

- `azure_log_forwarding` (Block List, Max: 1) Azure log forwarding processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--azure_log_forwarding))
- `bizevent` (Block List, Max: 1) Bizevent extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--bizevent))
- `bucket_assignment` (Block List, Max: 1) Bucket assignment processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--bucket_assignment))
- `cost_allocation` (Block List, Max: 1) Cost allocation processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--cost_allocation))
- `counter_metric` (Block List, Max: 1) Counter metric processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--counter_metric))
- `data_masking` (Block List, Max: 1) Data masking processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--data_masking))
- `davis` (Block List, Max: 1) Davis event extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--davis))
- `dql` (Block List, Max: 1) DQL processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--dql))
- `fields_add` (Block List, Max: 1) Fields add processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--fields_add))
- `fields_remove` (Block List, Max: 1) Fields remove processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--fields_remove))
- `fields_rename` (Block List, Max: 1) Fields rename processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--fields_rename))
- `geo_lookup` (Block List, Max: 1) Geo lookup processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--geo_lookup))
- `histogram_metric` (Block List, Max: 1) Histogram metric processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--histogram_metric))
- `inline_lookup` (Block List, Max: 1) Inline lookup processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--inline_lookup))
- `json_extraction` (Block List, Max: 1) JSON extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--json_extraction))
- `matcher` (String) [See our documentation](https://dt-url.net/bp234rv)
- `product_allocation` (Block List, Max: 1) Product allocation processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--product_allocation))
- `sample_data` (String) Sample data
- `sampling_aware_counter_metric` (Block List, Max: 1) Sampling-aware counter metric processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_counter_metric))
- `sampling_aware_histogram_metric` (Block List, Max: 1) Sampling aware histogram metric processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_histogram_metric))
- `sampling_aware_value_metric` (Block List, Max: 1) Sampling aware value metric processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_value_metric))
- `sdlc_event` (Block List, Max: 1) SdlcEvent extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sdlc_event))
- `security_context` (Block List, Max: 1) Security context processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--security_context))
- `security_event` (Block List, Max: 1) Security event extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--security_event))
- `security_problem_extraction` (Block List, Max: 1) Security problem extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--security_problem_extraction))
- `smartscape_edge` (Block List, Max: 1) Smartscape edge extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--smartscape_edge))
- `smartscape_node` (Block List, Max: 1) Smartscape node extraction processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--smartscape_node))
- `technology` (Block List, Max: 1) Technology processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--technology))
- `value_metric` (Block List, Max: 1) Value metric processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--value_metric))
- `vulnerability_security_problem` (Block List, Max: 1) Vulnerability security problem processor attributes (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--vulnerability_security_problem))

<a id="nestedblock--smartscape_node_extraction--processors--processor--azure_log_forwarding"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.azure_log_forwarding`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--azure_log_forwarding--field_extraction))
- `forwarder_config_id` (String) No documentation available

<a id="nestedblock--smartscape_node_extraction--processors--processor--azure_log_forwarding--field_extraction"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.azure_log_forwarding.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--azure_log_forwarding--field_extraction--include))

<a id="nestedblock--smartscape_node_extraction--processors--processor--azure_log_forwarding--field_extraction--include"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.azure_log_forwarding.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry))

<a id="nestedblock--smartscape_node_extraction--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.azure_log_forwarding.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--smartscape_node_extraction--processors--processor--bizevent"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.bizevent`

Required:

- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--bizevent--event_provider))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--bizevent--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--bizevent--field_extraction))

<a id="nestedblock--smartscape_node_extraction--processors--processor--bizevent--event_provider"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.bizevent.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--bizevent--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_node_extraction--processors--processor--bizevent--event_provider--field"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.bizevent.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_node_extraction--processors--processor--bizevent--event_type"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.bizevent.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--bizevent--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_node_extraction--processors--processor--bizevent--event_type--field"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.bizevent.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_node_extraction--processors--processor--bizevent--field_extraction"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.bizevent.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--bizevent--field_extraction--include))

<a id="nestedblock--smartscape_node_extraction--processors--processor--bizevent--field_extraction--include"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.bizevent.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--bizevent--field_extraction--include--field_extraction_entry))

<a id="nestedblock--smartscape_node_extraction--processors--processor--bizevent--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.bizevent.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--smartscape_node_extraction--processors--processor--bucket_assignment"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.bucket_assignment`

Required:

- `bucket_name` (String) Bucket name


<a id="nestedblock--smartscape_node_extraction--processors--processor--cost_allocation"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.cost_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set the cost allocation field (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--cost_allocation--value))

<a id="nestedblock--smartscape_node_extraction--processors--processor--cost_allocation--value"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.cost_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--cost_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_node_extraction--processors--processor--cost_allocation--value--field"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.cost_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--smartscape_node_extraction--processors--processor--counter_metric"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--counter_metric--dimensions))

<a id="nestedblock--smartscape_node_extraction--processors--processor--counter_metric--dimensions"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--smartscape_node_extraction--processors--processor--counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--smartscape_node_extraction--processors--processor--data_masking"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.data_masking`

Required:

- `data_masking_fields` (List of String) Data masking fields
- `masking_rules` (Block List, Min: 1, Max: 1) Masking rules (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--data_masking--masking_rules))

<a id="nestedblock--smartscape_node_extraction--processors--processor--data_masking--masking_rules"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.data_masking.masking_rules`

Required:

- `masking_rule` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--data_masking--masking_rules--masking_rule))

<a id="nestedblock--smartscape_node_extraction--processors--processor--data_masking--masking_rules--masking_rule"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.data_masking.masking_rules.masking_rule`

Required:

- `data_type` (String) Data type
- `masked_output` (String) Masked output
- `masking_strategy` (String) Masking strategy




<a id="nestedblock--smartscape_node_extraction--processors--processor--davis"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.davis`

Required:

- `properties` (Block List, Min: 1, Max: 1) No documentation available (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--davis--properties))

<a id="nestedblock--smartscape_node_extraction--processors--processor--davis--properties"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.davis.properties`

Required:

- `property` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--davis--properties--property))

<a id="nestedblock--smartscape_node_extraction--processors--processor--davis--properties--property"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.davis.properties.property`

Required:

- `key` (String) No documentation available

Optional:

- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`
- `value` (String) No documentation available




<a id="nestedblock--smartscape_node_extraction--processors--processor--dql"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.dql`

Required:

- `script` (String) DQL script


<a id="nestedblock--smartscape_node_extraction--processors--processor--fields_add"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.fields_add`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to Add (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--fields_add--fields))

<a id="nestedblock--smartscape_node_extraction--processors--processor--fields_add--fields"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.fields_add.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--fields_add--fields--field))

<a id="nestedblock--smartscape_node_extraction--processors--processor--fields_add--fields--field"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.fields_add.fields.field`

Required:

- `name` (String) Fields's name

Optional:

- `multi_value` (List of String) Multi value
- `value` (String) Field's value
- `value_type` (String) Field value type. Possible values: `arrayString`, `boolean`, `double`, `long`, `string`




<a id="nestedblock--smartscape_node_extraction--processors--processor--fields_remove"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.fields_remove`

Required:

- `fields` (Set of String) Fields to remove


<a id="nestedblock--smartscape_node_extraction--processors--processor--fields_rename"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.fields_rename`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to rename (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--fields_rename--fields))

<a id="nestedblock--smartscape_node_extraction--processors--processor--fields_rename--fields"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.fields_rename.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--fields_rename--fields--field))

<a id="nestedblock--smartscape_node_extraction--processors--processor--fields_rename--fields--field"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.fields_rename.fields.field`

Required:

- `from_name` (String) Fields's name
- `to_name` (String) New field's name




<a id="nestedblock--smartscape_node_extraction--processors--processor--geo_lookup"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.geo_lookup`

Required:

- `ip_field_key` (String) The field key that contains the IP address to be resolved to a geo location.

Optional:

- `geo_field_prefix` (String) Optional prefix for all output geo fields. If specified, output fields will be prefixed as <prefix>.geo.<field>. If omitted, output fields will be geo.<field>.
- `output_fields` (Set of String) The geo fields to enrich the record with. If empty or not specified, the default fields (city name, country ISO code, country name, location) are used. Possible values: `cityName`, `continentIsoCode`, `continentName`, `countryIsoCode`, `countryName`, `location`, `postalCode`, `regionIsoCode`, `regionName`, `subdivisionIsoCodes`


<a id="nestedblock--smartscape_node_extraction--processors--processor--histogram_metric"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.histogram_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--histogram_metric--dimensions))

<a id="nestedblock--smartscape_node_extraction--processors--processor--histogram_metric--dimensions"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--smartscape_node_extraction--processors--processor--histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--smartscape_node_extraction--processors--processor--inline_lookup"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.inline_lookup`

Required:

- `destination_field` (String) The field key to write the matched lookup value to.
- `inline_lookup_table` (String) The key-value pairs of the inline lookup table, encoded as a compact JSON string: [[["key1","key2"],"value1"],[["key3"],"value2"]].
- `source_field` (String) The field key whose value is looked up in the lookup table.

Optional:

- `default_value` (String) The value to write to the destination field when no lookup key matches. If absent, the destination field is left unchanged when no key matches.


<a id="nestedblock--smartscape_node_extraction--processors--processor--json_extraction"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.json_extraction`

Required:

- `max_nesting_depth` (Number) Maximum depth of nested JSON that is unwrapped.
- `max_objects_to_unwrap` (Number) Maximum number of JSON objects that are unwrapped.


<a id="nestedblock--smartscape_node_extraction--processors--processor--product_allocation"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.product_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set product allocation field (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--product_allocation--value))

<a id="nestedblock--smartscape_node_extraction--processors--processor--product_allocation--value"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.product_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--product_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_node_extraction--processors--processor--product_allocation--value--field"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.product_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_counter_metric"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sampling_aware_counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_counter_metric--dimensions))
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_counter_metric--dimensions"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sampling_aware_counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sampling_aware_counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_histogram_metric"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sampling_aware_histogram_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_histogram_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_histogram_metric--dimensions"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sampling_aware_histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sampling_aware_histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_value_metric"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sampling_aware_value_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_value_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_value_metric--dimensions"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sampling_aware_value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--smartscape_node_extraction--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sampling_aware_value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--smartscape_node_extraction--processors--processor--sdlc_event"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sdlc_event`

Required:

- `event_category` (Block List, Min: 1, Max: 1) Event category (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_category))
- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_provider))
- `event_status` (Block List, Min: 1, Max: 1) Event status (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_status))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--field_extraction))

<a id="nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_category"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sdlc_event.event_category`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_category--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_category--field"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sdlc_event.event_category.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_provider"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sdlc_event.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_provider--field"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sdlc_event.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_status"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sdlc_event.event_status`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_status--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_status--field"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sdlc_event.event_status.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_type"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sdlc_event.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--event_type--field"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sdlc_event.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--field_extraction"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sdlc_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--field_extraction--include))

<a id="nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--field_extraction--include"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sdlc_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--smartscape_node_extraction--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.sdlc_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--smartscape_node_extraction--processors--processor--security_context"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.security_context`

Required:

- `value` (Block List, Min: 1, Max: 1) Security context value assignment (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--security_context--value))

<a id="nestedblock--smartscape_node_extraction--processors--processor--security_context--value"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.security_context.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--security_context--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_node_extraction--processors--processor--security_context--value--field"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.security_context.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--smartscape_node_extraction--processors--processor--security_event"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.security_event`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--security_event--field_extraction))

<a id="nestedblock--smartscape_node_extraction--processors--processor--security_event--field_extraction"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.security_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--security_event--field_extraction--include))

<a id="nestedblock--smartscape_node_extraction--processors--processor--security_event--field_extraction--include"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.security_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--security_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--smartscape_node_extraction--processors--processor--security_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.security_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--smartscape_node_extraction--processors--processor--security_problem_extraction"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.security_problem_extraction`

Required:

- `category` (String) No documentation available
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--security_problem_extraction--id_components))

Optional:

- `fields_copied_from_record` (List of String) Record fields copied verbatim onto the extracted security problem.
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--security_problem_extraction--node_name))
- `security_context` (Block List, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. If not set, no security context is written. (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--security_problem_extraction--security_context))

<a id="nestedblock--smartscape_node_extraction--processors--processor--security_problem_extraction--id_components"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.security_problem_extraction.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--security_problem_extraction--id_components--id_component))

<a id="nestedblock--smartscape_node_extraction--processors--processor--security_problem_extraction--id_components--id_component"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.security_problem_extraction.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--smartscape_node_extraction--processors--processor--security_problem_extraction--node_name"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.security_problem_extraction.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--security_problem_extraction--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_node_extraction--processors--processor--security_problem_extraction--node_name--field"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.security_problem_extraction.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_node_extraction--processors--processor--security_problem_extraction--security_context"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.security_problem_extraction.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context



<a id="nestedblock--smartscape_node_extraction--processors--processor--smartscape_edge"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.smartscape_edge`

Required:

- `edge_type` (String) Edge type
- `source_id_field_name` (String) Source ID field name
- `source_type` (String) Source type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type


<a id="nestedblock--smartscape_node_extraction--processors--processor--smartscape_node"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.smartscape_node`

Required:

- `extract_node` (Boolean) Extract node
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--id_components))
- `node_id_field_name` (String) Node ID field name
- `node_type` (String) Node type

Optional:

- `fields_to_extract` (Block List, Max: 1) Fields to extract (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--fields_to_extract))
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--node_name))
- `node_validity_duration_minutes` (Number) Node validity duration
- `static_edges_to_extract` (Block List, Max: 1) Static edges to extract (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--static_edges_to_extract))

<a id="nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--id_components"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.smartscape_node.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--id_components--id_component))

<a id="nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--id_components--id_component"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.smartscape_node.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--fields_to_extract"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.smartscape_node.fields_to_extract`

Required:

- `smartscape_field_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry))

<a id="nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.smartscape_node.fields_to_extract.smartscape_field_extraction_entry`

Required:

- `referenced_field_name` (String) Referenced field name

Optional:

- `field_name` (String) Field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`



<a id="nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--node_name"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.smartscape_node.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--node_name--field"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.smartscape_node.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--static_edges_to_extract"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.smartscape_node.static_edges_to_extract`

Required:

- `smartscape_static_edge_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry))

<a id="nestedblock--smartscape_node_extraction--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.smartscape_node.static_edges_to_extract.smartscape_static_edge_extraction_entry`

Required:

- `edge_type` (String) Edge type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type




<a id="nestedblock--smartscape_node_extraction--processors--processor--technology"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.technology`

Required:

- `technology_id` (String) Technology ID

Optional:

- `custom_matcher` (String) Custom matching condition which should be used instead of technology matcher.


<a id="nestedblock--smartscape_node_extraction--processors--processor--value_metric"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.value_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--value_metric--dimensions))

<a id="nestedblock--smartscape_node_extraction--processors--processor--value_metric--dimensions"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--smartscape_node_extraction--processors--processor--value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--smartscape_node_extraction--processors--processor--vulnerability_security_problem"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.vulnerability_security_problem`

Required:

- `security_context` (Block List, Min: 1, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. (see [below for nested schema](#nestedblock--smartscape_node_extraction--processors--processor--vulnerability_security_problem--security_context))

<a id="nestedblock--smartscape_node_extraction--processors--processor--vulnerability_security_problem--security_context"></a>
### Nested Schema for `smartscape_node_extraction.processors.processor.vulnerability_security_problem.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context






<a id="nestedblock--storage"></a>
### Nested Schema for `storage`

Optional:

- `processors` (Block List, Max: 1) Processors of stage (see [below for nested schema](#nestedblock--storage--processors))

<a id="nestedblock--storage--processors"></a>
### Nested Schema for `storage.processors`

Required:

- `processor` (Block List, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor))

<a id="nestedblock--storage--processors--processor"></a>
### Nested Schema for `storage.processors.processor`

Required:

- `description` (String) No documentation available
- `enabled` (Boolean) This setting is enabled (`true`) or disabled (`false`)
- `id` (String) Processor identifier
- `type` (String) Processor type. Possible values: `azureLogForwarding`, `bizevent`, `bucketAssignment`, `costAllocation`, `counterMetric`, `dataMasking`, `davis`, `dql`, `drop`, `fieldsAdd`, `fieldsRemove`, `fieldsRename`, `geoLookup`, `histogramMetric`, `inlineLookup`, `jsonExtraction`, `noStorage`, `productAllocation`, `samplingAwareCounterMetric`, `samplingAwareHistogramMetric`, `samplingAwareValueMetric`, `sdlcEvent`, `securityContext`, `securityEvent`, `securityProblemExtraction`, `smartscapeEdge`, `smartscapeNode`, `technology`, `valueMetric`, `vulnerabilitySecurityProblem`

Optional:

- `azure_log_forwarding` (Block List, Max: 1) Azure log forwarding processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--azure_log_forwarding))
- `bizevent` (Block List, Max: 1) Bizevent extraction processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--bizevent))
- `bucket_assignment` (Block List, Max: 1) Bucket assignment processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--bucket_assignment))
- `cost_allocation` (Block List, Max: 1) Cost allocation processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--cost_allocation))
- `counter_metric` (Block List, Max: 1) Counter metric processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--counter_metric))
- `data_masking` (Block List, Max: 1) Data masking processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--data_masking))
- `davis` (Block List, Max: 1) Davis event extraction processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--davis))
- `dql` (Block List, Max: 1) DQL processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--dql))
- `fields_add` (Block List, Max: 1) Fields add processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--fields_add))
- `fields_remove` (Block List, Max: 1) Fields remove processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--fields_remove))
- `fields_rename` (Block List, Max: 1) Fields rename processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--fields_rename))
- `geo_lookup` (Block List, Max: 1) Geo lookup processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--geo_lookup))
- `histogram_metric` (Block List, Max: 1) Histogram metric processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--histogram_metric))
- `inline_lookup` (Block List, Max: 1) Inline lookup processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--inline_lookup))
- `json_extraction` (Block List, Max: 1) JSON extraction processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--json_extraction))
- `matcher` (String) [See our documentation](https://dt-url.net/bp234rv)
- `product_allocation` (Block List, Max: 1) Product allocation processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--product_allocation))
- `sample_data` (String) Sample data
- `sampling_aware_counter_metric` (Block List, Max: 1) Sampling-aware counter metric processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--sampling_aware_counter_metric))
- `sampling_aware_histogram_metric` (Block List, Max: 1) Sampling aware histogram metric processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--sampling_aware_histogram_metric))
- `sampling_aware_value_metric` (Block List, Max: 1) Sampling aware value metric processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--sampling_aware_value_metric))
- `sdlc_event` (Block List, Max: 1) SdlcEvent extraction processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--sdlc_event))
- `security_context` (Block List, Max: 1) Security context processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--security_context))
- `security_event` (Block List, Max: 1) Security event extraction processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--security_event))
- `security_problem_extraction` (Block List, Max: 1) Security problem extraction processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--security_problem_extraction))
- `smartscape_edge` (Block List, Max: 1) Smartscape edge extraction processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--smartscape_edge))
- `smartscape_node` (Block List, Max: 1) Smartscape node extraction processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--smartscape_node))
- `technology` (Block List, Max: 1) Technology processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--technology))
- `value_metric` (Block List, Max: 1) Value metric processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--value_metric))
- `vulnerability_security_problem` (Block List, Max: 1) Vulnerability security problem processor attributes (see [below for nested schema](#nestedblock--storage--processors--processor--vulnerability_security_problem))

<a id="nestedblock--storage--processors--processor--azure_log_forwarding"></a>
### Nested Schema for `storage.processors.processor.azure_log_forwarding`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--storage--processors--processor--azure_log_forwarding--field_extraction))
- `forwarder_config_id` (String) No documentation available

<a id="nestedblock--storage--processors--processor--azure_log_forwarding--field_extraction"></a>
### Nested Schema for `storage.processors.processor.azure_log_forwarding.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--storage--processors--processor--azure_log_forwarding--field_extraction--include))

<a id="nestedblock--storage--processors--processor--azure_log_forwarding--field_extraction--include"></a>
### Nested Schema for `storage.processors.processor.azure_log_forwarding.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry))

<a id="nestedblock--storage--processors--processor--azure_log_forwarding--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `storage.processors.processor.azure_log_forwarding.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--storage--processors--processor--bizevent"></a>
### Nested Schema for `storage.processors.processor.bizevent`

Required:

- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--storage--processors--processor--bizevent--event_provider))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--storage--processors--processor--bizevent--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--storage--processors--processor--bizevent--field_extraction))

<a id="nestedblock--storage--processors--processor--bizevent--event_provider"></a>
### Nested Schema for `storage.processors.processor.bizevent.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--storage--processors--processor--bizevent--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--storage--processors--processor--bizevent--event_provider--field"></a>
### Nested Schema for `storage.processors.processor.bizevent.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--storage--processors--processor--bizevent--event_type"></a>
### Nested Schema for `storage.processors.processor.bizevent.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--storage--processors--processor--bizevent--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--storage--processors--processor--bizevent--event_type--field"></a>
### Nested Schema for `storage.processors.processor.bizevent.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--storage--processors--processor--bizevent--field_extraction"></a>
### Nested Schema for `storage.processors.processor.bizevent.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--storage--processors--processor--bizevent--field_extraction--include))

<a id="nestedblock--storage--processors--processor--bizevent--field_extraction--include"></a>
### Nested Schema for `storage.processors.processor.bizevent.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--bizevent--field_extraction--include--field_extraction_entry))

<a id="nestedblock--storage--processors--processor--bizevent--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `storage.processors.processor.bizevent.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--storage--processors--processor--bucket_assignment"></a>
### Nested Schema for `storage.processors.processor.bucket_assignment`

Required:

- `bucket_name` (String) Bucket name


<a id="nestedblock--storage--processors--processor--cost_allocation"></a>
### Nested Schema for `storage.processors.processor.cost_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set the cost allocation field (see [below for nested schema](#nestedblock--storage--processors--processor--cost_allocation--value))

<a id="nestedblock--storage--processors--processor--cost_allocation--value"></a>
### Nested Schema for `storage.processors.processor.cost_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--storage--processors--processor--cost_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--storage--processors--processor--cost_allocation--value--field"></a>
### Nested Schema for `storage.processors.processor.cost_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--storage--processors--processor--counter_metric"></a>
### Nested Schema for `storage.processors.processor.counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--storage--processors--processor--counter_metric--dimensions))

<a id="nestedblock--storage--processors--processor--counter_metric--dimensions"></a>
### Nested Schema for `storage.processors.processor.counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--storage--processors--processor--counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `storage.processors.processor.counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--storage--processors--processor--data_masking"></a>
### Nested Schema for `storage.processors.processor.data_masking`

Required:

- `data_masking_fields` (List of String) Data masking fields
- `masking_rules` (Block List, Min: 1, Max: 1) Masking rules (see [below for nested schema](#nestedblock--storage--processors--processor--data_masking--masking_rules))

<a id="nestedblock--storage--processors--processor--data_masking--masking_rules"></a>
### Nested Schema for `storage.processors.processor.data_masking.masking_rules`

Required:

- `masking_rule` (Block List, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--data_masking--masking_rules--masking_rule))

<a id="nestedblock--storage--processors--processor--data_masking--masking_rules--masking_rule"></a>
### Nested Schema for `storage.processors.processor.data_masking.masking_rules.masking_rule`

Required:

- `data_type` (String) Data type
- `masked_output` (String) Masked output
- `masking_strategy` (String) Masking strategy




<a id="nestedblock--storage--processors--processor--davis"></a>
### Nested Schema for `storage.processors.processor.davis`

Required:

- `properties` (Block List, Min: 1, Max: 1) No documentation available (see [below for nested schema](#nestedblock--storage--processors--processor--davis--properties))

<a id="nestedblock--storage--processors--processor--davis--properties"></a>
### Nested Schema for `storage.processors.processor.davis.properties`

Required:

- `property` (Block List, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--davis--properties--property))

<a id="nestedblock--storage--processors--processor--davis--properties--property"></a>
### Nested Schema for `storage.processors.processor.davis.properties.property`

Required:

- `key` (String) No documentation available

Optional:

- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`
- `value` (String) No documentation available




<a id="nestedblock--storage--processors--processor--dql"></a>
### Nested Schema for `storage.processors.processor.dql`

Required:

- `script` (String) DQL script


<a id="nestedblock--storage--processors--processor--fields_add"></a>
### Nested Schema for `storage.processors.processor.fields_add`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to Add (see [below for nested schema](#nestedblock--storage--processors--processor--fields_add--fields))

<a id="nestedblock--storage--processors--processor--fields_add--fields"></a>
### Nested Schema for `storage.processors.processor.fields_add.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--fields_add--fields--field))

<a id="nestedblock--storage--processors--processor--fields_add--fields--field"></a>
### Nested Schema for `storage.processors.processor.fields_add.fields.field`

Required:

- `name` (String) Fields's name

Optional:

- `multi_value` (List of String) Multi value
- `value` (String) Field's value
- `value_type` (String) Field value type. Possible values: `arrayString`, `boolean`, `double`, `long`, `string`




<a id="nestedblock--storage--processors--processor--fields_remove"></a>
### Nested Schema for `storage.processors.processor.fields_remove`

Required:

- `fields` (Set of String) Fields to remove


<a id="nestedblock--storage--processors--processor--fields_rename"></a>
### Nested Schema for `storage.processors.processor.fields_rename`

Required:

- `fields` (Block List, Min: 1, Max: 1) Fields to rename (see [below for nested schema](#nestedblock--storage--processors--processor--fields_rename--fields))

<a id="nestedblock--storage--processors--processor--fields_rename--fields"></a>
### Nested Schema for `storage.processors.processor.fields_rename.fields`

Required:

- `field` (Block List, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--fields_rename--fields--field))

<a id="nestedblock--storage--processors--processor--fields_rename--fields--field"></a>
### Nested Schema for `storage.processors.processor.fields_rename.fields.field`

Required:

- `from_name` (String) Fields's name
- `to_name` (String) New field's name




<a id="nestedblock--storage--processors--processor--geo_lookup"></a>
### Nested Schema for `storage.processors.processor.geo_lookup`

Required:

- `ip_field_key` (String) The field key that contains the IP address to be resolved to a geo location.

Optional:

- `geo_field_prefix` (String) Optional prefix for all output geo fields. If specified, output fields will be prefixed as <prefix>.geo.<field>. If omitted, output fields will be geo.<field>.
- `output_fields` (Set of String) The geo fields to enrich the record with. If empty or not specified, the default fields (city name, country ISO code, country name, location) are used. Possible values: `cityName`, `continentIsoCode`, `continentName`, `countryIsoCode`, `countryName`, `location`, `postalCode`, `regionIsoCode`, `regionName`, `subdivisionIsoCodes`


<a id="nestedblock--storage--processors--processor--histogram_metric"></a>
### Nested Schema for `storage.processors.processor.histogram_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--storage--processors--processor--histogram_metric--dimensions))

<a id="nestedblock--storage--processors--processor--histogram_metric--dimensions"></a>
### Nested Schema for `storage.processors.processor.histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--storage--processors--processor--histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `storage.processors.processor.histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--storage--processors--processor--inline_lookup"></a>
### Nested Schema for `storage.processors.processor.inline_lookup`

Required:

- `destination_field` (String) The field key to write the matched lookup value to.
- `inline_lookup_table` (String) The key-value pairs of the inline lookup table, encoded as a compact JSON string: [[["key1","key2"],"value1"],[["key3"],"value2"]].
- `source_field` (String) The field key whose value is looked up in the lookup table.

Optional:

- `default_value` (String) The value to write to the destination field when no lookup key matches. If absent, the destination field is left unchanged when no key matches.


<a id="nestedblock--storage--processors--processor--json_extraction"></a>
### Nested Schema for `storage.processors.processor.json_extraction`

Required:

- `max_nesting_depth` (Number) Maximum depth of nested JSON that is unwrapped.
- `max_objects_to_unwrap` (Number) Maximum number of JSON objects that are unwrapped.


<a id="nestedblock--storage--processors--processor--product_allocation"></a>
### Nested Schema for `storage.processors.processor.product_allocation`

Required:

- `value` (Block List, Min: 1, Max: 1) The strategy to set product allocation field (see [below for nested schema](#nestedblock--storage--processors--processor--product_allocation--value))

<a id="nestedblock--storage--processors--processor--product_allocation--value"></a>
### Nested Schema for `storage.processors.processor.product_allocation.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--storage--processors--processor--product_allocation--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--storage--processors--processor--product_allocation--value--field"></a>
### Nested Schema for `storage.processors.processor.product_allocation.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--storage--processors--processor--sampling_aware_counter_metric"></a>
### Nested Schema for `storage.processors.processor.sampling_aware_counter_metric`

Required:

- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--storage--processors--processor--sampling_aware_counter_metric--dimensions))
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--storage--processors--processor--sampling_aware_counter_metric--dimensions"></a>
### Nested Schema for `storage.processors.processor.sampling_aware_counter_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry))

<a id="nestedblock--storage--processors--processor--sampling_aware_counter_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `storage.processors.processor.sampling_aware_counter_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--storage--processors--processor--sampling_aware_histogram_metric"></a>
### Nested Schema for `storage.processors.processor.sampling_aware_histogram_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--storage--processors--processor--sampling_aware_histogram_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--storage--processors--processor--sampling_aware_histogram_metric--dimensions"></a>
### Nested Schema for `storage.processors.processor.sampling_aware_histogram_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry))

<a id="nestedblock--storage--processors--processor--sampling_aware_histogram_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `storage.processors.processor.sampling_aware_histogram_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--storage--processors--processor--sampling_aware_value_metric"></a>
### Nested Schema for `storage.processors.processor.sampling_aware_value_metric`

Required:

- `measurement` (String) Possible values: `duration`, `field`
- `metric_key` (String) Metric key

Optional:

- `aggregation` (String) Possible values: `disabled`, `enabled`
- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--storage--processors--processor--sampling_aware_value_metric--dimensions))
- `field` (String) Field with metric value
- `sampling` (String) Possible values: `disabled`, `enabled`

<a id="nestedblock--storage--processors--processor--sampling_aware_value_metric--dimensions"></a>
### Nested Schema for `storage.processors.processor.sampling_aware_value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--storage--processors--processor--sampling_aware_value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `storage.processors.processor.sampling_aware_value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--storage--processors--processor--sdlc_event"></a>
### Nested Schema for `storage.processors.processor.sdlc_event`

Required:

- `event_category` (Block List, Min: 1, Max: 1) Event category (see [below for nested schema](#nestedblock--storage--processors--processor--sdlc_event--event_category))
- `event_provider` (Block List, Min: 1, Max: 1) Event provider (see [below for nested schema](#nestedblock--storage--processors--processor--sdlc_event--event_provider))
- `event_status` (Block List, Min: 1, Max: 1) Event status (see [below for nested schema](#nestedblock--storage--processors--processor--sdlc_event--event_status))
- `event_type` (Block List, Min: 1, Max: 1) Event type (see [below for nested schema](#nestedblock--storage--processors--processor--sdlc_event--event_type))
- `field_extraction` (Block List, Min: 1, Max: 1) Field extraction (see [below for nested schema](#nestedblock--storage--processors--processor--sdlc_event--field_extraction))

<a id="nestedblock--storage--processors--processor--sdlc_event--event_category"></a>
### Nested Schema for `storage.processors.processor.sdlc_event.event_category`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--storage--processors--processor--sdlc_event--event_category--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--storage--processors--processor--sdlc_event--event_category--field"></a>
### Nested Schema for `storage.processors.processor.sdlc_event.event_category.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--storage--processors--processor--sdlc_event--event_provider"></a>
### Nested Schema for `storage.processors.processor.sdlc_event.event_provider`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--storage--processors--processor--sdlc_event--event_provider--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--storage--processors--processor--sdlc_event--event_provider--field"></a>
### Nested Schema for `storage.processors.processor.sdlc_event.event_provider.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--storage--processors--processor--sdlc_event--event_status"></a>
### Nested Schema for `storage.processors.processor.sdlc_event.event_status`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--storage--processors--processor--sdlc_event--event_status--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--storage--processors--processor--sdlc_event--event_status--field"></a>
### Nested Schema for `storage.processors.processor.sdlc_event.event_status.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--storage--processors--processor--sdlc_event--event_type"></a>
### Nested Schema for `storage.processors.processor.sdlc_event.event_type`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--storage--processors--processor--sdlc_event--event_type--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--storage--processors--processor--sdlc_event--event_type--field"></a>
### Nested Schema for `storage.processors.processor.sdlc_event.event_type.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--storage--processors--processor--sdlc_event--field_extraction"></a>
### Nested Schema for `storage.processors.processor.sdlc_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--storage--processors--processor--sdlc_event--field_extraction--include))

<a id="nestedblock--storage--processors--processor--sdlc_event--field_extraction--include"></a>
### Nested Schema for `storage.processors.processor.sdlc_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--storage--processors--processor--sdlc_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `storage.processors.processor.sdlc_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--storage--processors--processor--security_context"></a>
### Nested Schema for `storage.processors.processor.security_context`

Required:

- `value` (Block List, Min: 1, Max: 1) Security context value assignment (see [below for nested schema](#nestedblock--storage--processors--processor--security_context--value))

<a id="nestedblock--storage--processors--processor--security_context--value"></a>
### Nested Schema for `storage.processors.processor.security_context.value`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--storage--processors--processor--security_context--value--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--storage--processors--processor--security_context--value--field"></a>
### Nested Schema for `storage.processors.processor.security_context.value.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value




<a id="nestedblock--storage--processors--processor--security_event"></a>
### Nested Schema for `storage.processors.processor.security_event`

Required:

- `field_extraction` (Block List, Min: 1, Max: 1) Field Extraction (see [below for nested schema](#nestedblock--storage--processors--processor--security_event--field_extraction))

<a id="nestedblock--storage--processors--processor--security_event--field_extraction"></a>
### Nested Schema for `storage.processors.processor.security_event.field_extraction`

Required:

- `type` (String) Fields Extraction type. Possible values: `exclude`, `include`, `includeAll`

Optional:

- `exclude` (Set of String) Fields
- `include` (Block List, Max: 1) Fields (see [below for nested schema](#nestedblock--storage--processors--processor--security_event--field_extraction--include))

<a id="nestedblock--storage--processors--processor--security_event--field_extraction--include"></a>
### Nested Schema for `storage.processors.processor.security_event.field_extraction.include`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--security_event--field_extraction--include--field_extraction_entry))

<a id="nestedblock--storage--processors--processor--security_event--field_extraction--include--field_extraction_entry"></a>
### Nested Schema for `storage.processors.processor.security_event.field_extraction.include.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`





<a id="nestedblock--storage--processors--processor--security_problem_extraction"></a>
### Nested Schema for `storage.processors.processor.security_problem_extraction`

Required:

- `category` (String) No documentation available
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--storage--processors--processor--security_problem_extraction--id_components))

Optional:

- `fields_copied_from_record` (List of String) Record fields copied verbatim onto the extracted security problem.
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--storage--processors--processor--security_problem_extraction--node_name))
- `security_context` (Block List, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. If not set, no security context is written. (see [below for nested schema](#nestedblock--storage--processors--processor--security_problem_extraction--security_context))

<a id="nestedblock--storage--processors--processor--security_problem_extraction--id_components"></a>
### Nested Schema for `storage.processors.processor.security_problem_extraction.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--security_problem_extraction--id_components--id_component))

<a id="nestedblock--storage--processors--processor--security_problem_extraction--id_components--id_component"></a>
### Nested Schema for `storage.processors.processor.security_problem_extraction.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--storage--processors--processor--security_problem_extraction--node_name"></a>
### Nested Schema for `storage.processors.processor.security_problem_extraction.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--storage--processors--processor--security_problem_extraction--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--storage--processors--processor--security_problem_extraction--node_name--field"></a>
### Nested Schema for `storage.processors.processor.security_problem_extraction.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--storage--processors--processor--security_problem_extraction--security_context"></a>
### Nested Schema for `storage.processors.processor.security_problem_extraction.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context



<a id="nestedblock--storage--processors--processor--smartscape_edge"></a>
### Nested Schema for `storage.processors.processor.smartscape_edge`

Required:

- `edge_type` (String) Edge type
- `source_id_field_name` (String) Source ID field name
- `source_type` (String) Source type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type


<a id="nestedblock--storage--processors--processor--smartscape_node"></a>
### Nested Schema for `storage.processors.processor.smartscape_node`

Required:

- `extract_node` (Boolean) Extract node
- `id_components` (Block List, Min: 1, Max: 1) ID components (see [below for nested schema](#nestedblock--storage--processors--processor--smartscape_node--id_components))
- `node_id_field_name` (String) Node ID field name
- `node_type` (String) Node type

Optional:

- `fields_to_extract` (Block List, Max: 1) Fields to extract (see [below for nested schema](#nestedblock--storage--processors--processor--smartscape_node--fields_to_extract))
- `node_name` (Block List, Max: 1) Node name (see [below for nested schema](#nestedblock--storage--processors--processor--smartscape_node--node_name))
- `node_validity_duration_minutes` (Number) Node validity duration
- `static_edges_to_extract` (Block List, Max: 1) Static edges to extract (see [below for nested schema](#nestedblock--storage--processors--processor--smartscape_node--static_edges_to_extract))

<a id="nestedblock--storage--processors--processor--smartscape_node--id_components"></a>
### Nested Schema for `storage.processors.processor.smartscape_node.id_components`

Required:

- `id_component` (Block List, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--smartscape_node--id_components--id_component))

<a id="nestedblock--storage--processors--processor--smartscape_node--id_components--id_component"></a>
### Nested Schema for `storage.processors.processor.smartscape_node.id_components.id_component`

Required:

- `id_component` (String) ID component
- `referenced_field_name` (String) Referenced field name



<a id="nestedblock--storage--processors--processor--smartscape_node--fields_to_extract"></a>
### Nested Schema for `storage.processors.processor.smartscape_node.fields_to_extract`

Required:

- `smartscape_field_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry))

<a id="nestedblock--storage--processors--processor--smartscape_node--fields_to_extract--smartscape_field_extraction_entry"></a>
### Nested Schema for `storage.processors.processor.smartscape_node.fields_to_extract.smartscape_field_extraction_entry`

Required:

- `referenced_field_name` (String) Referenced field name

Optional:

- `field_name` (String) Field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`



<a id="nestedblock--storage--processors--processor--smartscape_node--node_name"></a>
### Nested Schema for `storage.processors.processor.smartscape_node.node_name`

Required:

- `type` (String) Type of value assignment. Possible values: `constant`, `field`, `multiValueConstant`

Optional:

- `constant` (String) Constant value
- `field` (Block List, Max: 1) Value from field (see [below for nested schema](#nestedblock--storage--processors--processor--smartscape_node--node_name--field))
- `multi_value_constant` (List of String) Constant multi value

<a id="nestedblock--storage--processors--processor--smartscape_node--node_name--field"></a>
### Nested Schema for `storage.processors.processor.smartscape_node.node_name.field`

Required:

- `source_field_name` (String) Source field name

Optional:

- `default_value` (String) Default value



<a id="nestedblock--storage--processors--processor--smartscape_node--static_edges_to_extract"></a>
### Nested Schema for `storage.processors.processor.smartscape_node.static_edges_to_extract`

Required:

- `smartscape_static_edge_extraction_entry` (Block List, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry))

<a id="nestedblock--storage--processors--processor--smartscape_node--static_edges_to_extract--smartscape_static_edge_extraction_entry"></a>
### Nested Schema for `storage.processors.processor.smartscape_node.static_edges_to_extract.smartscape_static_edge_extraction_entry`

Required:

- `edge_type` (String) Edge type
- `target_id_field_name` (String) Target ID field name
- `target_type` (String) Target type




<a id="nestedblock--storage--processors--processor--technology"></a>
### Nested Schema for `storage.processors.processor.technology`

Required:

- `technology_id` (String) Technology ID

Optional:

- `custom_matcher` (String) Custom matching condition which should be used instead of technology matcher.


<a id="nestedblock--storage--processors--processor--value_metric"></a>
### Nested Schema for `storage.processors.processor.value_metric`

Required:

- `field` (String) Field with metric value
- `metric_key` (String) Metric key

Optional:

- `default_value` (String) Default value with metric value
- `dimensions` (Block List, Max: 1) List of dimensions (see [below for nested schema](#nestedblock--storage--processors--processor--value_metric--dimensions))

<a id="nestedblock--storage--processors--processor--value_metric--dimensions"></a>
### Nested Schema for `storage.processors.processor.value_metric.dimensions`

Required:

- `field_extraction_entry` (Block Set, Min: 1) (see [below for nested schema](#nestedblock--storage--processors--processor--value_metric--dimensions--field_extraction_entry))

<a id="nestedblock--storage--processors--processor--value_metric--dimensions--field_extraction_entry"></a>
### Nested Schema for `storage.processors.processor.value_metric.dimensions.field_extraction_entry`

Optional:

- `constant_field_name` (String) Destination field name
- `constant_value` (String) Constant value to be assigned to field
- `default_value` (String) Default value
- `destination_field_name` (String) Destination field name
- `extraction_type` (String) Field value extraction type. Possible values: `constant`, `field`
- `source_field_name` (String) Source field name
- `strategy` (String) Strategy for field extraction. Possible values: `equals`, `startsWith`




<a id="nestedblock--storage--processors--processor--vulnerability_security_problem"></a>
### Nested Schema for `storage.processors.processor.vulnerability_security_problem`

Required:

- `security_context` (Block List, Min: 1, Max: 1) Security context written on the extracted security problem. It controls who is allowed to read the security problem. (see [below for nested schema](#nestedblock--storage--processors--processor--vulnerability_security_problem--security_context))

<a id="nestedblock--storage--processors--processor--vulnerability_security_problem--security_context"></a>
### Nested Schema for `storage.processors.processor.vulnerability_security_problem.security_context`

Required:

- `type` (String) Whether the Dynatrace-defined default security context or a custom one is applied. Possible values: `custom`, `default`

Optional:

- `values` (List of String) Security context
