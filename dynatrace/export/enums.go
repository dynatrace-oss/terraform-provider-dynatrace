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

package export

import (
	"fmt"
	"slices"
	"strings"
)

type ResourceType string

func (rt ResourceType) Less(other ResourceType) bool {
	if rt == other {
		return false
	}
	if rt == ResourceTypes.JSONDashboard {
		return false
	} else if other == ResourceTypes.JSONDashboard {
		return true
	}
	if rt == ResourceTypes.DashboardSharing {
		return false
	} else if other == ResourceTypes.DashboardSharing {
		return true
	}
	if rt == ResourceTypes.JSONDashboardBase {
		return false
	} else if other == ResourceTypes.JSONDashboardBase {
		return true
	}
	return strings.Compare(string(rt), string(other)) == -1
}

func (rt ResourceType) IsPotentialCircularDependencyTo(referringResourceID string, referredToResourceType ResourceType, referredToResourceID string) bool {
	// CURRENTLY circular dependencies are only possible when
	// dynatrace_json_dashboard contains the ID of a dynatrace_json_dashboard_base
	//
	// If the dynatrace_json_dashboard JUST contains
	//    link_id  = "${dynatrace_json_dashboard_base.<name>id}" that's not a cicular dependency.
	// Both resources would have the same ID (but different resource type).
	// A circular dependency is possible if a dynatrace_json_dashboard refers to a dynatrace_json_dashboard_base with a DIFFERENT ID.
	return rt == ResourceTypes.JSONDashboard && referredToResourceType == ResourceTypes.JSONDashboardBase && referringResourceID != referredToResourceID
}

func (rt ResourceType) CanGetVoidedIfNotReferenced() bool {
	return rt == ResourceTypes.JSONDashboardBase
}

func (me ResourceType) Trim() string {
	return strings.TrimPrefix(string(me), "dynatrace_")
}

func (me ResourceType) AsDataSource() string {
	switch me {
	case ResourceTypes.ManagementZoneV2:
		return "dynatrace_management_zone_v2"
	case ResourceTypes.ManagementZone:
		return "dynatrace_management_zone"
	case ResourceTypes.AlertingProfile:
		return "dynatrace_alerting_profile"
	case ResourceTypes.Alerting:
		return "dynatrace_alerting_profile"
	case ResourceTypes.RequestAttribute:
		return "dynatrace_request_attribute"
	case ResourceTypes.WebApplication:
		return "dynatrace_application"
	case ResourceTypes.MobileApplication:
		return "dynatrace_mobile_application"
	case ResourceTypes.RequestNaming:
		return "dynatrace_request_naming"
	case ResourceTypes.Dashboard:
		return "dynatrace_dashboard"
	case ResourceTypes.JSONDashboard:
		return "dynatrace_dashboard"
	case ResourceTypes.Documents:
		return "dynatrace_document"
	case ResourceTypes.SLO:
		return "dynatrace_slo"
	case ResourceTypes.CalculatedServiceMetric:
		return "dynatrace_calculated_service_metric"
	case ResourceTypes.HTTPMonitor:
		return "dynatrace_entity"
	case ResourceTypes.BrowserMonitor:
		return "dynatrace_entity"
	case ResourceTypes.SyntheticLocation:
		return "dynatrace_entity"
	case ResourceTypes.Credentials:
		return "dynatrace_credentials"
	case ResourceTypes.FailureDetectionParameters:
		return "dynatrace_failure_detection_parameters"
	case ResourceTypes.UpdateWindows:
		return "dynatrace_update_windows"
	case ResourceTypes.AWSCredentials:
		return "dynatrace_aws_credentials"
	case ResourceTypes.AzureCredentials:
		return "dynatrace_azure_credentials"
	case ResourceTypes.IAMGroup:
		return "dynatrace_iam_group"
	case ResourceTypes.AppSecVulnerabilityAlerting:
		return "dynatrace_vulnerability_alerting"
	case ResourceTypes.AppSecAttackAlerting:
		return "dynatrace_attack_alerting"
	case ResourceTypes.IAMPolicy:
		return "dynatrace_iam_policy"
	}
	return ""
}

var ResourceTypes = struct {
	AutoTag                                        ResourceType
	AutoTagV2                                      ResourceType
	CustomService                                  ResourceType
	CustomServiceOrder                             ResourceType
	RequestAttribute                               ResourceType
	ApplicationAnomalies                           ResourceType
	DatabaseAnomalies                              ResourceType
	DiskEventAnomalies                             ResourceType
	HostAnomalies                                  ResourceType
	ServiceAnomalies                               ResourceType
	CustomAnomalies                                ResourceType
	WebApplication                                 ResourceType
	MobileApplication                              ResourceType
	MaintenanceWindow                              ResourceType
	ManagementZone                                 ResourceType
	SLO                                            ResourceType
	SLOV2                                          ResourceType
	SpanAttribute                                  ResourceType
	SpanCaptureRule                                ResourceType
	SpanContextPropagation                         ResourceType
	SpanEntryPoint                                 ResourceType
	ResourceAttributes                             ResourceType
	JiraNotification                               ResourceType
	WebHookNotification                            ResourceType
	AnsibleTowerNotification                       ResourceType
	EmailNotification                              ResourceType
	OpsGenieNotification                           ResourceType
	PagerDutyNotification                          ResourceType
	ServiceNowNotification                         ResourceType
	SlackNotification                              ResourceType
	TrelloNotification                             ResourceType
	VictorOpsNotification                          ResourceType
	XMattersNotification                           ResourceType
	Alerting                                       ResourceType
	FrequentIssues                                 ResourceType
	MetricEvents                                   ResourceType
	IBMMQFilters                                   ResourceType
	IMSBridge                                      ResourceType
	QueueManager                                   ResourceType
	KeyRequests                                    ResourceType
	Maintenance                                    ResourceType
	ManagementZoneV2                               ResourceType
	NetworkZones                                   ResourceType
	AWSCredentials                                 ResourceType
	AWSService                                     ResourceType
	AzureCredentials                               ResourceType
	AzureService                                   ResourceType
	CloudFoundryCredentials                        ResourceType
	KubernetesCredentials                          ResourceType
	Credentials                                    ResourceType
	CredentialsV2                                  ResourceType
	Dashboard                                      ResourceType
	JSONDashboard                                  ResourceType
	Documents                                      ResourceType
	DirectShares                                   ResourceType
	JSONDashboardBase                              ResourceType
	CalculatedServiceMetric                        ResourceType
	CalculatedWebMetric                            ResourceType
	CalculatedMobileMetric                         ResourceType
	CalculatedSyntheticMetric                      ResourceType
	HostNaming                                     ResourceType
	HostNamingOrder                                ResourceType
	ProcessGroupNaming                             ResourceType
	ProcessGroupNamingOrder                        ResourceType
	ServiceNaming                                  ResourceType
	ServiceNamingOrder                             ResourceType
	NetworkZone                                    ResourceType
	RequestNaming                                  ResourceType
	BrowserMonitor                                 ResourceType
	HTTPMonitor                                    ResourceType
	HTTPMonitorScript                              ResourceType
	DashboardSharing                               ResourceType
	ApplicationDetection                           ResourceType
	ApplicationErrorRules                          ResourceType
	ApplicationDataPrivacy                         ResourceType
	SyntheticLocation                              ResourceType
	Notification                                   ResourceType
	QueueSharingGroups                             ResourceType
	AlertingProfile                                ResourceType
	RequestNamings                                 ResourceType
	IAMUser                                        ResourceType
	IAMServiceUser                                 ResourceType
	IAMGroup                                       ResourceType
	IAMPermission                                  ResourceType
	IAMPolicy                                      ResourceType
	IAMPolicyBindings                              ResourceType
	IAMPolicyBindingsV2                            ResourceType
	IAMPolicyBoundary                              ResourceType
	ProcessGroupAnomalies                          ResourceType
	DDUPool                                        ResourceType
	ProcessGroupAlerting                           ResourceType
	ServiceAnomaliesV2                             ResourceType
	DatabaseAnomaliesV2                            ResourceType
	ProcessMonitoringRule                          ResourceType
	DiskAnomaliesV2                                ResourceType
	DiskSpecificAnomaliesV2                        ResourceType
	HostAnomaliesV2                                ResourceType
	CustomAppAnomalies                             ResourceType
	CustomAppCrashRate                             ResourceType
	ProcessMonitoring                              ResourceType
	ProcessAvailability                            ResourceType
	AdvancedProcessGroupDetectionRule              ResourceType
	MobileAppAnomalies                             ResourceType
	MobileAppCrashRate                             ResourceType
	WebAppAnomalies                                ResourceType
	MutedRequests                                  ResourceType
	ConnectivityAlerts                             ResourceType
	DeclarativeGrouping                            ResourceType
	HostMonitoring                                 ResourceType
	HostProcessGroupMonitoring                     ResourceType
	RUMIPLocations                                 ResourceType
	CustomAppEnablement                            ResourceType
	MobileAppEnablement                            ResourceType
	WebAppEnablement                               ResourceType
	RUMProcessGroup                                ResourceType
	RUMProviderBreakdown                           ResourceType
	UserExperienceScore                            ResourceType
	WebAppResourceCleanup                          ResourceType
	UpdateWindows                                  ResourceType
	ProcessGroupDetectionFlags                     ResourceType
	ProcessGroupMonitoring                         ResourceType
	ProcessGroupSimpleDetection                    ResourceType
	LogMetrics                                     ResourceType
	BrowserMonitorPerformanceThresholds            ResourceType
	HttpMonitorPerformanceThresholds               ResourceType
	HttpMonitorCookies                             ResourceType
	SessionReplayWebPrivacy                        ResourceType
	SessionReplayResourceCapture                   ResourceType
	UsabilityAnalytics                             ResourceType
	SyntheticAvailability                          ResourceType
	SyntheticV2Configuration                       ResourceType
	BrowserMonitorOutageHandling                   ResourceType
	HttpMonitorOutageHandling                      ResourceType
	CloudAppWorkloadDetection                      ResourceType
	MainframeTransactionMonitoring                 ResourceType
	MonitoredTechnologiesApache                    ResourceType
	MonitoredTechnologiesDotNet                    ResourceType
	MonitoredTechnologiesGo                        ResourceType
	MonitoredTechnologiesIIS                       ResourceType
	MonitoredTechnologiesJava                      ResourceType
	MonitoredTechnologiesNGINX                     ResourceType
	MonitoredTechnologiesNodeJS                    ResourceType
	MonitoredTechnologiesOpenTracing               ResourceType
	MonitoredTechnologiesPHP                       ResourceType
	MonitoredTechnologiesPython                    ResourceType
	MonitoredTechnologiesVarnish                   ResourceType
	MonitoredTechnologiesWSMB                      ResourceType
	ProcessVisibility                              ResourceType
	RUMHostHeaders                                 ResourceType
	RUMIPDetermination                             ResourceType
	MobileAppRequestErrors                         ResourceType
	TransactionStartFilters                        ResourceType
	OneAgentFeatures                               ResourceType
	RUMOverloadPrevention                          ResourceType
	RUMAdvancedCorrelation                         ResourceType
	WebAppBeaconOrigins                            ResourceType
	WebAppResourceTypes                            ResourceType
	GenericTypes                                   ResourceType
	GenericRelationships                           ResourceType
	SLONormalization                               ResourceType
	DataPrivacy                                    ResourceType
	ServiceFailure                                 ResourceType
	ServiceHTTPFailure                             ResourceType
	DiskOptions                                    ResourceType
	OSServices                                     ResourceType
	ExtensionExecutionController                   ResourceType
	NetTracerTraffic                               ResourceType
	AIXExtension                                   ResourceType
	MetricMetadata                                 ResourceType
	MetricQuery                                    ResourceType
	ActiveGateToken                                ResourceType
	AGToken                                        ResourceType
	AuditLog                                       ResourceType
	K8sClusterAnomalies                            ResourceType
	K8sNamespaceAnomalies                          ResourceType
	K8sNodeAnomalies                               ResourceType
	K8sWorkloadAnomalies                           ResourceType
	ContainerBuiltinRule                           ResourceType
	ContainerRule                                  ResourceType
	ContainerTechnology                            ResourceType
	ContainerRegistry                              ResourceType
	RemoteEnvironments                             ResourceType
	WebAppCustomErrors                             ResourceType
	WebAppRequestErrors                            ResourceType
	UserSettings                                   ResourceType
	DashboardsGeneral                              ResourceType
	DashboardsPresets                              ResourceType
	LogProcessing                                  ResourceType
	LogEvents                                      ResourceType
	LogTimestamp                                   ResourceType
	LogGrail                                       ResourceType
	LogCustomAttribute                             ResourceType
	LogSensitiveDataMasking                        ResourceType
	LogStorage                                     ResourceType
	LogBuckets                                     ResourceType
	LogSecurityContext                             ResourceType
	EULASettings                                   ResourceType
	APIDetectionRules                              ResourceType
	ServiceExternalWebRequest                      ResourceType
	ServiceExternalWebService                      ResourceType
	ServiceFullWebRequest                          ResourceType
	ServiceFullWebService                          ResourceType
	DashboardsAllowlist                            ResourceType
	FailureDetectionParameters                     ResourceType
	FailureDetectionRules                          ResourceType
	LogOneAgent                                    ResourceType
	IssueTracking                                  ResourceType
	GeolocationSettings                            ResourceType
	UserSessionCustomMetrics                       ResourceType
	CustomUnits                                    ResourceType
	DiskAnalytics                                  ResourceType
	NetworkTraffic                                 ResourceType
	TokenSettings                                  ResourceType
	ExtensionExecutionRemote                       ResourceType
	K8sPVCAnomalies                                ResourceType
	UserActionCustomMetrics                        ResourceType
	WebAppJavascriptVersion                        ResourceType
	WebAppJavascriptUpdates                        ResourceType
	OpenTelemetryMetrics                           ResourceType
	ActiveGateUpdates                              ResourceType
	OneAgentDefaultMode                            ResourceType
	OneAgentDefaultVersion                         ResourceType
	OneAgentUpdates                                ResourceType
	OwnershipTeams                                 ResourceType
	OwnershipConfig                                ResourceType
	LogCustomSource                                ResourceType
	ApplicationDetectionV2                         ResourceType
	Kubernetes                                     ResourceType
	CloudFoundry                                   ResourceType
	DiskAnomalyDetectionRules                      ResourceType
	AWSAnomalies                                   ResourceType
	VMwareAnomalies                                ResourceType
	BusinessEventsOneAgent                         ResourceType
	BusinessEventsOneAgentOutgoing                 ResourceType
	BusinessEventsBuckets                          ResourceType
	BusinessEventsMetrics                          ResourceType
	BusinessEventsProcessing                       ResourceType
	BusinessEventsSecurityContext                  ResourceType
	WebAppKeyPerformanceCustom                     ResourceType
	WebAppKeyPerformanceLoad                       ResourceType
	WebAppKeyPerformanceXHR                        ResourceType
	MobileAppKeyPerformance                        ResourceType
	BuiltinProcessMonitoring                       ResourceType
	LimitOutboundConnections                       ResourceType
	SpanEvents                                     ResourceType
	VMware                                         ResourceType
	CustomDevice                                   ResourceType
	K8sMonitoring                                  ResourceType
	AutomationWorkflow                             ResourceType
	AutomationBusinessCalendar                     ResourceType
	AutomationSchedulingRule                       ResourceType
	CustomTags                                     ResourceType
	HostMonitoringMode                             ResourceType
	HostMonitoringAdvanced                         ResourceType
	IPAddressMasking                               ResourceType
	AppSecVulnerabilitySettings                    ResourceType
	AppSecVulnerabilityThirdParty                  ResourceType
	AppSecVulnerabilityCode                        ResourceType
	AppSecNotification                             ResourceType
	AppSecVulnerabilityAlerting                    ResourceType
	AppSecAttackAlerting                           ResourceType
	AppSecAttackSettings                           ResourceType
	AppSecAttackRules                              ResourceType
	AppSecAttackAllowlist                          ResourceType
	GenericSetting                                 ResourceType
	UnifiedServicesMetrics                         ResourceType
	UnifiedServicesOpenTel                         ResourceType
	PlatformBucket                                 ResourceType
	KeyUserAction                                  ResourceType
	UrlBasedSampling                               ResourceType
	AttributeAllowList                             ResourceType
	AttributeBlockList                             ResourceType
	AttributeMasking                               ResourceType
	AttributesPreferences                          ResourceType
	OneAgentSideMasking                            ResourceType
	HubSubscriptions                               ResourceType
	MobileNotifications                            ResourceType
	CrashdumpAnalytics                             ResourceType
	AppMonitoring                                  ResourceType
	GrailSecurityContext                           ResourceType
	SiteReliabilityGuardian                        ResourceType
	JiraForWorkflows                               ResourceType
	SlackForWorkflows                              ResourceType
	Policy                                         ResourceType
	KubernetesApp                                  ResourceType
	WebAppBeaconEndpoint                           ResourceType
	WebAppCustomConfigProperties                   ResourceType
	WebAppInjectionCookie                          ResourceType
	UserGroup                                      ResourceType
	User                                           ResourceType
	PolicyBinding                                  ResourceType
	MgmzPermission                                 ResourceType
	ManagedNetworkZones                            ResourceType
	HubExtensionConfig                             ResourceType
	HubExtensionV2Config                           ResourceType
	HubActiveExtensionVersion                      ResourceType
	EBPFServiceDiscovery                           ResourceType
	DavisAnomalyDetectors                          ResourceType
	LogDebugSettings                               ResourceType
	InfraOpsAppSettings                            ResourceType
	DiskEdgeAnomalyDetectors                       ResourceType
	Reports                                        ResourceType
	NetworkMonitor                                 ResourceType
	NetworkMonitorOutageHandling                   ResourceType
	HubPermissions                                 ResourceType
	K8sAutomationConnections                       ResourceType
	WebAppCustomInjectionRules                     ResourceType
	DiscoveryDefaultRules                          ResourceType
	HistogramMetrics                               ResourceType
	KubernetesEnrichment                           ResourceType
	DevObsGitOnPrem                                ResourceType
	AWSAutomationConnections                       ResourceType
	AWSConnection                                  ResourceType
	AWSConnectionRoleARN                           ResourceType
	DevObsAgentOptin                               ResourceType
	DevObsDataMasking                              ResourceType
	DavisCoPilot                                   ResourceType
	CloudDevelopmentEnvironments                   ResourceType
	KubernetesSPM                                  ResourceType
	LogAgentFeatureFlags                           ResourceType
	ProblemFields                                  ResourceType
	AutomationControllerConnections                ResourceType
	EventDrivenAnsibleConnections                  ResourceType
	ServiceNowConnection                           ResourceType
	PagerDutyConnection                            ResourceType
	MSTeamsConnection                              ResourceType
	DefaultLaunchpad                               ResourceType
	JenkinsConnection                              ResourceType
	GitLabConnection                               ResourceType
	MSEntraIDConnection                            ResourceType
	GitHubConnection                               ResourceType
	Microsoft365EmailConnection                    ResourceType
	BusinessEventsCapturingVariants                ResourceType
	WebAppAutoInjection                            ResourceType
	SecurityContext                                ResourceType
	Segments                                       ResourceType
	PlatformSLO                                    ResourceType
	AppSecVulnerabilityThirdPartyK8s               ResourceType
	AppSecVulnerabilityThirdPartyAttr              ResourceType
	WebAppCustomProperties                         ResourceType
	WebAppJavascriptFilename                       ResourceType
	ServiceSplittingRules                          ResourceType
	ServiceDetectionRules                          ResourceType
	WebAppIPAddressExclusion                       ResourceType
	RPCBasedSampling                               ResourceType
	WebAppManualInsertion                          ResourceType
	SettingsPermissions                            ResourceType
	FailureDetectionRuleSets                       ResourceType
	EndpointDetectionRulesOptIn                    ResourceType
	EndpointDetectionRules                         ResourceType
	OpenpipelineBizeventsIngestsources             ResourceType
	OpenpipelineBizeventsPipelines                 ResourceType
	OpenpipelineBizeventsRouting                   ResourceType
	OpenpipelineDavisEventsIngestsources           ResourceType
	OpenpipelineDavisEventsPipelines               ResourceType
	OpenpipelineDavisEventsRouting                 ResourceType
	OpenpipelineDavisProblemsIngestsources         ResourceType
	OpenpipelineDavisProblemsPipelines             ResourceType
	OpenpipelineDavisProblemsRouting               ResourceType
	OpenpipelineEventsIngestsources                ResourceType
	OpenpipelineEventsPipelines                    ResourceType
	OpenpipelineEventsRouting                      ResourceType
	OpenpipelineEventsSdlcIngestsources            ResourceType
	OpenpipelineEventsSdlcPipelines                ResourceType
	OpenpipelineEventsSdlcRouting                  ResourceType
	OpenpipelineEventsSecurityIngestsources        ResourceType
	OpenpipelineEventsSecurityPipelines            ResourceType
	OpenpipelineEventsSecurityRouting              ResourceType
	OpenpipelineLogsIngestsources                  ResourceType
	OpenpipelineLogsPipelines                      ResourceType
	OpenpipelineLogsRouting                        ResourceType
	OpenpipelineMetricsIngestsources               ResourceType
	OpenpipelineMetricsPipelines                   ResourceType
	OpenpipelineMetricsRouting                     ResourceType
	OpenpipelineSecurityEventsIngestsources        ResourceType
	OpenpipelineSecurityEventsPipelines            ResourceType
	OpenpipelineSecurityEventsRouting              ResourceType
	OpenpipelineSpansIngestsources                 ResourceType
	OpenpipelineSpansPipelines                     ResourceType
	OpenpipelineSpansRouting                       ResourceType
	OpenpipelineSystemEventsIngestsources          ResourceType
	OpenpipelineSystemEventsPipelines              ResourceType
	OpenpipelineSystemEventsRouting                ResourceType
	OpenpipelineUserEventsIngestsources            ResourceType
	OpenpipelineUserEventsPipelines                ResourceType
	OpenpipelineUserEventsRouting                  ResourceType
	OpenpipelineUsersessionsIngestsources          ResourceType
	OpenpipelineUsersessionsPipelines              ResourceType
	OpenpipelineUsersessionsRouting                ResourceType
	AutomationApproval                             ResourceType
	AzureConnection                                ResourceType
	AzureConnectionAuthentication                  ResourceType
	OpenpipelineBizeventsPipelinegroups            ResourceType
	OpenpipelineDavisEventsPipelinegroups          ResourceType
	OpenpipelineDavisProblemsPipelinegroups        ResourceType
	OpenpipelineEventsPipelinegroups               ResourceType
	OpenpipelineEventsSdlcPipelinegroups           ResourceType
	OpenpipelineEventsSecurityPipelinegroups       ResourceType
	OpenpipelineLogsPipelinegroups                 ResourceType
	OpenpipelineMetricsPipelinegroups              ResourceType
	OpenpipelineSecurityEventsPipelinegroups       ResourceType
	OpenpipelineSpansPipelinegroups                ResourceType
	OpenpipelineSystemEventsPipelinegroups         ResourceType
	OpenpipelineUserEventsPipelinegroups           ResourceType
	OpenpipelineUsersessionsPipelinegroups         ResourceType
	ProcessGroupingRules                           ResourceType
	MaintenanceWindows                             ResourceType
	GCPConnection                                  ResourceType
	GCPPrincipal                                   ResourceType
	OpenpipelineBizeventsDataforwarding            ResourceType
	OpenpipelineDavisEventsDataforwarding          ResourceType
	OpenpipelineDavisProblemsDataforwarding        ResourceType
	OpenpipelineEventsDataforwarding               ResourceType
	OpenpipelineEventsSdlcDataforwarding           ResourceType
	OpenpipelineEventsSecurityDataforwarding       ResourceType
	OpenpipelineLogsDataforwarding                 ResourceType
	OpenpipelineMetricsDataforwarding              ResourceType
	OpenpipelineSecurityEventsDataforwarding       ResourceType
	OpenpipelineSpansDataforwarding                ResourceType
	OpenpipelineSystemEventsDataforwarding         ResourceType
	OpenpipelineUserEventsDataforwarding           ResourceType
	OpenpipelineUsersessionsDataforwarding         ResourceType
	SyntheticPrimarygrailtags                      ResourceType
	NetworkzonesZones                              ResourceType
	EventCorrelationRules                          ResourceType
	IngestEnrichmentConfig                         ResourceType
	OpenpipelineApplicationSnapshotsDataforwarding ResourceType
	OpenpipelineApplicationSnapshotsIngestsources  ResourceType
	OpenpipelineApplicationSnapshotsPipelinegroups ResourceType
	OpenpipelineApplicationSnapshotsPipelines      ResourceType
	OpenpipelineApplicationSnapshotsRouting        ResourceType
	OpenpipelinePrimarygrailtag                    ResourceType
	OpenpipelineSmartscapeEventsDataforwarding     ResourceType
	OpenpipelineSmartscapeEventsIngestsources      ResourceType
	OpenpipelineSmartscapeEventsPipelinegroups     ResourceType
	OpenpipelineSmartscapeEventsPipelines          ResourceType
	OpenpipelineSmartscapeEventsRouting            ResourceType
	SyntheticV2Location                            ResourceType
	SyntheticV2NetworkMonitor                      ResourceType
	SyntheticV2HTTPMonitor                         ResourceType
	SyntheticV2BrowserMonitor                      ResourceType
	RumMobileCaptureProperties                     ResourceType
	RumWebCaptureProperties                        ResourceType
}{
	"dynatrace_autotag",
	"dynatrace_autotag_v2",
	"dynatrace_custom_service",
	"dynatrace_custom_service_order",
	"dynatrace_request_attribute",
	"dynatrace_application_anomalies",
	"dynatrace_database_anomalies",
	"dynatrace_disk_anomalies",
	"dynatrace_host_anomalies",
	"dynatrace_service_anomalies",
	"dynatrace_custom_anomalies",
	"dynatrace_web_application",
	"dynatrace_mobile_application",
	"dynatrace_maintenance_window",
	"dynatrace_management_zone",
	"dynatrace_slo",
	"dynatrace_slo_v2",
	"dynatrace_span_attribute",
	"dynatrace_span_capture_rule",
	"dynatrace_span_context_propagation",
	"dynatrace_span_entry_point",
	"dynatrace_resource_attributes",
	"dynatrace_jira_notification",
	"dynatrace_webhook_notification",
	"dynatrace_ansible_tower_notification",
	"dynatrace_email_notification",
	"dynatrace_ops_genie_notification",
	"dynatrace_pager_duty_notification",
	"dynatrace_service_now_notification",
	"dynatrace_slack_notification",
	"dynatrace_trello_notification",
	"dynatrace_victor_ops_notification",
	"dynatrace_xmatters_notification",
	"dynatrace_alerting",
	"dynatrace_frequent_issues",
	"dynatrace_metric_events",
	"dynatrace_ibm_mq_filters",
	"dynatrace_ims_bridges",
	"dynatrace_queue_manager",
	"dynatrace_key_requests",
	"dynatrace_maintenance",
	"dynatrace_management_zone_v2",
	"dynatrace_network_zones",
	"dynatrace_aws_credentials",
	"dynatrace_aws_service",
	"dynatrace_azure_credentials",
	"dynatrace_azure_service",
	"dynatrace_cloudfoundry_credentials",
	"dynatrace_k8s_credentials",
	"dynatrace_credentials",
	"dynatrace_credentials_v2",
	"dynatrace_dashboard",
	"dynatrace_json_dashboard",
	"dynatrace_document",
	"dynatrace_direct_shares",
	"dynatrace_json_dashboard_base",
	"dynatrace_calculated_service_metric",
	"dynatrace_calculated_web_metric",
	"dynatrace_calculated_mobile_metric",
	"dynatrace_calculated_synthetic_metric",
	"dynatrace_host_naming",
	"dynatrace_host_naming_order",
	"dynatrace_processgroup_naming",
	"dynatrace_processgroup_naming_order",
	"dynatrace_service_naming",
	"dynatrace_service_naming_order",
	"dynatrace_network_zone",
	"dynatrace_request_naming",
	"dynatrace_browser_monitor",
	"dynatrace_http_monitor",
	"dynatrace_http_monitor_script",
	"dynatrace_dashboard_sharing",
	"dynatrace_application_detection_rule",
	"dynatrace_application_error_rules",
	"dynatrace_application_data_privacy",
	"dynatrace_synthetic_location",
	"dynatrace_notification",
	"dynatrace_queue_sharing_groups",
	"dynatrace_alerting_profile",
	"dynatrace_request_namings",
	"dynatrace_iam_user",
	"dynatrace_iam_service_user",
	"dynatrace_iam_group",
	"dynatrace_iam_permission",
	"dynatrace_iam_policy",
	"dynatrace_iam_policy_bindings",
	"dynatrace_iam_policy_bindings_v2",
	"dynatrace_iam_policy_boundary",
	"dynatrace_pg_anomalies",
	"dynatrace_ddu_pool",
	"dynatrace_pg_alerting",
	"dynatrace_service_anomalies_v2",
	"dynatrace_database_anomalies_v2",
	"dynatrace_process_monitoring_rule",
	"dynatrace_disk_anomalies_v2",
	"dynatrace_disk_specific_anomalies_v2",
	"dynatrace_host_anomalies_v2",
	"dynatrace_custom_app_anomalies",
	"dynatrace_custom_app_crash_rate",
	"dynatrace_process_monitoring",
	"dynatrace_process_availability",
	"dynatrace_process_group_detection",
	"dynatrace_mobile_app_anomalies",
	"dynatrace_mobile_app_crash_rate",
	"dynatrace_web_app_anomalies",
	"dynatrace_muted_requests",
	"dynatrace_connectivity_alerts",
	"dynatrace_declarative_grouping",
	"dynatrace_host_monitoring",
	"dynatrace_host_process_group_monitoring",
	"dynatrace_rum_ip_locations",
	"dynatrace_custom_app_enablement",
	"dynatrace_mobile_app_enablement",
	"dynatrace_web_app_enablement",
	"dynatrace_process_group_rum",
	"dynatrace_rum_provider_breakdown",
	"dynatrace_user_experience_score",
	"dynatrace_web_app_resource_cleanup",
	"dynatrace_update_windows",
	"dynatrace_process_group_detection_flags",
	"dynatrace_process_group_monitoring",
	"dynatrace_process_group_simple_detection",
	"dynatrace_log_metrics",
	"dynatrace_browser_monitor_performance",
	"dynatrace_http_monitor_performance",
	"dynatrace_http_monitor_cookies",
	"dynatrace_session_replay_web_privacy",
	"dynatrace_session_replay_resource_capture",
	"dynatrace_usability_analytics",
	"dynatrace_synthetic_availability",
	"dynatrace_synthetic_v2_configuration",
	"dynatrace_browser_monitor_outage",
	"dynatrace_http_monitor_outage",
	"dynatrace_cloudapp_workloaddetection",
	"dynatrace_mainframe_transaction_monitoring",
	"dynatrace_monitored_technologies_apache",
	"dynatrace_monitored_technologies_dotnet",
	"dynatrace_monitored_technologies_go",
	"dynatrace_monitored_technologies_iis",
	"dynatrace_monitored_technologies_java",
	"dynatrace_monitored_technologies_nginx",
	"dynatrace_monitored_technologies_nodejs",
	"dynatrace_monitored_technologies_opentracing",
	"dynatrace_monitored_technologies_php",
	"dynatrace_monitored_technologies_python",
	"dynatrace_monitored_technologies_varnish",
	"dynatrace_monitored_technologies_wsmb",
	"dynatrace_process_visibility",
	"dynatrace_rum_host_headers",
	"dynatrace_rum_ip_determination",
	"dynatrace_mobile_app_request_errors",
	"dynatrace_transaction_start_filters",
	"dynatrace_oneagent_features",
	"dynatrace_rum_overload_prevention",
	"dynatrace_rum_advanced_correlation",
	"dynatrace_web_app_beacon_origins",
	"dynatrace_web_app_resource_types",
	"dynatrace_generic_types",
	"dynatrace_generic_relationships",
	"dynatrace_slo_normalization",
	"dynatrace_data_privacy",
	"dynatrace_service_failure",
	"dynatrace_service_http_failure",
	"dynatrace_disk_options",
	"dynatrace_os_services",
	"dynatrace_extension_execution_controller",
	"dynatrace_nettracer",
	"dynatrace_aix_extension",
	"dynatrace_metric_metadata",
	"dynatrace_metric_query",
	"dynatrace_activegate_token",
	"dynatrace_ag_token",
	"dynatrace_audit_log",
	"dynatrace_k8s_cluster_anomalies",
	"dynatrace_k8s_namespace_anomalies",
	"dynatrace_k8s_node_anomalies",
	"dynatrace_k8s_workload_anomalies",
	"dynatrace_container_builtin_rule",
	"dynatrace_container_rule",
	"dynatrace_container_technology",
	"dynatrace_container_registry",
	"dynatrace_remote_environments",
	"dynatrace_web_app_custom_errors",
	"dynatrace_web_app_request_errors",
	"dynatrace_user_settings",
	"dynatrace_dashboards_general",
	"dynatrace_dashboards_presets",
	"dynatrace_log_processing",
	"dynatrace_log_events",
	"dynatrace_log_timestamp",
	"dynatrace_log_grail",
	"dynatrace_log_custom_attribute",
	"dynatrace_log_sensitive_data_masking",
	"dynatrace_log_storage",
	"dynatrace_log_buckets",
	"dynatrace_log_security_context",
	"dynatrace_eula_settings",
	"dynatrace_api_detection",
	"dynatrace_service_external_web_request",
	"dynatrace_service_external_web_service",
	"dynatrace_service_full_web_request",
	"dynatrace_service_full_web_service",
	"dynatrace_dashboards_allowlist",
	"dynatrace_failure_detection_parameters",
	"dynatrace_failure_detection_rules",
	"dynatrace_log_oneagent",
	"dynatrace_issue_tracking",
	"dynatrace_geolocation",
	"dynatrace_user_session_metrics",
	"dynatrace_custom_units",
	"dynatrace_disk_analytics",
	"dynatrace_network_traffic",
	"dynatrace_token_settings",
	"dynatrace_extension_execution_remote",
	"dynatrace_k8s_pvc_anomalies",
	"dynatrace_user_action_metrics",
	"dynatrace_web_app_javascript_version",
	"dynatrace_web_app_javascript_updates",
	"dynatrace_opentelemetry_metrics",
	"dynatrace_activegate_updates",
	"dynatrace_oneagent_default_mode",
	"dynatrace_oneagent_default_version",
	"dynatrace_oneagent_updates",
	"dynatrace_ownership_teams",
	"dynatrace_ownership_config",
	"dynatrace_log_custom_source",
	"dynatrace_application_detection_rule_v2",
	"dynatrace_kubernetes",
	"dynatrace_cloud_foundry",
	"dynatrace_disk_anomaly_rules",
	"dynatrace_aws_anomalies",
	"dynatrace_vmware_anomalies",
	"dynatrace_business_events_oneagent",
	"dynatrace_business_events_oneagent_outgoing",
	"dynatrace_business_events_buckets",
	"dynatrace_business_events_metrics",
	"dynatrace_business_events_processing",
	"dynatrace_business_events_security_context",
	"dynatrace_web_app_key_performance_custom",
	"dynatrace_web_app_key_performance_load",
	"dynatrace_web_app_key_performance_xhr",
	"dynatrace_mobile_app_key_performance",
	"dynatrace_builtin_process_monitoring",
	"dynatrace_limit_outbound_connections",
	"dynatrace_span_events",
	"dynatrace_vmware",
	"dynatrace_custom_device",
	"dynatrace_k8s_monitoring",
	"dynatrace_automation_workflow",
	"dynatrace_automation_business_calendar",
	"dynatrace_automation_scheduling_rule",
	"dynatrace_custom_tags",
	"dynatrace_host_monitoring_mode",
	"dynatrace_host_monitoring_advanced",
	"dynatrace_ip_address_masking",
	"dynatrace_vulnerability_settings",
	"dynatrace_vulnerability_third_party",
	"dynatrace_vulnerability_code",
	"dynatrace_appsec_notification",
	"dynatrace_vulnerability_alerting",
	"dynatrace_attack_alerting",
	"dynatrace_attack_settings",
	"dynatrace_attack_rules",
	"dynatrace_attack_allowlist",
	"dynatrace_generic_setting",
	"dynatrace_unified_services_metrics",
	"dynatrace_unified_services_opentel",
	"dynatrace_platform_bucket",
	"dynatrace_key_user_action",
	"dynatrace_url_based_sampling",
	"dynatrace_attribute_allow_list",
	"dynatrace_attribute_block_list",
	"dynatrace_attribute_masking",
	"dynatrace_attributes_preferences",
	"dynatrace_oneagent_side_masking",
	"dynatrace_hub_subscriptions",
	"dynatrace_mobile_notifications",
	"dynatrace_crashdump_analytics",
	"dynatrace_app_monitoring",
	"dynatrace_grail_security_context",
	"dynatrace_site_reliability_guardian",
	"dynatrace_automation_workflow_jira",
	"dynatrace_automation_workflow_slack",
	"dynatrace_policy",
	"dynatrace_kubernetes_app",
	"dynatrace_web_app_beacon_endpoint",
	"dynatrace_web_app_custom_config_properties",
	"dynatrace_web_app_injection_cookie",
	"dynatrace_user_group",
	"dynatrace_user",
	"dynatrace_policy_bindings",
	"dynatrace_mgmz_permission",
	"dynatrace_managed_network_zones",
	"dynatrace_hub_extension_config",
	"dynatrace_hub_extension_v2_config",
	"dynatrace_hub_extension_active_version",
	"dynatrace_ebpf_service_discovery",
	"dynatrace_davis_anomaly_detectors",
	"dynatrace_log_debug_settings",
	"dynatrace_infraops_app_settings",
	"dynatrace_disk_edge_anomaly_detectors",
	"dynatrace_report",
	"dynatrace_network_monitor",
	"dynatrace_network_monitor_outage",
	"dynatrace_hub_permissions",
	"dynatrace_automation_workflow_k8s_connections",
	"dynatrace_web_app_custom_injection",
	"dynatrace_discovery_default_rules",
	"dynatrace_histogram_metrics",
	"dynatrace_kubernetes_enrichment",
	"dynatrace_devobs_git_onprem",
	"dynatrace_automation_workflow_aws_connections",
	"dynatrace_aws_connection",
	"dynatrace_aws_connection_role_arn",
	"dynatrace_devobs_agent_optin",
	"dynatrace_devobs_data_masking",
	"dynatrace_davis_copilot",
	"dynatrace_cloud_development_environments",
	"dynatrace_kubernetes_spm",
	"dynatrace_log_agent_feature_flags",
	"dynatrace_problem_fields",
	"dynatrace_automation_controller_connections",
	"dynatrace_event_driven_ansible_connections",
	"dynatrace_servicenow_connection",
	"dynatrace_pagerduty_connection",
	"dynatrace_msteams_connection",
	"dynatrace_default_launchpad",
	"dynatrace_jenkins_connection",
	"dynatrace_gitlab_connection",
	"dynatrace_msentraid_connection",
	"dynatrace_github_connection",
	"dynatrace_ms365_email_connection",
	"dynatrace_business_events_capturing_variants",
	"dynatrace_web_app_auto_injection",
	"dynatrace_security_context",
	"dynatrace_segment",
	"dynatrace_platform_slo",
	"dynatrace_vulnerability_third_party_k8s",
	"dynatrace_vulnerability_third_party_attr",
	"dynatrace_web_app_custom_prop_restrictions",
	"dynatrace_web_app_javascript_filename",
	"dynatrace_service_splitting",
	"dynatrace_service_detection_rules",
	"dynatrace_web_app_ip_address_exclusion",
	"dynatrace_rpc_based_sampling",
	"dynatrace_web_app_manual_insertion",
	"dynatrace_settings_permissions",
	"dynatrace_failure_detection_rule_sets",
	"dynatrace_endpoint_detection_rules_optin",
	"dynatrace_endpoint_detection_rules",
	"dynatrace_openpipeline_v2_bizevents_ingestsources",
	"dynatrace_openpipeline_v2_bizevents_pipelines",
	"dynatrace_openpipeline_v2_bizevents_routing",
	"dynatrace_openpipeline_v2_davis_events_ingestsources",
	"dynatrace_openpipeline_v2_davis_events_pipelines",
	"dynatrace_openpipeline_v2_davis_events_routing",
	"dynatrace_openpipeline_v2_davis_problems_ingestsources",
	"dynatrace_openpipeline_v2_davis_problems_pipelines",
	"dynatrace_openpipeline_v2_davis_problems_routing",
	"dynatrace_openpipeline_v2_events_ingestsources",
	"dynatrace_openpipeline_v2_events_pipelines",
	"dynatrace_openpipeline_v2_events_routing",
	"dynatrace_openpipeline_v2_events_sdlc_ingestsources",
	"dynatrace_openpipeline_v2_events_sdlc_pipelines",
	"dynatrace_openpipeline_v2_events_sdlc_routing",
	"dynatrace_openpipeline_v2_events_security_ingestsources",
	"dynatrace_openpipeline_v2_events_security_pipelines",
	"dynatrace_openpipeline_v2_events_security_routing",
	"dynatrace_openpipeline_v2_logs_ingestsources",
	"dynatrace_openpipeline_v2_logs_pipelines",
	"dynatrace_openpipeline_v2_logs_routing",
	"dynatrace_openpipeline_v2_metrics_ingestsources",
	"dynatrace_openpipeline_v2_metrics_pipelines",
	"dynatrace_openpipeline_v2_metrics_routing",
	"dynatrace_openpipeline_v2_security_events_ingestsources",
	"dynatrace_openpipeline_v2_security_events_pipelines",
	"dynatrace_openpipeline_v2_security_events_routing",
	"dynatrace_openpipeline_v2_spans_ingestsources",
	"dynatrace_openpipeline_v2_spans_pipelines",
	"dynatrace_openpipeline_v2_spans_routing",
	"dynatrace_openpipeline_v2_system_events_ingestsources",
	"dynatrace_openpipeline_v2_system_events_pipelines",
	"dynatrace_openpipeline_v2_system_events_routing",
	"dynatrace_openpipeline_v2_user_events_ingestsources",
	"dynatrace_openpipeline_v2_user_events_pipelines",
	"dynatrace_openpipeline_v2_user_events_routing",
	"dynatrace_openpipeline_v2_usersessions_ingestsources",
	"dynatrace_openpipeline_v2_usersessions_pipelines",
	"dynatrace_openpipeline_v2_usersessions_routing",
	"dynatrace_automation_approval",
	"dynatrace_azure_connection",
	"dynatrace_azure_connection_authentication",
	"dynatrace_openpipeline_v2_bizevents_pipelinegroups",
	"dynatrace_openpipeline_v2_davis_events_pipelinegroups",
	"dynatrace_openpipeline_v2_davis_problems_pipelinegroups",
	"dynatrace_openpipeline_v2_events_pipelinegroups",
	"dynatrace_openpipeline_v2_events_sdlc_pipelinegroups",
	"dynatrace_openpipeline_v2_events_security_pipelinegroups",
	"dynatrace_openpipeline_v2_logs_pipelinegroups",
	"dynatrace_openpipeline_v2_metrics_pipelinegroups",
	"dynatrace_openpipeline_v2_security_events_pipelinegroups",
	"dynatrace_openpipeline_v2_spans_pipelinegroups",
	"dynatrace_openpipeline_v2_system_events_pipelinegroups",
	"dynatrace_openpipeline_v2_user_events_pipelinegroups",
	"dynatrace_openpipeline_v2_usersessions_pipelinegroups",
	"dynatrace_process_grouping_rules",
	"dynatrace_maintenance_windows",
	"dynatrace_gcp_connection",
	"dynatrace_gcp_principal",
	"dynatrace_openpipeline_v2_bizevents_dataforwarding",
	"dynatrace_openpipeline_v2_davis_events_dataforwarding",
	"dynatrace_openpipeline_v2_davis_problems_dataforwarding",
	"dynatrace_openpipeline_v2_events_dataforwarding",
	"dynatrace_openpipeline_v2_events_sdlc_dataforwarding",
	"dynatrace_openpipeline_v2_events_security_dataforwarding",
	"dynatrace_openpipeline_v2_logs_dataforwarding",
	"dynatrace_openpipeline_v2_metrics_dataforwarding",
	"dynatrace_openpipeline_v2_security_events_dataforwarding",
	"dynatrace_openpipeline_v2_spans_dataforwarding",
	"dynatrace_openpipeline_v2_system_events_dataforwarding",
	"dynatrace_openpipeline_v2_user_events_dataforwarding",
	"dynatrace_openpipeline_v2_usersessions_dataforwarding",
	"dynatrace_synthetic_primary_grail_tags",
	"dynatrace_network_zone_v2",
	"dynatrace_event_correlation_rules",
	"dynatrace_ingest_enrichment_config",
	"dynatrace_openpipeline_v2_application_snapshots_dataforwarding",
	"dynatrace_openpipeline_v2_application_snapshots_ingestsources",
	"dynatrace_openpipeline_v2_application_snapshots_pipelinegroups",
	"dynatrace_openpipeline_v2_application_snapshots_pipelines",
	"dynatrace_openpipeline_v2_application_snapshots_routing",
	"dynatrace_openpipeline_v2_primary_grail_tag",
	"dynatrace_openpipeline_v2_smartscape_events_dataforwarding",
	"dynatrace_openpipeline_v2_smartscape_events_ingestsources",
	"dynatrace_openpipeline_v2_smartscape_events_pipelinegroups",
	"dynatrace_openpipeline_v2_smartscape_events_pipelines",
	"dynatrace_openpipeline_v2_smartscape_events_routing",
	"dynatrace_synthetic_v2_location",
	"dynatrace_synthetic_v2_network_monitor",
	"dynatrace_synthetic_v2_http_monitor",
	"dynatrace_synthetic_v2_browser_monitor",
	"dynatrace_rum_mobile_capture_properties",
	"dynatrace_rum_web_capture_properties",
}

func (me ResourceType) GetFolderName(override string) string {
	folderName := me.Trim()
	if len(override) > 0 {
		folderName = override
	}
	if !me.IsChildResource() {
		return folderName
	}
	return fmt.Sprintf("%s_child_of_%s", folderName, me.GetParent().GetFolderName(""))
}

func (me ResourceType) GetChildren() []ResourceType {
	res := []ResourceType{}
	for k, v := range AllResources {
		if v.Parent != nil && (string(*v.Parent) == string(me)) {
			res = append(res, k)
		}
	}
	return res
}

func (me ResourceType) GetParent() ResourceType {
	if !me.IsChildResource() {
		return ""
	}
	for k, v := range AllResources {
		if string(k) == string(me) {
			return *v.Parent
		}
	}
	return ""
}

func (me ResourceType) IsChildResource() bool {
	for k, v := range AllResources {
		if string(k) == string(me) {
			return v.Parent != nil
		}
	}
	return false
}

type ResourceStatus string

func (me ResourceStatus) IsOneOf(stati ...ResourceStatus) bool {
	if len(stati) == 0 {
		return false
	}
	return slices.Contains(stati, me)
}

var ResourceStati = struct {
	Downloaded    ResourceStatus
	Erronous      ResourceStatus
	Excluded      ResourceStatus
	Discovered    ResourceStatus
	PostProcessed ResourceStatus
}{
	"Downloaded",
	"Erronous",
	"Excluded",
	"Discovered",
	"PostProcessed",
}

type DataSourceType string

func (me DataSourceType) Trim() string {
	return strings.TrimPrefix(string(me), "dynatrace_")
}

var DataSourceTypes = struct {
	Service          DataSourceType
	AWSIAMExternalID DataSourceType
}{
	"dynatrace_service",
	"dynatrace_aws_iam_external",
}

type ModuleStatus string

func (me ModuleStatus) IsOneOf(stati ...ModuleStatus) bool {
	if len(stati) == 0 {
		return false
	}
	return slices.Contains(stati, me)
}

var ModuleStati = struct {
	Untouched  ModuleStatus
	Discovered ModuleStatus
	Downloaded ModuleStatus
	Erronous   ModuleStatus
	Imported   ModuleStatus
}{
	"Untouched",
	"Discovered",
	"Downloaded",
	"Erronous",
	"Imported",
}
