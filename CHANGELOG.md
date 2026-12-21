# CHANGELOG

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/)

## 65.134.1 - 2026-12-22
### Added 
- Support for calling Oracle Cloud Infrastructure services in the af-nairobi-1 region 
- Support for creating, listing, and updating email senders with a domain ID in the Email Delivery service 
- Support for configuring custom ingress for data science notebook sessions in the Data Science service 
- Support for creating and updating First In First Out (FIFO) queues in the Queue service 
- Support for Enterprise Performance Management (EPM) and AppMan-managed Enterprise Performance Management (EPM_APPMAN) service attachment types in the Fusion Applications service 
- Support for viewing Remote Direct Memory Access (RDMA) fabric type, IPv6 enablement, and plane count for Compute HPC islands in the Compute service 
- Support for OCI Cache, OCI Database with PostgreSQL, OCI Search with OpenSearch, OCI Streaming with Apache Kafka, OCI Data Integration, and Enterprise AI in the Data Intelligence Foundation service 
- Support for updating Oracle Kubernetes Engine and Oracle Managed Kubernetes resources and deploying AI Data Platform artifacts in the Data Intelligence Foundation service 
- Support for retrying stack operations in the Data Intelligence Foundation service 
- Support for managing URL filtering profiles in network firewall policies, setting inspection profiles on security rules, and filtering URL lists by type in the Network Firewall service

## 65.134.0 - 2026-12-15
### Added 
- Support for IPv6 connectivity through dual-stack endpoints in the OCI Cache service 
- Support for storing cluster and pipeline service logs in a designated cluster in the OpenSearch service 
- Support for filtering and grouping usage by invoice ID in the Usage API service 
- Support for scheduling reconciliation reports for a single invoice or for each new invoice in the Usage API service 
- Support for selecting portable subnets for public and private load balancers in the Kubernetes Engine service 
- Support for retrieving and listing demand signal item and delivery fulfillment summaries in the OCI Control Center service 
- Support for listing holding availability and delivered resources in the OCI Control Center service 
- Support for creating, retrieving, and listing capacity movement requests in the OCI Control Center service 
- Support for managing application labels and importing or exporting them in the Java Management service 
- Support for filtering application usage by label and analysis results by work request in the Java Management service 
- Support for scheduled and enhanced fleet data exports in the Java Management service 
- Support for selecting Exadata release version 26.1 when creating Guest OS and ExaDB Stack collections in the Exadata Fleet Update service 
- Support for listing supported release versions in the Exadata Fleet Update service 
- Support for specifying preferred regions on inference requests in the Generative AI Inference service  

### Breaking Changes 
- The models `CreateInternalOccmDemandSignalDeliveryDetails`, `InternalOccmDemandSignal`, `InternalOccmDemandSignalCatalogResource`, `InternalOccmDemandSignalCatalogResourceCollection`, `InternalOccmDemandSignalCatalogResourceSummary`, `InternalOccmDemandSignalCollection`, `InternalOccmDemandSignalDelivery`, `InternalOccmDemandSignalDeliveryCollection`, `InternalOccmDemandSignalDeliverySummary`, `InternalOccmDemandSignalItemCollection`, `InternalOccmDemandSignalItemSummary`, `InternalOccmDemandSignalSummary`, `OccmDemandSignalCatalog`, `OccmDemandSignalCatalogCollection`, `OccmDemandSignalCatalogSummary`, `UpdateInternalOccCapacityRequestDetails`, `UpdateInternalOccmDemandSignalDeliveryDetails`, and `UpdateInternalOccmDemandSignalDetails` were removed from the OCI Control Center service 
- The `InternalDemandSignalClient` client was removed from the OCI Control Center service 
- The methods `ListInternalNamespaceOccOverviews`, `ListInternalOccHandoverResourceBlockDetails`, `ListInternalOccHandoverResourceBlocks`, `ListOccAvailabilityCatalogsInternal`, `ListOccCapacityRequestsInternal`, `PatchInternalOccCapacityRequest`, and `UpdateInternalOccCapacityRequest` were removed from `CapacityManagementClient` in the OCI Control Center service

## 65.133.0 - 2026-12-08
### Added 
- Support for the Vector database workload of Autonomous AI Database in the Database service 
- Support for Select AI on Exadata and Database Cloud Services in the Database service 
- Support for configuring workload identity on pluggable databases in the Database service 
- Support for configuring Internet Control Message Protocol (ICMP) responses based on backend set health in the Load Balancer service 
- Support for customer-provided capacity reservations during shape changes, autoscaling, and automatic node replacement in the Big Data service 
- Support for generic shapes during autoscaling and automatic node replacement in the Big Data service 
- Support for applying an operating system patch to a single customer-selected node in the Big Data service 
- Support for Oracle Distribution including Apache Hadoop (ODH) 3.0 in the Big Data service 
- Support for selecting Security Technical Implementation Guide (STIG) or non-STIG images for an ODH version using the EnhanceSecurity free-form tag in the Big Data service 
- Support for summarizing protected database analytics in the Recovery service 
- Support for requesting summarized protected database analytics in the Recovery service 
- Support for managing audit trails for target database groups in the Data Safe service 
- Support for metric-based read replica autoscaling for database systems in the PostgreSQL service 
- Support for schedule-based read replica autoscaling for database systems in the PostgreSQL service 
- Support for classifying text against customer-defined topics using ApplyGuardrails in the Generative AI service 
- Support for forcibly detaching instances from instance pools in the Compute service 
- Support for customer-initiated diagnostic reboot migration of DenseIO virtual machines in the Compute service  

### Breaking Changes 
- The property `KmsKeyId` was removed from `UpdateFusionEnvironmentDetails` in the Fusion Applications service

## 65.132.0 - 2026-11-24
### Added 
- Support for keystore configuration on Autonomous VM clusters on Exadata Cloud@Customer and Cloud Exadata Infrastructure in the Database service 
- Support for Thales external keystores for Autonomous Container Databases in the Database service 
- Support for Oracle AI Data Catalog in the GoldenGate service 
- Support for global service manager scaling work requests in the Globally Distributed Database service 
- Support for instance pool refreshes, including progress tracking, cancellation, and launch-before-termination maintenance policies in the Compute service 
- Support for Azure Blob Storage and Google Cloud Storage as dump-transfer media during Oracle logical migrations in the Database Migration service 
- Support for compute capacity reservations in service-managed fleets in the Batch service   

### Breaking Changes 
- The field `MigrationSettings` was removed from the models `CreateOracleMigrationDetails`, `UpdateOracleMigrationDetails`, `OracleCloneMigrationDetails`, `OracleMigration`, and `OracleMigrationSummary` in the Database Migration service 
- The Oracle migration settings interfaces and models, including their create, update, clone, and summary variants, and `OracleMigrationMethodsEnum` with its associated constants and helper functions were removed from the Database Migration service 
- The `UnmarshalJSON` methods were removed from the models `OracleCloneMigrationDetails` and `OracleMigrationSummary` in the Database Migration service

## 65.131.0 - 2026-11-17
### Added 
- Support for customer-reserved capacity during rolling upgrades in the VMware Solution service 
- Support for minor updates using VMware Lifecycle Manager in the VMware Solution service 
- Support for retrieving rolling upgrade status in the VMware Solution service 
- Support for estimated concurrent sessions for Graph and Oracle Machine Learning built-in tools in Autonomous Database Serverless in the Database service 
- Support for Agent-to-Agent (A2A) and Model Context Protocol (MCP) servers as built-in tools for Autonomous Database Serverless in the Database service 
- Support for configuring SSL inspection when creating Exadata Cloud@Customer infrastructure in the Database service 
- Support for scheduled activity enhancements for Oracle Configure, Price, Quote (CPQ) migration in the Fusion Applications service 
- Support for dynamic weighted load balancing in the Load Balancer service 
- Support for policy-based object tiering for Lustre file systems in the Lustre File Storage service  

### Breaking Changes 
- The type of field `FaultDomainHostDistributionState` has changed from `HostDistributionReportDetailsFaultDomainHostDistributionStateEnum` to `FaultDomainHostDistributionStateEnum` in the model `HostDistributionReportDetails` in the Oracle Cloud VMware Solution service 
- The enum `HostDistributionReportDetailsFaultDomainHostDistributionStateEnum` and its associated constants and helper functions have been removed from the Oracle Cloud VMware Solution service

## 65.130.0 - 2026-11-10
### Added 
- Support for Service Managed OKE (SM-OKE) enhancements in the Data Science service 
- Support for job run and pipeline run retention periods and per-run retention overrides in the Data Science service 
- Support for instance pool launch overrides for shapes, shape configurations, and capacity reservations with ordered fallback in the Compute service 
- Support for explicit risk acknowledgement when using older allowed Database, Grid Infrastructure, and Guest VM OS versions in the Exadata Fleet Update service  

### Breaking Changes 
- The type `core.Instances` has been removed from the Compute service

## 65.129.0 - 2026-11-03
Added 
- Support for pull-through caching of container images in the Container Registry service 
- Support for multi-region container repositories in the Container Registry service 
- Support for top-level container repositories in the Container Registry service 
- Support for a global endpoint for US multi-region access in the Container Registry service 
- Support for filtering container repositories by repository type and top-level status in the Container Registry service 
- Support for listing-level usage reporting within SaaS private offers and subscriptions in the Service Enablement Lifecycle Framework service 
- Support for partially succeeded work requests and filtering by this status in the Data Science service   

### Breaking Changes 
- The mandatory field `ListingId` has been added to the model `CreateSubscriptionUsageRecordDetails` in the Service Enablement Lifecycle Framework service 
- The field `OpcWorkRequestId` was removed from the model `UpdateModelArtifactSignatureResponse` in the Data Science service

## 65.128.0 - 2026-10-20
### Added 
- Support for the OCI Public Safety and Security service 
- Support for container database cloning and snapshots for Exadata Database Service on Exascale Infrastructure in the Database service 
- Support for sandbox warm pools, outbound network policies, and credential injection in the Generative AI service 
- Support for sandbox lifecycle and snapshot management, command execution, and file operations in the Generative AI service 
- Support for no-auth mode for hosted applications in the Generative AI service 
- Support for customer-provided capacity reservations for dedicated AI clusters in the Generative AI service 
- Support for listing allocatable GPUs for dedicated AI clusters in the Generative AI service 
- Support for the OAI_H100_X4 dedicated AI cluster unit shape in the Generative AI service 
- Support for audio-text-to-text, audio translation, and video-text-to-text model capabilities in the Generative AI service 
- Support for PostgreSQL database system members in the Disaster Recovery service 
- Support for dynamic and static resource management modes for compute shapes in the Compute service 
- Support for retrieving subscription details in the OneSubscription service 
- Support for listing subscription usage ledgers in the OneSubscription service 
- Support for remote reindexing trust configurations with CA bundles in the OpenSearch service 
- Support for AI provider connections in the GoldenGate service 
- Support for Databricks engine connections with Azure Data Lake Storage, OCI Object Storage, and Unity Catalog artifact locations in the GoldenGate service 
- Support for Spark connections with OCI Object Storage artifact locations in the GoldenGate service 
- Support for Oracle AI Data Platform engine connections in the GoldenGate service 
- Support for in-place major version upgrades of database systems in the PostgreSQL service   

### Breaking Changes 
- The field `CertificateId` was renamed to `CaBundleId` in the model `RemoteReindexSourceDetails` in the OpenSearch service

## 65.127.0 - 2026-10-13
### Added 
- Support for the Continuous Consumption Discount Offers service 
- Support for key pool for DB@AWS in the Database MultiCloud service 
- Support for cluster master-user authentication with a plain-text password or vault secret in the OpenSearch service 
- Support for artifact signature and integrity verification of models in the Data Science service 
- Support for the spatial studio tool in the Autonomous Database service 
- Support for self-service acknowledgment for older database versions in the Database service 
- Support for seamless integration of Exadata databases with Data Safe in the Database service 
- Support for AWS encryption keys during database creation, data guard association creation, and encryption key location changes in the Database service  

### Breaking Changes 
- The field `ModelDeploymentResourceConfiguration` was made mandatory in the model `ManagedComputeClusterModelDeployInfrastructureConfigDetails` in the Data Science service

## 65.126.2 - 2026-10-06
### Added 
- Support for the OCI Product Catalog service 
- Support for Non-Volatile Memory Express (NVMe) volume attachments, including attachments created during instance launch in the Compute service 
- Support for OAuth 2.1 authorization for hosted applications in the Generative AI service

## 65.126.1 - 2026-09-29
### Added 
- Support for data subsetting in the Data Safe service 
- Support for seamless registration of Exadata databases in the Data Safe service 
- Support for changing the memory-to-CPU ratio of autonomous VM clusters in the Database service 
- Support for network address translation on dynamic routing gateways in the Networking service

## 65.126.0 - 2026-09-22
### Added 
- Support for recurring maintenance windows in the Application Performance Monitoring Synthetics service 
- Support for crypto posture assessments in the Data Safe service 
- Support for customer-managed compute capacity reservations for model deployments, notebook sessions, jobs, and pipelines in the Data Science service 
- Support for code-only functions with managed runtimes and automated image builds in the Functions service 
- Support for routing profiles and model discovery in the Generative AI service 
- Support for generating, filtering, and downloading Customer Instance Report exports in the Marketplace Publisher service   

### Breaking Changes 
- The `distributeddatabasev26` package was renamed to `distributeddatabase` in the Globally Distributed Database service 
- The fields `Image` and `ImageDigest` were removed from the models `CreateFunctionDetails`, `UpdateFunctionDetails`, `Function`, and `FunctionSummary` in the Functions service 
- The fields `TenantAdminName` and `TenantAdminEmail` were removed from the model `CustomerInstanceReportRecord` in the Marketplace Publisher service 
- The field `DateRange` was removed from the request model `ListCustomerInstanceReportRecordsRequest` in the Marketplace Publisher service 
- The enum values `ListCustomerInstanceReportRecordsSortByTimecreated` and `ListCustomerInstanceReportRecordsSortByDisplayname` were removed from the enum `ListCustomerInstanceReportRecordsSortByEnum` in the Marketplace Publisher service 
- The enum values `ListDisbursementReportRecordsDateRangeMonth` and `ListDisbursementReportRecordsDateRangeThreeMonths` were renamed to `ListDisbursementReportRecordsDateRangeLastMonth` and `ListDisbursementReportRecordsDateRangeLastThreeMonths` in the enum `ListDisbursementReportRecordsDateRangeEnum` in the Marketplace Publisher service 
- The type of the field `MetricType` was changed to `MetricTypeEnum` in the model `ListingPart` in the Marketplace Publisher service 
- The type of the field `OpnStatus` was changed to `AdminOpnPartnerSummaryMembershipStatusEnum` in the model `OpnMembership` in the Marketplace Publisher service 
- The type of the field `PublisherStatus` was changed to `PublisherStatusEnum` in the model `Publisher` in the Marketplace Publisher service 
- The enum value `SaaSPricingPlanBillingFrequencyYearly` was removed from the enum `SaaSPricingPlanBillingFrequencyEnum` in the Marketplace Publisher service

## 65.125.0 - 2026-09-15
### Added 
- Support for higher usage submission limits for metered SaaS listings and legacy subscription endpoints in the Service Enablement Lifecycle Framework service 
- Support for customer-managed encryption keys for database systems and cross-region backup copies in the PostgreSQL service 
- Support for listing available VMware binaries and generating download links in the Oracle Cloud VMware Solution service 
- Support for data verification using database object counts, object statuses, and estimated table row counts in the Database Migration service 
- Support for settings specific to online logical, offline logical, and online standby Oracle migrations in the Database Migration service   

### Breaking Changes 
- The field `UsageRecordId` was removed from the model `CreateSubscriptionUsageRecordDetails` in the Service Enablement Lifecycle Framework service

## 65.124.2 - 2026-09-08
### Added 
- Support for configurable fault-domain preferences during provisioning in the Oracle Cloud VMware Solution service 
- Support for code-only functions with managed runtimes and automated image builds in the Functions service 
- Support for out-of-place Grid Infrastructure patching and upgrades with Oracle-provided or custom Grid Infrastructure software images in the Database service 
- Support for active-passive cross-region replication in the OCI Cache service

## 65.124.1 - 2026-09-01
### Added 
- Support for the Cluster Health service 
- Support for scheduling and canceling maintenance window changes after provisioning Autonomous Database Serverless instances in the Database service 
- Support for quick launches of BaseDB Database systems in the Database service 
- Support for IoT Flow Runtime (Node-RED) resources in the OCI Internet of Things (OCI IoT) service

## 65.124.0 - 2026-08-25
### Added 
- Support for blue/green deployments in the MySQL HeatWave service 
- Support for capacity reservations, capacity reservation configurations, and associating reservations when creating instances in the Big Data service 
- Support for Zero Trust Packet Routing (ZPR) security attributes on recovery subnets in the Autonomous Recovery service 
- Support for network firewall as a Virtual Test Access Points (VTAP) source in the Networking service 
- Support for NL2SQL model selection, annotation, background mode and delta enrichment in the Generative AI service 
- Support for NL2SQL model selection, annotation, background mode and delta enrichment in the Generative AI Data service 
- Support for B200, B300, L40S, and MI300X dedicated AI cluster unit shapes in the Generative AI service   

### Breaking Changes 
- The clients `CancelEnrichmentJobClient`, `GenerateEnrichmentJobClient`, `GetEnrichmentJobClient`, and `ListEnrichmentJobsClient` were replaced by `EnrichmentJobClient` in the Generative AI Data service 
- The client `GenerateSqlFromNlJobClient` was replaced by `GenerateSqlClient` in the Generative AI Data service 
- The field `BdsVersion` was made non-mandatory in the response model `BdsClusterVersionSummary` in the Big Data service

## 65.123.2 - 2026-08-18
### Added 
- Support for creating databases from another database with additional input fields and source encryption-key location details in the Database service 
- Support for IPv6 dual-stack endpoints in the Compute Instance Agent service

## 65.123.1 - 2026-08-11
### Added 
- Support for the OCI Device Data FHIR (Fast Healthcare Interoperability Resources) Service 
- Support for the Globally Distributed Database service 
- Support for availability domain selection during and after provisioning of autonomous databases in the Database service 
- Support for system tags in virtual cloud networks and subnets in the Networking service 
- Support for local time zones in the Resource Scheduler service 
- Support for IPv6 dual-stack endpoints in the Object Storage service 
- Support for B300 unit shapes in the Generative AI service 
- Support for retrieving work request log entries and their content in the Resource Manager service 
- Support for quick-recycle settings in compute host groups in the Compute service

## 65.123.0 - 2026-08-04
### Added 
- Support for cloning autonomous container databases from backups by timestamp and retrieving backup details in the Database service 
- Support for managing automatic failover for existing data guard configurations with multiple standby databases in the Database service 
- Support for creating and managing private-offer quotes and quote attachments in the Marketplace Private Offer service 
- Support for usage-based SaaS listings, subscription usage reporting, and subscription cancellation in the Service Enablement Lifecycle Framework service 
- Support for network security group IDs on private endpoints during open search cluster updates in the OpenSearch service 
- Support for database tools MCP server, DB API gateway configuration, and IAM authentication APIs in the Database Tools service    

### Breaking Changes 
- The type of the field `BillingDetails` was changed to `[]BillingDetails` in the model `SubscriptionDetails` in the Service Enablement Lifecycle Framework service  
- The type of the field `BillingFrequency` was changed to `BillingFrequencyEnum` in the model `PricingPlan` in the Service Enablement Lifecycle Framework service  
- The enum value `selfTokenId` was removed from the enum `ListingSubscriptionsSortByEnum` in the Service Enablement Lifecycle Framework service

## 65.122.0 - 2026-07-28
### Added 
- Support for retention locks for block backups in the Block Volume service 
- Support for Data Guard creation with Azure encryption keys and changing encryption key locations to Azure in the Database service 
- Support for registering and unregistering PKCS for Exadata Database Service on Dedicated Infrastructure VM clusters in the Database service 
- Support for Exadata DomU OS live updates in Exadata Cloud and Exadata Cloud@Customer in the Database service 
- Support for Oracle Base Database Cloud@Customer VM clusters in the Database service 
- Support for autonomous database and two-level approver groups in the Oracle API Access Control service 
- Support for creating virtual circuits with AWS as the provider in the Networking service 
- Support for listing available provider regions in the Networking service 
- Support for Oracle Exadata Exascale, Oracle Exadata Exascale at Azure, and Oracle Exadata Exascale at Google Cloud connection technology types in the GoldenGate service 
- Support for Google Cloud Managed Service for Apache Kafka connection technology types in the GoldenGate service 
- Support for AI model connections in the GoldenGate service 
- Support for listing supported AI models by provider, region, and tenancy in the GoldenGate service 
- Support for NEEDS_ATTENTION lifecycle state for connection resources in the GoldenGate service 
- Support for connectionType metadata and connectionTypeNotEqualTo filtering on connection assignment resources in the GoldenGate service 
- Support for H100_X16 and H100_X32 Dedicated AI Cluster shapes for model import in the Generative AI service  

### Breaking Changes 
- The field `CompartmentId` is now required in the request models `ListApiMetadataByEntityTypesRequest`, `ListApiMetadataRequest`, `ListPrivilegedApiControlsRequest`, `ListPrivilegedApiRequestsRequest`, and `ListWorkRequestsRequest` in the Oracle API Access Control service 
- The field `CompartmentId` is now required in the request model `CreatePrivilegedApiRequestDetails` in the Oracle API Access Control service

## 65.121.1 - 2026-07-21
### Added 
- Support for multiple FastConnect enhancements in the Networking service 
- Support for updating a Letter of Authority for a cross-connect in the Networking service 
- Support for creating, updating, deleting, getting, and listing Analytics instance resource groups in the Analytics Cloud service 
- Support for reporting snapshot-exclusive bytes for compartment-level quota tracking in the File Storage service

## 65.121.0 - 2026-07-14
### Added 
- Support for the Oracle Data Infrastructure Cloud@Customer service 
- Support for AI Agents features in the AI Data Platform service 
- Support for Hosted Application IAM resources in the Generative AI service 
- Support for File Storage Service (FSS) volumes in the Container Instances service 
- Support for Linux file system group security contexts for volumes in the Container Instances service 
- Support for Zero Trust Packet Routing (ZPR) security attributes on private endpoints in the Digital Assistant service 
- Support for placement constraints on compute clusters in the Compute service 
- Support for GPU memory cluster configurations in instance pools in the Compute service 
- Support for target database groups in target alert policy associations in the Data Safe service 
- Support for pagination when generating and scheduling reports in the Data Safe service 
- Support for refreshing audit policies in the Data Safe service 
- Support for single report generation for target database group security assessments in the Data Safe service 
- Support for Zero Trust Packet Routing (ZPR) security attributes on private endpoints in the Data Safe service 
- Support for IPv6 endpoints in the OS Management Hub service   

### Breaking Changes 
- The enum model `HostedApplicationLifecycleStateEnum` was renamed to `HostedApplicationBaseLifecycleStateEnum` in the Generative AI service 
- The field `InboundAuthConfig` is now required in the request model `CreateHostedApplicationDetails` in the Generative AI service

## 65.120.0 - 2026-07-07
### Added 
- Support for DAC hardware shapes for self-hosted models in the Generative AI service

### Breaking Changes
- Removed support for Golang 1.24

## 65.119.0 - 2026-06-30
### Added 
- Support for Bitbucket Cloud email and API token configuration source providers in the Resource Manager service 
- Support for configurable randomization windows for schedules in the Data Science service 
- Support for partner-provided Windows licensing in the Compute service 
- Support for Key Management service (KMS) bucket key in the Object Storage service 
- Support for Point-In-Time Recovery (PITR) in the PostgreSQL service   

### Breaking Changes 
- The models `BitbucketCloudUsernameAppPasswordConfigurationSourceProviderSummary`, `BitbucketCloudUsernameAppPasswordConfigurationSourceProvider`, `CreateBitbucketCloudUsernameAppPasswordConfigurationSourceProviderDetails`, and `UpdateBitbucketCloudUsernameAppPasswordConfigurationSourceProviderDetails` were removed in the Resource Manager service

## 65.118.1 - 2026-06-23
### Added  
- Support for static redirect paths in OAuth2 and OpenID Connect authentication policies in the API Gateway service  
- Support for returning SDK resources and etags during SDK updates in the API Gateway service  
- Support for virtual node pool cycling in the Kubernetes Engine service  
- Support for access types on Autonomous AI Database Serverless instances in the Database service  
- Support for external logical zones on Autonomous AI Database Serverless instances and local Autonomous Data Guard standby databases in the Database service  
- Support for scheduled backups of Autonomous Database Dedicated resources in the Resource Scheduler service  
- Support for action-type filtering of resource types in the Resource Scheduler service  
- Support for Log Analytics log groups on Oracle Process Automation (OPA) instances attached to Integration instances in the Integration service  
- Support for Zero Trust Packet Routing (ZPR) security attributes on DNS resolver endpoints in the DNS service  
- Support for free-form and defined tags on DNS resolver endpoints in the DNS service  
- Support for resolver, private endpoint, and VNIC identifiers in DNS resolver endpoint responses in the DNS service  
- Support for the `UPDATING` lifecycle state on DNS steering policies in the DNS service  

### Fixed  
- Fixed empty stream uploads in the Object Storage upload manager to use single-part uploads and preserve server-side encryption headers

## 65.118.0 - 2026-06-16
### Added 
- Support for ExaDB-D Public Cloud in the Operator Access Control service 
- Support for cross region replication with hot standby in the PostgreSQL service 
- Support for starting and stopping DB systems in the PostgreSQL service 
- Support for Kerberos authentication in the PostgreSQL service 
- Support for performance insights in the PostgreSQL service 
- Support for log analytics integration in the Application Performance Monitoring Control Plane service 
- Support for storing large data files in Application Performance Monitoring configurations in the Application Performance Monitoring service 
- Support for compute clusters and host groups in the Kubernetes Engine service 
- Support for Zero Trust Packet Routing (ZPR) security attributes on private endpoints in the Object Storage service 
- Support for Zero Trust Packet Routing (ZPR) security attributes in the Cloud Migrations service 
- Support for Zero Trust Packet Routing (ZPR) security attributes in the Secure Desktops service 
- Support for forcefully restarting and stopping Autonomous Databases and Autonomous Container Databases in the Database service 
- Support for restarting Oracle Rest Data Services (ORDS) services on Autonomous VM Clusters and Cloud Autonomous VM Clusters in the Database service 
- Support for triggering forced reboot and stop of DB nodes in ExaDB-D, ExaDB-XS and ExaDB-C@C in the Database service 
- Support for additional coordinator node pools for OCI Search in the OpenSearch service 
- Support for multi-link organizations in the Organizations service  

### Breaking Changes 
- The model `CustomerLoggingDetails` was removed in the OpenSearch service 
- The model `ReviveWorkflowInstanceDetails` was removed in the Organizations service

## 65.117.1 - 2026-06-09
### Added 
- Support for B200 shapes in dedicated AI clusters in the Generative AI service 
- Support for Oracle Managed Database Software Updates in the Database service 
- Support for Oracle-managed and customer-managed database home types in the Database service 
- Support for specifying VM cluster IDs when creating databases in the Database service 
- Support for Oracle Managed Software Updates delegation controls in the Delegate Access Control service 
- Support for Exadata Database VM clusters in delegation controls in the Delegate Access Control service 
- Support for database IDs in delegated resource access requests in the Delegate Access Control service 
- Support for approval action timestamps and SSH access indicators in the Delegate Access Control service 
- Support for public connectivity add-ons in the OCI Streaming with Apache Kafka service 
- Support for Kafka cluster add-ons in the OCI Streaming with Apache Kafka service 
- Support for GPU memory fabric IDs and size details in GPU memory cluster summaries, filtering GPU memory clusters by GPU memory fabric, associated GPU memory cluster IDs in GPU memory fabric resources, and partner-provided OS licenses when launching and updating instances in the Compute service 
- Support for work request and waiters when attaching volumes, detaching volumes, and terminating instances in the Compute service 
- Support for single-stack IPv6 in the Virtual Cloud Network service 
- Support for hostnames on IPv6 addresses during create, update, and bulk operations in the Virtual Cloud Network service 
- Support for IPv6 addresses on DB systems, read endpoints, read replicas, and snapshots in the MySQL HeatWave service 
- Support for IPv6 selection in replication channels on dual-stack DB systems in the MySQL HeatWave service 
- Support for X509 identity propagation trusts and CA certificate chains in the Identity Domains service 
- Support for resource subject type, impersonating resources, claim validations, and claim propagation in identity propagation trusts in the Identity Domains service

## 65.117.0 - 2026-06-02
### Added 
- Support for Zero Trust Packet Routing (ZPR) security attributes for private endpoints in the Operations Insights service 
- Support for Zero Trust Packet Routing (ZPR) security attributes for private endpoints in the Database Management service 
- Support for multimodal image input and flagged modalities when applying guardrails in the Generative AI service 
- Support for filtering incidents by last update time in the Cloud Incident Management service 
- Support for Cloud Incident Management APIs without Customer Support Identifier (CSI) parameters in the Cloud Incident Management service 
- Support for site IDs when creating and updating VMware BYOL registrations in the Oracle Cloud VMware Provisioning service 
- Support for VMware Cloud Foundation (VCF) BYOL allocation IDs during ESXi host replacement and in-place upgrades in the Oracle Cloud VMware Provisioning service   

### Breaking Changes 
- The field `Csi` has been removed from the models `CreateUserDetails`, `User`, `ListIncidentResourceTypesRequest`, `PutAttachmentRequest`, `ValidateUserRequest`, `CreateIncident`, `GetIncidentRequest`, `UpdateIncidentRequest`, and `ListIncidentRequest` in the Customer Incident Management service  
- The field `CustomerSupportKey` has been removed from the model `TenancyInformation` in the Customer Incident Management service

## 65.116.0 - 2026-05-26
### Added 
- Support for calling Oracle Cloud Infrastructure services in the me-alrayyan-1 region 
- Support for Veridata deployment types in the GoldenGate service 
- Support for cloning ZeroETL pipelines in the GoldenGate service 
- Support for Object Storage initial load in ZeroETL pipelines in the GoldenGate service 
- Support for specifying CPU core count and autoscaling in ZeroETL pipelines in the GoldenGate service 
- Support for setting disaster recovery status during deployment creation in the GoldenGate service 
- Support for switchover and failover mode selection in disaster recovery peer switchovers in the GoldenGate service 
- Support for generating and retrieving disaster recovery precheck reports for standby peers in the GoldenGate service 
- Support for scheduling policies and scheduling windows as part of granular maintenance scheduling of Exadata Infrastructure components in the Database service 
- Support for specifying System Global Area (SGA) memory percentage and distributed algorithm configuration in Autonomous VM Clusters and Cloud Autonomous VM Clusters in the Database service 
- Support for Database Resident Connection Pooling (DRCP) in Autonomous Container Databases in the Database service 
- Support for creating additional VMs in Exadata Cloud Service and Exadata Cloud@Customer in the Database service 
- Support for selecting specific compute shapes during cluster placement group creation in the Cluster Placement Groups service 
- Support for compute target resource when creating and managing reusable managed compute capacity for workload deployments in the Data Science service 
- Support for managed compute cluster as a compute target type in the Data Science service 
- Support for creating model deployments and jobs that use a compute target as the deployment infrastructure in the Data Science service 
- Support for multi-inference endpoints in model deployments in the Data Science service 
- Support for flexible dense virtual machine shapes in the Compute service 
- Support for network firewall health status APIs in the Network Firewall service 
- Support for security attributes when creating or updating network firewalls in the Network Firewall service
- Support for mapped secrets when creating or updating decryption rules in the Network Firewall service
- Support for Zero Trust Packet Routing (ZPR) security attributes in the Kubernetes Engine service   

### Breaking Changes 
- Enum values `IDCS` and `IDCS_CUSTOM_SERVICE` were removed from model `AuthConfigurationTypeEnum` in the Data Science service 
- Classes `CreateIdcsAuthConfigurationDetails`, `CreateIdcsCustomServiceAuthConfigurationDetails`, `IdcsAuthConfiguration`, and `IdcsCustomServiceAuthConfiguration` have been removed in the Data Science service

## 65.115.0 - 2026-05-19
### Added 
- Support for the Cost Anomaly Detection service 
- Support for listing OCI Generative AI Guardrails versions with accuracy and performance in the Generative AI service 
- Support for guardrail versions when applying guardrails in the Generative AI service 
- Support for data population status on tenancy attachment in the Resource Analytics service 
- Support for compute count options in the Resource Analytics service 
- Support for Cluster Placement Groups (CPG) and security groups (SG) in compute capacity reports in the Compute service 
- Support for failed node replacement in the Big Data service 
- Support for creating new DB systems from existing DB systems with an optional replication channels in the MySQL HeatWave service 
- Support for work requests to track create, update, and delete operations for streams, stream pools, and Kafka Connect configuration resources in the Streaming service   

### Breaking Changes 
- The fields `ClusterAdminPassword` and `SecretId` were removed from the model `CreateBdsCertificateConfigurationDetails` in the Big Data service

## 65.114.2 - 2026-05-12
### Added 
- Support for the Database Tools Runtime service 
- Support for multi modality models and their new capabilities in the Generative AI service  
- Support for Indirectly Connected Devices in the OCI Internet of Things (OCI IoT) service 
- Support for patch APIs to add and delete multiple IPv6 prefixes in the Virtual Cloud Network service 
- Support for Model Context Protocol (MCP) servers in the Database Tools service 
- Support for SQL reports in the Database Tools service 
- Support for database API gateway configurations in the Database Tools service 
- Support for Oracle database external authentication with OCI IAM and Azure Active Directory in the Database Tools service

## 65.114.1 - 2026-05-05
### Added 
- Support for large generic v4 and v5 unit shapes in the Generative AI service

## 65.114.0 - 2026-04-28
### Added 
- Support for OCI cache backup/restore and export/import in the Redis service 
- Support for embed V4 multimodal capabilities in the Generative AI Inference service 
- Support for new rerank models `CohereH100X1`, `CohereA10080GX1`, `CohereA10040GX1` , `CohereA10X1`  in dedicated AI clusters in the Generative AI service 
- Support for assessments in the Database Migration Service 
- Support for improved failure and logging visibility during container creation in the Batch service 
- Support for group tasks, enhanced task execution observability, job and task lifecycle event visibility, updated job lifecycle behavior and increased task argument length limit in the Batch service 
- Support for activity logs in dedicated KMS in the Key Management service 
- Support for demo fusion environment type in the Fusion Apps as a Service service 
- Support for adding Vanity Domain feature in the Fusion Apps as a Service service 
- Support for IPv6 dual stack endpoint in the Java Management Service 
- Support for listing Java installation usage summaries with JRE security status filter in the Java Management service 
- Support for enabling inheritance in security zone entities after deletion in the Cloud Guard service   

### Breaking Changes 
- The type of field Cb was changed from *gobreaker.CircuitBreaker to *gobreaker.CircuitBreaker[any] in the model OciCircuitBreaker in the common package 
- The fields `FreefromTags` and `DefinedTags` were removed from the model `CreateIdentityTokenDetails` in the Redis service

## 65.113.0 - 2026-04-21
### Added 
- Support for Azure AD, Avro Metadata, and Microsoft Fabric Eventstream (Kafka-like) data sources in the GoldenGate service 
- Support for creating branded email subdomains without delegating DNS subzone in the Fusion Apps as a Service 
- Support for IPv6 endpoints in the Events service  
- Support for IPv6 endpoints in the Logging service  
- Support for IPv6 endpoints in the Logging Search service  
- Support for IPv6 endpoints in the Logging Ingestion service 
- Support for reserved private IP IDs in the Compute service 
- Support for USAGE_ONLY query type in the Usage Api service 
- Support for resizing Data, Reco, and Sparse disk groups in the Database service 
- Support for logging line format in the Functions service   

### Breaking Changes 
- Enum value `OperationTypeGoldengateConnectionAssigmnentDelete` was removed from model `OperationTypeEnum` in the GoldenGate service 
- The field `TimeUpgradeRequired` was removed in the model Deployment in the GoldenGate service 
- The model `DeploymentUpgradeLifecycleStateEnum` was removed in the GoldenGate service 
- Type of field `LifecycleState` was changed to `DeploymentBackupLifecycleStateEnum` in the models `DeploymentBackupSummary`, `DeploymentBackup`, `DeploymentSummary`, `DeploymentUpgradeSummary`, `DeploymentUpgrade`, `Deployment`, `ListDeploymentBackupsRequest`, `ListDeploymentPeersRequest`, `ListDeploymentUpgradesRequest`, and `ListDeploymentsRequest` in the GoldenGate service 
- Type of field `BootstrapServers` was changed from `[]KafkaBootstrapServer` to `[]CreateKafkaBootstrapServer` in the model `CreateKafkaConnectionDetails` in the GoldenGate service 
- The field `PrivateIp` was removed from the models `CreateGoldenGateConnectionDetails`, `CreateJavaMessageServiceConnectionDetails`, `CreateMicrosoftSqlserverConnectionDetails`, `CreateKafkaSchemaRegistryConnectionDetails`, `CreateMysqlConnectionDetails`, and `CreatePostgresqlConnectionDetails` in the GoldenGate service 
- The model `UpdateComputeHostsRequest` renamed to `UpdateComputeHostRequest` in the Compute service 
- The model `UpdateComputeHostsDetails` was renamed to `UpdateComputeHostDetails` in the Compute service 
- The model `GetComputeHostsRequest` renamed to `GetComputeHostRequest` in the Compute service 
- Methods `getComputeHosts(GetComputeHostsRequest)` and `updateComputeHosts(UpdateComputeHostsRequest)` have been removed from `Compute` in the Compute service. 
- Methods `forUpdateComputeHosts(UpdateComputeHostsRequest)` and `forUpdateComputeHosts(UpdateComputeHostsRequest, TerminationStrategy, DelayStrategy)` have been removed from `ComputeWaiters` in the Compute service. 
- Classes `UpdateComputeHostsDetails`, `GetComputeHostsRequest`, `UpdateComputeHostsRequest`, `GetComputeHostsResponse`, and `UpdateComputeHostsResponse` have been removed in the Compute service.

## 65.112.0 - 2026-04-14
### Added 
- Support for filesystem snapshot locking for ransomware protection in the File Storage service 
- Support for creating refresh-able metadata clones in Autonomous Database in the Database service 
- Support for cross-region Data Guard for Azure, GCP, and AWS KMS-based databases in the Database MultiCloud service 
- Support for multicloud policies API and OMHub Resource View and Policy Hub UI features in the Multicloud service 
- Support for Development and Production domain group types in place of Lightweight and Standard in the OCI Internet of Things (OCI IoT) service 
- Support for Fusion Data Intelligence (FDI) self-service integration in the Fusion Application as a Service 
- Support for implementing Customer self-service feature to add egress ports in the Fusion Application as a Service 
- Support for a new flag to the create and update capacity reservation APIs in the Compute service 
- Support for alarms and notifications in the OCI Control Center service   

### Breaking Changes 
- The field `CompartmentIdInSubtree` removed from the model `ListNetworkAnchorsRequest` in the MultiCloud service

## 65.111.0 - 2026-04-07
### Added 
- Support for managing OLVM environment and endpoint fields for asset sources in the Cloud Bridge service 
- Support for managing OLVM environment asset class name, asset class version, and asset details in the Cloud Bridge service 
- Support for Ubuntu, Windows Server 2025, Windows 11, and Dynamic Groupings in the OS Management Hub service 
- Support for S3 virtual host URLs for existing and regionally unique buckets in the Object Storage service 
- Support for dual-stack IPv6 endpoints in the Management Agent Cloud service 
- Support for generic VNIC Attachment node pools with application resource-based pod networking and secondary VNIC profiles in the Kubernetes Engine service 
- Support for getting currentSize of the instancePool resource in the Compute service 
- Support for new launch instance networkType value ACCELERATEDPV in the Compute service   

### Breaking Changes 
- The fields `ApplianceImageSummary` and `DefinedTags` removed from models `ApplianceImageSummary` and `SupportedCloudRegionSummary` in the Cloud Bridge service

## 65.111.0 - 2026-04-07
### Added 
- Support for managing OLVM environment and endpoint fields for asset sources in the Cloud Bridge service 
- Support for managing OLVM environment asset class name, asset class version, and asset details in the Cloud Bridge service 
- Support for Ubuntu, Windows Server 2025, Windows 11, and Dynamic Groupings in the OS Management Hub service 
- Support for S3 virtual host URLs for existing and regionally unique buckets in the Object Storage service 
- Support for dual-stack IPv6 endpoints in the Management Agent Cloud service 
- Support for generic VNIC Attachment node pools with application resource-based pod networking and secondary VNIC profiles in the Kubernetes Engine service 
- Support for getting currentSize of the instancePool resource in the Compute service 
- Support for new launch instance networkType value ACCELERATEDPV in the Compute service   

### Breaking Changes 
- The fields `ApplianceImageSummary` and `DefinedTags` removed from models `ApplianceImageSummary` and `SupportedCloudRegionSummary` in the Cloud Bridge service

## 65.110.0 - 2026-03-31
### Added 
- Support for the Container Registry service 
- Support for the Service Enablement Lifecycle Framework (SELF) service 
- Support for custom CA certificates for LDAP on mount targets in the File Storage service 
- Support for using IPv6 addresses as mount target IP addresses in the File Storage service 
- Support for natural language to SQL (NL2SQL) in the Generative AI Data service 
- Support for Zero Data Loss recovery in the Database service 
- Support for private network replication in the Cloud Migrations service 
- Support for reserved private IPs in the Network Load Balancer service 
- Support for creating and updating model deployments with public egress in the Data Science service  
- Support for validation of migrated Disaster Recovery instances in the Integration service 
- Support for additional AI Autonomous Database types (Autonomous JSON DB (AJD), Autonomous APEX (APEX), and Autonomous Vector DB (AVD)) in the Ops Insights service 
- Support for controlled updates in the MySQL HeatWave service   

### Breaking Changes 
- The field `OpcCompartmentId` was removed from the model `GenerateSqlFromNlRequest` in the Generative AI Data service 
- The field `CompartmentId` was removed from the model `GenerateSqlFromNlJob` in the Generative AI Data service

## 65.109.3 - 2026-03-24
### Added 
- Support for the Generative AI Data service 
- Support for Generative AI Project features in the Generative AI service 
- Support for the Generative AI Vector Store Connector feature in the Generative AI service 
- Support for Hosted Deployment in the Generative AI service 
- Support for cluster admin password stored in OCI Vaults in the Big Data service (BDS) 
- Support for Block Storage to Master/Utility and Edge Nodes in the Big Data service 
- Support for deleting multiple nodes in the Big Data service

## 65.109.2 - 2026-03-17
### Added 
- Support for additional node pools for ML and Coordinator nodes in the OpenSearch service

## 65.109.1 - 2026-03-10
### Added 
- Support for the Guarded Data Pipelines (GDP) service 
- Support for the Limits Increase service 
- Support for VMware Bring-Your-Own-License with VCF5.2 in the Oracle Cloud VMware Provisioning service 
- Support for Identity Verification in the Identity Domains service 
- Support for OKV-based keys, moving replication units and recreating failed resources based on Exascale and Autonomous infrastructure in the Globally Distributed Database service 
- Support for setting the last IP drain period for email IP pools in the Email Delivery service. 
- Support for additional filters when listing work requests in the Email Delivery service 
- Support for the VCNIP IP Lifetime feature in the Compute service

## 65.109.0 - 2026-03-03
### Added  
- Support for the User Managed Maintenance Window Feature in the Lustre File service 
- Support for multiple standby databases across AD and Regions in a Data Guard environment for Base Database in the Database service 
- Support for OS Patching in Base Database in the Database service 
- Support for Valkey 8.1 in the Redis service 
- Support for Exadata Cost Management in the Ops Insights service 
- Support for accepting target database user credentials for masking and generating health reports in the Data Safe service  

### Breaking Changes 
- The field `Password` has been removed from the model `CreateFusionEnvironmentAdminUserDetails` in the Fusion Apps service

## 65.108.3 - 2026-02-24
### Added 
- Support for calling Oracle Cloud Infrastructure services in the af-casablanca-1 region 
- Support for specifying TCP and SSL scan listener ports for Disaster Recovery Networks in the Database service 
- Support for readiness check in the Exadata Fleet Update service 
- Support for zone transparency in the DNS service 
- Support for retrieving DB system and channel status (information about availability and operational indicators) in the MySQL HeatWave service 
- Support for configuring telemetry (exporting logs to Log Analytics) in the MySQL HeatWave Service 
- Support for enabling and disabling the logging feature in Dataflow SQL endpoints in the Data Flow service

## 65.108.2 - 2026-02-17
### Added 
- Support for customer-controlled public IP decommissioning in the Kubernetes Engine service 
- Support for managing declarative auto-scaling of GPU cluster size in the Compute service 
- Support for advanced Database Management ExaDB-D/ExaDB-C@C Storage Monitoring in the Oracle Exadata Database service 
- Support for listing maintenance events and configuring maintenance-disabled windows in the MySQL HeatWave service

## 65.108.1 - 2026-02-10
### Added 
- Support for assessments in the Database Migration Service 
- Support for managing fleet updates for collections of Databases and VM Clusters in the Oracle Exadata Database Service (ExaDB-XS) 
- Support for audit vulnerabilities in the Application Dependency Management service 
- Support for new fields DeviceName and InterfaceName for CreateCrossConnect in the Networking service 
- Support for bulk CRUD operation for Private IP and IPv6 in the Virtual Networking service 
- Support for burstable capacity coverage in Compute Capacity Report API in the Virtual Networking service 
- Support for flexible MySQL Configurations in the MySQL HeatWave service

## 65.108.0 - 2026-02-03
### Added 
- Support for calling Oracle Cloud Infrastructure services in the ap-kulai-2 region 
- Support for calling Oracle Cloud Infrastructure services in the sa-riodejaneiro-1 region 
- Support for new model capability in the Generative AI service 
- Support for DAC Endpoint Inference Protection with additional configurations like Prompt Injection (PI) and Personally Identifiable Information (PII) along with existing Content Moderation (CM) Configuration in the Generative AI service 
- Support for VM backup storage on Exascale in the Database service 
- Support for allowing name search in entity associations and source associations in the Log Analytics service 
- Support for allowing user to update cloud resource id and OMDS OCID when updating entity in the Log Analytics service 
- Support for passing Search variable values as arguments in the query API in the Log Analytics service 
- Support for returning task status description in listRules API for saved search detection rules in the Log Analytics service 
- Support for adding recall data size and release data size in the Log Analytics service 
- Support for connection status and pool image update in the Secure Desktops service  
- Support for non persistent desktops and boot volume sizing in the Secure Desktops service 
- Support for Video Input in the Secure Desktops service 
- Support for customers to view host correlation ID in compute host API list response in the Core service 
- Support for compartmentIdInSubtree in List APIs in the Management Dashboard service 
- Support smaller firewall and metadata description in the Network Firewall service   

### Breaking Changes 
- Removed support for the Globally Distributed Database ("globallydistributeddatabase") service, use "distributeddatabase" instead

## 65.107.0 - 2026-01-27
### Added 
- Support for message fanout with filtering using Consumer Groups in the Queue service 
- Support for model selection on Agent and RAG/SQL Tool in the OCI Generative AI Agent service 
- Support for new rolling restart option for autonomous databases in the Database service 
- Support for importing external Certificate Authority hierarchies with two new Certificate Authority types in the Certificates service 
- Support for specifying Certificate Authority name and path constraints with new Issuance Rules in the Certificates service 
- Support for Management Appliance in the Oracle Cloud VMware Provisioning service 
- Support for creating and updating load balancer configuration for a cluster in the OpenSearch service  
- Support for more processor families when selecting clusters in the OCI Streaming with Apache Kafka service 
- Support for compute cluster in instance pool and instance configuration in the Compute Service 
- Support for AI Data Platform, Oracle Managed Kubernetes, and Oracle Kubernetes Engine in the Data Intelligence Foundation service 
- Support for exporting backup images to customer Object Storage buckets and for canceling ongoing export operations in the MySQL HeatWave service   

### Breaking Changes 
- The model `UpdateComputeHostRequest` has been renamed to `UpdateComputeHostsRequest`in the Compute service 
- The model `GetComputeHostRequest` has been renamed to `GetComputeHostsRequest`in the Compute service 
- The model `UpdateComputeHostDetails` has been renamed to `UpdateComputeHostsDetails`in the Compute service

## 65.106.1 - 2026-01-20
### Added 
- Support for the Private Service Access (PSA) service 
- Support for ApiKey in the Generative AI service 
- Support for Cohere v2 APIs for Chat, Embed and Rerank endpoints in the Generative AI Inference service 
- Support for new generic chat request parameters in the Generative AI inference service 
- Support for summarized thinking traces in Generative AI inference service 
- Support for importing Transportable Tablespace in the Database service 
- Support for old Execution window to reference the new Execution window in the Database service 
- Support for the PARTIAL_SUCCESS lifecycle state and COMPLETE and FAILED patching state in maintenance run summary in the Database service 
- Support for the CANCELED_BY_OPS lifecycle substate in execution action summary in the Database service 
- Support for adding new scheduled action types for Exadata Fleet Update service (FPPCS) requirement in the Database service 
- Support for skiping datapatch and closed PDBs and applying datapatch options in ExaCS and ExaCC in the Database service 
- Support for updating the wallet for the specified Autonomous AI Database in the Database service 
- Support for database connection bundle and Service
- Owned Certificates in DB Cloud Databases in the Database service 
- Support for AWS KMS in Autonomous Dedicated Database in the Database service 
- Support for Flexible Domain Group Resourcing in the OCI Internet of Things (OCI IoT) service

## 65.106.0 - 2026-01-12
### Added 
- Support for Point-In-Time Recovery (PITR) as iRestore using timestamps in the Database service 
- Support for selecting a maintenance window when enabling dedicated storage on a Resource Pool leader in the Database service 
- Support for pausing and resuming maintenance patching in the Database service 
- Support for providing the OCID of the standby local Autonomous Data Guard (ADG) Resource Pool leader when enabling local ADG on a Resource Pool with dedicated storage in the Database service 
- Support for Security Attributes in the DevOps Deploy service 
- Support for platform configuration soft links with new optional parameters in the Fleet Application Management service 
- Support for Database Console operations in the MySQL HeatWave service   

### Breaking Changes 
- The enum `SortByEnum` was removed from the Budget service 
- The models `GetPullRequestChangeSummaryMetricsRequest`, `ListPullRequestCommitsRequest`, `ListPullRequestFileChangesRequest`, `PullRequestChangeSummaryMetrics`, `PullRequestFileChangeSummary`, and `ResolvePullRequestCommentRequest` were removed from the Devops Deploy service

## 65.105.2 - 2025-12-16
### Added 
- Support for Batch service 
- Support for fetching mapped attributes in the Identity Domains service 
- Support for Oracle Integration Cloud (OIC) resource as a member in the Disaster Recovery service 
- Support for model explorer for model deployments in the Data Science service 
- Support for configuring backend network security groups at cluster level in the Kubernetes Engine service 
- Support for IPv6 for iSCSI volume attachment in the Compute service 
- Support for firmware pinning using host groups in the Compute service 
- Support for creating Access Control Lists (ACLs) for Oracle Integration Cloud (OIC) Design Time in the Integration Cloud service  
- Support for disabling and deleting existing Oracle Process Automation (OPA) instances attached to a Gen3 Integration instance in the Integration Cloud service 
- Support for sending Oracle Integration Cloud (OIC) activity streams to OCI Logging Analytics in the Integration Cloud service 
- Support for enabling disaster recovery of existing instances in the Integration Cloud service

## 65.105.1 - 2025-12-09
### Added 
- Support for listing elastic pool cost savings in the Database service 
- Support for OpenAI GPT-OSS model in the Generative AI Inference service

## 65.105.0 - 2025-11-18
### Added 
- Support for calling Oracle Cloud Infrastructure services in the eu-turin-1 region 
- Support for security attributes in the Bastion service 
- Support for DataGuard Health Status check in the Database service 
- Support for DataGuard creation with AWS in the Database service 
- Support for changing encryption key location to AWS in the Database service 
- Support for registering and unregistering PKCS for AWS in the Database service 
- Support for new service catalog access control on marketplace in the Service Catalog service 
- Support for bring-your-own-certificate in the OpenSearch service 
- Support for AWS KMS integration for DB@AWS in the Database MultiCloud service 
- Support for multi-cloud subscriptions and multi-cloud resource management in the MultiCloud service 
- Support for new GenericChatRequest parameters in the Generative AI Inference service 
- Support for Self-Serve IP Pool API in the Email Delivery service 
- Support for Object Batch Delete in the Object Storage service 
- Support for IPv6 and Reserved IPs in the API Gateway service 
- Support for Zero Trust Packet Routing (ZPR) security attributes in the Data Catalog service 
- Support for pinning the firmware of a Compute GPU Memory Fabric in the Compute service 
- Support for pausing ZeroETL pipelines in the GoldenGate service 
- Support for shared connections for ZeroETL pipelines in the GoldenGate service 
- Support for migrating digital twin instances from non-ingestible to ingestible in the IoT Service  

### Fixed 
- Fixed InvokeRawCommand API by changing response header from "Content-Location" to "Location" in the OCI Internet of Things (OCI IoT) service 
- Fixed UpdateDigitalTwinInstance API by adding missing model id and spec URI properties in the OCI Internet of Things (OCI IoT) service  

### Breaking Changes 
- Support for default retries on the operations of the Service Catalog service 
- The field `ContentLocation` was changed to `Location` in the model `InvokeRawCommandResponse` in the OCI Internet of Things (OCI IoT) service 
- The field `LifecycleState` was changed to `NetworkAnchorLifecycleState` and its type was changed to `NetworkAnchorNetworkAnchorLifecycleStateEnum` in the models `NetworkAnchor` and `NetworkAnchorSummary` in the MultiCloud service 
- The type of field `NetworkAnchorConnectionStatus` has been changed to `NetworkAnchorConnectionStatusEnum` in the model `OciNetworkMetadata` in the MultiCloud service 

## 65.104.1 - 2025-11-10
### Added 
- Support for image lookup by URI in OCI Registry in the Generic Artifacts service 
- Support for allocating limits by partner clouds in the Limits service 
- Support for additional parameters for filtering node pool options in the Kubernetes Engine service 
- Support for configuration governance in provisioning through catalog items in the Fleet Application Management service 
- Support for curated reports in the Fleet Application Management service 
- Support for runbook import and export in the Fleet Application Management service  
- Support for resource inventory with patch details in the Fleet Application Management service 
- Support for multiple capacity bucket configurations in dedicated VM Hosts in the Compute service 
- Support for project flash APIs in the Generative AI service

## 65.104.0 - 2025-11-04
### Added 
- Support for Data Intelligence Foundation service 
- Support for Private Service Access (PSA) service 
- Support for pluggable database snapshots for exadata databases in the Database service 
- Support for backup configurations for globally distributed databases in the Database service 
- Support for fine grained configurations for data guards in globally distributed databases in the Database service 
- Support for Zero trust Packet Routing (ZPR) policy analysis in the Network Monitoring service 
- Support for instance pool pre-termination action in the Compute service   

### Breaking Changes 
- The models `AddPublicIpPoolCapacityDetails`, `AddSubnetIpv6CidrDetails`, `AddVcnCidrDetails`, `AddVcnIpv6CidrDetails`, `AllowedIkeIpSecParameters`, `AllowedPhaseOneParameters`, `AllowedPhaseTwoParameters`, `BgpSessionInfo`, `ByoipAllocatedRangeCollection`, `ByoipAllocatedRangeSummary`, `ByoipRange`, `ByoipRangeCollection`, `ByoipRangeSummary`, `ByoipRangeVcnIpv6AllocationSummary`, `Byoipv6CidrDetails`, `CaptureFilter`, `ChangeByoipRangeCompartmentDetails`, `ChangeCaptureFilterCompartmentDetails`, `ChangeCpeCompartmentDetails`, `ChangeCrossConnectCompartmentDetails`, `ChangeCrossConnectGroupCompartmentDetails`, `ChangeDhcpOptionsCompartmentDetails`, `ChangeDrgCompartmentDetails`, `ChangeInternetGatewayCompartmentDetails`, `ChangeIpSecConnectionCompartmentDetails`, `ChangeLocalPeeringGatewayCompartmentDetails`, `ChangeNatGatewayCompartmentDetails`, `ChangeNetworkSecurityGroupCompartmentDetails`, `ChangePublicIpCompartmentDetails`, `ChangePublicIpPoolCompartmentDetails`, `ChangeRemotePeeringConnectionCompartmentDetails`, `ChangeRouteTableCompartmentDetails`, `ChangeSecurityListCompartmentDetails`, `ChangeServiceGatewayCompartmentDetails`, `ChangeSubnetCompartmentDetails`, `ChangeVcnCompartmentDetails`, `ChangeVirtualCircuitCompartmentDetails`, `ChangeVlanCompartmentDetails`, `ChangeVtapCompartmentDetails`, `CreateByoipRangeDetails`, `CreateCaptureFilterDetails`, `CreateIpSecConnectionTunnelDetails`, `CreateIpSecTunnelBgpSessionDetails`, `CreateIpSecTunnelEncryptionDomainDetails`, `CreateMacsecKey`, `CreateMacsecProperties`, `CreateNatGatewayDetails`, `CreatePublicIpPoolDetails`, `CreateVlanDetails`, `CreateVnicDetails`, `CreateVtapDetails`, `CpeDeviceConfigAnswer`, `CpeDeviceConfigQuestion`, `CpeDeviceInfo`, `CpeDeviceShapeDetail`, `CpeDeviceShapeSummary`, `CrossConnectMappingDetails`, `CrossConnectMappingDetailsCollection`, `DefaultPhaseOneParameters`, `DefaultPhaseTwoParameters`, `DpdConfig`, `DrgAttachmentMatchAllDrgRouteDistributionMatchCriteria`, `DrgRedundancyStatus`, `EncryptionDomainConfig`, `FastConnectProviderServiceKey`, `FlowLogCaptureFilterRuleDetails`, `IpSecConnectionTunnel`, `IpSecConnectionTunnelErrorDetails`, `IpSecConnectionTunnelSharedSecret`, `MacsecKey`, `MacsecProperties`, `ModifyVcnCidrDetails`, `NatGateway`, `PhaseOneConfigDetails`, `PhaseTwoConfigDetails`, `PublicIpPool`, `PublicIpPoolCollection`, `PublicIpPoolSummary`, `RemovePublicIpPoolCapacityDetails`, `RemoveSubnetIpv6CidrDetails`, `RemoveVcnCidrDetails`, `RemoveVcnIpv6CidrDetails`, `TunnelCpeDeviceConfig`, `TunnelPhaseOneDetails`, `TunnelPhaseTwoDetails`, `TunnelRouteSummary`, `TunnelSecurityAssociationSummary`, `UpdateByoipRangeDetails`, `UpdateCaptureFilterDetails`, `UpdateIpSecConnectionTunnelDetails`, `UpdateIpSecConnectionTunnelEncryptionDomainDetails`, `UpdateIpSecConnectionTunnelSharedSecretDetails`, `UpdateIpSecTunnelBgpSessionDetails`, `UpdateMacsecKey`, `UpdateMacsecProperties`, `UpdateNatGatewayDetails`, `UpdatePublicIpPoolDetails`, `UpdateTunnelCpeDeviceConfigDetails`, `UpdateVlanDetails`, `UpdateVtapDetails`, `VcnDnsResolverAssociation`, `Vlan`, `Vtap`, and `VtapCaptureFilterRuleDetails` have been removed in the Network Monitoring service 
- The field `CpeDeviceShapeId` was removed from the models `Cpe` and `UpdateCpeDetails` 
-  The fields `DefinedTags`, `FreeformTags`, `CustomerReferenceName` and `MacsecProperties` were removed from the model `CreateCrossConnectDetails` in the Network Monitoring service 
- The field `DomainNameType` was removed from the model `CreateDhcpDetails` in the Network Monitoring service 
- The field `RouteTableId` was removed from the models `CreateDrgAttachmentDetails`, `UpdateLocalPeeringGatewayDetails`, `ServiceGateway`, `DrgAttachment`, `InternetGateway`, `CreateLocalPeeringGatewayDetails` and `CreateInternetGatewayDetails` in the Network Monitoring service 
- The fields `StaticRoutes`, `CpeLocalIdentifier`, `TunnelConfiguration` and `TunnelCount` were removed from the model `CreateIpSecConnectionDetails` in the Network Monitoring service 
- The fields `Ipv6CidrBlocks` and  `ProhibitInternetIngress` were removed from the model `CreateSubnetDetails` in the Network Monitoring service 
- The field `Ipv6PrivateCidrBlocks`, `CidrBlocks`, `IsOracleGuaAllocationEnabled`, and `Byoipv6CidrDetails` were removed from the model `CreateVcnDetails` in the Network Monitoring service 
- The fields `DefinedTags`, `FreeformTags`, `CustomerReferenceName`, `MacsecProperties`, `OciPhysicalDeviceName` and `OciLogicalDeviceName` were removed from the models `CrossConnectGroup` and `CrossConnect` in the Network Monitoring service 
- The fields `CustomerBgpPeeringIpv6` and `OracleBgpPeeringIpv6` were removed from the model `CrossConnectMapping` in the Network Monitoring service 
- The field `DomainNameType` was removed from the model `DhcpOptions` in the Network Monitoring service 
- The fields `CustomerAsnManagement`, `ProviderServiceKeyManagement`, `BandwithShapeManagement`, and `RequiredTotalCrossConnects` were removed from the model `FastConnectProviderService` in the Network Monitoring service 
- The field `Description` was removed from the model `IngressSecurityRule` in the Network Monitoring service 
- The fields `PeerId`, `PeerAdvertisedCidr`, `PeerAdvertisedCidrDetails`, and `RouteTableId` were removed from the model `LocalPeeringGateway` in the Network Monitoring service 
- The field `VlanId` was removed from the model `PrivateIp` in the Network Monitoring service 
- The fields `AssignedEntityId`, `AssignedEntityType`, and `PublicIpPoolId` were removed from the model `PublicIp` in the Network Monitoring service 
- The fields `FreeformTags` and `DefinedTags` were removed from the models `RemotePeeringConnection` and `UpdateRemotePeeringConnectionDetails` in the Network Monitoring service 
- The fields `Description` and `RouteType` were removed from the model `RouteRule` in the Network Monitoring service 
- The fields `ProhibitInternetIngress` and `AvailabilityDomain` were removed from the model `Subnet` in the Network Monitoring service 
- The fields `DefinedTags`, `FreeformTags`, `CustomerReferenceName` and `MacsecProperties` were removed from the models `UpdateCrossConnectDetails` and `UpdateCrossConnectGroupDetails` in the Network Monitoring service 
- The fields `CpeLocalIdentifier`, `CpeLocalIdentifierType`, and `StaticRoutes` were removed from the model `UpdateIpSecConnectionDetails` in the Network Monitoring service 
- The fields `RoutingPolicy`, `BgpAdminState`, `IsBfdEnabled`, and `CustomerBgpAsn` were removed from the model `UpdateVirtualCircuitDetails` and `VirtualCircuit` in the Network Monitoring service 
- The field `VcnRouteType` was removed from the models `VcnDrgAttachmentNetworkCreateDetails`, `VcnDrgAttachmentNetworkDetails` and `VcnDrgAttachmentNetworkUpdateDetails` in the Network Monitoring service 
- The fields `CidrBlocks`, `Byoipv6CidrBlocks`, and `Ipv6PrivateCidrBlocks` were removed from the model `Vcn` in the Network Monitoring service 
- The fields `VlanId` and `SubnetId` were removed from the model `Vnic` in the Network Monitoring service

## 65.103.0 - 2025-10-28
### Added 
- Support for calling Oracle Cloud Infrastructure services in the eu-madrid-3 region 
- Support for Zero Trust Packet Routing (ZPR) security attributes for mount targets in the File Storage service 
- Support for Object Storage bi-directional sync in the File Storage with Lustre service 
- Support for renaming autonomous databases in the Database service 
- Support for vanity connection urls and vanity url details when updating autonomous databases in the Database service 
- Support for Apple as a social Identity Domains Provider (IDP) in the Identity Domains service 
- Support for APEX cloud integrations in the Database Tools service 
- Support for automatic disaster recovery based on database events in the Disaster Recovery service  
- Support for providing non-translation words in the AI Language service   
- Support for new mode for detecting PII entities in the AI Language service 
- Support for online conversion of IPv4 load balancer to dual stack IPv4 and IPv6 load balancer in the Load Balancer service 
- Support for compute hosts in subtree when listing compute hosts in the Compute service 
- Support for additional parameters when creating IPv4 Flex CIDR in the Networking service 
- Support for additional parameters when creating subnet with multiple CIDR blocks in the Networking service   

### Breaking Changes 
- The field `ComputeType` was removed in the models `CreateEndpointDetails`,`EndpointSummary`, and `Endpoint` in the AI Language service

## 65.102.1 - 2025-10-21
### Added 
- Support for LDAP schema version RFC2307bis when creating and updating mount targets in the File Storage service 
- Support for Helm Critical Resource Protection (HCRP) in the DevOps Deploy service 
- Support for parameterized pipelines in the Data Science service 
- Support for Zero Trust Packet Routing (ZPR) security attributes in the Streaming service 
- Support for configurable version upgrade policies in the MySQL HeatWave service 
- Support for 26ai version in the Exadata Fleet Update service

## 65.102.0 - 2025-10-07
### Added 
- Support for OCI Internet of Things (OCI IoT) service  
- Support for Zero Trust Packet Routing (ZPR) security attributes in the Resource Manager service 
- Support for Zero Trust Packet Routing (ZPR) security attributes in the Streaming service 
- Support for Zero Trust Packet Routing (ZPR) security attributes in the MySQL HeatWave service 
- Support for Zero Trust Packet Routing (ZPR) security attributes in the GoldenGate service 
- Support for Zero Trust Packet Routing (ZPR) security attributes in the OCI Cache service 
- Support for Zero Trust Packet Routing (ZPR) security attributes in the Database Tools service 
- Support for Zero Trust Packet Routing (ZPR) security attributes in the OpenSearch service 
- Support for Zero Trust Packet Routing (ZPR) security attributes in the Functions service 
- Support for Zero Trust Packet Routing (ZPR) security attributes in the Integration Cloud service 
- Support for data guards to convert standby database types in the Database service  
- Support for Network Security Groups (NSGs) when creating clusters in the OpenSearch service 
- Support for specifying compartment id when listing cluster shapes in the OpenSearch service 
- Support for additional parameters when listing add-on options in the Kubernetes Engine service  
- Support for dynamic resource VMs in the Compute service 
- Support for adding and removing subscriptions for resources in the GoldenGate service 
- Support for additional parameters when creating and updating deployments in the GoldenGate service 
- Support for additional parameters when creating and updating connections in the GoldenGate service 
- Support for new connection type for database resources in the AI Data Platform service 
- Support for resource principal authentication for OCI streaming connections in the GoldenGate service 
- Support for new technology type for Kafka connections in the GoldenGate service   

### Breaking Changes 
- The mandatory field `CompartmentId` was added to the model `ListOpensearchClusterShapesRequest` in the OpenSearch service 
- The field `Size` was made mandatory in the model `CreateVirtualNodePoolDetails` in the Kubernetes Engine service 

## 65.101.1 - 2025-09-30
### Added 
- Support for private endpoints for dedicated AI clusters in the Generative AI service 
- Support for Customer Managed Encryption Keys for Google Cloud Platform (CMEK for GCP) for autonomous databases in the Database service 
- Support for datastore management for standard shapes in the Oracle Cloud VMware Provisioning service 
- Support for audio and video inputs for Gemini models in the Generative AI Inference service 
- Support for applying exadata VM OS updates and exadata stack updates to collections of ExaDB-Dedicated and ExaDB-C@C VM clusters in the Fleet Update service 
- Support for enabling IPv6 dual stack endpoints in the application environments in the Fusion Applications service 
- Support for long-running functions (up to 60 minutes) in detached mode in the Functions service 
- Support for response destinations (Streaming, Queueing, and Notifications service) on functions create and update operations in the Functions service  
- Support for enabling AI enterprise on the instance when creating and updating instances in the Compute service

## 65.101.0 - 2025-09-23
### Added 
- Support for calling Oracle Cloud Infrastructure services in the me-ibri-1 region 
- Support for Resource Analytics service 
- Support for Oracle MultiCloud service  
- Support for standalone Java Development Kit (JDK) scanning and usage tracking using shared external volumes in the Java Management service 
- Support for enhanced Java library detection and Software Bill of Materials (SBOM) generation in the Java Management Service 
- Support for dynamic Java library scanning in the Java Management service 
- Support for vulnerability scanning using Application Dependency Management (ADM) and confidence level scoring in the Java Management service 
- Support for Java runtime discovery and tracking in Kubernetes environments in the Java Management service 
- Support for detecting, installing, and reporting Oracle Enterprise Performance Pack releases in the Java Management service 
- Support for task scheduling for scans and lifecycle operations in the Java Management service 
- Support for capturing and displaying managed instance IP addresses and hostnames in the Java Management service 
- Support for selecting multiple applications and target Java Development Kits (JDKs) during Java migration analysis in the Java Management service 
- Support for subscription acknowledgment in the Java Management service 
- Support for analyzing application artifacts in the Java Management service 
- Support for querying work requests independently from fleets in applications in the Java Management service  
- Support for custom report generation with advanced filters in the Java Management service 
- Support for configuring exascale storage on dedicated infrastructure (Exacs) in the Database service  
- Support for listing marketplace metadata public keys in the Marketplace service 
- Support for external attested metadata creation in the Marketplace service 
- Support for discovery endpoint for shared clusters in the OCI Cache service     

### Breaking Changes 
- The type of `PricingTypes` has been changed from `ListingSummaryPricingTypesEnum` to `PricingTypeEnumEnum` in the model `ListingSummary` in the marketplace service

## 65.100.1 - 2025-09-16
### Added 
- Support for AI Data Platform service 
- Support for creating refreshable metadata clones of autonomous databases in the Database service 
- Support for Oracle Base Database for multicloud partners in the Database service

## 65.100.0 - 2025-09-09
### Added 
- Support for resource locking in the Email Delivery service 
- Support for setting backup retention policies while creating and updating autonomous container databases in the Database service 
- Support for deleting associated long term backups while deleting the autonomous databases in the Database service 
- Support for listing autonomous database backups by backup destination id and infrastructure type in the Database service 
- Support for listing autonomous database backups by key store id and infrastructure type in the Database service 
- Support for undeleting autonomous databases on public cloud and Cloud at Customer in the Database service 
- Support for additional database edition query parameters in the Database service    

### Breaking Changes 
- Enum value `ListDbSystemStoragePerformancesDatabaseEditionEnterpriseEditionHighPerformance` was renamed to `ListDbSystemStoragePerformancesDatabaseEditionEnterpriseEditionExtremePerformance` in the Database service

## 65.99.2 - 2025-09-02
### Added 
- Support for key management integration for Google Cloud Platform (GCP) in the Database Multicloud service 
- Support for autoscale database storage vault in the Database service 
- Support for creating Data Guards and moving encrypted keys to Google Cloud Provider in the Database service 
- Support for validating backup for the backup in the HeatWave service 
- Support for additional detector types, recipes and rules in the Cloud Guard service 
- Support for internal DAC shapes in the the Generative AI service

## 65.99.1 - 2025-08-26
### Added 
- Support for OCI Streaming with Apache Kafka (OCI Managed Kafka) service
- Support for Oracle 19C databases on exascale infrastructure in the Database Service 
- Support for VM.Standard.x86 shape for base databases in the Database Service 
- Support for disaster recovery for MySQL database systems in the Disaster Recovery Service 
- Support for additional languages using whisper model in the AI Speech Service 
- Support for additional host count properties in the GPU memory fabric resource in the Compute Service 
- Support for additional parameters on deployment create and update operations in the GoldenGate Service

## 65.99.0 - 2025-08-19
### Added 
- Support for calling Oracle Cloud Infrastructure services in the eu-budapest-1 region 
- Support for pluggable database snapshot for Oracle Exadata Database Service 
- Support for new GenericChatRequest parameters in Generative AI inference service 
- Support for Flexible CIDR for secondary IPs on a VNIC for Virtual Cloud Network Service   

### Breaking Changes 
- Removed deprecated service Anomaly Detection 
- Removed deprecated service Data Transfer Service 
- Removed deprecated service OS Management Service 
- Removed deprecated service Service Mesh

## 65.98.0 - 2025-08-12
### Added 
- Support for calling Oracle Cloud Infrastructure services in the us-newark-1 region 
- Support for OCI Cache Config Sets in the Redis service 
- Support for Oracle Linux 8 in Devops Build Stage in the Build service 
- Support for Distributed Training V2 (DTv2) in the Data Science service 
- Support for stream video processing in the AI Vision service 
- Support for specifying compute cluster and placement constraints when launching instances in the Compute service 
- Support for SCIM query to allow advanced filtering across various columns in the List Finding Analytics operation in the Data Safe service 
- Support for Target Database Group in the Data Safe service 
- Support for adding additional contact to CMOS SR in the Cloud Incident Management service 
- Support for attachment uploads in the Cloud Incident Management service 
- Support for Amazon Kinesis endpoints in the Golden Gate service 
- Support for Azure Data Lake Storage azureAuthorityHost in the Golden Gate service   

### Breaking Changes 
- The models `GenericArtifactLocationDetails`, `GenericArtifacts`, `ObjectStorageGenericArtifactLocationDetails`, `StageOutput`, `TestReportOutput` were removed from the Build service 
- The enum model `LifecycleStateEnum` was renamed to `OnPremConnectorLifecycleStateEnum` in the Data Safe service 
- The enum model `ListOnPremConnectorsOnPremConnectorLifecycleStateEnum` was renamed to `ListOnPremConnectorsLifecycleStateEnum` in the Data Safe service 
- The enum values `schemaName` and `tableName` removed from model `ListMaskingPolicyReferentialRelationsSortByEnum` in the Data Safe service 
- The field `OpcRetryToken` was removed from the model `CancelWorkRequestRequest` in the Data Safe service 
- The field `ComputeHostgroupId` was removed from the models `launchIntanceDetails`, `Instance`, and `LicensingConfig` in the Compute service 
- The model `SubscriptionInfo` was removed from the the Cloud Incident Management service

## 65.97.1 - 2025-08-05
### Added 
- Support for the Oracle Multicloud Hub service 
- Support for raw request API to support http emails with attachments in the Email Delivery service 
- Support for language auto-detection for Whisper Model in the AI Speech service 
- Support for prompting and custom prompts for Whisper Model in the AI Speech service

## 65.97.0 - 2025-07-29
### Added 
- Support for the APIP Platform service 
- Support for resource locking for all resources in the API Gateway service 
- Support for optional parameters in the import and export dashboard APIs in the Management Dashboard service 
- Support for agent configurations and MACS extension configurations in the Application Performance Monitoring service 
- Support for specifying replication configuration when creating or updating a secret in the Vault service 
- Support for CPU architecture agnostic configurations in the PostgreSQL service 
- Support for creating, deploying, cloning, getting, listing, activating and deactivating model groups in the Data Science service 
- Support for creating, updating, getting, listing and deleting model group version history in the Data Science service 
- Support for uploading and downloading model group artifacts in the Data Science service 
- Support for listing the state of the deployed models associated with a model group in the Data Science service 
- Support for updating model group deployments in the Data Science service 
- Support for burstable shapes in data science notebooks, machine learning jobs and machine learning pipelines in the Data Science service 
- Support for multilingual text to speech for 8 more languages in the AI Speech service    

### Breaking Changes 
- The field `LanguageCode` was changed from type `VoiceSummaryLanguageCodeEnum` to `*string` in the model `VoiceSummary` in the AI Speech service

## 65.96.0 - 2025-07-22
### Added 
- Support for calling Oracle Cloud Infrastructure services in the `ap-batam-1` region 
- Support for updating autonomous databases with schedule DB version upgrade in the Database service 
- Support for new OKV Endpoint group parameter for Autonomous Container Database operations in the Database service 
- Support for specifying tags in backup databases and standby databases in the Database service 
- Support for cloud database systems and improved system monitoring in the Database Management service 
- Support for stack, image, lead generation, and service listing types in the Marketplace service 
- Support for adding custom metric-based policies in the Autoscaling service 
- Support for Named Credentials in the Management Agent service 
- Support for multilingual capability, user configured Agent-As-A-Tool, data ingestion of documents, and sequentially executed steps in the Generative AI Agent service 
- Support for IAM authentication in the Cache service    

### Breaking Changes 
- The model HttpEndpointAuthConfig was changed from type interface to type struct in the Generative AI Agent service 
- The field `HttpEndpointAuthConfig` was changed to type `*HttpEndpointAuthConfig` in the model `HttpEndpointToolConfig` in the Generative AI Agent service 
- The models `HttpEndpointDelegatedBearerAuthConfig` and `HttpEndpointOciResourcePrincipalAuthConfig` were removed in the Generative AI Agent service 
- The models `AttachmentSummary`, `Attachment`, `BuyerInformation`, `CreateAttachmentDetails`, `CreateOfferDetails`, `CreateOfferRequest`, `DeleteOfferRequest`, `ListAttachmentsRequest`, `ListOffersRequest`, `AttachmentClient`, `OfferClient`, `OfferCollection`, `OfferInternalDetail`, `OfferSummary`, `Offer`, `Pricing`, `ResourceBundle`, `SellerInformation`, and `UpdateOfferDetails` were removed in the Marketplace service 
- The AI Anomaly Detection service has reached End-of-life

## 65.95.2 - 2025-07-15
### Added 
- Support for calling Oracle Cloud Infrastructure services in the ap-delhi-1 region

## 65.95.1 - 2025-07-08
### Added 
- Support for insight of Autonomous Database on Exadata Cloud@Customer (ADB on ExaC@C) in the Operations Insights service 
- Support for Spanish and Portuguese language recognition with Azure-backed Optical Character Recognition (OCR) in the AI Document service 
- Support for UK, Australian, and Canadian address and tax form recognition in the AI Document service 
- Support for Personal-to-Corporate conversation check in the OSP Gateway service

## 65.95.0 - 2025-07-01
### Added 
- Support for calling Oracle Cloud Infrastructure services in the us-ashburn-2 region 
- Support for the Database MultiCloud service 
- Support for System Tags in the Database service 
- Support for PKCS11 Library Integration for Azure Key Store in the Database service 
- Support for changing subscription ID and the opc-dry-run parameter in the Database service 
- Support for listing all members of an Elastic Resource Pool for a provided Elastic Resource Pool leader in the Database service 
- Support for managing scheduled queries in the Application Performance Monitoring service 
- Support for Bring Your Own Key (BYOK) in the MySQL Heatwave service 
- Support for customer-initiated collection of diagnostic information in the Database Migration service    

### Breaking Changes 
- The type of field `State` has been changed from *String to `AutoActivateStatusStateEnum` in the models `AutoActivateToggleStatus` and `AutoActivateStatus` in the Application Performance Monitoring service

## 65.94.0 - 2025-06-24
### Added 
- Support for database backups to Amazon S3 as default option for all databases running on Exa@AWS in the Database service 
- Support for customer-managed encryption keys in hosted environments in the NoSQL Database service 
- Support for upgrading a fleet of Grid Infrastructure and Databases to 23ai for ExaCS and ExaCC in the Exadata Fleet Update service 
- Support for Bring Your Own IPv6 (BYOIPv6) in the Load Balancer service

## 65.93.2 - 2025-06-17
### Added 
- Support for node cycling (reboot/replaceBootVolume) for worker nodes in the Kubernetes Engine service 
- Support for the WebLogic Management service 
- Support for the Privileged API Access Control service 
- Support for Role Based Access Control List in the OCI Cache service 
- Support for integrating native Redis authentication with OCI Identity/IAM in the OCI Cache service 
- Support for Command String in Runcommand API in the Instance Agent service 
- Support for new fields capacitySummary and computeBareMetalHostId in the API response when fetching Dedicated Virtual Machine Hosts in the Compute service

## 65.93.1 - 2025-06-10
### Added 
- Support for performing an explicit Data Guard pre-check by setting new optional dry-run parameter when creating a database in the Database service

## 65.93.0 - 2025-06-03
### Added 
- Support for creating auto Autonomous Container Database backups in a remote region in the Database service 
- Support for creating new Autonomous Container Databases from a backup in the remote region in the Database service 
- Support for input/output token usage information in the Generative AI Agent service 
- Support for standby connection in the Database Management service 
- Support for additional metrics, including replication metrics, in the Database Management service 
- Support for replication dashboard in the Database Management service 
- Support for soft-deleting backups in the HeatWave service 
- Support for additional connections types for Oracle Rest Data Services (ORDS), Apache Iceberg, and IBM Db2 for i in the Golden Gate service    

### Breaking Changes 
- Type of field `PatchModel` was changed to `CreateAutonomousContainerDatabaseDetailsPatchModelEnum` in the model `createAutonomousContainerDatabaseDetails` in the Database service 
- Type of field `ServiceLevelAgreementType` was changed to `CreateAutonomousContainerDatabaseDetailsServiceLevelAgreementTypeEnum` in the model `createAutonomousContainerDatabaseDetails` in the Database service 
- Type of field `ProtectionMode` was changed to `CreateAutonomousContainerDatabaseDetailsProtectionModeEnum` in the model `CreateAutonomousContainerDatabaseDetails` in the Database service 
- Type of field `VersionPreference` was changed to `CreateAutonomousContainerDatabaseDetailsVersionPreferenceEnum` in the model `createAutonomousContainerDatabaseDetails` in the Database service 
- Type of field `DistributionAffinity` was changed to `CreateAutonomousContainerDatabaseBaseDistributionAffinityEnum` in the model `createAutonomousContainerDatabaseDetails` in the Database service 
- Type of field `NetServicesArchitecture` was changed to `CreateAutonomousContainerDatabaseBaseNetServicesArchitectureEnum` in the model `createAutonomousContainerDatabaseDetails` in the Database service 
- Type of field `CreateAutonomousContainerDatabaseDetails` was changed to `CreateAutonomousContainerDatabaseBase` in the model `createAutonomousContainerDatabaseRequest` in the Database service 
- Field `Username` was made mandatory in request model `CreateSnowflakeConnectionDetails` in the Golden Gate service

## 65.92.0 - 2025-05-27
### Added 
- Support for List and Get APIs for out-of-box management dashboard resources in Management Dashboard service 
- Support for REST option in HeatWave MySQL service 
- Support for warnings in list-application-dependency-vulnerability response for vulnerability audits in Adm service 
- Support for HostGroups in Compute service 
- Support for ENTERPRISE_EDITION_DEVELOPER enum in Db System Launch and Create DB external backup commands in Database service 
- Support for databaseEditionQueryParam in dbSystemInitialStorageSizes, dbSystemStoragePerformance, quotaDefinitions, and internalQuotaDefinitions in Database service 
- Support for EmissionType parameter in UsageCarbonEmissionSummary and EmissionCalculationMethod, EmissionType, Granularity parameters in UsageCarbonEmissionsReportQuery in Usage Api service 
- Support for querying capacity report under BDSs tenancy in Big Data service 
- Support for installing Dataplane Software and python packages updates in Big Data service 
- Support for triggering a dry run with OS patch in Big Data service 
- Support for NAT on firewall feature in Network Firewall service 
- Support for Predictable OIDC Discovery in OKE service 
- Support for SQL monitor creation and updation in Application Performance Monitoring Synthetic service 
- Support for FTP monitor creation and updation in Application Performance Monitoring Synthetic service 
- Support for Demand signal feature in OCI Capacity Management service 
- Support for Targeted Launch in Launch Instance API service    

### Breaking Changes 
- The values for `ATTACHING` and `DETACHING` were removed from the enum models `LifecycleStateEnum`, `ListNetworkFirewallPoliciesLifecycleStateEnum`, and `ListNetworkFirewallsLifecycleStateEnum` in the Network Firewall service

## 65.91.1 - 2025-05-20
### Added 
- Support for the Globally Distributed Database service 
- Support for listing the available upgrades (OS & GI) for VirtualMachine DB systems in the Database service 
- Support for running dry-run operations in the Database service 
- Support for Network Security Groups in MySQL HeatWave service

## 65.91.0 - 2025-05-13
### Added 
- Support for the Model Deployment service 
- Support for enabling and monitoring Pluggable Databases(PDB) in the Database Management service 
- Support for additional unit shapes in AI clusters in the Generative AI service 
- Support for node search details and node shape details on create and update cluster operations in the OpenSearch service   

### Breaking Changes 
- The operations `DisableExternalMysqlAssociatedService` and `EnableExternalMysqlAssociatedService` were removed from the model `ManagedMySqlDatabasesClient` in the Database Management service 
- The property `LifecycleState` was renamed to `State` and it's type changed to `ExadataInfrastructureLifecycleStateValuesStateEnum` in the model `ExadataInfrastructureLifecycleStateValues` in the Database Management service 
- The models `DisableExternalMysqlAssociatedServiceDetails`, `EnableExternalMysqlAssociatedServiceDetails`, `DisableExternalMysqlAssociatedServiceRequest`, `EnableExternalMysqlAssociatedServiceRequest`, `DisableExternalMysqlAssociatedServiceResponse`, `EnableExternalMysqlAssociatedServiceResponse`,  and `ExternalMysqlAssociatedServiceNameEnum` were removed in the Database Management service

## 65.90.0 - 2025-05-06
### Added 
- Support for dry run while creating cloud exadata Infrastructure and VM clusters in the Database service 
- Support for filters to get latest versions on list system versions API in the Database service 
- Support for generic fleets without fleet type in the Fleet Application Management service 
- Support for creating resources and changing compartment in the Fleet Application Management service 
- Support for infrastructure management via provisioning with terraform based catalog items and deployments in the Fleet Application Management service 
- Support for platform configuration metadata management in the Fleet Application Management service 
- Support for managing runbook versions in the Fleet Application Management service 
- Support for provisioning runbooks in the Fleet Application Management service 
- Support for resource inventory in the Fleet Application Management service  
- Support for changing compartment for fleets, platforms configurations, properties, patches, runbooks and task resources in the Fleet Application Management service 
- Support for new migration phase in the Database migration service   

### Breaking Changes 
- The fields `ApplicationType`, `FleetType`, `GroupType`, `RuleSelectionCriteria`, and `ResourceSelectionType` have been removed from the models `CreateFleetDetails`, `Fleet`, `CreateFleetDetails` in the Fleet Application Management service 
- The type of `ActionGroup` has been changed from `struct` to `interface`, and all existing fields have been removed except for `DisplayName` in the Fleet Application Management service 
- The type of `ActionGroupDetails` has been changed from `struct` to `interface`, and all fields have been replaced with getter methods in the Fleet Application Management service 
- The field `TenancyId` has been removed from the model `AssociatedSchedulerDefinition` in the Fleet Application Management service 
- The models `LifeCycleActionGroupTypeEnum` and `MaintenanceWindowTypeEnum` have been removed in the Fleet Application Management service 
- The fields `MaintenanceWindowType` and `TaskInitiationCutoff` have been removed from the models `MaintenanceWindow` and `CreateMaintenanceWindowDetails` in the Fleet Application Management service 
- The fields `Associations` and `RunbookRelevance` have been removed from the models `CreateRunbookDetails` and `Runbook` in the Fleet Application Management service 
- The field `PatchType` has been removed from the models `CompliancePolicyRule` and `CompliancePolicyRuleSummary` in the Fleet Application Management service 
- The fields `Condition` and `RunOn` have been removed from the model `ComponentProperties` in the Fleet Application Management service 
- The fields `PatchType` and `CompartmentId` have been removed from the model `CreateCompliancePolicyRuleDetails` in the Fleet Application Management service 
- The field `Compartmentid` has been removed from the models `CreateFleetCredentialDetails`, `CreateFleetPropertyDetails`, `ListScheduledFleetsRequest`, `ListFleetPropertiesRequest, `ListFleetCredentialsRequest`, `UpdatePatchDetails` in the Fleet Application Management service 
- The field `ActivityInitiationCutOff` has been removed from the model `CreateSchedulerDefinitionDetails` in the Fleet Application Management service 
- The field `ApplicationType` has been removed from the models `FleetResource` and `FleetResourceSummary` in the Fleet Application Management service 
- The field `FleetType` has been removed from the model `FleetSummary` in the Fleet Application Management service 
- The field `Content` has been removed from the model `GenericArtifact` in the Fleet Application Management service 
- The field `Id` has been removed from the model `OperationRunbook` in the Fleet Application Management service 
- The field `OnUpcomingSchedule` has been removed from the model `Preferences` in the Fleet Application Management service 
- The field `Substate` has been removed from the model `ListSchedulerJobsRequest` in the Fleet Application Management service 
- The field `AssociatedType` has been removed from the model `Task` in the Fleet Application Management service

## 65.89.3 - 2025-04-29
### Added 
- Support for custom headers for model retirement in the Generative AI service 
- Support for usage statistics in the responses of Cohere chat and embed APIs in the Generative AI service 
- Support for custom prechecks in disaster recovery plans in the Disaster Recovery service 
- Support for retention of automatic backups in the database system deletion policy in the HeatWave service 
- Support for updating compartment of schedules in the Resource Scheduler service 
- Support for listing schedules by resource identifier in the Resource Scheduler service 
- Support for custom parameters when creating schedules in the Resource Scheduler service

## 65.89.2 - 2025-04-22
### Added 
- Support for patch management in the Database Lifecycle Management service 
- Support for restricting public network access to service instances in the Visual Builder service 
- Support for iSCSI-3 persistent reservations on block volume in the Core services (Networking, Compute, Block Volume)

## 65.89.1 - 2025-04-15
### Added 
- Support for applying guardrails, enabling content moderation and detection of Prompt Injection and Personally Identifiable Information (PII) in the Generative AI Inference service 
- Support for providing customer contacts for operational notifications in the Database service

## 65.89.0 - 2025-04-08
### Added 
- Support for connector source and targets with private endpoints in the Resource Scheduler service 
- Support for Cross Region Replication(XRR) for external key managers in the Key Management service 
- Support for dry run of function invocation in the Functions service 
- Support for collecting diagnostics for ZeroETL pipelines in the GoldenGate service 
- Support for adding, removing and switchover to local peers of deployment in different availability and fault domains within in the same region in the GoldenGate service 
- Support for creating standby deployments in the GoldenGate service   

### Breaking Changes 
- The type of properties `Tasks`, `Target`, and `Source` were changed to `TaskDetailsResponse`, `TargetDetailsResponse`, and `SourceDetailsResponse` respectively in the model `ServiceConnector` in the Resource Scheduler service

## 65.88.1 - 2025-04-01
### Added 
- Support for the Lustre File service 
- Support for machine learning applications in the Data Science service 
- Support for action endpoints to export and import configurations in the Application Performance Monitoring service 
- Support for ECPU (Elastic Compute Unit) compute model based warehouses in the Operations insights service 
- Support for parsing encrypted pkcs8 format key

## 65.88.0 - 2025-03-25
### Added 
- Support for agent platforms and Retrieval Augmented Generation (RAG) agents in the Generative AI Agent service 
- Support for knowledge based metadata summaries in the Generative AI Agent service 
- Support for create and update operations on onboard configurations in the Stack Monitoring service 
- Support for automatic activation of the management agents on compute instance launch in the Stack Monitoring service 
- Support for importing collectd resources in the Stack Monitoring service 
- Support for updating the handler configurations for collected resources in Stack Monitoring service 
- Support for monitored resource types based on source type and resource category in the Stack Monitoring service 
- Support for adding tags in maintenance windows in the Stack Monitoring service 
- Support for host API feature in the Compute service   

### Breaking Changes 
- The type of property `SizeInBytes` was changed from `*int` to `*int64` in the model `KnowledgeBaseStatistics` in the Generative AI Agent service

## 65.87.0 - 2025-03-18
### Added 
- Support for Managed Services for Mac service 
- Support for scheduling customer-initiated backups in the GoldenGate service 
- Support for GPU memory clusters and fabrics in the Compute service 
- Support for creating and updating AWS EC2 and EBS assets in the Cloud Bridge service 
- Support for listing AWS regions available for discovery and migration in the Cloud Bridge service    

### Breaking Changes 
- The properties `IpAnycastId` and `MonitorIp` were removed from the models `UpdateByoipRangeDetails` and `CreateByoipRangeDetails` in the Core service 
- The property `Plugin` and `Etag` were removed from the model `UpdatePluginResponse` in the Cloud Bridge service 
- The mandatory property `Data` was added to the request model `ImportInventoryViaAssetsDetails` in the Cloud Bridge service 
- The properties `Compute`, `Vm`, `VmwareVm`, and `VmwareVCenter` were made mandatory in the request model `CreateVmwareVmAssetDetails` in the Cloud Bridge service

## 65.86.0 - 2025-03-11
### Added 
- Support for pipelines in the OpenSearch service 
- Support for uploading and downloading the model metadata artifacts in the Data Science service 
- Support for model references via native API in the Data Science service 
- Support for scheduling cross-region database backups in the HeatWave service 
- Support for specifying backup retention days for manual cross-region backups in the HeatWave service 
- Support for IPv6 addresses for dedicated infrastructure in the Database service 
- Support for NewDev edition for the development community in the Database service 
- Support for grouping sensitive types across the tenancies and reuse of groups in the discovery workflow in the Data Safe service 
- Support for generating custom assessment reports in the Data Safe service     

### Breaking Changes 
- The properties `MaxMemoryGB`, `MaxOcpuCount`, `MinMemoryGB`, `MinOcpuCount` were removed from the models `CreateOpensearchClusterPipelineDetails`, `OpensearchClusterPipeline`, `OpensearchClusterPipelineSummary`, and `UpdateOpensearchClusterPipelineDetails` in the OpenSearch service 
- The property `SystemTags` was removed from the model `CreateOpensearchClusterPipelineDetails` in the OpenSearch service 
- The models `OpensearchPipelineValidationResponse`, `ValidateOpensearchPipelineDetails`, and `PipelineValidationErrorDetails` were removed in the OpenSearch service

## 65.85.0 - 2025-03-04
### Added 
- Support for user quotas on file system resources in the File Storage service 
- Support for long term retention backups in the Autonomous Recovery service 
- Support for Cross Region Replication(CRR) in the PostgreSQL service 
- Support for subscriptions and cluster placement groups on exascale infrastructure in the Database service 
- Support for multiple standby databases for autonomous dataguard associations in the Database service 
- Support for major version upgrade of clusters in the OpenSearch service 
- Support for Customer Service Identifier(CSI) number in list assigned subscriptions response in the Organizations service    

### Breaking Changes 
- The property `OpcWorkRequestId` was removed from the model `CreateSubscriptionMappingResponse` in the Organizations service

## 65.84.0 - 2025-02-25
### Added 
- Support for Database Lifecycle Management service 
- Support for Valkey cluster creation and Valkey migration in the OCI Cache service 
- Support for Dataflow Steps and Storage Mounts in Pipelines in the Data Science service 
- Support for Bring Your Own DKIM Keys in the Email Delivery service 
- Support for OpenId Connect Multi Authentication command in the OCI Kubernetes Engine service 
- Support for security attributes for Load Balancer resource in the Load Balancer service 
- Support for reservation of private IP addresses in the Networking service 
- Support for additional configuration parameters in the HeatWave service 
- Support for private and 3rd party software repositories, and rebooting of instances in the OS Management service   

### Breaking Changes 
- The property `ZprTags` was removed from models `UpdateLoadBalancerDetails`, `CreateLoadBalancerDetails` and `LoadBalancer` in the Load Balancer service 
- The models `CreateContainerCommandHealthCheckDetails` and `ContainerCommandHealthCheck` were removed in the Container Instances service 
- The enum member `Command` was removed from the enum `ContainerHealthCheckType` in the Container Instances service 
- The field `VnicId` was made non-mandatory in the response model `Ipv6` in the Compute Service

## 65.83.2 - 2025-02-18
### Added 
- Support for Customer Onboarding Success(COS) in the Java Management service 
- Support for filtering performance tuning analysis results in the Java Management service 
- Support for improved plugin filtering in the Java Management service 
- Support for operating system distribution information in the Java Management service

## 65.83.1 - 2025-02-11
### Added 
- Support for backups and recovery enhancements in autonomous databases in the Database service 
- Support for IPv6 addresses on system launch in the Database service 
- Support for enterprise edition GPU infrastructure in the Stack Monitoring service 
- Support for monitoring templates in the Stack Monitoring service 
- Support for IPv6 cluster creation in the Kubernetes Engine service 
- Support for automatic and spoken punctuations in realtime in the AI Speech service 
- Support for additional connection types for Databricks, Google PubSub and Microsoft Fabric in the GoldenGate service

## 65.83.0 - 2025-02-04
### Added 
- Support for Cohere Embed v3 in the Generative AI Inference service 
- Support for Llama 3.2 tools in the Generative AI Inference service 
- Support for nginx discovery and monitoring in the Stack Monitoring service 
- Support for Oracle JVM runtime discovery and monitoring in the Stack Monitoring service 
- Support for JBoss discovery and monitoring in the Stack Monitoring service 
- Support for Service Managed Container(SMC) endpoints on list service operation in the Data Science service 
- Support for schedulers in the Data Science service 
- Support for DB system database and access modes in the HeatWave service 
- Support for DB system read endpoints in the HeatWave service 
- Support for sensitive types for data discovery in the Data Safe service 
- Support for referential relation APIs in the Data Safe service    

### Breaking Changes 
- The models `CreateAuditPolicyDetails` and `CreateAuditProfileDetails` were removed in the Data Safe service

## 65.82.0 - 2025-01-28
### Added 
- Support for external MySQL database management in the Database Management service 
- Support for fetching highly available metrics for managed databases in the Database Management service 
- Support for Exadata Infrastructure on Exadata Cloud@Customer in the Database service 
- Support for disaster recovery for cloud native applications running on OKE clusters in the Disaster Recovery service 
- Support for subscription assignment at creation of the child tenancies in the Organizations service 
- Support for additional actionable insights content-types for news reports in the Operations Insights service 
- Support for MySQL Heatwave database systems in the Operations Insights service    

### Breaking Changes 
- The enum ClassicSubscriptionEnvironmentNameEnum was removed from the Organizations service

## 65.81.3 - 2025-01-21
### Added 
- Support for Bring Your Own ASN (BYOASN) in the Networking service 
- Support for Data Guard transaction processing in the Database service 
- Support for permanently disconnecting peer autonomous databases from its primary database in the Database service 
- Support for databases with external Hardware Security Module (HSM) in the Database service 
- Support for active and standby purist modes in the Network Load Balancer service 
- Support for configurable TCP reset in the Network Load Balancer service

## 65.81.2 - 2025-01-14
### Added 
- Support for attaching route tables to VNICs and private IPs in the Networking service 
- Support for Cross Cluster Search(CCS) for an opensearch cluster in the OpenSearch service 
- Support for patch-level updates of the autonomous databases after provisioning in the Database service

## 65.81.1 - 2024-12-18
### Reverted 
- Revert changes in CloudBridge service to 65.80.0

## 65.81.0 - 2024-12-17
### Added 
- Support for backup retention locks on autonomous database create and update operations in the Database service 
- Support for multi-modality flags in data source in the Generative AI service 
- Support for knowledge base statistics in the Generative AI service 
- Support for document id, title and page numbers in citations in the Generative AI service 
- Support for creating and updating Amazon Web Services (AWS) asset-sources, EC2 and Elastic Block Store (EBS) assets in the Cloud Bridge service 
- Support for listing Amazon Web Services (AWS) regions available for discovery and migrations in the Cloud Bridge service 
- Support for stored video analysis in the AI Vision service 
- Support for HTTP or REST endpoint-based metric extensions in the OCI Monitoring service 
- Support for metric extension filter in the list metric extensions operation in the OCI Monitoring service 
- Support for creating and updating private endpoints for model deployments in the Data Science service 
- Support for OCI Identity user integration in the Big Data service 
- Support for user principal session tokens in the Big Data service 
- Support for historical cluster versions in the Big Data service 
- Support for new SKUs for digital assets editions in the Blockchain Platform service 
- Support for Zero ETL pipelines in the GoldenGate service    

### Breaking Changes 
- The properties `Plugin` and `Etag` were removed from the model `UpdatePluginResponse` in the Cloud Bridge service 
- The property `DesiredState` was made mandatory in the request model `UpdatePluginDetails` in the Cloud Bridge service 
- The properties `AssetType` and `Data` were made mandatory in the request model `ImportInventoryViaAssetsDetails` in the Cloud Bridge service 
- The properties `Compute`, `Vm`, `VmwareVm`, and `VmwareVCenter` were made mandatory in the request model `CreateVmwareVmAssetDetails` in the Cloud Bridge service

## 65.80.0 - 2024-12-10
### Added 
- Support for Bring Your Own Key (BYOK) in the Database service
- Support for refreshing disaster recovery plans in the Disaster Recovery service
- Support for private access to service instances in the Visual Builder service
- Support for exadata fleet update and rollback maintenance cycle in the Fleet Application Management service
- Support for Bring Your Own License (BYOL) for windows virtual machines in the Compute service
- Support for cascading deletion of applications and runs in the Data Flow service
- Support for on-demand translation and auto language detection during file translation in the AI Language service
- Support for alias for endpoints in custom model flow and custom anonymization in the AI Language service
- Removed fallback to the deprecated Instance Metadata service (IMDS) V1 endpoint

### Breaking Changes 
-  Models `IdcsInfoDetails` and `AttachmentDetails` were removed from the Visual Builder service

## 65.79.0 - 2024-11-19
### Added 
- Support for optional parameters for unified auditing in the Database service 
- Support for user groups for creating technical requests in the Support Management service 
- Support for additional checksum algorithms (SHA-256, SHA-384, CRC32C) in the Object Storage service 
- Support for single Read Only (RO) endpoint for the read replicas in the PostgreSQL service 
- Support for exascale database vaults in the Database service 
- Support for virtual machine clusters with database vaults in the Database service 
- Support for N3-Gi version in the Database service    

### Breaking Changes 
- The model `ServiceCategories` was renamed to `Services` in the Customer Incident Management Service 
- The property `SubComponents` was renamed to `SubCategories` in the `SubCategories` model in the Customer Incident Management Service 
- The property `LimitStatus` and the enum `LimitStatusEnum` were removed from the model `CreateLimitItemDetails` in the Customer Incident Management Service 
- The property `IpAddress` was made non-mandatory in the return model `endpoint` in the PostgreSQL service

## 65.78.1 - 2024-11-12
### Added 
- Support for calling Oracle Cloud Infrastructure services in the `me-alain-1` region 
- Support for connection refresh in the GoldenGate service 
- Support for secret compartment id in import and export operations of deployment wallet in the GoldenGate service 
- Support for creating metadata only backups in the GoldenGate service 
- Support for Llama 3.2 unit shape in Generative AI service 
- Support for Llama 3.2 vision in Generative AI Inference service 
- Support for Cohere CommandR response format in Generative AI Inference service

## 65.78.0 - 2024-11-05
### Added 
- Support for calling Oracle Cloud Infrastructure services in the `ap-seoul-2` region 
- Support for calling Oracle Cloud Infrastructure services in the `ap-suwon-1` region 
- Support for calling Oracle Cloud Infrastructure services in the `ap-chuncheon-2` region 
- Support for MFA Enablement v2 in the Identity Domains service 
- Support for starting, stopping and updating min/max executor count for SQL Endpoints in the Data Flow service 
- Support for customer message in the Customer Incident Management Service 
- Support for REJECTED limitStatus in the Customer Incident Management Service   

### Breaking Changes 
- The retry strategy for getting the X509 token from Identity service was modified and is now protected via circuit breaker 
- The operations `GetCsiNumber` and `GetStatus` were removed from the `IncidentClient` in the Customer Incident Management Service 
- The property `ServiceCategories` was removed from the model `IncidentResourceType` in the Customer Incident Management Service 
- The properties `ServiceCategory` and `IssueType` were removed from the model `ServiceCategories` in the Customer Incident Management Service 
- The property `ItemKey` was made mandatory in the model `AccountItem` in the Customer Incident Management Service

## 65.77.1 - 2024-10-29
### Added 
- Support for L3IP (Layer 3 IP) listeners in the Network Load Balancing service 
- Support for overriding an existing add-on installation in the Kubernetes Engine service

## 65.77.0 - 2024-10-22
### Added 
- Support for resource locking in the File storage service 
- Support for customer managed keys via Azure key vault and Amazon Web Services key vault in the Database service 
- Support for generated tokens on create secret operations in the Identity Domains service 
- Support for model backup retention and restore in the Datascience service 
- Support for host capacity planning for host IO metrics in the Operations Insight service 
- Support for FastConnect redundancy in the Compute service 
- Support for create, publish, clone and delete operations on runbooks in the Fleet Application Management service 
- Support for platform configurations and metadata management in the Fleet Application Management service 
- Support for management of compliance policy rules in the Fleet Application Management service 
- Support for compliance report details based on compliance policy in the Fleet Application Management service 
- Support for administrative settings like auto discovery frequency in the Fleet Application Management service       

### Breaking Changes 
- The operation `UpdatePlugin` was removed from the `OcbAgentSvcClient` client in the Cloud Bridge service 
- The properties `Compute`, `VmwareVM`, and `VmwareVCenter` were made mandatory in the request model `CreateVmwareVmAssetDetails` in the Cloud Bridge service 
- The property `Data` was made mandatory in the request model `ImportInventoryViaAssetsDetail` in the Cloud Bridge service 
- The enum `HOST_CONTAINERS` was removed from the enum `MetricNameEnum` in the model `HostPerformanceMetricGroup` in the Operations Insight service

## 65.76.0 - 2024-10-15
### Added 
- Support for open id connect discovery in the Oracle Kubernetes Engine service 
- Support for DNS security extensions (DNSSEC) in the DNS service 
- Support for restoring delta between backups to a new volume in the Block Volume service 
- Support for cross region backup copy and replication for volumes encrypted with customer keys in the Block Volume service 
- Support for list operation on deployment environments in the GoldenGate service 
- Support for defining environment types for deployments in the GoldenGate service    

### Breaking Changes 
- The type of property `Category` was changed from `DeploymentTypeSummaryCategoryEnum` to `DeploymentCategoryEnum` in the model `DeploymentTypeSummary` in the GoldenGate service

## 65.75.2 - 2024-10-08
### Added 
- Support for OCI Secure Desktops service 
- Support for window preferences on cloud automation tooling updates on ExaCC and ExaCS VM clusters in the Database service 
- Support for maintenance windows in the Stack Monitoring service 
- Renamed service OCI Container Engine to OCI Kubernetes Engine 
- Support for password as an optional parameter on creating admin users in the Fusion Apps as a Service 
- Support for IAM credentials for autonomous databases in the Operations Insights service

## 65.75.1 - 2024-10-01
### Added 
- Support for calling Oracle Cloud Infrastructure services in the us-somerset-1 region 
- Support for calling Oracle Cloud Infrastructure services in the us-thames-1 region 
- Support for Security Attribute service 
- Support for Zero Trust Packet Routing service 
- Support for zero trust packet routing security attributes in the Database service 
- Support for zero trust packet routing security attributes in the Networking service 
- Support for zero trust packet routing security attributes in the Network Load Balancer service 
- Support for disaster recovery failover in the Integration Cloud service

## 65.75.0 - 2024-09-24
### Added 
- Support for Generative AI Agent service 
- Support for undeleting autonomous databases in the Database service 
- Support for assigning key versions for the pluggable databases in the Database service 
- Support for lifecycle states on list autonomous database operation in the Database service 
- Support for data masking parameter on list refresh activity operation in the Fusion Application as a Service 
- Support for configuring custom endpoints on an instance in the Integration Cloud service 
- Support for updating channel schedules on instance create operation in the Analytics service 
- Support for ExaCC via management agents in the Operations Insights service 
- Support for appending and deleting allowed SQLs from SQL firewall policies in the Data Safe service 
- Support for alarm suppressions with compartment targets and recurring schedules in the Monitoring service    

### Breaking Changes 
- The Enum value `STANDBY` was removed from the models `ListIntegrationInstancesLifecycleStateEnum`, `IntegrationInstanceLifecycleStateEnum`, and `IntegrationInstanceSummaryLifecycleStateEnum` in the Integration Cloud service 
- The field `Dimensions` was made non-mandatory in the response model `AlarmSuppressionSummary` in the Monitoring service

## 65.74.0 - 2024-09-17
### Added 
- Support for calling Oracle Cloud Infrastructure services in the eu-crissier-1 region 
- Support for dedicated AI cluster unit shapes in the Generative AI service 
- Support for ticket numbers when creating access requests in the Managed Access service 
- Support for 23ai database, cloud VM clusters and VM cluster patching in the Exadata Fleet Update service 
- Support for text to speech feature in the AI Speech service 
- Support for notifications and transfer of capacity requests in the OCI Control Center service    

### Breaking Changes 
- The field `OccCustomerGroupId` was made mandatory in the models  `ListOccAvailabilityCatalogsInternalRequest`, `ListOccCapacityRequestsInternalRequest`, and `ListInternalNamespaceOccOverviewsRequest` in the OCI Control Center service

## 65.73.0 - 2024-08-27
### Added 
- Support for Delegate Access Control service 
- Support for upgrade and downgrade of shapes of high performance mount targets in the File Storage service 
- Support for private endpoints in the Object Storage service 
- Support for create, update, list and delete operations on scheduling policies and scheduling windows in the Database service 
- Support for specifying domains while creating data guard associations in the Database service 
- Support for provision of developer autonomous databases in the Database service 
- Support for upgrade of developer autonomous databases to paid autonomous databases in the Database service 
- Support for scheduling plans, actions, execution windows and execution actions for maintenance scheduling in the Database service 
- Support for cross-region replication of virtual vaults in the Key Management service 
- Support for listing all active service summaries in the Announcements service 
- Support for VMware major and minor version upgrades in VMware Solution service 
- Support for updating protected database subscriptions in the Autonomous Recovery service 
- Support for health insurance id as an allowed document type in the Document Understanding service 
- Support for advanced database management features for autonomous databases in the Database Management service 
- Support for propagating request ids to load balancer servers in the Load balancer service 
- Support for automatic update orders in Fusion Application as a Service    

### Breaking Changes 
- Constant `DocumentTypeInsuranceClaim` was renamed to `DocumentTypeHealthInsuranceId` in models `AnalyzeDocumentDetails` and `GeneralProcessorConfig` in the Document Understanding service 
- Property `DocumentId` was removed from model `DetectedDocumentType` in the Document Understanding service 
- Property `TenancyId` was removed from models `DocumentClassificationFeature` and `DocumentKeyValueExtractionFeature` in the Document Understanding service

## 65.72.0 - 2024-08-20
### Added 
- Support for Fleet Application Management service 
- Support for creating maintenance runs using autonomous database software images in the Database service 
- Support for Object Storage buckets, Oracle databases, Oracle databases on exascale Infrastructure, autonomous container databases, and autonomous container databases on Cloud at Customer in the Disaster Recovery service 
- Support for multiple sharing modes in the OCI Cache service 
- Support for extended data retention periods for instances in the Integration Cloud service 
- Support for SQL watch and lifecycle management in the Database management service 
- Support for identity domains and feature sets in the Analytics Cloud service 
- Support for automatically extending the storage space for MySQL DB systems in pre-defined increments in the MySQL Database service    

### Breaking Changes 
- The property `DrPlanExecutionType` has been removed from the model `ListDrPlanExecutionsRequest` in the Disaster Recovery service

## 65.71.1 - 2024-08-13
### Added 
- Support for calling Oracle Cloud Infrastructure services in the `me-abudhabi-4` region 
- Support for viewing subscription limits in the Limits service 
- Support for TCP idle timeout on network load balancer create and update operations in the Network Load Balancing service 
- Support for creating integration instances of type Healthcare in the Integration Cloud service

## 65.71.0 - 2024-08-06
### Added 
- Support for Nested Resource Principals (RPv3.0) 
- Support for calling Oracle Cloud Infrastructure services in the `me-riyadh-1` region 
- Support for vertically scaling a Database system in the PostgreSQL service 
- Support for flex shapes in the PostgreSQL service 
- Support for new fork repository feature in the Source Code Management service 
- Support for Developer Charts in the Source Code Management service 
- Support for pull requests and merge in Source Code Management service 
- Support for limiting custom and versioned custom software source content to the latest package versions in the OS Management service 
- Support for Open Data Hub (ODH) patching in a staged manner in the Big Data service 
- Support for Autoscale Memory Utilization in the Big Data service 
- Support for Resource Principal configuration feature in the Big Data service 
- Support for a new optional parameter compartment ID in the Java Management service 
- Support for Agent Installer in the Java Management service 
- Support for Java migration analysis request of deployed applications in the Java Management service 
- Support for JmsPlugin in the Java Management service 
- Support for improved cryptographic analysis result listing in the Java Management service 
- Support for improved fleet agent configuration setting in the Java Management service 
- Support for improved Java migration analysis result listing in the Java Management service 
- Support for improved library usage summary in the Java Management service 
- Support for improved performance tuning analysis result listing in the Java Management service 
- Support for improved work request listing in the Java Management service    

### Breaking Changes  
- The property `Credentials` was made required in the model `CreateDbSystemDetails` in the PostgreSQL service

## 65.70.0 - 2024-07-30
### Added
- Support for cluster placement groups on get operations in the Database service
- Support for baseline metric for imported resources and metric extensions in the Stack Monitoring service
- Support for implicit JIT and group membership provisioning during OpenID connect flow in the Identity Domains service
- Support for realtime speech and customizations in the AI Speech service
- Support for self-service instance maintenance API in the Compute service
- Support for GoldenGate suspend phase in the Database Migration service
- Support for creating custom alert policies in the Data Safe service
- Support for tunnel inspection in the Network firewall service
- Support for diagnostics collection preferences and custom GI images in the Exadata Fleet Update service
  
### Breaking Changes
- The property `ServicePrincipals` was removed from the model `IdentityPropagationTrust` in the Identity Domains service


## 65.69.3 - 2024-07-23
### Added
- Support for subscription id attribute in Cloud Exadata Infrastructure and Cloud VM Clusters in the Database service
- Support for SQL and FTP monitors on create and update operations in the Application Performance Monitoring service
- Support for MySQL Heatwave database systems in the Operations Insights service
- Support for creating and updating schedules for user assessments and security assessments in the Data Safe service
- Support for creating and updating sensitive data models of the tables for discovery in the Data Safe service
- Support for additional optional parameters on autonomous database create and update operations in the Database service


## 65.69.2 - 2024-07-16
### Added
- Support for calling Oracle Cloud Infrastructure services in the `me-abudhabi-2` region


## 65.69.1 - 2024-07-09
### Added
- Support for cost management of shared resources in the Usage service
- Support for creating new databases with oracle key vault on Exadata Cloud at Customer in the Database service
- Support for confirming key store details on Exadata Cloud at Customer in the Database service


## 65.69.0 - 2024-07-02
### Added
- Support for calling Oracle Cloud Infrastructure services in the `ap-singapore-2` region
- Support for additional parameters in list and delete operations in the File Storage service
- Support for host capacity planning to analyze disabled and deleted resources in the Operations Insights service
- Support for title and description updates in the Capacity Management service
- Support for listing parameters for migrations in the Database Migration service
- Support for Oracle exadata database service on exascale Infrastructure (ExaDB-XS) in the Database service
  
### Breaking Changes
- The Enum `HostInsightHostRecommendationsMetricRecommendationNameHostCpuRecommendations` was renamed to `HostInsightHostRecommendationsMetricRecommendationNameCpuRecommendations` in the Operations Insights service


## 65.68.0 - 2024-06-25
### Added
- Support for MySQL to MySQL homogeneous migrations in the Database Migration service
- Support for manual cross-region backups in the MySQL Heatwave service
  
### Breaking Changes
- The models AdvisorSettings, Agent, AgentCollection, AgentImageCollection, AgentImageSummary, AgentSummary, AwsS3DataTransferMediumDetails, AwsS3Details, ChangeAgentCompartmentDetails, ConnectDescriptor, CreateAdvisorSettings, CreateAwsS3Details, CreateConnectDescriptor, CreateDataPumpSettings, CreateDataTransferMediumDetails, CreateDatabaseLinkDetails, CreateDumpTransferDetails, CreateGoldenGateDetails, CreateGoldenGateHub, CreateGoldenGateServiceDetails, CreateGoldenGateServiceDetails, CreatePrivateEndpoint, CreateSshDetails, CreateVaultDetails, DataPumpJobMode, DataPumpSettings, DataTransferMediumDetails, DataTransferMediumDetailsV2, DatabaseConnectionTypes, DatabaseCredentials, DatabaseLinkDetails, DatabaseManualConnectionSubTypes, DatabaseObject, DbLinkDataTransferMediumDetails, DumpTransferDetails, GoldenGateDetails, GoldenGateHub, GoldenGateServiceDetails, GoldenGateSettings, MigrationObjectSummary, NfsDataTransferMediumDetails, ObjectStorageDataTransferMediumDetails, PrivateEndpointDetails, SshDetails, UpdateAdvisorSettings, UpdateAgentDetails, UpdateAwsS3Details, UpdateConnectDescriptor, UpdateDataPumpSettings, UpdateDataTransferMediumDetails, UpdateDatabaseLinkDetails, UpdateDumpTransferDetails, UpdateGoldenGateDetails, UpdateGoldenGateHub, UpdateGoldenGateServiceDetails, UpdateGoldenGateSettings, UpdatePrivateEndpoint, UpdateSshDetails, UpdateVaultDetails, VaultDetails, ChangeAgentCompartmentRequest, DeleteAgentRequest, GetAgentRequest, ListAgentImagesRequest, ListAgentsRequest, UpdateAgentRequest, ChangeAgentCompartmentResponse, DeleteAgentResponse, GetAgentResponse, ListAgentImagesResponse, ListAgentsResponse, and UpdateAgentResponse were removed in the Database Migration service
- The operations ChangeAgentCompartment, DeleteAgent, GetAgent, ListAgentImages, ListAgents, and UpdateAgent were removed in the Database Migration service
- The waiters ForAgent were removed in the Database Migration service
- The type of parameter targetStates was changed from an array of LifecycleStates to an array of Connection.LifecycleStateEnum in the waiters ForConnection in the Database Migration service
- The properties AgentId, SourceContainerDatabaseConnectionId, ExcludeObjects, IncludeObjects and VaultDetails were removed from the model CloneMigrationDetails in the Database Migration service
- The properties AdminCredentials, ConnectDescriptor, CertificateTdn, CredentialsSecretId, DatabaseId, DatabaseType, IsDedicated, ManualDatabaseSubType, PrivateEndpoint, ReplicationCredentials, SshDetails, and VaultDetails were removed in the model Connection in the Database Migration service
- The properties DatabaseId, DatabaseType, IsDedicated, and ManualDatabaseSubType were removed in the model ConnectionSummary in the Database Migration service
- The properties AdminCredentials, CertificateTdn, ConnectDescriptor, DatabaseId, DatabaseType, ManualDatabaseSubType, PrivateEndpoint, ReplicationCredential, SshDetails, TlsKeystore, TlsWallet, and VaultDetails were removed from the model CreateConnectionDetails in the Database Migration service
- The properties AdvisorSettings, AgentId, CsvText, DataTransferMediumDetails, DataTransferMediumDetailsV2, DatapumpSettings, DumpTransferDetails, ExcludeObjects, GoldenGateDetails, GoldenGateServiceDetails, IncludeObjects, SourceContainerDatabaseConnectionId, and VaultDetails were removed in the model CreateMigrationDetails in the Database Migration service
- The properties MapParallelism, MaxApplyParallelism, and MinApplyParallelism were removed in the models Replicat, UpdateReplicat, and CreateReplicat in the Database Migration service
- The properties AdvisorSettings, AgentId, CredentialsSecretId, DataTransferMediumDetails, DataTransferMediumDetailsV2, DatapumpSettings, DumpTransferDetails, ExcludeObjects, GoldenGateDetails, GoldenGateServiceDetails, IncludeObjects, SourceContainerDatabaseConnectionId, and VaultDetails were removed in the model Migration in the Database Migration service
- The properties CsvText and Items were removed in the model MigrationObjectCollection in the Database Migration service
- The properties AgentId, SourceContainerDatabaseConnectionId, and VaultDetails were removed in the model MigrationSummary in the Database Migration service
- The properties AdminCredentials, CertificateTdn, ConnectDescriptor, DatabaseId, PrivateEndpoint, ReplicationCredential, SshDetails, TlsKeystore, TlsWallet, and VaultDetails were removed from the model UpdateConnectionDetails in the Database Migration service
- The properties AdvisorSettings, AgentId, DataTransferMediumDetails, DataTransferMediumDetailsV2, DatapumpSettings, DumpTransferDetails, ExcludeObjects, GoldenGateDetails, GoldenGateServiceDetails, IncludeObjects, SourceContainerDatabaseConnectionId, and VaultDetails were removed in the model UpdateMigrationDetails in the Database Migration service
- The EnumMember UnknownEnumValue was removed in the enum LifecycleStates in the model LifecycleStates in the Database Migration service
- The EnumMembers OdmsInitializeGgs and OdmsValidateGgService were removed in the enum OdmsJobPhases in the model OdmsJobPhases in the Database Migration service
- The type of property LifecycleState was changed from LifecycleStates to LifecycleStateEnum in the models ConnectionS and ConnectionSummary in the Database Migration service


## 65.67.2 - 2024-06-18
### Added
- Support for public connection urls and public endpoints for autonomous databases in the Database service
- Support for insurance claim document type in the AI Document service
- Support for Microsoft IIS discovery and monitoring in the Stack Monitoring service


## 65.67.1 - 2024-06-11
### Added
- Support for 23ai based databases in Globally Distributed Database service
- Support for testing span enrichment groups in Application Performance Monitoring service
- Support for subscription suspension and termination orders in Fusion Apps as a Service
- Support for time first occurred and time last occurred for resource sightings in Cloud Guard service
- Support for alarm summary, notification title, and slack duration on create and update operations in Monitoring service
- Support for message creation timestamp in Queue service


## 65.67.0 - 2024-06-04
### Added
- Support for creating cross-region autonomous data guards in the Database service
- Support for listing autonomous database peers in the Database service
- Support for dedicated AI clusters in the Generative AI service
- Support for Llama chat and Lora Fine-Tuning method in the Generative AI service
- Support for adding and removing locks for connections, deployments, and deployment backups in the GoldenGate service
- Support for additional connection types for deployments and connections in the GoldenGate service
  
### Breaking Changes
- The model `Message` was changed from type struct to type interface, and the property `Role` was removed, in the Generative AI service
- The model `CohereMessage` was changed from type struct to type interface, and the properties `Role` and `Message` were removed, in the Generative AI service
- The enum members `OPENAI` and `DALLE3` were removed in the model `LlmInferenceResponseRuntimeTypeEnum`, in the Generative AI service
- The property `Message` was changed from type `*Message` to type `Message` in the `ChatChoice` model in the Generative AI service


## 65.66.0 - 2024-05-28
### Added
- Support for Demand Signal service
- Support for external database connectors in the Database service
- Support for monitoring standby databases in the Database Management service
- Support for resource overviews in the Capacity Management service
- Support for optional parameters in the download API in the Java Management Service Downloads service
  
### Breaking Changes
- The return type of property `ResourceType` and `WorkloadType` was changed to `*string` in the models `OccAvailabilitySummary`, `ListOccAvailabilitiesRequest`, and `OccCapacityRequestBaseDetails` in the Capacity Management service
- The model `OccCapacityRequestComputeDetails` has been removed in the Capacity Management service


## 65.65.3 - 2024-05-21
### Added
- Support for the Resource Scheduler service
- Support for Bring Your Own Container (BYOC), custom networking and graceful termination of pipelines in the Data Science service
- Support for backup and replacement of master, utility, and edge nodes in the Big Data service
- Support for nested resource principal in the Data Science service


## 65.65.2 - 2024-05-14
### Added
- Support for the Marketplace Private Offer service
- Support for resizing local file systems in the Database service
- Support for PPv2 (Proxy Protocol version 2) in the Load Balancer service
- Support for custom return path for sent emails in the Email Delivery service
- Support for session resumption in the Load Balancer service


## 65.65.1 - 2024-05-07
### Added
- Support for resizing of local file systems in the Database service
- Support for adding user defined pause group in disaster recovery plan in the Disaster Recovery service
- Support for OS patching configs in the Big Data service
- Support for IP inventory and notification feature in the Networking service
- Support for accidental delete protection for load balancers, load balancer listeners, and load balancer backends in the Load Balancer service
- Support for backend max connections for load balancers in the Load Balancer service
- Support for listener max connections for load balancers in the Load Balancer service


## 65.65.0 - 2024-04-30
### Added
- Support for enabling unified auditing for DBHome in the Database service
- Support for listing minor Grid Infrastructure (GI) versions available for custom GI software image creation in the Database service
- Support for network security groups in the Recovery Cloud service 
- Support for lineage metadata import in the Data Catalog service
- Support for workspace properties in workspace create and update operations in the Data Integration service
- Support for monitoring ExaCC databases in the Database Management service
- Support for validations on target and policy before the masking process in the Data Safe service
  
### Breaking Changes
- The type of property `AllSqlStatementsFetched` was changed from string to `SqlTuningSetAllSqlStatementsFetchedEnum` in the model `SqlTuningSet` in the Database Management service
- The type of property `Reproduced` was changed from string to `SqlPlanBaselineSummaryReproducedEnum` in the model `sql_plan_baseline_summary` in the Database Management service
- The type of property `Reproduced` was changed from string to `SqlPlanBaselineReproducedEnum` in the model `sql_plan_baseline` in the Database Management service
- The type of property `AutoPurge` was changed from string to `SqlPlanBaselineSummaryAutoPurgeEnum` in the model `sql_plan_baseline_summary` in the Database Management service
- The type of property `AutoPurge` was changed from string to `SqlPlanBaselineAutoPurgeEnum` in the model `sql_plan_baseline` in the Database Management service
- The type of property `Adaptive` was changed from string to `SqlPlanBaselineSummaryAdaptiveEnum` in the model `sql_plan_baseline_summary` in the Database Management service
- The type of property `Adaptive` was changed from string to `SqlPlanBaselineAdaptiveEnum` in the model `sql_plan_baseline` in the Database Management service
- The type of property `Adaptive` was changed from string to `SqlPlanBaselineSummaryAdaptiveEnum` in the model `sql_plan_baseline_summary` in the Database Management service
- The type of property `Adaptive` was changed from string to `SqlPlanBaselineAdaptiveEnum` in the model `sql_plan_baseline` in the Database Management service
(will return to this)


## 65.64.0 - 2024-04-23
### Added
- Support for the Cluster Placement Groups service
- Support for new optional parameter for managing approval template in the Managed Access service
- Support for cluster placement groups in the Compute service
- Support for replacing boot volume for virtual machines in the Compute service
- Support for assigning a cluster placement group to boot and block volumes in the Block Storage service
- Support for container workload integration in the Cloud Guard service
- Support for instances in OCI and 3rd party clouds in the OS Management service

### Breaking Changes
- The Application Migration service was decommissioned and removed
- Support for default retries on the operations of the Managed Access service
- The property `ManagedInstances` was made mandatory in the model `AttachManagedInstancesToManagedInstanceGroupDetails` in the OS Management service
- The property `SoftwareSources` was made mandatory in the model `AttachSoftwareSourcesToManagedInstanceGroupDetails` in the OS Management service
- The property `SoftwareSourceAvailabilities` was made mandatory in the model `ChangeAvailabilityOfSoftwareSourcesDetails` in the OS Management service
- The property `ModuleName` was made mandatory in the models for `ModuleStreamProfileOnManagedInstanceGroupDetails` in the OS Management service
- The property `InstanceLocation` was renamed to `Location` in the model `GetManagedInstanceAnalyticContentRequest` in the OS Management service
- The property `PackageNames` was made mandatory in the model `InstallPackagesOnManagedInstanceGroupDetails` and `RemovePackagesFromManagedInstanceGroupDetails` in the OS Management service
- The property `AdvisoryType` was renamed to `ClassificationType` in the model `ListManagedInstanceErrataRequest` in the OS Management service
- The type of property `Architecture` was changed from `string` to `SoftwarePackageArchitectureEnum` in the OS Management service


## 65.63.2 - 2024-04-16
### Added
- Support for calling Oracle Cloud Infrastructure services in the me-abudhabi-3 region
- Support for new Image resource for an Autonomous Database in the Database service
- Support for creating Autonomous Container Database using Autonomous Database Software Image in the Database service
- Support for new dedicated AI cluster unit shape in the Generative AI service
- Support for Chat API for LLM models in the Generative AI service
- Support for network security groups (NSGs) in the Redis service
- Support for custom public egress on model deployments in the Data Science service
- Support for a new data transfer parameter for AWS S3 bucket in the Database Migration service
- Support for Oracle Process Automation instance start and stop operations in the Process Automation service
- Support for healthcare Natural Language Processing (NLP) in the AI Language service
- Support for identification and de-identification of Private Health Information (PHI) service in the AI Language service
- Support for multilingual content for using machine learning models in the AI Language service
- Support for usage statements in cost management in the Usage service


## 65.63.1 - 2024-04-09
### Added
- Support for calling Oracle Cloud Infrastructure services in the ap-dcc-gazipur-1 region
- Support for the DNS-based backend health check in the Network Load Balancer service
- Support for Fail Open in the Network Load Balancer service
- Support for adding and updating Instant failover in the Network Load Balancer service
- Support for adding and updating source type and resource category for resource types in the Stack Monitoring service
- Support for searching resources based on resource category,  source type, multiple compartments, multiple lifecycle states in the Stack Monitoring service
- Support for filtering listed resources based on lifecycle status in the Stack Monitoring service
- Support for creating tasks with new config parameters in the Stack Monitoring service
- Support for Composite Resource Principal integration in the Data Flow service


## 65.63.0 - 2024-04-02
### Added
- Support for assigned private IP and single stack IPV6 feature for Network Load Balancer Service
- Support for Configuration API in Email Delivery Service
- Support for the status field in creating data source resource for Cloud Guard Service
- Support for TLSv1.3 in Load Balancer Service
- Support for sending mails via HTTPS for Email Delivery Service
  
### Breaking Changes
- The type of property `Reason` was changed from `SuppressionSummaryReasonEnum` to `SuppressionReasonEnum` in the model `SuppressionSummary` in the Email Delivery Service


## 65.62.0 - 2024-03-26
### Added
- Support for creating and updating a refreshable clone with auto-refresh for an Autonomous Database in the Database service
- Support for symmetric hashing in the Network Load Balancer service
- Support for creating and deploying helm command specifications in the DevOps Service
- Support for uninstalling helm chart when deleting an Oracle Kubernetes Stage through the DevOps Service
- Support for collecting metrics and filter plugin with Unified Monitoring Agent (UMA) in the Logging service
- Support for reading logs from head position after agent restart in the Logging service
- Support for monitoring MySQL HeatWave clusters in Database Management Service
- Support for multiple severities in an alarm in the Monitoring service
  
### Breaking Changes
- Support for default retries on the operations of the Network Load Balancer service
- The properties `DisplayName` and `Description` were made required in the model `CreateUnifiedAgentConfigurationDetails` in the Logging service
- The property `RecordInput` was made required in the model `OperationalMetricsSource` in the Logging service


## 65.61.2 - 2024-03-19
### Added
- Support for standalone Oracle HTTP server discovery and monitoring in the Stack Monitoring service
- Support for attribute management for traces in the Application Performance Monitoring service
- Support for async jobs and document translations in the AI language service


## 65.61.1 - 2024-03-12
### Added
- Support for new development license type on dedicated infrastructure in the Database service
- Support for placement parameters on Autonomous Container Database create operation in the Database service
- Support for autoscaling on model deployment in the Data Science service


## 65.61.0 - 2024-03-05
n### Added
- Support for Linux capabilities configuration for the containers in the Container Instances service
- Support for service platforms in the Oracle Store Platform Gateway service
- Support for whisper models and delete job operation in the Speech service
- Support for new SQL insight content types in news reports in the Operations Insights service
- Support for launching virtual machines with multiple volumes in the Compute service
  
### Breaking Changes
- The property `CapacityPlanningResources` was made optional in the model `NewsContentTypes` in the Operations Insights service


## 65.60.0 - 2024-02-27
### Added
- Support for specifying dialog version when creating skills entities in the Digital Assistant service
- Support for bulk creation of skill entities in the Digital Assistant service
- Support for training skill query entities in the Digital Assistant service
- Support for cascading delete of skill custom entities in the Digital Assistant service
- Support for creating autonomous dataguard associations in the Database service
- Support for auto generation of secrets in the Secret Management service
- Support for cluster placement groups in Cloud Exadata Infrastructure in the Database service
- Support for retrieving previous logs of the container in the Container Instances service
- Support for queue sources in the Connector Hub service
- Support for automatic key rotation in the Key Management Service
- Support for downloading operator activity reports and assignment healthchecks in the Operator Access Control service
- Support for operator requesting access in the future time in the Operator Access Control service
- Support for forwarding hypervisor logs in the Operator Access Control service
- Support for asynchronous data asset export in the Data Catalog service
- Support for launch with multiple volumes for virtual machines in the Compute Service
- Support for tagging in Database Management service
  
### Breaking Changes
- The property `MaxCpuCoreCount` was removed from the models `AutonomousDatabase`, `AutonomousDatabaseSummary`, `CreateAutonomousDatabaseBase`, `CreateAutonomousDatabaseCloneDetails`, `CreateAutonomousDatabaseDetails`, `CreateAutonomousDatabaseFromBackupDetails`, `CreateAutonomousDatabaseFromBackupTimestampDetails`, `CreateCrossRegionAutonomousDatabaseDataGuardDetails`, `CreateCrossRegionDisasterRecoveryDetails`, `CreateRefreshableAutonomousDatabaseCloneDetails`, and `UpdateAutonomousDatabaseDetails` in the Database service
- The model `DatabaseConnectionCredentailsByName` was renamed to `DatabaseConnectionCredentialsByName` in the Database service
- The property `KeyId` was added and made mandatory in the model `CreateSecretDetails` in the Vault service


## 65.59.0 - 2024-02-20
### Added
- Support for calling Oracle Cloud Infrastructure services in the me-dcc-doha-1 region
- Support for Secure Desktops service
- Support for enabling and disabling Simultaneous Multithreading (SMT) for virtual machines in the Compute service
- Support for Bring Your Own Container Jobs (BYOC v2) in the Data Science service
- Support for expanded language translation in the AI Language service
- Support for additional flags for ignoring transliteration and text length to be considered for determining dominant language in the AI Language service
  
### Breaking Changes
- The model `PreTrainedPhiModelDetails` has been removed in the AI Language Service
- The field `SystemTags` has changed from type `map[string]interface{}` to `map[string]map[string]interface{}` in the models `Endpoint`, `EndpointSummary`, `Model`, `ModelSummary`, `Project`, and `ProjectSummary` in the AI Language Service


## 65.58.1 - 2024-02-13
### Added
- Support for adding automatic backups during cross region operations and disaster recovery in the Autonomous Database service
- Support for overlapping CIDR in network path analyzer in the Virtual Network Monitoring service
- Support for additional attributes in entity and topology in the Log Analytics service
- Support for historic collection and log type while creating object collection rules in the Log Analytics service
- Support for position aware parsers in the Log Analytics service
- Support for filtering log sources, detection rules and scheduled tasks based on target service in the Log Analytics service
- Support for additional recall and release attributes in the Log Analytics service
- Support for opc-meta-properties header while uploading log events in the Log Analytics service


## 65.58.0 - 2024-02-06
### Added
- Support for the Globally Distributed Database service
- Support for secret auto-rotation in the Secret Management service
- Support for dedicated key management in the Key Management service
- Support for resource locking operations in the Digital Media service
- Support for data sources, including prometheus emitter, in the Management Agent service
- Support for Bring Your Own Certificates (BYOC) in the MySQL HeatWave Database service
  
### Breaking Changes
- The property Type was changed from ListWorkRequestsTypeEnum to []OperationTypesEnum and made mandatory in the ListWorkRequestsRequest model in the Management Agent Service
- The Enums EditModesEnum and DatatypesEnum were removed in the Management Agent Service


## 65.57.0 - 2024-01-30
### Added
- Support for OCI Control Center service
- Support for giro value set for address rules in the Oracle Store Platform service
- Support for giro in tax information for subscriptions in the Oracle Store Platform service
- Support for REST connectivity with Oath2 in the Data Integration service
- Support for resolver rules limit increase in the DNS service
- Support for named credentials in the Database Management service
  
### Breaking Changes
- Default retry disabled on the operations of the DNS service


## 65.56.1 - 2024-01-23
### Added
- Support for the Generative AI service
- Support for additional currencies and countries for paid listings in the Marketplace service
- Support for process sets in the Stack Monitoring service


## 65.56.0 - 2024-01-16
### Added
- Support for resource id filter on the service work requests in the Container Instances service
- Support for polyglot vulnerability audit in the Application Dependency Management service
- Support for create, read, and update operations on peer databases in the Data Safe service
- Support for dimension specific alarm suppressions in the Monitoring service
- Support for calculating audit volume in the Data Safe service
- Support for viewing schema accesses in data safe user assessments in the Data Safe service
- Support for security feature usage in the Data Safe service
- Support for viewing the top security findings in data safe security assessments in the Data Safe service
- Support for additional filters in list findings operation in the Data Safe service
- Support for updating risk level of the specified finding in the Data Safe service
 
### Breaking Changes
- The property `OpcWorkRequestId` was removed from the response model `CreateVulnerabilityAuditResponse.cs` in the Application Dependency Management service
- The property `Gav` was changed from mandatory to optional in `ApplicationDependency` model
- The property `MaxObservedCvssV2Score`, `MaxObservedCvssV2ScoreWithIgnored` and `MaxObservedCvssV3ScoreWithIgnored` were changed from mandatory to optional in `VulnerabilityAudit` and `VulnerabilityAuditSummary` model
- The property `CvssV2Score` and `CvssV3Score` were changed from mantory to optional in Vulnerability model
- The property `OpcWorkRequestId` was changed from mandatory to optional in `CreateVulnerabilityAuditResponse` model


## 65.55.1 - 2024-01-09
### Added
- Support for calling Oracle Cloud Infrastructure services in the sa-valparaiso-1 region
- Support for creation of up to 60 containers per container instance in the Container Instances service
- Support for Oracle GoldenGate discovery and monitoring in the Stack Monitoring service
- Support for GoldenGate stream analytics in the GoldenGate service
- Support for backup work requests in MySQL Heatwave service
- Support for create, update, delete and list operations on premise vantage points in the Application Performance Monitoring service
- Support for create, update, delete and list operations on workers in the Application Performance Monitoring service
- Support for host capacity planning for compute instances and host unallocated metrics in the Operations Insights service


## 65.55.0 - 2023-12-12
### Added
- Support for changing compartments of configurations in the PostgreSQL service
- Support for granular policies including compartments, resource types, and recommendations in the Optimizer service
- Support for token exchanges in the Identity Domains service
- Support for Apache HTTP server discovery and monitoring in the Stack Monitoring service
- Support for resource locking in the Data Catalog service
- Support for concurrency throttling in the Data Integration service
- Support for reboot migrations for VMs on dedicated hosts in the Compute service
- Support for connection routing method settings and subnet update in the GoldenGate service
- Support for data discovery of commonly used sensitive types in the Data Safe service
- Support for incremental extraction and updates to the workflows in the Data Integration service  
  
### Breaking Changes
- Support for default retries on the operations of the Optimizer service
- The parameters `Etag` and `Configuration` were removed from the model `ChangeConfigurationCompartmentResponse` in the PostgreSQL service


## 65.54.0 - 2023-12-04
### Added
- Support for calling Oracle Cloud Infrastructure services in the eu-dcc-zurich-1 and the sa-bogota-1 region
- Support for managing certificates of target Servers in the Golden Gate service
- Support for AWR Hub Snapshot ingest endpoints in the Operations Insights service
- Support for reducing false positives in the Application Dependency Management service
- Support for ARM shapes in the Data Science service
- Support for new optional parameters in the upload discovery data API in the Usage service
- Support for multiple clusters in a Software-Defined Data Centers (SDDCs) in the VMWare Solution service
- Support for No/Zero days backup in Autonomous Container Database in the Database service
- Support for provisioning a VM Cluster with a choice of Exadata image version in the Database service
- Support for updating ocpu/ecpu count, local storage, ACD count and Exadata storage on Cloud Autonomous VM Cluster and Autonomous VM Cluster in the Database service
- Support for serial console history in the Database service
- Support for Oracle Linux 8 version database system in the Database service
 
### Breaking
- Parameters `SddcId`, `CurrentSku`, `NextSku`, were renamed to `ClusterId`, `CurrentCommitment`, `NextCommitment` in models `CreateEsxiHostDetails`, `EsxiHost` and `EsxiHostSummary` in the VMWare Solution service
- Parameter `FailedEsxiHostId` was removed from `CreateEsxiHostDetails` model in the VMWare Solution service
- Parameter `NonUpgradedEsxiHostId` was renamed to `EsxiSoftwareVersion` in `CreateEsxiHostDetails` model in the VMWare Solution service
- Parameter `EsxiHostsCount` was removed from `CreateEsxiHostDetails` model in the VMWare Solution service
- Parameters `ProvisioningSubnetId`, `VsphereVlanId`, `VmotionVlanId`, `VsanVlanId`, `NsxVTepVlanId`, `NsxEdgeVTepVlanId`, `NsxEdgeUplink1VlanId`, `NsxEdgeUplink2VlanId`, `InstanceDisplayNamePrefix`, `InitialSku`, `IsHcxEnabled`, `HcxVlanId`, `IsHcxEnterpriseEnabled` were removed from `CreateSddcDetails` model in the VMWare Solution service
- Parameters `VsphereVlanId`, `VmotionVlanId`, `VsanVlanId`, `NsxVTepVlanId`, `NsxEdgeVTepVlanId`, `NsxEdgeUplink1VlanId`, `NsxEdgeUplink2VlanId`, `ReplicationVlanId`, `ProvisioningVlanId`, `HcxVlanId` were removed from `UpdateSddcDetails` model in the VMWare Solution service
- Parameters `SupportedSddcTypes` and `IsSupportMonthlySku` were removed from `SupportedHostShapeSummary` model in the VMWare Solution service
- Parameter `ComputeAvailabilityDomain` was removed from `Sddc` and `SddcSummary` models in the VMWare Solution service
- Parameter `SddcType` was removed from `ListSupportedHostShapesRequest` model in the VMWare Solution service


## 65.53.0 - 2023-11-14
### Added
- Support for the PostgreSQL service
- Support for new operations in the Identity Domains service
- Support for enabling, disabling, and renewing SSL/TLS in the Big Data service
- Support for diarization in the AI Speech service
- Support for Capacity Topology API in the Compute service
 
### Breaking Changes
- The type of property `Status` was changed from `*string` to `MyRequestStatusEnum` in the `MyRequest` model in the Identity Domains service


## 65.52.1 - 2023-11-07
### Added
- Support for Java Management Service Downloads
- Support for creating autonomous dataguard associations in the Database service
- Support for SaaS administrative user configurations for autonomous database in the Database service
- Support for macOS in the the Java Management service
- Support for distribution and management of deployment rule sets in the Java Management service
- Support for new download location of Oracle Java runtime binaries in the Java Management service
- Support for exporting data across regions in the Java Management service


## 65.52.0 - 2023-10-31
### Added
- Support for calling Oracle Cloud Infrastructure services in the us-saltlake-2 region
- Support for disaster recovery of load balancers, network load balancers and file systems in the Disaster Recovery service
- Support for performing disaster recovery drills in the Disaster Recovery service
- Support for enterprise SKUs and extensibility in the Stack Monitoring service
- Support for metric extensions in the Stack Monitoring service
- Support for baseline and anomaly detection in the Stack Monitoring service
- Support for integration with Database Management service in the MySQL HeatWave service
- Support for MySQL database management in the Database Management service
- Support for database firewalls in the Data Safe service
 
### Breaking Changes
- The properties `CompartmentId` and `UserAssessmentId` were removed from the `ProfileAggregation` model in the Data Safe service


## 65.51.0 - 2023-10-24
### Added
- Support for optional parameters for autonomous container database create and update operations in the Database service
- Support for maintenance runs for autonomous container database resources in the Database service
- Support for runtime unsupported connections for Oracle Database and MySQL database types in the Database Tools service
- Support for PostgreSQL, Generic JDBC connections with runtime unsupported in the Database Tools service
- Support for resource locking in the Database Tools service
- Support for proxy sessions for Oracle database connections in the Database Tools service
- Support for global active tables in the NoSQL Database service
- Support for application dependency management (ADM) remediation features in the Application Dependency Management service
- Support for additional connections types for Amazon Kinesis, Amazon Redshift, Elasticsearch, Generic, Google BigQuery, Google Cloud Storage and Redis Database resources in the Golden Gate service
- Support for optional parameters for the list alarms status operation in the Monitoring Service
 
### Breaking Changes
- Support for retries by default on operations of the Database Tools service
- Support for retries by default on operations of the Monitoring service
- The property `OpcRetryToken` was removed from `ChangeDatabaseToolsPrivateEndpointCompartmentRequest` and `ChangeDatabaseToolsConnectionCompartmentRequest` models in the Database Tools service


## 65.50.0 - 2023-10-17
### Added
- Support for the Caching Service
- Support for the Marketplace Publisher service
- Support for higher limits for network firewalls in the Network Firewall service
- Support for exporting access request reports in the Lockbox service
- Support for storage mounts for jobs and notebooks in the Data Science service
- Support for unified agent operational metrics for the service configurations in the Logging Management service
- Support for Dynamic refresh for custom certs

### Breaking Changes
- The properties `DisplayName` and `RqsType` were removed in the `Parameter` model in the Logging Management service
- The enum members `EnumString` and `RqsFilter` were remoeved from the `mappingParameterTypeEnum` in the `Parameter` model in the Logging Management service
- The property `ServiceStage` was removed in the `ListServicesRequest` model in the Logging Management service
- The models `TcpApplication` and `UdpApplication` were removed in the Network Firewall service
- The type `DecryptionProfileTypeEnum` was removed in the model `DecryptionProfile` in the Network Firewall service
- The properties `MappedSecrets`, `ApplicationLists`, `UrlLists`, `IpAddressLists`, `SecurityRules`, `DecryptionRules` and `DecryptionProfiles` were removed in the model `CreateNetworkFirewallPolicyDetails` in the Network Firewall service
- The type `DecryptionRuleActionEnum` was removed in the model `DecryptionRule` in the Network Firewall service
- The type of property `Action` was changed to `DecryptionActionTypeEnum` in the model `DecryptionRule` in the Network Firewall service
- The property `Sources` has been replaced by `SourceAddress` in the models `SecurityRuleMatchCriteria` and `DecryptionRuleMatchCriteria` in the Network Firewall service
- The property `Destinations` has been replaced by `DestinationAddress` in the models `SecurityRuleMatchCriteria` and `DecryptionRuleMatchCriteria` in the Network Firewall service
- The type `MappedSecretTypeEnum` was removed in the model `MappedSecret` in the Network Firewall service
- The type of property `Type` was changed to `InspectionType` in the model `MappedSecret` in the Network Firewall service
- The properties `ApplicationLists`, `UrlLists`, `IpAddressLists`, `SecurityRules`, `DecryptionRules`, `DecryptionProfiles`, `MappedSecrets` and `IsFirewallAttached` were removed in the model `NetworkFirewallPolicy` in the Network Firewall service
- The types `SecurityRuleActionEnum` and `SecurityRuleInspectionEnum` were removed in the model `SecurityRule` in the Network Firewall service
- The type of property `Action` was changed to `TrafficActionTypeEnum` in the model `SecurityRule` in the Network Firewall service
- The type of property `Inspection` was changed to `TrafficInspectionTypeEnum` in the model `SecurityRule` in the Network Firewall service
- The property `Applications` has been replaced by `Application` in the model `SecurityRuleMatchCriteria` in the Network Firewall service
- The property `Urls` has been replaced by `Url` in the model `SecurityRuleMatchCriteria` in the Network Firewall service
- The properties `MappedSecrets`, `ApplicationLists`, `UrlLists`, `IpAddressLists`, `SecurityRules`, `DecryptionRules` and `DecryptionProfiles` were removed in the model `UpdateNetworkFirewallPolicyDetails` in the Network Firewall service


## 65.49.4 - 2023-10-10
n### Added
- Support for creating flow log type capture filters in the Virtual Cloud Network service
- Support for importing and exporting metadata in Data Integration service
- Support for displaying resource usage information on autonomous vm cluster get operations in the Database service
- Support for displaying resource usage information for the list of autonomous container databases on autonomous vm cluster get operations in the Database service
- Support for pluggable database with enhanced features in the Database service
- Support for exporting container and kubernetes app listings in the Marketplace service
- Support for work request statuses for export container and kubernetes app listings in the Marketplace service


## 65.49.3 - 2023-10-03
### Added 
- Support for elastic resource pools in the Database service
- Support for private endpoints in the Data Science service
- Support for File System Service (FSS) as transfer medium for data export and import in the Database Migration service
- Support for new optional parameters on replica create, update and list operations in the MySQL Heatwave service
- Support for error 409-ResourceAlreadyExists being eventually consistent


## 65.49.2 - 2023-09-26
### Added
- Support for listing compute performances and storage performances in Database service
- Support for private endpoints for external key managers in Key Management service
- Support for additional parameters in vaults and keys for external key managers in Key Management service
- Support for domains while creating integration instances in Oracle Integration Cloud service


## 65.49.1 - 2023-09-12
### Added
- Support for SQL tuning sets in Database Management service
- Support for announcement chaining in Announcements service
- Support for automatic promotion of hosts in Stack Monitoring service
- Support for face detection in AI Vision service
- Support for change parameters on list character sets operation in Database Management service
- Support for displaying software sources attached to a managed instance group in OS Management service


## 65.49.0 - 2023-09-05
### Added
- Support for queue channels in the Queue Service
- Support for entity lineage retrieval and asynchronous glossary export in the Data Catalog service
- Support for filtering and sorting while listing work requests in the Container Instances service
- Support for the ability to create support requests for various support ticket types (TECH,LIMIT, ACCOUNT) in the Customer Incident Management Service
- Endpoint changed from https://incidentmanagement.{region}.{domainAndTopLevelDomain} to https://incidentmanagement.{region}.oci.{domainAndTopLevelDomain} (e.g. https://incidentmanagement.us-phoenix-1.oraclecloud.com to https://incidentmanagement.us-phoenix-1.oci.oraclecloud.com) in the Customer Incident Management Service
 
### Breaking Changes 
- The type of property `Region` was changed from `RegionEnum` to `*string` in the models `Resource` and `CreateResourceDetails` in the Customer Incident Management Service
- The models `AvailabilityDomain`, `RegionEnum`, `CreateUserRequest`, and `UserClient` were removed from the Customer Incident Management Service
- The type of property `ProblemType` was changed from `string` to `ProblemType` in the `ValidateUserRequest` model in the Customer Incident Management Service
- The property `Source` was removed from the model `GetStatusRequest` in the Customer Incident Management Service
- The property `ProblemType` was renamed to `Problemtype` in the model `GetIncidentRequest` in the Customer Incident Management Service
- The property `AvailabilityDomain` was removed from the models `Resource` and `CreateResourceDetails` in the Customer Incident Management Service
- The property `Country` was removed from the model `CreateUserDetails` in the Customer Incident Management Service


## 65.48.0 - 2023-08-29
### Added 
- Support for creating and updating network monitors in the Application Performance Monitoring Synthetics service
- Support for integration of GoldenGate service for replication in the Database Migration Service
- Support for displaying resource usage information on autonomous container database and cloud autonomous vm cluster get operations in the Database service
- Support for FastConnect Media Access Control Security (MACSec) fail open option in the Network Monitoring service
- Support for generic bare metal types and configuration maps in compute instance platform configuration in the Compute service
- Support for encrypted FastConnect in the Network Monitoring service
- Support for new parameters on customer premises equipment and virtual circuit create operations in the Network Monitoring service
- Support for virtual circuit associated tunnels in the Network Monitoring service
- Support for additional parameters on dynamic routing gateway create and update operations in the Network Monitoring service
- Support for assigning an IPv6 address to a compute instance during instance launch or secondary VNIC attach in the Compute service      
 
### Breaking Changes
- The models `AnalyticsCluster`, `AnalyticsClusterMemoryEstimate`, `AnalyticsClusterMemoryEstimateStatus`, `AnalyticsClusterNode`, `AnalyticsClusterSchemaMemoryEstimate`, `AnalyticsClusterSummary`, `AnalyticsClusterTableMemoryEstimate`, `UpdateAnalyticsClusterDetails`, `AddAnalyticsClusterRequest`, `DeleteAnalyticsClusterRequest`, `GenerateAnalyticsClusterMemoryEstimateRequest`, `GetAnalyticsClusterRequest`, `RestartAnalyticsClusterRequest`, `StartAnalyticsClusterRequest`, `StopAnalyticsClusterRequest`, `UpdateAnalyticsClusterRequest`, `DeleteAnalyticsClusterResponse`, `GetAnalyticsClusterMemoryEstimateResponse`, `RestartAnalyticsClusterResponse`, `StartAnalyticsClusterResponse`, `StopAnalyticsClusterResponse`, `UpdateAnalyticsClusterResponse` were removed in the MySQL Database service
- The properties `IsAnalyticsClusterAttached` and `AnalyticsCluster` were removed from `DbSystem` and `DbSystemSummary` models in the MySQL Database service
- The enum member `ANALYTICSCLUSTER` was removed from the enum `IsSupportedForEnum` in the models `ShapeSummary` and `ListShapesRequest` in the MySQL Database service
- The enum members `ADD_ANALYTICS_CLUSTER`, `UPDATE_ANALYTICS_CLUSTER`, `DELETE_ANALYTICS_CLUSTER`, `START_ANALYTICS_CLUSTER`, `STOP_ANALYTICS_CLUSTER`, `RESTART_ANALYTICS_CLUSTER`, `GENERATE_ANALYTICS_CLUSTER_MEMORY_ESTIMATE` were removed from the enum `WorkRequestOperationType` in the MySQL Database service
- The property `IsAnalyticsClusterAttached` was removed from the model `ListDbSystemsRequest` in the MySQL Database service
- The operations `AddAnalyticsCluster`, `DeleteAnalyticsCluster`, `GenerateAnalyticsClusterMemoryEstimate`, `GetAnalyticsCluster`, `GetAnalyticsClusterMemoryEstimate`, `RestartAnalyticsCluster`, `StartAnalyticsCluster`, `StopAnalyticsCluster`, `UpdateAnalyticsCluster` were removed from the `DbSystemClient` in the MySQL Database service


## 65.47.2 - 2023-08-22
### Added 
- Support for Compute Cloud at Customer service
- Support for warehouse data objects in the Operations Insights service
- Support for standard queries on operations Insights data objects in the Operations Insights service
- Support for database in memory on autonomous database create operations in the Database service


## 65.47.1 - 2023-08-15
### Added
- Support for credential stores, including Single Sign-On support, for deployments in the GoldenGate service
- Support for container security contexts in the Container Instances service
- Support for placement constraints and cluster configurations on cluster networks in the Compute service


## 65.47.0 - 2023-08-08
### Added
- Support for backup retention on autonomous database create operations in the Database service
- Support for exclude tables for replication in the Database Migration service
- Support for adding and updating auto failover maximum data loss limits for local autonomous data guards in the Database service
- Support for limiting networking diagram ingestion in the Networking Monitoring service
- Support for new operations for deployment upgrades in the GoldenGate service
- Support for getting model type information and base model versions while creating language custom models in the AI Language service
- Support for support field in class metric in the AI Language service
- Support for Compute Cloud at Customer resource type in the Operator Access Control service
- Support for managing account management info, account recovery settings, app roles, apps, app status changers, grants, identity propagation trusts and settings, request-able groups, requests, security questions, OAuth tokens, and user attribute settings in the Identity Domains service
 
### Breaking Changes
- Support for retries by default on operations in Operator Access Control service
- IsInternetAccessAllowed is removed from CreateIpv6Details, UpdateIpv6Details and Ipv6 models in Networking Monitoring service
- PublicIpAddress is removed from Ipv6 model in Networking Monitoring service
- Ipv6CidrBlock is removed from Vcn and CreateVcnDetails model in Networking Monitoring service
- Ipv6PublicCidrBlock is removed from Vcn and Subnet model in Networking Monitoring service


## 65.46.0 - 2023-08-01
### Added
- Support for the Exadata Fleet Update service
- Support for REST-based log collection, multi-conditional labels, and collection properties in the Logging Analytics service
- Support for Kubernetes cluster credential rotation in the Container Engine for Kubernetes service
- Support for zero-downtime features in the Fusion Apps as a Service service
- Support for news reports in the Operations Insights service
  
### Breaking Changes
- The enum type `TaskTypeAccelerationMaintenance` was removed from the `TaskTypeEnum` enum in the `TaskType` model in the Logging Analytics service
- The enum type `ListScheduledTasksTaskTypeAccelerationMaintenance` was removed from the `ListScheduledTasksTaskTypeEnum` enum in the `ListScheduledTasksRequest` model in the Logging Analytics service


## 65.45.0 - 2023-07-25
### Added
- Support for composing multiple document service custom key value models into one single model in Document Understanding Service
- Support for custom hostname in the Compute service
- Support for cloud subscription in the Organizations service
- Support for automatic backup download in the GoldenGate service
- Support for creating single use (non-recurring) budgets in the Budgets service
 
 
### Breaking Changes
- Default Retries enabled in Budgets service
- The properties `ClassicSubscriptionId`, `IsClassicSubscription`, `RegionAssignment`, `LifecycleState`, `StartDate` and `EndDate` were removed from the models `AssignedSubscription`, `AssignedSubscriptionSummary`, `Subscription` and `SubscriptionSummary` in the Organizations service
- The property `PaymentModel` has been removed from `Subscription` and `SubscriptionSummary` models in the Organizations service
- The properties `SubscriptionTier`, `IsGovernmentSubscription`, `Promotion`, `PurchaseEntitlementId`, `Skus`, `CsiNumber`, `CloudAmountCurrency`, `CustomerCountryCode, and `ProgramType` have been removed from `AssignedSubscription` and `Subscription` models in the Organizations service
- The property `OrderIds` has been removed from `AssignedSubscription` model in the Organizations service
- The EnumMembers `UPDATING`, `DELETING` and `DELETED` were removed from the enum `SubscriptionLifecycleState` in the Organizations service


## 65.44.0 - 2023-07-18
### Added
- Support for calling Oracle Cloud Infrastructure services in the mx-monterrey-1 region
- Support for Kerberos and LDAP with NFSv3 in the File Storage service
- Support for capacity reservation checks for movable compute instances in the Disaster Recovery service
- Support for Oracle MFT monitoring in the Stack Monitoring service
- Support for OS patching in the Big Data service
- Support for master and utility nodes in the Big Data service
- Support for connectivity testing in the GoldenGate service
 
### Breaking Changes
- The type of property `SizeInBytes` was changed from `*float32` to `*int64` for the `DeploymentBackup`, `DeploymentBackupSummary`, `TrailFileSummary`, and `TrailSequenceSummary` in the GoldenGate service
- The property `FunctionId` was made mandatory in the model `UpdateInvokeFunctionUserDefinedStepDetails` in the Disaster Recovery service
- The properties `RunOnInstanceId` and `ScriptCommand` were made mandatory in the model `UpdateRunLocalScriptUserDefinedStepDetails` in the Disaster Recovery service
- The properties `RunOnInstanceId` and `ObjectStorageScriptLocation` were made mandatory in the model `UpdateRunObjectStoreScriptUserDefinedStepDetails` in the Disaster Recovery service
- The properties `FunctionId` and `FunctionRegion` were made mandatory in the model `InvokeFunctionStep` in the Disaster Recovery service
- The property `AdditionalCapabilities` was removed from the models `Container` and `CreateContainerDetails` in the Container Instances service


## 65.43.0 - 2023-07-11
### Added
- Support for specifying default snapshot enablement, verified response codes, client certificate details, and request authentication schemes when creating or updating synthetic monitors in the Application Performance Monitoring service
- Support for address rules, address verification, and requesting addresses in the OSP Gateway service
- Support for synchronous operations in the Document Understanding service
- Support for migration without SSH to database hosts (DMS) in the Database Migration service
- Support for processing workload mappings in the Container Engine for Kubernetes service
- Support for Salesforce, MySQL HeatWave, and Oracle EBS, Sieble, and PeopleSoft connectors in the Data Integration service
- Support for updating the envelope key of a volume backup in the Block Volume service
 
### Breaking Changes
- Support for retries by default on operations of the OSP Gateway service
- The type of property `BillingAddress` was changed from `*BillingAddress` to `*Address` in the `Subscription` and `SubscriptionSummary` models in the OSP Gateway service


## 65.42.0 - 2023-06-27
### Added
- Support for calling Oracle Cloud Infrastructure services in the eu-frankfurt-2 region
- Support for the OS Management Hub service
- Support for changing the key store type, and rotating keys, on Exadata Cloud at Customer in the Database service
- Support for launching VM database systems using Ampere A1 shapes in the Database service
- Support for additional currencies and countries on paid listings in the Marketplace service
- Support for ECPU integration in the License Manager service
- Support for freeform and defined tags on resources in the Generic Artifacts service
- Support for SQL endpoints in the Data Flow service
- Support for setting replication delays on channels in the MySQL Database service
- Support for setting how channels handle replicated tables with no primary key in the MySQL Database service
- Support for SQL Plan Management (SPM) in Database Management service
 
 
### Breaking Changes
- Support for retries by default on operations of the Generic Artifacts service


## 65.41.1 - 2023-06-20
### Added
- Support for serial console access in the Database service
- Support for an increased storage size limit of up to 384 TBs in the Database service
- Support for network security group (NSG) support for private database registrations / private endpoints in the Database Migration service
- Support for document classification on documents of more than one page in the Data Labeling service
- Support for importing datasets in the Data Labeling service
- Support for specifying a shape when creating applications in the Functions service
- Support for creating and managing pools in the Data Flow service
- Support for specifying certificate parameters when creating or updating a node in the Roving Edge Infrastructure service
- Support for certificate management in the Roving Edge Infrastructure service
- Support for upgrade bundle management in the Roving Edge Infrastructure service


## 65.41.0 - 2023-06-13
### Added
- Support for the OCI Control Center service
- Support for resource quotas and limits in the Usage service
- Support for allowing users to select the billing interval of deleted ESXi hosts while adding new ESXi hosts in the VMWare Solution service
- Support for custom key/value pairs and custom document classification in the AI Document service
- Support for namespace-prefixed domains in the Object Storage service
- Support for getting the full path to a pre-authenticated request in the Object Storage service
- Support for Java migration analysis, performance tuning recommendations, and JDK LCM customization in the Java Management service
- Support for the TCPS protocol for cloud databases in the Operations Insights service
- Support for AIX hosts that are monitored via Enterprise Manager in the Operations Insights service
 
### Breaking Changes
- The return type of property `Capacity` was changed from `*float32` to `*float64` in `datastore_summary` model in the VMWare Solution service


## 65.40.1 - 2023-06-06
### Added
- Support for calling Oracle Cloud Infrastructure services in the `eu-madrid-2` region
- Support for bulk include/exclude of migration objects in the Database Migration service
- Support for Kafka cluster profiles, including dedicated Kafka broker nodes, in the Big Data service
- Support for MySQL HeatWave Lakehouse in the MySQL Database service
- Support for capacity reports in the Compute service


## 65.40.0 - 2023-05-30
### Added
- Support for policy-based snapshots in the File Storage service
- Support for creating and updating a VM cluster network with disaster recovery network support in the Database service
- Support for setting a management dashboard or saved search to be shared across OCI Observability and Management services in the Management Dashboard service
  
### Breaking Changes
- The property `Port` was deprecated and made optional in the `ScanDetails` model in the Database service


## 65.39.0 - 2023-05-23
### Added
- Support for CRI-O parsing in the Logging service
- Support for retrieving the resource availability domain when getting Exadata infrastructure or VM clusters in the Database service
- Support for specifying database servers when creating dedicated autonomous databases in the Database service
- Support for secondary egress zones in the DNS service
     
### Breaking Changes
- The models `LogIncludedSearch`, `LogIncludedSearchSummaryCollection`, `ListLogIncludedSearchesRequest` and `ListLogIncludedSearchesResponse` were removed in the Logging service
- The property `Keys` was made required in the `UnifiedAgentCsvParser` and `UnifiedAgentTsvParser` models in the Logging service
- The property `Patterns` was made required in the `UnifiedAgentGrokParser` and `UnifiedAgentMultilineGrokParser` models in the Logging service
- The properties `Sources` and `Destination` were made required in the `UnifiedAgentLoggingConfiguration` model in the Logging service
- The property `Format` was made required in the `UnifiedAgentMultilineParser` model in the Logging service
- The property `Expression` was made required in the `UnifiedAgentRegexParser` model in the Logging service
- The property `Paths` was made required in the `UnifiedAgentTailLogSource` model in the Logging service
- The property `Channels` was made required in the `UnifiedAgentWindowsEventSource` model in the Logging service 
- The operations `GetLogIncludedSearch` and `ListLogIncludedSearches` were removed from the `LoggingManagementClient` in the Logging service
- A new required property `ExternalDownstreams` was added in the `Zone` model in the DNS service


## 65.38.0 - 2023-05-16
### Added
- Support for self-service integration in the Fusion Apps as a Service service  
 
### Breaking Changes
- The models `AttachExistingInstanceDetails`, `CreateNewInstanceDetails`, `CreateOicServiceInstanceDetails`, `CreateServiceInstanceDetails`, `FawAdminInfoDetails` and `CreateOaxServiceInstanceDetails` were removed from the Fusion Apps as a Service service
- The enum `ActionEnum` was removed from the `CreateServiceAttachmentDetails` model in the Fusion Apps as a Service service
- The property `Action` was removed from the `ServiceAttachment` model in the Fusion Apps as a Service service


## 65.37.1 - 2023-05-09
### Added
- Support for the Access Governance service
- Support for creating, updating, listing and downloading one-off patches in the Database service
- Support for changing disaster recovery configurations of remote autonomous databases in the Database service
- Support for scheduling automatic backups in the Database service
- Support for provisioning Software-Defined Data Centers (SDDCs) using standard bare metal shapes, with Block   Storage as the datastore, in the VMWare Solution service
- Support for parity with the configuration options of the Compute service in the Compute Autoscaling service


## 65.37.0 - 2023-05-02
### Added
- Support for calling Oracle Cloud Infrastructure services in the `eu-jovanovac-1` region
- Support for bring-your-own-license TLS and ORDS certificates in the Database service
- Support for tags in the Stack Monitoring service
- Support for GPU shapes for model deployments in the Data Science service
- Support for returning networking details of instances in the Visual Builder service
- Support for high-memory VMs in the Compute service
- Support for integrating with the Integration Cloud service in the Process Automation service
- Support for managing on-demand node upgrades in node pools in the Container Engine for Kubernetes service
     
### Breaking Changes
- The model `UpdateVirtualNodeDetails` was removed from the Container Engine for Kubernetes service
- Support for retries by default on operations of the Process Automation service


## 65.36.1 - 2023-04-25
### Added
- Support for enabling mTLS authentication with Listener and for providing custom value for TLS port and Non-TLS Port during AVM Cluster Creation in Database service
- Support for usedDataStorageSizeInGbs property for autonomous database in the Database service
- Support for csiNumber organization in Tenant Manager Control Plane service
- Support for creating and updating an infrastructure with LACP support in Database service
- Support for changePrivateEndpointOutboundConnection operation in Integration Cloud service
- Support for Enable Process in Integration Cloud service
- Support for Disaster Recovery, DR enablement, switchover, and failover feature in Fusion Apps service
- Support for discovery and monitoring of External Exadata infrastructure in Database Management Service

## 65.36.0 - 2023-04-18
### Added
- Support for private endpoints in the Digital Assistant service
- Support for canceling backups in the Database service
- Support for improved labeling of key/value pairs in the Data Labeling service  
 
### Breaking Changes
- Support for retries by default on operations of the Digital Assistant service
- The property `LifetimeLogicalClock` was removed from the models `Record`, `Dataset` and `Annotation` in the Data Labeling service
- The property `OpcRetryToken` was removed from the models `ConfigureDigitalAssistantParametersRequest`, `RotateChannelKeysRequest`, `StartChannelRequest`, `StopChannelRequest` in the Data Labeling service
- The property `DigitalAssistantId` was renamed to `Id` in the `ListDigitalAssistantsRequest` model in the Data Labeling service
- The property `IsLatestSkillOnly` was renamed to `IsLatestVersionOnly` in the `ListPackagesRequest` model in the Data Labeling service
- The property `IsLatestSkillOnly` was renamed to `IsLatestVersionOnly` in the `ListPackagesRequest` model in the Data Labeling service
- The property `SkillId` was renamed to `Id` in the `ListSkillsRequest` model in the Data Labeling service
- The properties `AuthorizationEndpointUrl` and `SubjectClaim` were made optional in the `AuthenticationProvider` model in the Data Labeling service

## 65.35.0 - 2023-04-11
### Added
- Support for rotation of certificates on autonomous VM clusters on Exadata Cloud at Customer in the Database service
- Support for ACD and OKV wallet naming for autonomous databases and dedicated autonomous databases on Exadata Cloud at Customer in the Database service
- Support for Exadata cloud service application virtual IPs (VIPs) in the Database service
- Support for additional manageability features for large sensitive data models and masking policies in the Data Safe service
- Support for getting user profile details and assignments for databases and fleets in the Data Safe service
- Support for enabling ADDM spotlight for databases in the Operations Insights service
 
### Breaking Changes
- The property `AdditionalDatabaseStatus` was removed from the models `AutonomousDatabase`, `AutonomousDatabaseSummary`, `AutonomousDataWarehouse`and `AutonomousDataWarehouseSummary` in the Database service


## 65.34.0 - 2023-04-04
### Added
- Support for pre-emptible worker nodes in the Container Engine for Kubernetes service
- Support for larger data storage (now up to 128TB) in the MySQL Database service
- Support for HTTP health checks for HTTPS backend sets in the Load Balancer service  
     
### Breaking Changes
- The property `BackendSetName` was made required in the `ForwardToBackendSet` model in the Load Balancer service
- Support for the Data Connectivity Management service was removed


## 65.33.1 - 2023-03-28
### Added
- Support for ACD and OKV wallet naming for autonomous databases and dedicated autonomous databases on Exadata Cloud at Customer in the Database service
- Support for validating the credentials of a connection in the DevOps service
- Support for GoldenGate Replicat performance profiles when creating a migration in the Database Migration service
- Support for connection diagnostics on registered databases in the Database Migration service
- Support for launching bare metal instances in an RDMA network in the Compute service


## 65.33.0 - 2023-03-21
### Added
- Support for backup automation integration with the Database Recovery service in the Database service
- Support for changing the disaster recovery configuration of an autonomous database in remote regions of its disaster recovery association in the Database service
- Support for creating a remote disaster recovery association clone of an autonomous database in the Database service
- Support for managed build stages to be configured to use custom shape build runners in the DevOps service
- Support for listing pre-built functions and creating functions from pre-built functions in the Functions service
- Support for connections types for database resources of type Amazon S3, HDFS, SQL Server, Java Messaging service, Mongo DB, Oracle NoSQL, and Snowflake in the GoldenGate service

### Changes
- Upgraded golang.org/x/sys package version to v0.6.0

### Breaking Changes
- The enum value `LAKE_HOUSE_CONNECTION` was renamed to `LAKE_CONNECTION` in the enum ModelTypeEnum in the Connection, ConnectionDetails, ConnectionSummary, CreateConnectionDetails and UpdateConnectionDetails models in the Data Integration Service
- The enum value `LAKE_HOUSE_DATA_ASSET` was renamed to `LAKE_DATA_ASSET` in the enum ModelTypeEnum in the DataAsset, CreateDataAssetDetails, DataAssetSummary, and UpdateDataAssetDetails models in the Data Integration Service
- `DefaultValue` is now a required param in `BuildPipelineParameter` model in the Devops service


## 65.32.1 - 2023-03-14
### Added
- Support for the Identity Domains service
- Support for long-term backups for autonomous databases on Exadata Cloud at Customer in the Database service
- Support for database OS patching in the Database service
- Support for managing enhanced clusters, cluster add-ons, and serverless virtual node pools in the Container Engine for Kubernetes service
- Support for templates and copy object requests in the Data Integration service
- Support for maintenance features in the GoldenGate service
- Support for `AMD_MILAN_BM_GPU` configuration type on instances in the Compute service
- Support for host storage metrics and network metrics as part of host capacity planning in the Operations Insights service


## 65.32.0 - 2023-03-07
### Added
- Support for creating and updating autonomous database long-term backup schedules in the Database service
- Support for creating, updating, and deleting autonomous database long-term backups in the Database service
- Support for model deployment resources to use customized container images containing runtime dependencies of ML models and custom web servers to handle inference requests in the Data Science service
- Support for using the compartmentIdInSubtree parameter when summarizing management agent counts in the Management Agent Cloud service
- Support for getting agent property details in the Management Agent Cloud service
- Support for filtering by gateway ID when listing agents in the Management Agent Cloud service
- Support for the Hebrew and Greek languages during AI language text translation in the AI Language service
- Support for auto-detection when analyzing text with pre-trained models in the AI Language service
- Support for specifying update operation constraints when updating an instance in the Compute Service
- Support for disaster recovery in the Content Management service
- Support for advanced autonomous databases insights in the Operations Insights service
     
### Breaking Changes
- Support for retries by default on operations of the Analytics Cloud service
- The enum member `ACTIVE` was removed from the enum LifecycleDetailsActive is removed from OCE service


## 65.31.1 - 2023-02-28
### Added
- Support for calling Oracle Cloud Infrastructure services in the eu-dcc-rating-1, eu-dcc-rating-2, eu-dcc-dublin-1, eu-dcc-dublin-2, and eu-dcc-milan-2 regions
- Support for on-demand bootstrap script execution in the Big Data Service


## 65.31.0 - 2023-02-21
### Added
- Support for async jobs in the AI Anomaly Detection service
- Support for specifying algorithm hints and windows sizes during model training in the AI Anomaly Detection service
- Support for specifying a sensitivity value during model detection in the AI Anomaly Detection service
- Support for discovery and monitoring of external Oracle database infrastructure components in the Database Management service   
 
### Breaking Changes
- The type for property `SystemTags` was changed from `map[string]map[string]interface{}` to `map[string]interface{}` for `ProjectSummary`, `Project`, `ModelSummary`, `Model`, `DataAssetSummary`, `DataAsset`, `AiPrivateEndpointSummary`, `AiPrivateEndpoint` models in the AI Anomaly Detection service
- Support for retries by default on operations of the AI Anomaly Detection service


## 65.30.0 - 2023-02-14
### Added
- Support for the Visual Builder Studio service
- Support for the Autonomous Recovery service
- Support for selecting specific database servers when creating autonomous VM clusters in the Database service
- Support for creating autonomous VMs during the creation of autonomous VM clusters in the Database service

### Breaking Changes
- Support for retries by default on operations of the Compute service


## 65.29.0 - 2023-02-07
### Added
- Support for changing Data Guard role of a database instance within the Database service
- Support for listing autonomous container database versions in the Database service
- Support for specifying a database version when creating or updating an autonomous container database in the Database service
- Support for specifying an eCPU count when creating or updating autonomous shared databases in the Database service
- Support for Helm attestation and Helm arguments on deploy operations in the DevOps service
- Support for uploading master key wallets for deployments in the GoldenGate service
- Support for custom configurations in the Operations Insights service
- Support for refreshing the session token in SessionTokenAuthenticationDetailsProvider
     
### Breaking Changes
- The property `CpuCoreCount` has been made optional in `AutonomousDatabase` and `AutonomousDatabaseSummary` model in the Database service


## 65.28.3 - 2023-01-31
### Added
- Support for ECPU billing for autonomous databases and dedicated autonomous databases on Exadata Cloud at Customer in the Database service
- Support for providing a vault secret ID when creating or updating autonomous shared databases in the Database service
- Support for including ORDS and database transform URLs as autonomous database connections in the Database service
- Support for role-based access control on OpenSearch clusters in the Search service
- Support for managed shell stages on deployments in the DevOps service
- Support for memory encryption on confidential VMs in the Compute service
- Support for configuration items, and reporting ownership of configuration items, in the Application Performance Monitoring service


## 65.28.2 - 2023-01-24
### Added
- Support for the Cloud Migrations service
- Support for setting up custom private IPs while creating private endpoints in the Database service
- Support for machine learning pipelines in the Data Science service
- Support for personally identifiable information detection in the AI Language service


## 65.28.1 - 2023-01-17
### Added
- Support for calling Oracle Cloud Infrastructure services in the us-chicago-1 region
- Support for cross-region replication in the File Storage service
- Support for setting up private DNS on ExaCS systems during provisioning in the Database service
- Support for elastic storage expansion on infrastructure resources for Exadata Cloud at Customer in the Database service
- Support for target versions during infrastructure patching on Cloud Exadata infrastructure in the Database service
- Support for creating model version sets in the model catalog in the Data Science service
- Support for associating a model with a model version set in the Data Science service
- Support for custom key/value annotations on documents in the Data Labeling service
- Support for configurable timeouts in the Service Mesh service


## 65.28.0 - 2022-12-13
### Added
- Support for the Queue service
- Support for Intel X9 shapes when launching VM database systems in the Database service
- Support for enabling, disabling, and editing Database Management service connections on pluggable databases in the Database service
- Support for availability configurations and maintenance window schedules on synthetic monitors in the Application Performance Monitoring service
- Support for scheduling cascading deletes on a project in the DevOps service
- Support for cancelling a scheduled cascading delete on a project in the DevOps service
- Support for issue and action fields on job phases of validation and migration processes in the Database Migration service
- Support for cluster profiles in the Big Data service
- Support for egress-only services in the Service Mesh service
- Support for optional listeners and service discovery metadata on virtual deployments in the Service Mesh service
- Support for canceling work requests in the accepted state in the Service Mesh service
- Support for filtering work requests on associated resource id and operation status in the Service Mesh service
- Support for sorting while listing work requests, listing work request logs, and listing work request errors in the Service Mesh service  
 
 
### Breaking Changes
- The type for property `RouteRules` was changed from a List of `VirtualServiceTrafficRouteRule` to a List of `VirtualServiceTrafficRouteRuleDetails` in the models `UpdateVirtualServiceRouteTableDetails` and `CreateVirtualServiceRouteTableDetails` in the Service Mesh service
- The type for property `Mtls` was changed from `CreateMutualTransportLayerSecurityDetails` to `VirtualServiceMutualTransportLayerSecurityDetails` in the models `UpdateVirtualServiceDetails` and `CreateVirtualServiceDetails.` in the Service Mesh service
- The type for property `RouteRules` was changed from a List of `IngressGatewayTrafficRouteRule` to a List of `IngressGatewayTrafficRouteRuleDetails` in the models `UpdateIngressGatewayRouteTableDetails` and `CreateIngressGatewayRouteTableDetails` in the Service Mesh service
- The type for property `Mtls` was changed from `CreateIngressGatewayMutualTransportLayerSecurityDetails` to `IngressGatewayMutualTransportLayerSecurityDetails` in the models `UpdateIngressGatewayDetails` and `CreateIngressGatewayDetails` in the Service Mesh service
- The type for property `Rules` was changed from a List of `AccessPolicyRule` to a List of `AccessPolicyRuleDetails` in the models `UpdateAccessPolicyDetails` and `CreateAccessPolicyDetails` in the Service Mesh service
- Support for default retries on operations of the Service Mesh service
- Support for default retries on operations of the Database Migration service
- Support for default retries on operations of the Fusion Apps as a Service service


## 65.27.0 - 2022-12-06
### Added
- Support for the Container Instances service
- Support for the Document Understanding service
- Support for creating stacks from OCI DevOps service and Bitbucket Cloud/Server as source control management in the Resource Manager service
- Support for deployment stage level parameters in the DevOps service
- Support for PeopleSoft discovery in the Stack Monitoring service
- Support for Apache Tomcat discovery in the Stack Monitoring service
- Support for SQL Server discovery in the Stack Monitoring service
- Support for OpenId Connect in the API Gateway service
- Support for returning compartment ids when listing backups in the MySQL Database service
- Support for adding a load balancer endpoint to a DB system in the MySQL Database service
- Support for managed read replicas in the MySQL Database service
- Support for setting replication filters on channels in the MySQL Database service
- Support for replicating from a source configured without global transaction identifiers into a channel in the MySQL Database service
- Support for time zone and language preferences in the Announcements service
- Support for adding report schedules for activity auditing and alerts reports in the Data Safe service
- Support for bulk operations on alerts in the Data Safe service
- Support for Java server usage reporting in the Java Management service
- Support for Java library usage reporting in the Java Management service
- Support for cryptographic roadmap impact analysis in the Java Management service
- Support for Java Flight Recorder recordings in the Java Management service
- Support for post-installation steps in the Java Management service
- Support for restricting management of advanced functionality in the Java Management service
- Support for plugin improvements in the Java Management service
- Support for collecting diagnostics on deployments in the GoldenGate service
- Support for onboarding Exadata Public Cloud (ExaCS) targets to the Operations Insights service  
 
### Breaking Changes
- A required property `CompartmentId` was added to `PatchAlertsDetails` model in the Data Safe service
- The property `items` is changed from optional to required in `PatchAlertsDetails` model in the Data Safe service
- The property `datasafePrivateEndpointId` is changed from optional to required in the `PrivateEndpoint` model in the Data Safe service
- The properties `ListenerPort` and `ServiceName` were made required in `InstalledDatabaseDetails` model in the Data Safe service
- The property `serviceName` is is changed from optional to required in `DatabaseCloudServiceDetails` model in the Data Safe service
- The property `AutonomousDatabaseId` was made required in `AutonomousDatabaseDetails` model in the Data Safe service
- The property `OnPremConnectorId` was made required in `OnPremiseConnector` model in the Data Safe service


## 65.26.1 - 2022-11-15
### Added
- Support for mTLS authentication with listeners during Autonomous VM Cluster creation on Exadata Cloud at Customer in the Database service
- Support for providing custom values for TLS and non-TLS ports during Autonomous VM Cluster creation on Exadata Cloud at Customer in the Database service
- Support for creating multiple Autonomous VM Clusters in the same Exadata infrastructure in the Database service
- Support for listing resources associated with a job in the Resource Manager service
- Support for listing resources associated with a stack in the Resource Manager service
- Support for listing outputs associated with a job in the Resource Manager service
- Support for the Oracle distribution of Apache Hadoop 2.0 in the Big Data service


## 65.26.0 - 2022-11-08
### Added
- Support for listing local and cross-region refreshable clones in the Database service
- Support for adding multiple cloud VM clusters in the Database service
- Support for creating rollback jobs in the Resource Manager service
- Support for edge nodes in the Big Data service
- Support for Single Client Access Name (SCAN) in the Data Flow service
- Support for additional filters when listing application dependencies in the Application Dependency Management service
- Support for additional properties when reading Vulnerability Audit resources in the Application Dependency Management service
- Support for optionally passing compartment IDs when creating Vulnerability Audit resources in the Application Dependency Management service

### Breaking Changes
- The property `CertificateId` was made required in `PrivateServerConfigDetails` model in the Resource Manager service


## 65.25.0 - 2022-11-01
### Added
- Support for cloning from a backup from the last available timestamp in the Database service
- Support for third-party scanning using Qualys in the Vulnerability Scanning service
- Support for customer-provided encryption keys in the Logging Analytics service
- Support for connections for database resources in the GoldenGate service

### Breaking Changes
- HostScanAgentConfigurationVendorEnum is removed from vulnerability scanning service
- CompartmentId, TimeDataEnded and DataType properties are no longer a mandatory field in StorageWorkRequestSummary model


## 65.24.0 - 2022-10-25
### Added
- Support for the Disaster Recovery service
- Support for running code interactively with session applications using statements in the Data Flow service
- Support for language custom models and language translation in the AI Language service

### Breaking Changes
- `TextClassificationDocument` and `KeyPhraseDocument` modles are removed from  ailanguage service
- Document parameter in `BatchDetectLanguage` related models changed to `TextDocument` type

## 65.23.0 - 2022-10-04
### Added
- Support for calling Oracle Cloud Infrastructure services in the eu-dcc-milan-1 region
- Support for target host identification and SOCKS support on dynamic port forwarding sessions in the Bastion service
- Support for viewing top processes running at a particular point of time in the Operations Insights service
- Support for filtering top processes by a single process to view that process's trend over time in the Operations Insights service
- Support for creating Enterprise Manager-based Windows host targets in the Operations Insights service
- Support for creating Management Agent Cloud-based Windows and Solaris host targets in the Operations Insights service

### Breaking Changes
- The property `TargetResourcePort` was removed from the models `TargetResourceDetails` and `CreateSessionTargetResourceDetails` in the Bastion service

## 65.22.0 - 2022-09-27
### Added
- Support for search capabilities for monitored resources in the Stack Monitoring service
- Support for deleting monitored resources with their members in the Stack Monitoring service
- Support for creating host-type monitored resources in the Stack Monitoring service
- Support for associating external resources during creation of monitored resources in the Stack Monitoring service
- Support for uploading bulk data in the NoSQL Database Cloud service
- Support for examining query execution plans in the NoSQL Database Cloud service
- Support for starting and stopping clusters in the Big Data service
- Support for additional compute shapes in the Big Data service
- Support for backwards pagination in the Search service
- Support for elastic compute for Exadata Cloud at Customer in the Database service
 
### Breaking Changes
- Support for default retries on operations of the NoSQL Database Cloud service

## 65.21.0 - 2022-09-20
### Added Support for the Cloud Bridge service
- Support for the Cloud Migrations service
- Support for display banners, trails, and sizes in the GoldenGate service
- Support for generic REST data assets, flattening of data in Data Flow, and runtime information on pipelines in the Data Integration service
- Support for expanded search functionality in the Threat Intelligence service
- Support for ingest-time rules and specifying logsets and query strings during recalls in the Logging Analytics service
- Support for repository mirroring from Visual Builder Studio in the DevOps service
- Support for running a managed build stage with the source code hosted in a Visual Builder Studio repository in the DevOps service
- Support for triggering a build run based on an event in a Visual Builder Studio repository in the DevOps service
- Support for additional parameters during cost management scheduling in the Usage service
 
### Breaking Changes
- Support for retries by default on operations of the GoldenGate service
- Support for retries by default on operations of the Threat Intelligence service
- PreviousDeploymentId and DeployStageId are now mandatory parameters in operations in devops service


## 65.20.0 - 2022-09-13
### Added
- Support for calling Oracle Cloud Infrastructure services in the eu-madrid-1 region
- Support for exporting and importing larger model artifacts in the model catalog in the Data Science service
- Support for Request Based Authorization in the API Gateway service
- Support for Dynamic Authentication in the API Gateway service
- Support for Dynamic Routing Backend in the API Gateway service

### Breaking Changes
- Support for retries by default on some operations of the Data Science service

## 65.19.0 - 2022-09-06
### Added
- Support for generic REST, OCI Streaming service, and Lake House connectors in the Data Connectivity Management service
- Support for connecting to the Data Catalog service in the Data Connectivity Management service
- Support for Kerberos and SSL for HDFS operations in the Data Connectivity Management service
- Support for excel-formatted data and default columns in the Data Connectivity Management service
- Support for reporting connector usage in the Data Connectivity Management service
- Support for preferred credentials for performing privileged operations in the Database Management service
- Support for passing a content encoding when posting metrics in the Monitoring service
- Support for Session Token authentication
  
### Breaking Changes
- The operations `DeleteConnectionValidation` and `ListConnectionValidations` were removed from `DataConnectivityManagementClient` in the Data Connectivity Management service
- The operation `ListConnectionValidationsResponseEnumerator` was removed from `DataConnectivityManagementPaginators` in the Data Connectivity Management service
- The models `ListConnectionValidationsResponse`, `ListConnectionValidationsRequest` and `DeleteConnectionValidationRequest` were removed in the Data Connectivity Management service
- The return type of property `LifecycleState` was changed to `LifecycleStateEnum` from `Registry.LifecycleStateEnum` in `ListRegistriesRequest` model in the Data Connectivity Management service

## 65.18.1 - 2022-08-30
### Added
- Support for opting out of guest VM event collection, health metrics, diagnostics logs, and traces in the Database service
- Support for in-place upgrades for software-defined data centers in the VMWare Solution service
- Support for single-client access name protocol as a data source for private access channels in the Analytics Cloud service
- Support for network security groups, egress control on public datasources, and GitHub access in the Analytics Cloud service
- Support for performance-based autotuning of block and boot volumes in the Block Storage service

## 65.18.0 - 2022-08-23
### Added
- Support for the Enterprise Manager Warehouse service
- Support for additional configuration variables in the MySQL Database service
- Support for file filters in the DevOps service
- Support for support rewards redemption summaries in the Usage service
- Support for the parent tenancy of an organization to view child tenancy categories, recommendations, and resource actions in the Optimizer service
- Support for choosing prior versions during infrastructure maintenance on Exadata Cloud at Customer in the Database service

### Breaking Changes
- The property `parameters` has its object value type changed from `string` to `any`
- EmDataLakeClient is renamed to EmWarehouseClient for the EM Warehouse service.

### Changed
- Compute Out of Capacity error improvement for Go SDK

## 65.17.0 - 2022-08-16
### Added
- Support for Logging Analytics as a streaming source target in the Service Connector Hub service
- Support for data sources for logging query registration in the Cloud Guard service
- Support for custom detector rules on insight detector recipes in the Cloud Guard service
- Support for fetching data source events and problem entities in the Cloud Guard service
- Support for E3, E4, Standard3, and Optimized3 flexible compute shapes on notebooks, model deployment, and jobs in the Data Science service
- Support for streaming application logs to the Logging service in the Data Flow service
 
### Breaking Changes
- Support for retries by default on operations of the Dataflow service

## 65.16.0 - 2022-08-09
### Added
- Support for single-host software-defined data centers in the VMWare Solution service
- Support for Java download and installation in the Java Management service
- Support for lifecycle management for Windows in the Java Management service
- Support for installation scripts in the Java Management service
- Support for unlimited-installation keys in the Java Management service
- Support for configuring automatic usage tracking in the Java Management service
- Support for STANDARDX and ENTERPRISEX instance types in Integration service
- Support for additional languages and multimedia formats in transcription jobs in the AI Speech service
- Support for maintenance run history for Exadata Cloud at Customer in the Database service
- Support for Optimizer statistics monitoring and management on various database administration operations in the Database Management service
- Support for OCI Compute instances in the Operations Insights service
- Support for moving resources in the Console Dashboard service
- Support for round-robin alerting in the Application Performance Monitoring service
- Support for aggregated network data of synthetic monitors in the Application Performance Monitoring service
- Support for etags on operations in the Load Balancing service
 
 
### Breaking Changes
- The enum `UsageUnit` was replaced by `UsageUnitEnum` in the Operations Insights service
- Property `inventoryLog` changed from optional to required in the model `CreateFleetDetails` in Java Management Service

## 65.15.0 - 2022-08-02
### Added
- Support for OpenSearch in the Search service
- Support for child tables in the NoSQL Database Cloud service
- Support for private repositories in the DevOps service

### Breaking Changes
- Support for retries by default on operations of the Quotas service

## 65.14.0 - 2022-07-26
### Added
- Support for the Fusion Apps as a Service service
- Support for the Digital Media service
- Support for accessing all Terraform providers from Hashicorp Registry, as well as bringing your own providers, in the Resource Manager service
- Support for runtime configurations in notebook sessions in the Data Science service
- Support for compartmentIdInSubtree and accessLevel filters when listing management agents in the Management Agent Cloud service
- Support for filtering by type when listing work requests in the Management Agent Cloud service
- Support for filtering by agent id when listing management agent plugins in the Management Agent Cloud service
- Support for specifying size preference when requesting a data transfer appliance in the Data Transfer service
- Support for encryption of boot and block volumes associated with a cluster using customer-specified KMS keys in the Big Data service
- Support for the VM.Standard.E4.Flex shape for Cloud SQL (CSQL) nodes in the Big Data service
- Support for listing block and boot volumes, as well as block and boot volume replicas, within a volume group in the Block Volume service
- Support for dedicated autonomous databases in the Operator Access Control service
- Support for viewing automatic workload repository (AWR) data for databases added to AWRHub in the Operations Insights service
- Support for ports, protocols, roles, and SSL secrets when enabling or modifying database management in the Database service
- Support for monthly security maintenance runs in the Database service
- Support for monthly infrastructure patching for Exadata Cloud at Customer resources in the Database service
  
### Breaking Changes
- `DataMaskingActivityClient`,`FusionEnvironmentClient`, `FusionEnvironmentFamilyClient`, `RefreshActivityClient`,`ScheduledActivityClient`, and `ServiceAttachmentClient` clients were merged into a single client `FusionApplicationsClient` for the Fusion Apps as a Service service
- Properties `addressee`, `address1`, `cityOrLocality`, `stateOrRegion`, `zipcode`, `country` are changed from optional to required for ShippingAddress model in Data Transfer Service.

## 65.13.1 - 2022-07-19
### Added
- Support for calling Oracle Cloud Infrastructure services in the `mx-queretaro-1` region
- Support for the Process Automation service
- Support for the Managed Access service
- Support for extending maintenance reboot due dates on virtual machines in the Compute service
- Support for ingress routing tables on NAT gateways and internet gateways in the Networking service
- Support for container database and pluggable database discovery in the Stack Monitoring service
- Support for displaying rack serial numbers for Exadata infrastructure resources in the Database service
- Support for grace periods for wallet rotation on autonomous databases in the Database service
- Support for hosting models on flexible compute shapes with customizable OCPUs and memory in the Data Science service

## 65.13.0 - 2022-07-12
### Added
- Support for DBCS databases in the Operations Insights service
- Support for point-in-time recovery for non-highly-available database systems in the MySQL Database service
- Support for triggering reboot migration on instances with pending maintenance in the Compute service
- Support for native pod networking in the Container Engine for Kubernetes service
- Support for creating Data Guard associations with new database systems in the Database service
- Fix for double encoding in URL
  
### Breaking Changes
- The data type of the property `HostType` was changed from a List of `string` to a List of `HostTypeEnum` in ListHostInsightsRequest in the Operations Insights service
- The property `PreserveDataVolumes` was removed from the TerminateInstanceRequest in the Compute service

## 65.12.0 - 2022-07-05
### Added
- Support for backup policies returned as part of the database system list operation in the MySQL Database service
 
### Breaking Changes
- Support for retries by default on some operations of the Bastion service

## 65.11.0 - 2022-06-27
### Added
- Support for the Network Monitoring service
- Support for specifying application scan settings when creating or updating host scan recipes in the Vulnerability Scanning service
- Support for moving data into an autonomous data warehouse in the Operations Insights service
- Support for shared infrastructure autonomous database character sets in the Database service
- Support for data collection logging events on Exadata instances in the Database service
- Support for specifying boot volume VPUs when launching instances from images in the Compute service
- Support for safe-deleting nodes in the Container Engine for Kubernetes service

### Breaking Changes
- Support for retries by default on operations of the Logging Analytics service

## 65.10.0 - 2022-06-21
### Added
- Support for the Network Firewall service
- Support for smaller and larger HeatWave cluster nodes in the MySQL Database service
- Support for CSV file type datasets for text labeling and JSONL in the Data Labeling service
- Support for diagnostics in the Database Management service
  
### Breaking Changes
- Support for retries by default on operations of the Network Firewall service
- Support for retries by default on the createAnnotation operation of the Data Labeling service

## 65.9.0 - 2022-06-14
### Added
- Support for the Web Application Acceleration (WAA) service
- Support for the Governance Rules service
- Support for the OneSubscription service
- Support for resource locking in the Identity service
- Support for quota resource locking in the Limits service
- Support for returning the backup with the requested changes in the MySQL Database service
- Support for time zone in Cloud Autonomous VM (CAVM) clusters in the Database service
- Support for configuration options in the Application Performance Monitoring service
- Support for MySQL connections in the Database Tools service
 
### Breaking Changes
- Support for retries by default on operations in the Database Tools service
- Model `DatabaseToolsAllowedNetworkSources`, `DatabaseToolsVirtualSource` and `ServiceCapability`  removed in Database Tools service
- `SecretId` is a required property in `DatabaseToolsUserPasswordSecretIdDetails` model in Databasetools service

## 65.8.1 - 2022-06-07
### Added
- Support for calling Oracle Cloud Infrastructure services in the eu-paris-1 region
- Support for private endpoints in Resource Manager service
- Support downloading generated Terraform plan output in JSON or binary format in Resource Manager service
- Support for querying OPSI Data Objects in the Operations Insights service
- Added 400-ResourceDisabled to EventualConsistency retry
### Changed
- Network security groups (NSGs) are now optional for autonomous databases on private endpoints in the Database service
- Changed the scope of `DefaultSDKLogger`, `SetSDKLogger` and `NewSDKLogger` functions to public for enabling logs by code

## 65.8.0 - 2022-05-31
### Added
- Support for in-depth monitoring, diagnostics capabilities, and advanced management functionality for on-premise Oracle databases in the Database Management service
- Support for using Oracle Cloud Agent to perform iSCSI login and logout for non-multipath-enabled iSCSI attachments in the Container Engine for Kubernetes service
- Support for Fault Domain placement in the Container Engine for Kubernetes service
- Support for worker node images in the Container Engine for Kubernetes service
- Support for flexible shapes using the driverShapeConfig and executorShapeConfig properties in the Data Flow service

### Breaking Changes
- Support for retries by default on operations in the Application Dependency Management service

## 65.7.0 - 2022-05-24
### Added
- Support for the License Manager service
- Support for usage plans in the API Gateway service
- Support for packaged skill and instance metadata management, role-based access options on instance creation, and assigned ownership in the Digital Assistant service
- Support for compute capacity reservations in the VMWare Solution service
- Support for Oracle Linux 8 application streams in the OS Management service
  
### Breaking Changes
- Support for retries by default on operations in the API Gateway service
- Property `specification` is changed from optional to required from model `Deployment` and `CreateDeploymentDetails` in the API Gateway service

## 65.6.0 - 2022-05-17
### Added
- Support for information requests in the Operator Access Control service
- Support for Helm charts and repositories on deployments in the DevOps service
- Support for Application Dependency Management service scan results on builds in the DevOps service
- Support for build resources to use Bitbucket Cloud repositories for source code in the DevOps service
- Support for character set selection on autonomous dedicated databases in the Database service
- Support for listing autonomous dedicated database supported character sets in the Database service
- Support for AMD E4 flex shapes on virtual machine database systems in the Database service
- Support for terraform and improvements for cross-region ADGs in the Database service

### Breaking Changes
- Support for retries by default on GET and LIST operations in the Visual Builder service


## 65.5.0 - 2022-05-10
### Added
- Support for getting usage information for autonomous databases and Cloud at Customer autonomous databases in the Database service
- Support for the `standby` lifecycle state on autonomous databases in the Database service
- Support for BIP connections and dataflow operators in the Data Integration service

### Breaking Changes
- Support for retries by default on WAF Edge Policy GET / LIST operations in the Web Application Acceleration and Security service
- Support for retries by default on some operations in the Stack Monitoring service
- Support for retries by default on some resource discovery and monitoring operations in the Application Management service
- Support for retries by default on some operations in the MySQL Database service

## 65.4.0 - 2022-05-03
### Added
- Support for the Application Dependency Management service
- Support for platform configuration options on some bare metal shapes in the Compute service
- Support for shielded instances for BM.Standard.E4.128 and BM.Standard3.64 shapes in the Compute service
- Support for E4 dense VMs on launch and update instance operations in the Compute service
- Support for reboot migration on DenseIO shapes in the Compute service
- Support for an increased database name maximum length, from 14 to 30 characters, in the Database service
- Support for provisioned concurrency in the Functions service

### Breaking
- Support for retries by default on operations in the Vault service
- Support for retries by default on operations in the DNS service
- Support for retries by default on operations in the Content Management service
- Support for retries by default on operations in the Console Dashboard service
- Support for retries by default on Web Application Firewall operations in the Web Application Acceleration and Security service
- Support for retries by default on operations in the Data Science service

## 65.3.0 - 2022-04-26
### Added
- Support for the Service Mesh service
- Support for security zones in the Cloud Guard service
- Support for virtual test access points (VTAPs) in the Networking service
- Support for monitoring as a source in the Service Connector Hub service
- Support for creating budgets that target subscriptions and child tenancies in the Budgets service
- Support for listing shapes and specifying a shape during creation of a node in the Roving Edge Infrastructure service
- Support for bringing your own key in the Roving Edge Infrastructure service
- Support for enabling inspection of HTTP request bodies in the Web Application Acceleration and Security
- Support for cost management schedules in the Usage service
- Support for TCPS on external containers as well as non-container and pluggable databases in the Database service
- Support for autoscaling on Open Data Hub (ODH) clusters in the Big Data service
- Support for creating Open Data Hub (ODH) 0.9 clusters in the Big Data service
- Support for Open Data Hub (ODH) patch management in the Big Data service
- Support for customizable Kerberos realm names in the Big Data service
- Support for dedicated vantage points in the Application Performance Monitoring service
- Support for reactivating child tenancies in the Organizations service
- Support for punctuation and the SRT transcription format in the AI Speech service
 
### Breaking Changes
- Support for default retries on some operations in the Networking service
- Support for default retries on all operations in the Data Safe service
- Support for default retries on some additional operations in the Application Performance Monitoring service
- The deprecated parameter `RiskScore` was removed in the sighting model in the Cloud Guard service

## 65.2.0 - 2022-04-19
### Added
- Support for the Stack Monitoring service
- Support for stack monitoring on external databases in the Database service
- Support for upgrading VM database systems in place in the Database service
- Support for viewing supported VMWare software versions when listing host shapes in the VMWare Solution service
- Support for choosing compute shapes when creating SDDCs and ESXi hosts in the VMWare Solution service
- Support for work requests on delete operations in the Vulnerability Scanning service
- Support for additional scan metadata in reports, including CVE descriptions, in the Vulnerability  Scanning service
- Support for redemption codes in the Usage service

### Breaking Changes
- The property `Etag` was removed from ListRedeemableUsersResponse model in the Usage service


## 65.1.0 - 2022-04-12
### Added
- Support for bringing your own IPv6 addresses in the Networking service
- Support for specifying database edition and maximum CPU core count when creating or updating an autonomous database in the Database service
- Support for enabling and disabling data collection options when creating or updating Exadata Cloud at Customer VM clusters in the Database service
 
### Breaking Changes
- Support for retries by default on operations in the Identity service
- Support for retries by default on operations in the Operations Insights service

## 65.0.0 - 2022-04-05
### Added
- Support for content length and content type response headers when downloading PDFs in the Account Management service
- Support for creating Enterprise Manager-based zLinux host targets, creating alarms, and viewing top process analytics in the Operations Insights service
- Support for diagnostic reboots on VM instances in the Compute service

### Breaking Changes
- The return type of property LifecycleState was changed from `LifecycleState` to `TargetDatabaseLifecycleState` for TargetDatabase and TargetDatabaseSummary model in the Data Safe service

## 64.0.0 - 2022-03-29
### Added
- Support for returning the number of network ports as part of listing shapes in the Compute service
- Support for Java runtime removal and custom logs in the Java Management service
- Support for new parameters for BGP admin state and enabling/disabling BFD in the Networking service
- Support for private OKE clusters and blue-green deployments in the DevOps service
- Support for international customers to consume and launch third-party paid listings in the Marketplace service
- Support for additional fields on entities, attributes, and folders in the Data Catalog service
 
### Breaking Changes
- Support for retries by default on operations in the Marketplace service

## 63.0.0 - 2022-03-22
### Added
- Support for getting the storage utilization of a deployment on deployment list and get operations in the GoldenGate service
- Support for virtual machines, bare metal machines, and Exadata databases with private endpoints in the Operations Insights service
- Support for setting deletion policies on database systems in the MySQL Database service

### Breaking Changes
- Support for retries by default on operations in the Data Labeling service (data plane and control plane)

## 62.0.0 - 2022-03-15
### Added
- Support for Ubuntu platforms and unlimited installation keys in the Management Agent Cloud service
- Support for shielded instances in the VMWare Solution service
- Support for application resources in the Data Integration service
- Support for multi-AVM on Exadata Cloud at Customer infrastructure in the Database service
- Support for heterogeneous (VM and AVM) clusters on Exadata Cloud at Customer infrastructure in the Database service
- Support for custom maintenance schedules for AVM clusters on Exadata Cloud at Customer infrastructure in the Database service
- Support for listing vulnerabilities, vulnerability-impacted containers, and vulnerability-impacted hosts in the Vulnerability Scanning service
- Support for specifying an image count when creating or updating container scan recipes in the Vulnerability Scanning service

### Changed
- Improved error message for service error, auth provider error, upload manager and other miscellaneous errors

### Breaking Changes
- LifecycleState type in `workspace_summary` model in dataintegration service changed from `WorkspaceLifecycleStateEnum` to `WorkspaceSummaryLifecycleStateEnum`

## 61.0.0 - 2022-03-08
### Added
- Support for the Sales Accelerator license option in the Content Management service
- Support for VCN hostname cluster endpoints in the Container Engine for Kubernetes service
- Support for optionally specifying an admin username and password when creating a database system during a restore operation in the MySQL Database service
- Support for automatic tablespace creation on non-autonomous and autonomous database dedicated targets in the Database Migration service
- Support for reporting excluded objects based on static exclusion rules and dynamic exclusion settings in the Database Migration service
- Support for removing, listing, and adding database objects reported by the Cloud Premigration Advisor Tool (CPAT) in the Database Migration service
- Support for migrating Oracle databases from the AWS RDS service to OCI as autonomous databases, using the AWS S3 service and DBLINK for data transfer, in  the Database Migration service
- Support for querying additional fields of a resource using return clauses in the Search service
- Support for clusters and station clusters in the Roving Edge Infrastructure service
- Support for creating database systems and database homes using customer-managed keys in the Database service
 
### Breaking Changes
- Support for retries enabled by default on operations in the Container Engine for Kubernetes service
- Support for retries enabled by default on operations in the Resource Manager service
- Support for retries enabled by default on operations in the Search service

## 60.0.0 - 2022-03-01
### Added
- Support for DRG route distribution statements to be specified with a new match type 'MATCH_ALL' for matching criteria in the Networking service
- Support for VCN route types on DRG attachments for deciding whether to import VCN CIDRs or subnet CIDRs into route rules in the Networking service
- Support for CPS offline reports in the Database service
- Support for infrastructure patching v2 features in the Database service
- Support for auto-scaling the storage of an autonomous database, as well as shrinking an autonomous database, in the Database service
- Support for managed egress via a default networking option on jobs and notebooks in the Data Science service
- Support for more types of saved search enums in the Management Dashboard service
### Breaking Changes
- Support for retries enabled by default on some operations in the AI Vision service


## 59.0.0 - 2022-02-22
### Added
- Support for the Data Connectivity Management service
- Support for the AI Speech service
- Support for disabling crash recovery in the MySQL Database service
- Support for detector recipes of type 'threat', new detector rule of type 'rogue user', and sightings operations in the Cloud Guard service
- Support for more VM shape configurations when listing shapes in the Compute service
- Support for customer-managed encryption keys in the Analytics Cloud service
- Support for FastConnect device information in the Networking service
 
### Breaking Changes
- Update the property `riskLevel` from required to optional in `TargetDetectorDetails` in Cloud Guard service.
- Update the property `riskLevel` from required to optional in `DetectorDetails` in Cloud Guard service.
- Support for retries enabled by default on all operations in the Application Performance Monitoring control plane service

## 58.0.0 - 2022-02-15
### Added
- Support for the AI Vision service
- Support for the Threat Intelligence service
- Support for creation of NoSQL database tables with on-demand throughput capacity in the NoSQL Database Cloud service
- Support for tagging features in the Oracle Container Engine for Kubernetes (OKE) service
- Support for trace snapshots in the Application Performance Monitoring service
- Support for auditing and alerts in the Data Safe service
- Support for data discovery and data masking in the Data Safe service
- Support for customized subscriptions and delivery of announcements by email and SMS in the Announcements service
- Support for case insensitive validation for enum values
### Breaking Changes
- API `QueryOld` is removed from QueryClient in APM Traces service

## 57.0.0 - 2022-02-08
### Added
- Support for managing tablespaces in the Database Management service
- Support for upgrading and managing payment for subscriptions in the Account Management service
- Support for listing fast launch job configurations in the Data Science service

### Breaking Changes
- Support for retries enabled by default on all operations in the Application Performance Monitoring service
- Support for enum value validation when sending API requests
- The data type of the property BillToAddress was changed from `Address` to `BillToAddress` for the Invoice model of the Account Management service

## 56.1.0 - 2022-02-01
### Added
- Support for calling Oracle Cloud Infrastructure services in the ap-dcc-canberra-1 region
- Support for the Console Dashboard service
- Support for capacity reservation in the Container Engine for Kubernetes service
- Support for tagging in the Container Engine for Kubernetes service
- Support for fetching listings by image OCID in the Marketplace service
- Support for underscores and hyphens in project resource names in the DevOps service
- Support for cross-region cloning in the Database service

## 56.0.0 - 2022-01-25
### Added
- Support for OneSubscription services
- Support for specifying if a run or application is streaming or batch in the Data Flow service
- Support for updating the Instance Configuration of an Instance Pool within a Cluster Network in the Compute Management service
- Updated documentation for Cross Region ADG feature for Autonomous Database in the Database service

### Breaking Changes
- Support for retries enabled by default on all operations in the Object Storage service

## 55.1.0 - 2022-01-18
### Added
- Support for calling Oracle Cloud Infrastructure services in the me-dcc-muscat-1 region
- Support for the Visual Builder service
- Support for cross-region replication of volume groups in the Block Storage service
- Support for boot volume encryption in the Container Engine for Kubernetes service
- Support for adding metadata to records when creating and updating records in the Data Labeling service
- Support for global export formats in snapshot datasets in the Data Labeling service
- Support for adding labeling instructions to datasets in the Data Labeling service
- Support for updating autonomous dataguard associations for autonomous container databases in the Database service
- Support for setting up automatic failover when creating autonomous container databases in the Database service
- Support for setting the RECO storage size when updating a database system in the Database service
- Support for reconnecting refreshable clones to source for autonomous databases on shared infrastructure in the Database service
- Support for checking if an autonomous database on shared infrastructure can be reconnected to source, in the Database service

## 55.0.0 - 2022-01-11
### Added
- Support for calling Oracle Cloud Infrastructure services in the af-johannesburg-1 and eu-stockholm-1 regions
- Support for multiple protocols on the same listener in the Network Load Balancing service
- IPv6 support in the Network Load Balancing service
- Support for creating Enterprise Manager-based Solaris and SunOS host targets in the Operations Insights service
- Support for choosing Data Guard type (Active Data Guard or regular) on databases in the Database service

### Breaking Changes
- Support for retries enabled by default on all operations in the Java Management service'

## 54.0.0 - 2021-12-14
### Added
- Support for node replacement in the VMWare Solution service
- Support for ingestion of SQL stats metrics in the Operations Insights service
- Support for AWR hub integration in the Operations Insights service
- Support for automatically generating logical entities from filename patterns and relationships between business terms across glossaries in the Data Catalog service
- Support for automatic start/stop at scheduled times in the Database service
- Support for cloud VM cluster resources on autonomous dedicated databases in the Database service
- Support for external Hive metastores in the Big Data service
- Support for batch detection/inference in the AI Language service
- Support for dimensions on monitoring targets in the Service Connector Hub service
- Support for invoice operations in the Account Management service
- Support for custom CA trust stores in the API Gateway service
- Support for generating scoped database tokens in the Identity service
- Support for database passwords for users, for logging into database accounts, in the Identity service

### Breaking changes
- Support for retries enabled by default on some operations in the Data Catalog service
- Support for retries enabled by default on all operations in the Ocvp service

## 53.1.0 - 2021-12-07
### Added
- Support for the Application Management service
- Support for getting the inventory of JMS resources and listing Java runtime usage in a specified host in the Java Management service
- Support for categories, entity topology, and verifying scheduled tasks in the Logging Analytics service
- Support for RAC databases in the GoldenGate service
- Support for querying additional fields of a resource using return clauses in the Search service
- Support for key versions and key version OCIDs in the Key Management service

## 53.0.0 - 2021-11-30
### Added
- Support for SQL Tuning Advisor in the Database Management service
- Support for listing users and getting user details in the Database Management service
- Support for autonomous databases in the Database Management service
- Support for enabling and disabling Database Management features on autonomous databases in the Database service
- Support for the Solaris platform in the Management Agent Cloud service
- Support for cross-compartment operations in the Operations Insights service
- Support for listing deployment backups in the GoldenGate service
- Support for standard tags in the Identity service
- Support for viewing problems for deleted targets in the Cloud Guard service
- Support for choosing a platform version while creating a platform instance in the     Blockchain Platform service
- Support for custom IPSec connection tunnel internet key exchange phase 1 and phase 2 encryption algorithms in the Networking service
- Support for pagination when listing work requests corresponding to an APM domain in the Application Performance Monitoring service
- Support for the "deleted" lifecycle state on APM domains in the Application Performance Monitoring service
- Support for calling Oracle Cloud Infrastructure services in the eu-milan-1 and me-abudhabi-1 regions

### Breaking
- Support for retries enabled by default in all operations of the DevOps, Build, and Source Code Management services

## 52.0.0 - 2021-11-17
### Added
- Support for getting subnet topology in the Networking service
- Support for encrypted FastConnect resources in the Networking service
- Support for performance and high availability, as well as recommendation metrics, in the Optimizer service
- Support for optional TDE wallet passwords in the Database service
- Support for Object Storage service integration in the Big Data service

### Breaking
- Circuit breakers enabled by default in all services except Streaming and Compute
- Retries enabled by default in all operations of the Functions and Roving Edge services, and in some operations of the Streaming service.

## 51.0.0 - 2021-11-09
### Added
- Support for drill down metadata in the Management Dashboard service
- Support for operator access control on dedicated autonomous databases in the Operator Access Control service

### Breaking changes
- `OperatorControlName`, `ApproverGroupsList` and `IsFullyPreApproved` changed from optional to required in UpdateOperatorControlDetails
- `IsEnforcedAlways` changed from optional to required in UpdateOperatorControlAssignmentDetails
- `ResourceType` in OperatorControlAssignmentSummary changed return type from *string to ResourceTypesEnum
- `ApproverGroupsList`, `IsFullyPreApproved` and `ResourceType` in CreateOperatorControlDetails changed from optional to required
- `ResourceType` and `IsEnforcedAlways` in CreateOperatorControlAssignmentDetail changed from optional to required

## 50.1.0 - 2021-11-02
### Added
- Support for the Database Tools service
- Support for scan listener port TCP and TCP SSL on cloud VM clusters in the Database service
- Support for domains in the Identity service
- Support for redeemable users and support rewards in the Usage service
- Support for calling Oracle Cloud Infrastructure services in the ap-singapore-1 and eu-marseille-1 regions
- Endpoint for Identity service changed to include ".oci" subdomain
- Support for unknown region fallback to secondary level domain configured through environment variable `OCI_DEFAULT_REALM`

## 50.0.0 - 2021-10-26
### Added
- Support for the Source Code Management service
- Support for the Build service
- Support for the Certificates service
- Support to create child tenancies in an organization and manage subscriptions in the Organizations service
- Support for Certificates service integration in the Load Balancing service
- Support for creating hosts in specific availability domains in the VMWare Solution service
- Support for user-defined functions and libraries, as well as scheduling and orchestration, in the Data Integration service
- Support for EM-managed Exadatas and EM-managed hosts in the Operations Insights service

### Breaking changes
- Model `ComputeInstanceGroupBlueGreenDeployStageExecutionProgress`, `ComputeInstanceGroupBlueGreenTrafficShiftDeployStageExecutionProgress`, 
`ComputeInstanceGroupCanaryApprovalDeployStageExecutionProgress`, `ComputeInstanceGroupCanaryDeployStageExecutionProgress`,
  `ComputeInstanceGroupCanaryTrafficShiftDeployStageExecutionProgress`, `RunPipelineDeployStageExecutionProgress` and 
  `RunValidationTestOnComputeInstanceDeployStageExecutionProgress` were removed in the Build service

## 49.2.0 - 2021-10-19
### Added
- Support for creating database systems from backups with database software images in the Database service
- Support for optionally providing a SID prefix during Exadata database creation in the Database service
- Support for node subsetting on VM clusters in the Database service
- Support for non-CDB to PDB conversion in the Database service
- Support for default homepages, unprocessed data buckets, and parsing geostats in the Logging Analytics service
- Support for creating instance principal delegation token in a specific region
- Support for circuit breaker feature

## 49.1.0 - 2021-10-12
### Added
- Support for the Data Labeling Service
- Support for the Web Application Firewall service
- Support for querying and setting Application Performance Monitoring configurations in the Application Performance Monitoring service
- Support for the run-once monitor feature and network data collection in the Application Performance Monitoring service
- Support for Oracle Enterprise Manager bridges, source auto-association, source event types mapping, and partitioning and searching data by LogSet in the Logging Analytics service
- Support for Log events APIs used by plugins like fluentd, fluentbit, etc. to upload data in the Logging Analytics service
- Support for a new ActionType: FAILED in work requests in the VMware Provisioning service
- Support for calling Oracle Cloud Infrastructure services in the il-jerusalem-1 region

## 49.0.0 - 2021-10-05
### Added
- Support for configuring Binlog variables in the MySQL Database service.
- Support new response value "OPERATOR" for backup creationType in list and get MDS - backup API in the MySQL Database service.
- Support for SetAutoUpgradableConfig and GetAutoUpgradableConfig operations in - Management Agent Cloud service.
- Support for additional installType filter for List Management Agents, Images and Count - API operations in Management Agent Cloud service.
- Support for list and read DeploymentUpgrade, cancel and restore DeploymentBackup in - the Golden Gate service.
- Support for non-autonomous databases targets, executing Pre-Migration advisor, - uploading Datapump logs into Object Storage bucket, and filtering Database Objects in - the Database Migration service.
- Support for calling Oracle Cloud Infrastructure services in the ap-ibaraki-1 region.

### Breaking
- Property `Display` was removed from `ListWorkRequestErrorRequest`, `ListWorkRequestLogsRequest`, `ListWorkRequestsRequest`  models in Database Migration service
- Property `LifecycleState` was changed to `MigrationLifecycleStatesEnum` type from `Migration`, `MigrationSummary` models in Database Migration service
- Property `CompartmentId` was removed from `UpdateAgentDetails` model in Database Migration service
- Property `TimeStamp` was renamed to `Timestamp` from `WorkRequestError`, `WorkRequestLogEntry` models in Database Migration service
- Property `IsAgentAutoUpgradable` was removed from `UpdateManagementAgentDetails` model in Management Agent service

## 48.0.0 - 2021-09-28
### Added
- Support for autonomous databases and clones on shared infrastructure not requiring mTLS in the Database service
- Support for server-side encryption using object-specific KMS keys in the Object Storage service
- Support for Windows in the Java Management service
- Support for using network security groups in the API Gateway service
- Support for network security groups in the Functions service
- Support for signed container images in the Functions service
- Support for setting message format when creating and updating alarms in the Monitoring service
- Support for user and security assessment features in the Data Safe service

### Breaking changes
- Model `RequestSummarizedApplicationUsageDetails`, `RequestSummarizedInstallationUsageDetails`, `RequestSummarizedJreUsageDetails` 
  and `RequestSummarizedManagedInstanceUsageDetails` were removed in the Java Management service
- Operation `RequestSummarizedApplicationUsage`, `RequestSummarizedInstallationUsage`, `RequestSummarizedJreUsage` and 
`RequestSummarizedManagedInstanceUsage` were removed in the Java Management service
  

## 47.1.0 - 2021-09-14
### Added
- Support for serviceHostKeyFingerprint property for InstanceConsoleConnection in Core service
- Support for Shielded Instances in Core service
- Support for ML Jobs in the Data Science service

## 47.0.0 - 2021-09-07
### Added
- Support for terraform advanced options (detailed log level, refresh, and parallelism) on jobs in the Resource Manager service
- Support for forced cancellation when cancelling jobs in the Resource Manager service
- Support for getting the detailed log content of a job in the Resource Manager service
- Support for provider information in the responses of list operations in the Management Dashboard service
- Support for scheduled jobs in Database Management service
- Support for monitoring and management of OCI virtual machine, bare metal, and ExaCS databases in the Database Management service
- Support for a unified way of managing both external and cloud databases in the Database Management service
- Support for metrics and Performance Hub on virtual machine, bare metal, and ExaCS databases in the Database Management service

### Breaking changes:
- Parameter `OciSplatGeneratedOcids` was removed from operation `CreateTemplate` in the Resource Manager service

## 46.2.0 - 2021-08-31
### Added
- Support for Oracle Analytics Cloud and OCI Vault integration on connections in the Data Catalog service
- Support for critical event monitoring in the OS Management service
- Added eventual consistency for retry strategies

## 46.1.0 - 2021-08-24
### Added
- Support for generating recommended VM cluster networks in the Database service
- Support for creating VM cluster networks with a specified listener port in the Database service

## 46.0.0 - 2021-08-17
### Added
- Support for getting management agent hosts which are eligible to create Operations Insights host resources on, in the Operations Insights service
- Support for getting summarized agent counts and summarized plugin counts in the Management Agent Cloud service

### Breaking
- The type for property `PluginName` was changed from `*string` to `[]string` for `ListManagementAgentsRequest` model under the ManagementAgent service
- The type for property `Version` was changed from `*string` to `[]string` for `ListManagementAgentsRequest` model under the ManagementAgent service
- The type for property `PlatformType` was changed from `ListManagementAgentsPlatformTypeEnum` to `[]PlatformTypesEnum` for  `ListManagementAgentsRequest` model under the ManagementAgent service

## 45.2.0 - 2021-08-03
### Added
- Support for manually copying volume group backups across regions in the Block Volume service
- Support for work requests for the copy volume backup and copy boot volume backup operations in the Block Volume service
- Support for specifying external Hive metastores during application creation in the Data Flow service
- Support for changing the compartment of a backup in the MySQL Database service
- Support for model catalog features including provenance, metadata, schemas, and artifact introspection in the Data Science service
- Support for Exadata system network bonding in the Database service
- Support for creating autonomous databases with early patching enabled in the Database service

## 45.1.0 - 2021-07-27
### Added
- Support for filtering by tag on capacity planning and SQL warehouse list operations in the Operations Insights service
- Support for creating cross-region autonomous data guards in the Database service
- Support for the customer contacts feature on cloud exadata infrastructure in the Database service
- Support for cost analysis custom tables in the Usage service
- Updated THIRD_PARTY_LICENSES and added THIRD_PARTY_LICENSES_DEV file

## 45.0.0 - 2021-07-20
### Added
- Support for schedules, schedule tasks, REST tasks, operators, S3, and Fusion Apps in the Data Integration service
- Support for getting available updates and update histories for VM clusters in the Database service
- Support for downloading network validation reports for Exadata network resources in the Database service
- Support for patch and upgrade of Grid Infrastructure (GI), and update of DomU OS software for VM clusters in the Database service
- Support for updating data guard associations in the Database service

### Breaking
- The property `ModelType` was removed and property `BucketName` was replaced by `BucketSchema` in the models OracleAdwcWriteAttributes and OracleAtpWriteAttributes under the Data Integration service
- The type for property `Type` was changed from `BaseType` to `*interface{}` for Parameter model under the Data Integration service
- The type for property `Type` was changed from `*string` to `*interface{}` for ShapeField and NativeShapeField models under the Data Integration service
- Added extraHeaders parameter to `HTTPRequest` method in OCIRquest interface

## 44.0.0 - 2021-07-13
### Added
- Support for the AI Anomaly Detection service
- Support for retrieving a DNS zone as a zone file in the DNS service
- Support for querying manual adjustments in the Usage service
- Support for searching Marketplace listings in the Marketplace service
- Support for new cluster type 'ODH' in the Big Data service
- Support for availability domain as an optional parameter when creating VLANs in the Networking service
- Support for search domain type on DHCP options, to support multi-level domain search in the Networking service

### Breaking
- Parameter `Tsig` in model `external_master` was removed in the DNS service
- model `create_custom_table_details`, `create_schedule_report_details`, `custom_table`, `custom_table_collection`, `custom_table_summary`, `saved_schedule_report`, `schedule_report`, `schedule_report_collection`, `schedule_report_summary`, `update_custom_table_details`, `update_schedule_report_details` were removed in the Usage service

## 43.1.0 - 2021-07-06
### Added
- Support for order activation in the Organizations service
- Support for resource principal authorization on Enterprise Manager bridge resources in the Operations Insights service
- Support for the starter edition license type in the Content and Experience service
- Support for the Generic Artifacts service's new domain name

## 43.0.0 - 2021-06-29
### Added
- Support for the DevOps service
- Support for configuring network security groups for node pools in the Container Engine for Kubernetes service
- Support for optionally specifying CPU core count and data storage size when creating autonomous databases in the Database service
- Support for metastore and initial data asset import/export in the Data Catalog service
- Support for associating domain names to emails and managing email domain names / DKIM in the Email Delivery service
- Support for email domain names on senders and suppressions in the Email Delivery service
- Add multipart download example

### Breaking changes
- Property `LifecycleState` in model `SenderSummary`'s type was changed from `SenderSummaryLifecycleStateEnum` to `SenderLifecycleStateEnum` 
  in the Email Delivery service
- Parameter `SoryBy` in the operation `ListJobExecutions`'s type `ListJobExecutionsSortByEnum`, item `ListJobExecutionsSortByDisplayname`
  was removed in the Data Catalog service

    

## 42.1.0 - 2021-06-22
### Added
- Support for virtual machine and bare metal pluggable databases in the Database service

## 42.0.0 - 2021-06-15
### Added
- Support for elastic storage on Exadata Infrastructure resources for Cloud at Customer in the Database service
- Support for registration and management of target databases in the Data Safe service
- Support for config on metadata in the Management Dashboard service
- Support for a new work request operation type for node pool reconciliation events in the Container Engine for Kubernetes service
- Support for migrating clusters with a public Kubernetes API endpoint which are not integrated with a customer's VCN to a VCN-native cluster in the Container Engine for Kubernetes service
- Support for getting the spark version of applications, and filtering applications by spark version, in the Data Flow service

### Breaking
- Propertry `FreeformTags` and `DefinedTags` were removed from the management_dashboard_export_details model in the Management Dashboard service

## 41.2.0 - 2021-06-08
### Added
- Support for Java Management service
- Support for resource principals for the Enterprise Manager bridge resource in Operations Insights service
- Support for encryptionInTransitType in BootVolumeAttachment and IScsiVolumeAttachment in Core service
- Support for updating iscsiLoginState for VolumeAttachment in Core service
- Support for a new type of Source called Import for use with the Export tool in Application Migration service
- Support for Expect/100-continue HTTP header. Expect headers are added by default for all PUT/POST operations

## 41.1.0 - 2021-06-01
### Added
- Support for configuration of autonomous database KMS keys in the Database service
- Support for creating database software images with any supported RUs in the Database service
- Support for creating database software images from an existing database home in the Database service
- Support for listing all NSGs associated with a given VLAN in the Networking service
- Support for a duration windows, task failure reasons, and next execution times on scheduled tasks in the Logging Analytics service 
- Support for calling Oracle Cloud Infrastructure services in the sa-vinhedo-1 region

## 41.0.0 - 2021-05-25
### Added
- Support for the Generic Artifacts service
- Support for the Bastion service
- Support for reading secrets by name in the Vault service
- Support for the isDynamic field when listing definitions in the Limits service
- Support for getting billable image sizes in the Compute service
- Support for getting Automatic Workload Repository (AWR) data on external databases in the Database Management service
- Support for the VM.Standard.E3.Flex flexible compute shape with customizable OCPUs and memory on notebooks in the Data Science service
- Support for container images and generic artifacts billing in the Registry service
- Support for the HCX Enterprise add-on in the VMware Solution service

### Breaking changes
- Property `Name` of Model `SupportedSkuSummary` type changed from `SupportedSkuSummaryNameEnum` to `SkuEnum` in the VMware Solution service

## 40.4.0 - 2021-05-18
### Added
- Support for spark-submit compatible options in the Data Flow service
- Support for Object Storage as a configuration source in the Resource Manager service
  
### Fixed
- Fixed UploadManager creates too many small parts issue

## 40.3.0 - 2021-05-11
### Added
- Support for creating notebook sessions with larger block volumes in the Data Science service
- Support for database maintenance run patch modes in the Database service

## 40.2.0 - 2021-05-04
### Added
- Support for the Operator Access Control service
- Support for the Service Catalog service
- Support for the AI Language service
- Support for autonomous database on Exadata Cloud at Customer infrastructure patching in the Database service
- Added default retry policy, which retries on 409(IncorrectState), 429(TooManyRequests) and any 5XX errors except 
  501(MethodNotImplemented), and uses exponential backoff




## 40.1.0 - 2021-04-27
### Added
- VCN id parameters were moved from being required to being optional on all list operations in the Networking service
- Support for RACs (real application clusters) for external container, non-container, and pluggable databases in the Database service
- Support for data masking in the Cloud Guard service
- Support for opting out of DNS records during instance launch, as well as attaching secondary VNICs, in the Compute service
- Support for mutable sizes on cluster networks in the Autoscaling service
- Support for auto-tiering on buckets in the Object Storage service




## 40.0.0 - 2021-04-20
### Added
- Support for opting in/out of live migration on instances in the Compute service
- Support for enabling/disabling Operations Insights on external non-container and external pluggable databases in the Database service
- Support for a GraphStudio URL as a connection URL on databases in the Database service
- Support for adding customer contacts on autonomous databases in the Database service
- Support for name annotations on harvested objects in the Data Catalog service
- Fixed retry doesn't work once the request is with binary request body issue, for detail, can refer https://github.com/oracle/oci-go-sdk/blob/master/oci.go#L271

### Breaking changes
- Added a method `BinaryRequestBody()` to interface `OCIRetryableRequest`, any data type inherit the interface has to implement the method

## 39.0.0 - 2021-04-13
### Added
- Support for the Database Migration service
- Support for the Networking Topology service
- Support for getting the id of peered VCNs on local peering gateways in the Networking service
- Support for burstable instances in the Compute service
- Support for preemptible instances in the Compute service
- Support for fractional resource usage and availability in the Limits service
- Support for streaming analytics in the Service Connector Hub service
- Support for flexible routing inside DRGs to enable packet flow between any two attachments in the Networking service 
- Support for routing policy to customize dynamic import/export of routes in the Networking service
- Support for IPv6, including on FastConnect and IPsec resources, in the Networking service
- Support for request validation policies in the API Gateway service
- Support for RESP-compliant (e.g. REDIS) response caches, and for configuring response caching per-route in the API Gateway service
- Support for flexible billing in the VMWare Solution service
- Support for new DNS format for the Web Application Acceleration and Security service
- Support for configuring APM tracing on applications and functions in the Functions service
- Support for Enterprise Manager external databases and Management Agent Service managed external databases and hosts in the Operations Insights service
- Support for getting cluster cache metrics for RAC CDB managed databases in the Database Management service

### Breaking Changes
- Property `IsInternetAccessAllowed` in model `CreateIpv6Details` was removed in the Networking service
- Property `Ipv6CidrBlock` in model `CreateVcnDetails` was removed in the Networking service
- Property `IsInternetAccessAllowed` and `PublicIpAddress` in model `Ipv6` were removed in the Networking service
- Property `Ipv6PublicCidrBlock` in model `Subnet` was removed in the Networking service
- Property `IsInternetAccessAllowed` in model `UpdateIpv6Details` was removed in the Networking service
- Property `Ipv6CidrBlock` and `Ipv6PublicCidrBlock` in model `Vcn` were removed in the Networking service
- Property `CurrentSku` in model `CreateEsxiHostDetails` was added in the VMWare Solution service
- Property `InitialSku` in model `CreateSddcDetails` was added in the VMWare Solution service
- Model `DatabaseInsightSummary` type was changed from struct to interface in the Operations Insights service

## 38.1.0 - 2021-04-06
### Added
- Support for scheduling the suspension and resumption of compute instance pools based on predefined schedules in the Autoscaling service
- Support for database software images for Cloud@Customer in the Database service
- Support for OCIC IDCS authorization details in the Application Migration service
- Support for cross-region asynchronous volume replication in the Block Storage service
- Support for SDK generation in the API Gateway service
- Support for container image signing in the Registry service
- Support for cluster features as a part of the Container Engine for Kubernetes service
- Support for filtering dedicated virtual machine hosts by remaining memory and OCPUs in the Compute service
- Support for read/write-any object from buckets using pre-authenticated requests in the Object Storage service
- Support for restricting pre-authenticated requests by prefix in the Object Storage service
- Support for route filtering on public virtual circuits in the Virtual Networking service

## 38.0.0 - 2021-03-30
### Added
- Support for the Vulnerability Scanning service
- Support for vSphere 7.0 in the VMware Solution service
- Support for forecasting in the Usage service
- Support for viewing, searching, and modifying parameters for on-premise Oracle databases in the Database Management service
- Support for listing tablespaces of managed databases in the Database Management service
- Support for cross-regional replication of keys in the Key Management service
- Support for highly-available database systems in the MySQL Database service
- Support for Oracle Enterprise Manager bridges, source auto-association, source event type mappings, and plugins to upload data in the Logging Analytics service

### Breaking changes
- Model `Forecast`'s Enum value was changed from `ForecastForcastTypeEnum` to `ForecastForecastTypeEnum` in the Usage service
- Operation `ListLookups`'s Enum value was changed from `ListLookupsStatusSuccesful` to `ListLookupsStatusSuccessful` in the
Logging Analytics service

## 37.0.0 - 2021-03-23
### Added
- Support for the Network Load Balancing service
- Support for maintenance runs on autonomous databases in the Database service
- Support for announcement preferences in the Announcements service
- Support for domain claiming in the Organizations service
- Support for saved reports in the Usage service
- Support for the HeatWave in-memory analytics accelerator in the MySQL Database service
- Support for community applications in the Marketplace service
- Support for capacity reservations in the Compute service

### Breaking changes
- Operation `ListWorkRequests`'s param `Status`'s type was changed from `[]ListWorkRequestsStatusEnum` to 
`[]WorkRequestStatusEnum` in the Analytics service
- Operation `RequestSummarizedProblems`'s parameter `ListDimensions`'s type was changed from 
`[]RequestSummarizedProblemsListDimensionsEnum` to `[]ProblemDimensionEnum` in the Cloudguard service
- Operation `RequestSummarizedResponderExecutions`'s parameter `ResponderExecutionsDimensions`'s type was changed from 
`[]RequestSummarizedResponderExecutionsResponderExecutionsDimensionsEnum` to `[]ResponderDimensionEnum` in the Cloudguard service
- Operation `ListClusters`'s parameter `LifecycleState`'s type was changed from `[]ListClustersLifecycleStateEnum` to 
`[]ClusterLifecycleStateEnum` in the ContainerEngine service
- Model `Attribute`'s property `AssociatedRuleTypes`'s type was changed from `[]AttributeAssociatedRuleTypesEnum` to 
`[]RuleTypeEnum` in the Datacatalog service
- Model `AttributeSummary`'s property `AssociatedRuleTypes`'s type was changed from `[]AttributeSummaryAssociatedRuleTypesEnum`
to `[]RuleTypeEnum` in the Datacatalog service
- Operation `ListCustomProperties`'s parameter `DataTypes`'s type was changed from `[]ListCustomPropertiesDataTypesEnum` to 
`[]CustomPropertyDataTypeEnum` in the Datacatalog service
- Operation `Recommendations`'s parameter `RecommendationType`'s type was changed from `[]RecommendationsRecommendationTypeEnum`
to `[]RecommendationTypeEnum` in the Datacatalog service
- Operation `ListListings`'s parameter `Pricing`'s type was changed from `[]ListListingsPricingEnum`  to `[]PricingTypeEnumEnum`
in the Marketplace service
- Operation `ListListings`'s parameter `ListingTypes`'s type was changed from `[]ListListingsListingTypesEnum`  to `[]ListingTypeEnum`
in the Marketplace service
- Operation `ListAddressLists`'s parameter `LifecycleState`'s type was changed from `[]ListAddressListsLifecycleStateEnum` to
`LifecycleStatesEnum` in the Waas service
- Operation `ListCertificates`'s parameter `LifecycleState`'s type was changed from `[]ListCertificatesLifecycleStateEnum` to 
`[]LifecycleStatesEnum` in the Waas service
- Operation `ListCustomProtectionRules`'s parameter `LifecycleState`'s type was changed from `[]ListCustomProtectionRulesLifecycleStateEnum`
to `[]LifecycleStatesEnum` in the Waas service
- Operation `ListHttpRedirects`'s parameter `LifecycleState`'s type was changed from `[]ListHttpRedirectsLifecycleStateEnum`
to `[]LifecycleStatesEnum` in the Waas service
- Operation `ListWaasPolicies`'s parameter `LifecycleState`'s type was changed from `[]ListWaasPoliciesLifecycleStateEnum` to
`LifecycleStatesEnum` in the Waas service
- Operation `ListWorkRequestErrors`'s parameter `CompartmentId` was removed in the Tenantmanagercontrolplane Service
- Model `Ipv6`'s property `VnicId` was tagged as mandatory in the VCN service
- Model `CreateIpv6Details`'s property `VnicId` was tagged as mandatory in the VCN service

## 36.2.0 - 2021-03-16
### Added
- Support for routing policies and HTTP2 listener protocols in the Load Balancing service
- Support for model deployments in the Data Science service
- Support for private clusters in the Container Engine for Kubernetes service
- Support for updating an instance's usage type in the Content and Experience service

## 36.1.0 - 2021-03-09
### Added
- Support for the Application Performance Monitoring service
- Support for the Golden Gate service
- Support for SMS subscriptions in the Notifications service
- Support for friendly-formatted messages in the Service Connector Hub service
- Support for attaching and detaching instances to instance pools in the Autoscaling service

## 36.0.0 - 2021-03-02
### Added
- Support for pipelines, pipeline tasks, and favorites in the Data Integration service
- Support for publishing tasks to OCI Data Flow in the Data Integration service
- Support for clones in the File Storage service

### Breaking changes
- Changed model `UniqueKey` type from struct to interface in the Data Integration service
- Removed property `ModelType` from Model `PrimaryKey` in the Data Integration service
- Changed model `ForeignKey` property `ReferenceUniqueKey` type from `*UniqueKey` to `UniqueKey` in the Data Integration service
- Removed KeyModelTypeEnum enum type `PRIMARY_KEY` and `UNIQUE_KEY` from model `key` in the Data Integration service

## 35.3.0 - 2021-02-23
### Added
- Support for the OCI Registry service
- Support for exporting an existing running VM, or a copy of VM, into a VMDK, QCOW2, VDI, VHD, or OCI formatted image in the Compute service
- Support for platform configurations on instances in the Compute service
- Support for providing target tags and target compartments on profiles in the Optimizer service
- Support for the 'Fix it' feature in the Optimizer service

## 35.2.0 - 2021-02-16
### Added
- Support for scan DNS names and zone ids on database system, cloud VM cluster, and autonomous Exadata infrastructure responses in the Database service
- Support for specifying ACL rules to limit ingress into public load balancers in the Integration service
- Support for Cloud at Customer as a source type in the Application Migration service
- Support for selective migration of specific resources in the Application Migration service

## 35.1.0 - 2021-02-09
### Added
- Support for the Database Management service
- Support for setting an offset for budget processing in the Budgets service
- Support for enabling and disabling Oracle Cloud Agent plugins in the Compute service
- Support for listing available plugins and for getting the status of plugins in the Oracle Cloud Agent service
- Support for one-off patching in autonomous transaction processing - dedicated databases in the Database service
- Support for additional database upgrade options in the Database service
- Support for glossary term recommendations in the Data Catalog service
- Support for listing errata in the OS Management service

## 35.0.0 - 2021-02-02
### Added
- Support for checking if a contact for Exadata infrastructure is valid in My Oracle Support in the Database service
- Support for checking if Exadata infrastructure is in a degraded state in the Database service
- Support for updating the operating system on a VM cluster in the Database service
- Support for external databases in the Database service
- Support for uploading objects to the infrequent access storage tier in the Object Storage service
- Support for changing the storage tier of existing objects in the Object Storage service
- Support for private templates in the Resource Manager service
- Support for multiple encryption domains on IPSec tunnels in the Networking service

### Breaking changes
- Header Parameter `Etag` in Operation `ListAppCatalogListingResourceVersions` response was removed from the Core service
- Property `VnicId` in model `Ipv6` was removed from from the Core service
- Const `GetObjectArchivalStateAvailable` was removed from operation `GetObject` response from the Object Storage service

## 34.0.0 - 2021-01-26
### Added
- Support for creating, managing, and using asymmetric keys in the Key Management service
- Support for peer ACD unique names in Exadata Cloud at Customer in the Database service
- Support for ACLs on autonomous databases in Exadata Cloud at Customer Data Guard in the Database service
- Support for drift detection on individual resources of a stack in the Resource Manager service
- Support for private access channels and vanity URLs in the Analytics Cloud service
- Support for updating load balancer shapes in the Blockchain Platform service
- Support for assigning volume backup policies to volume groups in the Block Volume service

### Breaking changes
- Property `IdcsAccessToken` in model `CreateBlockchainPlatformDetails` changed from `optional` to `required` in the Blockchain Platform service
- Const `WrappedImportKeyWrappingAlgorithmRsaOaepSha256` was removed from model `WrappedImportKey` in the Key Management service

## 33.0.0 - 2021-01-19
### Added
- Support for Logging Analytics as a target in the Service Connector Hub service
- Support for lookups, agent collection warnings, task commands, and data archive/recall in the Logging Analytics service

### Fixed
- Fixed a bug in the endpoint used for the Management Dashboard service

### Breaking changes
- Parameter `SortBy` type in request `ListMetaSourceTypesRequest` changed from `*string` to `ListMetaSourceTypesSortByEnum` in the Logging Analytics service
- Parameter `SortBy` type in request `ListParserFunctionsRequest` changed from `*string` to `ListParserFunctionsSortByEnum` in the Logging Analytics service
- Parameter `SortBy` type in request `ListParserMetaPluginsRequest` changed from `*string` to `ListParserMetaPluginsSortByEnum` in the Logging Analytics service
- Parameter `SortBy` type in request `ListSourceLabelOperatorsRequest` changed from `*string` to `ListSourceLabelOperatorsSortByEnum` in the Logging Analytics service
- Parameter `SortBy` type in request `ListSourceMetaFunctionsRequest` changed from `*string` to `ListSourceMetaFunctionsSortByEnum` in the Logging Analytics service
- Model `UpdateScheduledTaskDetails` type changed from struct to interface
- Model `ScheduledTask` type changed from struct to interface in the Logging Analytics service

## 32.0.0 - 2021-01-12
### Added
- Support for auto-scaling in the Big Data service
- Documentation fixes for the Logging Search service

### Breaking changes
- Removed `NodeLifecycleStateStarting` and `NodeLifecycleStateStopping` from the model of `NodeLifecycleStateEnum` in the Big Data service
- Removed `BdsInstanceLifecycleStateUpdatingInfra` from `BdsInstanceLifecycleStateEnum` from the model of `BdsInstance` in the Big Data service

## 31.0.0 - 2020-12-15
### Added
- Support for filtering listKeys based on KeyShape in KeyManagement service
- Support for the Oracle Roving Edge Infrastructure service
- Support for flexible ShapeDetails in Load Balancer service
- Support for listing of harvested Rules, additional filtering for Logical Entity list calls in Data Catalog service
- Support second level domain for audit SDK
- Support for listing flex components in Database service
- Support for APEX service for ADBS on OCI console for Database service
- Support for Customer-Managed Key features as a part of the Database service
- Support for Github configuration source provider as part of the Resource Manager service

### Breaking changes
- Removed deprecated API `CreateAutonomousDataWarehouse` from Database service
- Removed deprecated API `CreateAutonomousDataWarehouseBackup` from Database service
- Removed deprecated API `DeleteAutonomousDataWarehouse` from Database service
- Removed deprecated API `GenerateAutonomousDataWarehouseWallet` from Database service
- Removed deprecated API `GetAutonomousDataWarehouse` from Database service
- Removed deprecated API `GetAutonomousDataWarehouseBackup` from Database service
- Removed deprecated API `ListAutonomousDataWarehouseBackups` from Database service
- Removed deprecated API `ListAutonomousDataWarehouses` from Database service
- Removed deprecated API `RestoreAutonomousDataWarehouse` from Database service
- Removed deprecated API `StartAutonomousDataWarehouse` from Database service
- Removed deprecated API `StopAutonomousDataWarehouse` from Database service
- Removed deprecated API `UpdateAutonomousDataWarehouse` from Database service
- Method GetLifecycleState()'s return type in the interface `ConfigurationSourceProviderSummary` was changed from 
`ConfigurationSourceProviderSummary` to `ConfigurationSourceProviderLifecycleStateEnum`

## 30.1.0 - 2020-12-08
### Added
- Support for Integration Service custom endpoint feature
- Support for metadata field in IdentityProvider Get and List response
- Support for fine-grained data analysis and improved SQL insights
- Support for ADB Dedicated - ORDS and SSL cert rotation at AEI
- Support for Maintenance Schedule feature for Exadata Infrastructure resources for ExaCC

## 30.0.0 - 2020-12-01
### Added
- Support for calling Oracle Cloud Infrastructure services in the sa-santiago-1 region
- Support for peer and OSN resources, as well as retry tokens, in the - Blockchain Platform service
- Support for getting the availability status of management agents in the Management Agent service
- Support for the on-prem-connector resource type in the Data Safe service
- Support for service channels in the MySQL Database service
- Support for getting the creation type of backups, and for filtering backups by creation type in the MySQL Database service

### Breaking changes
- Update property `IsEnabled` in model `EnableDataSafeConfigurationDetails` of service `datasafe`

## 29.0.0 - 2020-11-17
### Added
- Support for specifying memory for AMD E3 shapes during node pool creation and update in the Container Engine for Kubernetes service
- Support for upgrading a database on a VM database system in the Database service
- Support for listing autonomous database clones in the Database service
- Support for Data Guard with autonomous container databases on Exadata Cloud at Customer in the Database service
- Support for getting the last login time of a user in the Identity service
- Support to bulk editing tags on resources in the Identity service

### Breaking changes
- Models `AgentUpload`, `Attribute`, `CreateNamespaceDetails`, `FieldMap`, `GenerateAgentObjectNameDetails`, 
`LogAnalytics`, `LogAnalyticsCollectionWarning`, `LogAnalyticsSummary`, `OutOfBoxEntityTypeDetails`, `Query`, 
`QueryWorkRequestResource`, `RegisterEntityTypesDetails`, `ServiceTenancy`, `StringListDetails` and property 
`SortOrdersEnum` are removed in loganalytics service
- Property 'Id' type changed from *interface{} to *string of model `LogAnalyticsParserFilter` in loganalytics service
- Property `mappingAbstractCommandDescriptorName` key `CUSLTER_SPLIT` and value `AbstractCommandDescriptorNameCuslterSplit`
were changed to `CLUSTER_SPLIT` and `AbstractCommandDescriptorNameClusterSplit` in loganalytics service

## 28.0.0 - 2020-11-10
### Added
- Support for the 21C autonomous database version in the Database service
- Support for creating a Data Guard association with a standby database from a database software image in the Database service
- Support for specifying a TDE wallet password when creating a database or database system in the Database service
- Support for enabling access control lists for autonomous databases on Exadata Cloud At Customer in the Database service
- Support for private DNS resolvers, resolver endpoints, and views in the DNS service
- Support for getting a VCN and resolver association in the Networking service
- Support for additional parameters when updating subnets and VLANs in the Networking service
- Support for analytics clusters (database accelerators) in the MySQL Database service
- Support for migrations to Java Cloud Service and Oracle Weblogic Server instances that use existing databases in the Application Migration service
- Support for specifying reserved IPs when creating load balancers in the Load Balancing service
- Fix once request header content-length is 0, request body is not nil, then send chunked-encoding header issue

### Breaking changes
- Parameter `LifecycleState` type in `listMigrations` API from applicationmigration service is changed to `ListMigrationsLifecycleStateEnum`
- Parameter `LifecycleState` type in `listSources` API from applicationmigration service is changed to `ListSourcesLifecycleStateEnum`

## 27.3.0 - 2020-11-03
### Added
- Support for calling Oracle Cloud Infrastructure services in the uk-cardiff-1 region
- Support for the Organizations service
- Support for the Optimizer service
- Support for tenancy ID and name on responses in the Usage service
- Support for object versioning in object lifecycle management in the Object Storage service
- Support for specifying a syslog URL for applications in the Functions service
- Support for creation of always-free NoSQL database tables in the NoSQL Database service

## 27.2.0 - 2020-10-27
### Added
- Support for the Compute Instance Agent service
- Support for key store resources and operations in the Database service
- Support for specifying a key store when creating autonomous container databases in the Database service

## 27.1.0 - 2020-10-20
### Added
- Support for the Operations Insights service
- Support for updating autonomous databases to enable/disable Operations Insights service integration, in the Database service
- Support for the NEEDS_ATTENTION lifecycle state on database systems in the Database service
- Support for HCX in the VMware Solutions service

## 27.0.0 - 2020-10-13
### Added
- Support for API definitions in the API Gateway service
- Support for pattern-based logical entities, namespace-bound custom properties, and faceted search in the Data Catalog service
- Support for autonomous Data Guard on autonomous infrastructure in the Database service
- Support for creating a Data Guard association on an existing standby database home in the Database service
- Support for upgrading cloud VM cluster grid infrastructure in the Database service
- Support for applying same retry policy across multiple requests in the same service
- Support for resource principal v1.1 authentication.

### Breaking changes
- Removed property `IsQuickStart` from model `LogSavedSearch`, `LogSavedSearchSummary`, `UpdateLogSavedSearchDetails` and 
`CreateLogSavedSearchDetails` in logging service.
- Removed LogSavedSearchLifecycleStateEnum `DELETED` in logging service

## 26.0.0 - 2020-10-06
### Added
- Support for calling Oracle Cloud Infrastructure services in the me-dubai-1 region
- Support for rotating keys on autonomous container databases and autonomous databases in the Database service
- Support for cloud Exadata infrastructure and cloud VM clusters in the Database service
- Support for controlling the display of tax banners in the Marketplace service
- Support for application references, patch changes, generic JDBC and MySQL data asset types, and publishing tasks to OCI Dataflow in the Data Integration service
- Support for disabling the legacy Instance Metadata endpoints v1 in the Compute service
- Support for instance configurations specifying instance options in the Compute Management service

### Breaking changes
- Removed model `TypedNamePatternRule` method `UnmarshalJSON` in dataintegration service.

## 25.2.0 - 2020-09-29
### Added
- Support for specifying custom content dispositions when downloading objects in the Object Storage service
- Support for the “bring your own IP address” feature in the Virtual Networking service
- Support for updating the tags of instance console connections in the Compute service
- Support for custom SSL certificates on gateways in the API Gateway service

## 25.1.0 - 2020-09-22
### Added
- Support for software keys in the Key Management service
- Support for customer contacts on Exadata Cloud at Customer in the Database service
- Support for updating open modes and permission levels of autonomous databases in the Database service
- Support for flexible memory on VM instances in the Compute and Compute Management services

## 25.0.0 - 2020-09-15
### Added
- Support for the Cloud Guard service
- Support for specifying desired consumption models when creating instances in the Integration service
- Support for dynamic shapes in the Load Balancing service
- Support for allowing clients to return their currently configured endpoint
- Support for running existing code/samples which call the SDK in Cloud Shell without any changes
- Support for dumping request/response body in SDK logging error for 4XX/5XX errors
- Support for Go Modules

### Breaking changes
- All oci-go-sdk imports need to add specific major version for go module users, for more information please refer README.md
- Method `AuthType()` was added to the interface `ConfigurationProvider`, any interface/struct that inherits the interface is expected to implement AuthType()
- Client end logging level was updated from debug to info level for errors in `client.HTTPClient.Do(request)`

## 24.3.0 - 2020-09-08
### Added
- Support for Logging Service
- Support for Logging Analytics Service
- Support for Logging Search Service
- Support for Logging Ingestion Service
- Support for Management Agent Cloud Service
- Support for Management Dashboard Service
- Support for Service Connector Hub service
- Support for Policy based Request/Response transformation in the API Gateway Service
- Support for sending diagnostic interrupt to a VM instance in the Compute Service
- Support for custom Database Software Images in the Database Service
- Support for getting and listing container database patches for Autonomous Container Database resources in the Database Service
- Support for updating patch id on maintenance run for Autonomous Container Database resources in the Database Service
- Support for searching Oracle Cloud resources across tenancies in the Search Service
- Documentation update for Logging Policies in the API Gateway service

## 24.2.0 - 2020-09-01
### Added
- Support for calling Oracle Cloud Infrastructure services in the ap-chiyoda-1 region
- Support for VM database cloning in the Database service
- Support for the MAINTENANCE_IN_PROGRESS lifecycle state on database systems, VM clusters, and Cloud Exadata in the Database service
- Support for provisioning refreshable clones in the Database service
- Support for new options on listeners and backend sets for specifying SSL protocols, SSL cipher suites, and server ordering preferences in the Load Balancing service
- Support for AMD flexible shapes with configurable CPU in the Container Engine for Kubernetes service
- Support for network sources in authentication policies in the Identity service

## 24.1.0 - 2020-08-18
### Added
- Support for custom boot volume size and other node pool updates in the Container Engine for Kubernetes service
- Support for Data Guard on Exadata Cloud at Customer VM clusters in the Database service
- Support for stopping VM instances after scheduled maintenance or hypervisor reboots in the Compute service
- Support for creating and managing private endpoints in the Data Flow service
- Fix upload manager upload extreme large file out of memory issue
- Temporarily remove go mod feature

## 24.0.0 - 2020-08-11
### Added
- Support for autonomous json databases in the Database service
- Support for cleaning up uncommitted multipart uploads in the Object Storage service
- Support for additional list API filters in the Data Catalog service
- Support for Go SDK logging to file 
- Support for Go Modules

### Breaking changes
- Some unusable region enums were removed from the Support Management service
- `CreateIncidentRequest` parameter `OpcRetryToken` was removed from the Support Management service

## 23.0.0 - 2020-08-04
### Added
- Support for calling Oracle Cloud Infrastructure services in the uk-gov-cardiff-1 region
- Support for creating and managing private endpoints in the Data Flow service
- Support for changing instance shapes and restarting nodes in the Big Data service
- Support for additional versions (for example CSQL) in the Big Data service
- Support for creating stacks from compartments in the Resource Manager service

### Breaking changes
- Updated the property of `LifeCycleDetails` to `LifecycleDetails` from the model of `BlockchainPlatformSummary` and `BlockchainPlatformByHostname` in the blockchain service

## 22.0.0 - 2020-07-28
### Added
- Support for calling Oracle Cloud Infrastructure services in the us-sanjose-1 region
- Support for PKCS#8 format API Keys
- Support for updating the fault domain and launch options of VM instances in the Compute service
- Support for image capability schemas and schema versions in the Compute service
- Support for 'Patch Now' maintenance runs for autonomous Exadata infrastructure and autonomous container database resources in the Database service
- Support for automatic performance and cost tuning on volumes in the Block Storage service

### Breaking changes
- Removed the accessToken field from the GitlabAccessTokenConfigurationSourceProvider model in the Resource Manager service

## 21.4.0 - 2020-07-21
### Added
- Support for license types on instances in the Content and Experience service

## 21.3.0 - 2020-07-14
### Added
- Support for the Blockchain service
- Support for failing over an autonomous database that has Data Guard enabled in the Database service
- Support for switching over an autonomous database that has Data Guard enabled in the Database service
- Support for git configuration sources in the Resource Manager service
- Support for optionally specifying a VCN id on list operations of DHCP options, subnets, security lists, route tables, internet gateways, and local peering gateways in the Networking service

## 21.2.0 - 2020-07-07
### Added
- Support for registering and deregistering autonomous dedicated databases with Data Safe in the Database service
- Support for switching between non-private-endpoints and private endpoints on autonomous databases in the Database service
- Support for returning group names when listing identity provider groups in the Identity service
- Support for server-side object re-encryption in the Object Storage service
- Support for private endpoint (ingress) and public endpoint whitelisting in the Analytics Cloud service

### Fixed
- Fixed a bug where setting a Content-Type header twice in the same request

## 21.1.0 - 2020-06-30
### Added
- Support for the Usage service
- Support for the VMware Provisioning service
- Support for applying one-off patches to databases in the Database service
- Support for layer-2 virtualization features on vlans in the Networking service
- Support for all AttachVolumeDetails and ParavirtualizedAttachVolumeDetails properties on instance configurations in the Compute Management service
- Support for setting HTTP header size and allowing invalid characters in HTTP request headers in the Load Balancing service

## 21.0.0 - 2020-06-23
### Added
- Support for the Data Integration service
- Support for updating database home IDs on databases in the Database service
- Support for backing up autonomous databases on Cloud at Customer in the Database service
- Support for managing autonomous VM clusters on Cloud at Customer in the Database service
- Support for accessing data assets via private endpoints in the Data Catalog service
- Support for dependency archive zip files to be specified for use by applications in the Data Flow service

### Breaking changes
- Property `LifecycleState` type changed from `JobLifecycleStateEnum` to `ListJobsLifecycleStateEnum` in the Data Catalog service
- Property `JobType` type changed from `JobTypeEnum` to `ListJobsJobTypeEnum` in the Data Catalog service

## 20.1.0 - 2020-06-16
### Added
- Support for creating a new database from an existing database based on a given timestamp in the Database service
- Support for enabling archive log backups of databases in the Database service
- Support for returning the database version on autonomous container databases in the Database service
- Support for the new DNS format of the Data Transfer service
- Support for scheduled autoscaling, which allows for scaling actions triggered at particular times based on CRON expressions, in the Compute Autoscaling service
- Support for filtering of list APIs for groups, identity providers, identity provider groups, compartments, dynamic groups, network sources, policies, and users by name or lifecycle state in the Identity Service

## 20.0.0 - 2020-06-09
### Added
- Support for returning the database version of backups in the Database service
- Support for patching on Exadata Cloud at Customer resources in the Database service
- Support for new lifecycle substates on instances in the Digital Assistant service
- Support for file servers in the Integration service
- Support for deleting non-empty tag namespaces and bulk deleting tags in the Identity service
- Support for bulk move and bulk delete of resources by compartment in the Identity service
- Support for allowing config file location to be set via env var

### Breaking changes
- Updated property DataStorageSizeInTBs type from *int to *float64 in the database service
- Removed state 'OFFLINE' and added 'DISCONNECTED' for property ExadataInfrastructureLifecycleStateEnum in database service


## 19.4.0 - 2020-06-02
### Added
- Support for optionally supplying a signature when deleting an agreement in the Marketplace service
- Support for launching paid listings in non-US regions in the Marketplace service
- Support for returning the image id of packages in the Marketplace service
- Support for calling Oracle Cloud Infrastructure services in the ap-chuncheon-1 region
- Support security-token based authentication for all services


## 19.3.0 - 2020-05-18
### Added
- Support for returning the private IP of a private endpoint database in the Database service
- Support for native JWT validation in the API Gateway service


## 19.2.0 - 2020-05-12
### Added
- Support for drift detection in the Resource Manager service


## 19.1.0 - 2020-05-05
### Added
- Support for updating the license type of database systems in the Database service
- Support for updating the version of 19c autonomous databases in the Database service
- Support for backup and restore functionality in the Key Management service
- Support for reports in the Marketplace service
- Support for calling Oracle Cloud Infrastructure services in the ap-hyderabad-1 region

## 19.0.0 - 2020-04-28
### Added
- Support for the MySQL Database service
- Support for updating the database home of a database in the Database service
- Support for government regions in the Marketplace service
- Support for starting and stopping instances in the Integration service
- Support for installing Windows updates in the OS Management service

### Breaking changes
- Removed the models of `UpdatablePackageSummary`, `ManagedInstanceUpdateDetails` and the header parameter `etag` from `WorkRequestErrorsResponse` and `WorkRequestLogsResponse` in the osmanagement service

## 18.0.0 - 2020-04-21
### Added
- Support for the Data Safe service
- Support for the Incident Management service
- Support for showing which database versions support always-free in the Database service
- Support in instance configurations for flex shapes, dedicated VM hosts, encryption in transit, and KMS keys in the Compute Autoscaling service
- Support for server-side object encryption using a customer-provided encryption key in the Object Storage service
- Support for specifying maintenance preferences while launching and updating Exadata Database systems in the Database service
- Support for flexible-shaped VM instances in the Compute service
- Support for scheduled cross-region backups in the Block Volume service
- Support for object versioning in the Object Storage service

### Breaking changes
- Removed the models of `Archiver`, `CreateArchiverDetails` and `UpdateArchiverDetails`, operations of `CreateArchiver`, `GetArchiver`, `StartArchiver`, `StopArchiver` and `UpdateArchiver` in the streaming service

## 17.4.0 - 2020-04-14
### Added
- Support for access types on instances in the Content and Experience service
- Support for identity contexts in the Search service

## 17.3.0 - 2020-04-07
### Added
- Support for changing compartments of runs and applications in the Data Flow service
- Support for getting usage information in the Key Management Vault service
- Support for custom Key Management service endpoints and private endpoints on stream pools in the Streaming service

## 17.2.0 - 2020-03-31
### Added
- Support for the Secrets Management service 
- Support for the Big Data service
- Support for updating class name, file URI, language, and spark version of applications in the Data Flow service
- Support for cross-region replication in the Object Storage service
- Support for retention rules in the Object Storage service
- Support for enabling and disabling pod security policy admission controllers in the Container Engine for Kubernetes service

## 17.1.0 - 2020-03-24
### Added
- Support for Web Application Acceleration and Security configurations on instances in the Content and Experience service
- Support for shared database homes on Exadata Cloud at Customer resources in the Database service
- Support for Exadata database creation from backup in the Database service
- Support for conditions on JavaScript challenges, new action types on access rules, new policy configuration settings, exclusions on custom protection rules, and IP address lists on IP whitelists in the Web Application Acceleration and Security service

## 17.0.0 - 2020-03-17
### Added
- Support for serial console connections in the Database service
- Support for preview database versions in the Database service
- Support for node reboot migration maintenance status and maintenance windows in the Database service
- Support for using instance metadata API v2 for instance principals authentication


### Breaking changes
- Removed the model of `AutonomousExadataInfrastructureMaintenanceWindow` from Database service

## 16.0.0 - 2020-03-10
### Added
- Support for Events service integration with alerts in the Budgets service
- Support delegation-token auth for all services

### Breaking changes
- The parameters sort_by and lifecycle_state type from Budget service are changed from str to enum

## 15.8.0 - 2020-03-03
### Added
- Support for updating the shape of a Database System in the Database service
- Support for generating CPE configurations for download in the Networking service
- Support for private IPs and fault domains of cluster nodes in the Container Engine for Kubernetes service
- Support for calling Oracle Cloud Infrastructure services in the ca-montreal-1 region
- Support for exposing error after retrying failed in all services.

## 15.7.0 - 2020-02-25
### Added
- Support for restarting autonomous databases in the Database service
- Support for private endpoints on autonomous databases in the Database service
- Support for IP-based policies in the Identity service
- Support for management of OAuth 2.0 client credentials in the Identity service
- Support for OCI Functions as a subscription protocol in the Notifications service

## 15.6.0 - 2020-02-18
### Added
- Support for the NoSQL Database service
- Support for filtering database versions by storage management type in the Database service
- Support for specifying paid listing types within pricing models in the Marketplace service
- Support for primary and non-primary instance types in the Content and Experience service

## 15.5.0 - 2020-02-11
### Added
- Support for listing supported database versions for Autonomous Database Serverless, and selecting a version at provisioning time in the Database service
- Support for TCP proxy protocol versions on listener connection configurations in the Load Balancer service
- Support for calling the Notifications service in alternate realms
- Support for calling Oracle Cloud Infrastructure services in the eu-amsterdam-1 and me-jeddah-1 regions
- Support for non-default profiles for credentials

## 15.4.0 - 2020-02-04
## Added
- Support for the Data Science service
- Support for calling Oracle Cloud Infrastructure services in the ap-osaka-1 and ap-melbourne-1 regions

## 15.3.0 - 2020-01-28
## Added
- Support for the Application Migration service
- Support for the Data Flow service
- Support for the Data Catalog service
- Support for cross-shape Data Guard in the Database service
- Support for offline data export in the Data Transfer service

## 15.2.0 - 2020-01-21
## Added
- Support for getting DRG redundancy status in the Networking service
- Support for cloning autonomous databases from backups in the Database service

## 15.1.0 - 2020-01-14
### Added
- Support for a description field on route rules and security rules in the Networking service
- Support for starting and stopping Digital Assistant instances in the Digital Assistant service
- Support for shared database homes on Exadata, bare metal, and virtual machine instances in the Database service
- Support for tracking a number of Database service operations through the Work Requests service

## 15.0.0 - 2020-01-07
### Added
- Support for optionally specifying the corporate proxy field when creating Exadata infrastructure in the Database service
- Support for maintenance windows, and rescheduling maintenance runs, on autonomous container databases in the Database service

### Breaking changes
- Field `hostname` in `NodeDetails` from Database service is changed to mandatory

## 14.0.0 - 2019-12-17
### Added
- Support for the API Gateway service
- Support for the OS Management service
- Support for the Marketplace service
- Support for "default"-type vaults in the Key Management service
- Support for bringing your own keys in the Key Management service 
- Support for cross-region backups of boot volumes in the Block Storage service
- Support for top-level TSIG keys in the DNS service
- Support for resizing virtual machine instances to different shapes in the Compute service
- Support for management configuration of cloud agents in the Compute service
- Support for launching node pools using image IDs in the Container Engine for Kubernetes service

### Breaking changes
- Removed support for v1 auth tokens in kubeconfig files in the `CreateClusterKubeconfigContentDetails` class of the Container Engine for Kubernetes service
- Removed the IDCS access token requirement on the delete deleteOceInstance operation in the Content and Experience service, which is why the `DeleteOceInstanceDetails` class was removed
- Parameter `compartment_id` in `list_stream_pools` API from Streaming service is changed to required parameter

## 13.1.0 - 2019-12-10
### Added
- Support for etags on results of the List Objects API in the Object Storage service
- Support for OCIDs on buckets in the Object Storage service
- Support for content-disposition and cache-control headers on objects in the Object Storage service
- Support for recovering deleted compartments in the Identity service
- Support for sharing volumes across multiple instances in the Block Storage service
- Support for connect harnesses and stream pools in the Streaming service
- Support for associating file storage mount targets with network security groups in the File Storage service 
- Support for calling Oracle Cloud Infrastructure services in the uk-gov-london-1 region

## 13.0.0 - 2019-11-26
### Added
- Support for maintenance windows on autonomous databases in the Database service
- Support for getting the compute units (OCPUs) of an Exadata autonomous transaction processing - dedicated resource in the Database service

### Breaking changes
- Create database home from VM_CLUSTER_BACKUP is removed from Database Service
- Response type is changed for following two APIs in Virtual Network Service 
    - Before

    ```golang
    BulkAddVirtualCircuitPublicPrefixes (err error)

    BulkDeleteVirtualCircuitPublicPrefixes (err error)
    ```

    - After

    ```golang
    BulkAddVirtualCircuitPublicPrefixes (response BulkAddVirtualCircuitPublicPrefixesResponse, err error)

    BulkDeleteVirtualCircuitPublicPrefixes (response BulkDeleteVirtualCircuitPublicPrefixesResponse, err error)
    ```

## 12.5.0 - 2019-11-19
### Added
- Support for four-byte autonomous system numbers (ASNs) on FastConnect resources in the Networking service
- Support for choosing fault domains when creating instance pools in the Compute service
- Support for allowing connections from only specific VCNs to autonomous data warehouse and autonomous transaction processing instances in the Database service
- Support for Streaming Client Non-Regional

## 12.4.0 - 2019-11-12
### Added
- Support for access to APEX and SQL Dev features on autonomous transaction processing and autonomous data warehouse resources in the Database service
- Support for registering / deregistering autonomous transaction processing and autonomous data warehouse resources with Data Safe in the Database service
- Support for redirecting HTTP / HTTPS request URIs to different URIs in the Load Balancing service
- Support for specifying compartments on options APIs in the Container Engine for Kubernetes service
- Support for volume performance units on block volumes in the Block Storage service
- Support for opc-multipart-md5 verification for UploadManager. Example can be found on [Github](https://github.com/oracle/oci-go-sdk/blob/v8.0.0/example/example_objectstorage_test.go#L57)

## 12.3.0 - 2019-11-05
### Added
- Support for the Analytics Cloud service
- Support for the Integration Cloud service
- Support for IKE versions in IPSec connections in the Virtual Networking service
- Support for getting a stack's Terraform state in the Resource Manager service

## 12.2.0 - 2019-10-29
### Added
- Support for wallet rotation operations on Autonomous Databases in the Database service
- Support for adding and removing image shape compatibility entries in the Compute service
- Support for managing redirects in the Web Application Acceleration and Security service
- Support for migrating zones from the Dyn HTTP Redirect Service to Oracle Cloud Infrastructure in the DNS service

## 12.1.0 - 2019-10-15
### Added
- Support for the Digital Assistant service
- Support for work requests on Instance Pool operations in the Compute service

## 12.0.0 - 2019-10-08
### Added
- Support for the new schema for events in the Audit service
- Support for entitlements in the Data Transfer service
- Support for custom scheduled backup policies on volumes in the Block Storage service
- Support for specifying the network type when launching virtual machine instances in the Compute service
- Support for Monitoring service integration in the Health Checks service

### Fixed
- OCI Golang SDK hook/callback to display progress bar for uploads [Github issue 187](https://github.com/oracle/oci-go-sdk/issues/187)

### Breaking changes
* The TenantId parameter is now Id (Id of the Transfer Application Entitlement) for GetTransferApplianceEntitlementRequest in TransferApplianceEntitlementClient
* The Audit service version was bumped to 20190901, use older version of Go SDK for Audit service version 20160918 

## 11.0.0 - 2019-10-01
### Added
- Support for required tags in the Identity service
- Support for work requests on tagging operations in the Identity service
- Support for enumerated tag values in the Identity service
- Support for moving dynamic routing gateway resources across compartments in the Networking service
- Support for migrating zones from Dyn managed DNS to OCI in the DNS service
- Support for fast provisioning for virtual machine databases in the Database service

### Breaking changes
- The field``CreateZoneDetails`` is no longer an anonymous field and the type changed from struct to interface in struct ``CreateZoneRequest``. Here is sample code that shows how to update your code to incorporate this change. 


    - Before

    ```golang
    // There were two ways to initialize the CreateZoneRequest struct.
    // This breaking change only impact option #2
    request := dns.CreateZoneRequest{}

    // #1. Instantiate CreateZoneDetails directly: no impact
    details := dns.CreateZoneDetails{}
    details.Name = common.String('some name')
    // ... other properties
    // Set it to the request class
    request.CreateZoneDetails = details

    // #2. Instantiate CreateZoneDetails through anonymous fields: will break
    request.Name = common.String('some name')
    // ... other properties
    ```

    - After

    ```golang
    // #2 no longer supported. Create CreateZoneDetails directly
    details := dns.CreateZoneDetails{}
    details.Name = common.String('some name')
    // ... other properties

    request := dns.CreateZoneRequest{
        CreateZoneDetails: details
    }
    // ...
    ```

## 10.1.0 - 2019-09-24
### Added
- Support for selecting the Terraform version to use in the Resource Manager service
- Support for bucket re-encryption in the Object Storage service
- Support for enabling / disabling bucket-level events in the Object Storage service

## 10.0.0 - 2019-09-17
### Added
- Support for importing state files in the Resource Manager service
- Support for Exadata Cloud at Customer in the Database service
- Support for free tier resources and system tags in the Load Balancing service
- Support for free tier resources and system tags in the Compute service
- Support for free tier resources and system tags in the Block Storage service
- Support for free tier and system tags on autonomous databases in the Database service

### Breaking
- Interface CreateDbHomeWithDbSystemIdBase is renamed to CreateDbHomeBase and dbSystemId property is removed from it
- CreateDbHomeWithDbSystemIdBase in CreateDbHomeRequest is replaced with CreateDbHomeWithDbSystemIdDetails

## 9.0.0 - 2019-09-10
### Added
- Support for specifying the autoBackupWindow field for scheduling backups in the Database service
- Support for network security groups on autonomous Exadata infrastructure in the Database service
- Support for Kubernetes secrets encryption in customer clusters, regional subnets, and cluster authentication for instance principals in the Container Engine for Kubernetes service
- Support for the Oracle Content and Experience service

### Breaking
- The etag field has been removed from the ChangeSubscriptionCompartmentResponse and ChangeTopicCompartmentResponse structs of the Notifications service

## 8.1.0 - 2019-09-03
### Added
- Support for the Sydney (SYD) region
- Support for managing cluster networks in the Compute Autoscaling service
- Support for tracking asynchronous operations via work requests in the Database service

## 8.0.0 - 2019-08-27
### Added
- Support for the Sao Paulo (GRU) region
- Support for dedicated virtual machine hosts in the Compute service
- Support for resource groups in metrics and alarms in the Monitoring service
- Support for resource principle auth. Example can be found on [Github](https://github.com/oracle/oci-go-sdk/tree/master/example/example_resource_principal_function/README.md)

### Breaking changes
- Breaking changes were made for following enum values
    - Before
    ```golang
    autoscaling.ActionTypeEnum.ActionTypeBy
    keymanagement.CreateVaultDetailsVaultTypeEnum.CreateVaultDetailsVaultTypePrivate
    keymanagement.VaultSummaryVaultTypeEnum.VaultSummaryVaultTypePrivate
    keymanagement.VaultVaultTypeEnum.VaultVaultTypePrivate
    objectstorage.WorkRequestSummaryOperationTypeEnum.WorkRequestSummaryOperationTypeObject
    objectstorage.WorkRequestOperationTypeEnum.WorkRequestOperationTypeObject
    resourcemanager.LogEntryTypeEnum.LogEntryTypeConsole
    resourcemanager.WorkRequestOperationTypeEnum.WorkRequestOperationTypeCompartment
    ```

    - After
    ```golang
    autoscaling.ActionTypeEnum.ActionTypeChangeCountBy
    keymanagement.CreateVaultDetailsVaultTypeEnum.CreateVaultDetailsVaultTypeVirtualPrivate
    keymanagement.VaultSummaryVaultTypeEnum.VaultSummaryVaultTypeVirtualPrivate
    keymanagement.VaultVaultTypeEnum.VaultVaultTypeVirtualPrivate
    objectstorage.WorkRequestSummaryOperationTypeEnum.WorkRequestSummaryOperationTypeCopyObject
    objectstorage.WorkRequestOperationTypeEnum.WorkRequestOperationTypeCopyObject
    resourcemanager.LogEntryTypeEnum.LogEntryTypeTerraformConsole
    resourcemanager.WorkRequestOperationTypeEnum.WorkRequestOperationTypeChangeStackCompartment
    ```

## 7.1.0 - 2019-08-20
### Added
- Support for the Limits service
- Support for archiving to Object Storage in the Streaming service
- Support for etags on resources in the Streaming service
- Support for Key Management service (KMS) encryption of file systems in the File Storage service
- Support for moving public IP, DHCP, local peering gateway, internet gateway, network security group, and DRG attachment resources across compartments in the Networking service
- Support for multi-origin, basic cache, certificate mapping, and OCI Monitoring service integration in the Web Application Acceleration and Security service

## 7.0.0 - 2019-08-13
### Added
- Support for the Data Transfer service
- Support for the Zurich (ZRH) region

### Breaking changes
- Breaking changes were made in the Web Application Acceleration and Security (WAAS) service
  - `WorkRequestSummaryOperationTypePurgeWaasPolicy` const removed from `waas/work_request_summary.go`
  - `WorkRequestOperationTypesPurgeWaasPolicy` const removed from `waas/work_request_operation_types.go`
  - `WorkRequestOperationTypesPurgeWaasPolicy` const removed from `waas/work_request.go`
  - `IssuerName` in `Certificate` struct changed type from `*CertificateSubjectName` to `*CertificateIssuerName`
  - `LifecycleState` changed from array of string to array of `ListCertificateLifeCycleStateEnum` in `waas/list_certificates_request_response.go` and `waas/list_waas_policies_request_response.go`
  - `Etag` was removed from the following structs:
     - `AcceptRecommendationsResponse`
     - `DeleteWaasPolicyResponse`
     - `UpdateAccessRulesResponse`
     - `UpdateCaptchasResponse`
     - `UpdateDeviceFingerprintChallengeResponse`
     - `UpdateGoodBotsResponse`
     - `UpdateHumanInteractionChallengeResponse`
     - `UpdateJsChallengeResponse`
     - `UpdatePolicyConfigResponse`
     - `UpdateProtectionRulesResponse`
     - `UpdateProtectionSettingsResponse`
     - `UpdateThreatFeedsResponse`
     - `UpdateWaasPolicyResponse`
     - `UpdateWafAddressRateLimitingResponse`
     - `UpdateWafConfigResponse`
     - `UpdateWhitelistsResponse`

## 6.2.0 - 2019-08-06
### Added
- Support for IPv6 load balancers in the Load Balancing service
- Support for IPv6 on VCN and FastConnect resources in the Networking service

## 6.1.0 - 2019-07-30
### Added
- Support for the Mumbai (BOM) region
- Support for the Events service
- Support for moving streams across compartments in the Streaming service
- Support for moving FastConnect resources across compartments in the Networking service
- Support for moving policies across compartments in the Web Application Acceleration and Security service
- Support for tagging FastConnect resources in the Networking service

## 6.0.0 - 2019-07-23
### Added
- Support for moving resources across compartments in the Database service
- Support for moving resources across compartments in the Health Checks service
- Support for moving alarms across compartments in the Monitoring service
- Support for creating instance configurations from running instances in the Compute service
- Support for setting up budget alerts for cost tracking tags in the Budgets service

## 5.15.0 - 2019-07-16
### Added
- Support for the Functions service
- Support for the Quotas service
- Support for moving resources across compartments in the DNS service
- Support for moving instances across compartments in the Compute service
- Support for moving keys and vaults across compartments in the Key Management service
- Support for moving topics and subscriptions across compartments in the Notifications service
- Support for moving load balancers across compartments in the Load Balancing service
- Support for specifying permitted REST methods in load balancer rule sets in the Load Balancing service
- Support for configuring cookie session persistence in backend sets in the Load Balancing service
- Support for ACL rules in rule sets in the Load Balancing service
- Support for move compartment tree in the Identity service
- Support for specifying and returning a KMS key in backup operations in the Block Storage service
- Support for transit routing in the Networking service

## 5.14.0 - 2019-07-09
### Added
- Support for network security groups in the Load Balancing service
- Support for network security groups in Core Services
- Support for network security groups on database systems in the Database service
- Support for creating autonomous transaction processing and autonomous data warehouse previews in the Database service
- Support for getting the load balancer attachments of instance pools in the Compute service
- Support for moving resources across compartments in the Resource Manager service
- Support for moving VCN resources across compartments in the Networking service

## 5.13.0 - 2019-07-02
### Added
- Support for moving images, instance configurations, and instance pools across compartments in Core Services
- Support for moving autoscaling configurations across compartments in the Compute Autoscaling service

### Fixed
- Fixed a bug where the Streaming service's endpoints in Tokyo, Seoul, and future regions were not reachable from the SDK

## 5.12.0 - 2019-06-25
### Added
- Support for moving senders across compartments in the Email service
- Support for moving NAT gateway resources across compartments in Core Services

## 5.11.0 - 2019-06-18
### Added
- Support for moving service gateway resources across compartments in Core Services
- Support for moving block storage resources across compartments in Core Services
- Support for key deletion in the Key Management service

## 5.10.0 - 2019-06-11
### Added
- Support for specifying custom boot volume sizes on instance configurations in the Compute Autoscaling service
- Support for 'Autonomous Transaction Processing - Dedicated' features, as well as maintenance run and backup operations on autonomous databases, autonomous container databases, and autonomous Exadata infrastructure in the Database service

## 5.9.0 - 2019-06-04
### Added
- Support for autoscaling autonomous databases and autonomous data warehouses in the Database service
- Support for specifying fault domains as part of instance configurations in the Compute Autoscaling service
- Support for deleting tag definitions and tag namespaces in the Identity service

### Fixed
- Support for regions in realms other than oraclecloud.com in the Load Balancing service

## 5.8.0 - 2019-05-28
### Added
- Support for the Work Requests service, and tracking of a number of Core Services operations through work requests
- Support for emulated volume attachments in Core Services
- Support for changing the compartment of resources in the File Storage service
- Support for tags in list operations in the File Storage service
- Support for returning UI password creation dates in the Identity service

## 5.7.0 - 2019-05-21
### Added
- Support for returning tags when listing instance configurations, instance pools, or autoscaling configurations in the Compute Autoscaling service
- Support for getting the namespace of another tenancy than the caller's tenancy in the Object Storage service
- Support for BGP dynamic routing and providing pre-shared secrets (PSKs) when establishing tunnels in the Networking service

## 5.6.0 - 2019-05-14
### Added
- Support for the Seoul (ICN) region
- Support for logging context fields on data-plane APIs of the Key Management Service
- Support for reverse pagination on list operations of the Email service
- Support for configuring backup retention windows on database backups in the Database service

## 5.5.0 - 2019-05-07
### Added
- Support for the Tokyo (NRT) region

- Support UploadManager for uploading large objects. Sample is available on [Github](https://github.com/oracle/oci-go-sdk/tree/master/example/example_objectstorage_test.go)

## 5.4.0 - 2019-04-16
### Added
- Support for tagging dynamic groups in the Identity service
- Support for updating network ACLs and license types for autonomous databases and autonomous data warehouses in the Database service
- Support for editing static routes and IPSec remote IDs in the Virtual Networking service

## 5.3.0 - 2019-04-09
### Added
- Support for etag and if-match headers (for optimistic concurrency control) in the Email service

## 5.2.0 - 2019-04-02
### Added
- Support for provider service key names on virtual circuits in the FastConnect service
- Support for customer reference names on cross connects and cross connect groups in the FastConnect service

## 5.1.0 - 2019-03-26
### Added
- Support for glob patterns and exclusions for object lifecycle management in the Object Storage service
- Documentation enhancements and corrections for traffic management in the DNS service

### Fixed
- The 'tag' info is always ignored in the returned string of Version() function [Github issue 157](https://github.com/oracle/oci-go-sdk/issues/157)

## 5.0.0 - 2019-03-19
### Added

- Support for specifying metadata on node pools in the Container Engine for Kubernetes service
- Support for provisioning a new autonomous database or autonomous data warehouse as a clone of another in the Database service
### Breaking changes
- The field``CreateAutonomousDatabaseDetails`` is no longer an anonymous field and the type changed from struct to interface in struct ``CreateAutonomousDatabaseRequest``. Here is sample code that shows how to update your code to incorporate this change. 

    - Before

    ```golang
    // create a CreateAutonomousDatabaseRequest
    // There were two ways to initialize the CreateAutonomousDatabaseRequest struct.
    // This breaking change only impact option #2
    request := database.CreateAutonomousDatabaseRequest{}

    // #1. Instantiate CreateAutonomousDatabaseDetails directly: no impact
    details := database.CreateAutonomousDatabaseDetails{}
    details.CompartmentId = common.String(getCompartmentID())
    // ... other properties

    // Set it to the request class
    request.CreateAutonomousDatabaseDetails = details

    // #2. Instantiate CreateAutnomousDatabaseDetails through  anonymous fields: will break
    request.CompartmentId = common.String(getCompartmentID())
    // ... other properties
    ```

    - After

    ```golang
    // #2 no longer supported. Create CreateAutonomousDatabaseDetails directly
    details := database.CreateAutonomousDatabaseDetails{}
    details.CompartmentId = common.String(getCompartmentID())
    // ... other properties

    // and set the details to CreateAutonomousDatabaseBase
    request := database.CreateAutonomousDatabaseRequest{}
    request.CreateAutonomousDatabaseDetails = details
    // ...
    ```


## 4.2.0 - 2019-03-12
### Added
- Support for the Budgets service
- Support for managing multifactor authentication in the Identity service
- Support for managing default tags in the Identity service
- Support for account recovery in the Identity service
- Support for authentication policies in the Identity service
- Support for specifying the workload type when creating autonomous databases in the Database service
- Support for I/O resource management for Exadata database systems in the Database service
- Support for customer-specified timezones on database systems in the Database service

## 4.1.0 - 2019-02-28
### Added
- Support for the Monitoring service
- Support for the Notification service
- Support for the Resource Manager service
- Support for the Compute Autoscaling service
- Support for changing the compartment of a tag namespace in the Identity service
- Support for specifying fault domains in the Database service
- Support for managing instance monitoring in the Compute service
- Support for attaching/detaching load balancers to instance pools in the Compute service

## 4.0.0 - 2019-02-21
### Added
- Support for government-realm regions
- Support for the Streaming service
- Support for tags in the Key Management service
- Support for regional subnets in the Virtual Networking service

### Fixed
- Removed unused Announcements service 'NotificationFollowupDetails' struct and 'GetFollowups' operation
- InstancePrincipals now invalidates a token shortly before its expiration time to avoid making  a service call with an expired token
- Requests with binary bodies that require its body to be included in the signature are now being signed correctly

## 3.7.0 - 2019-02-07
### Added
- Support for the Web Application Acceleration and Security (WAAS) service
- Support for the Health Checks service
- Support for connection strings on Database resources in the Database service
- Support for traffic management in the DNS service
- Support for tagging in the Email service
### Fixed
- Retry context in now cancelable during wait for new retry

## 3.6.0 - 2019-01-31
### Added
- Support for the Announcements service

## 3.5.0 - 2019-01-24
### Added

- Support for renaming databases during restore-from-backup operations in the Database service
- Built-in logging now supports log levels. More information about the changes can be found in the [go-docs page](https://godoc.org/github.com/oracle/oci-go-sdk#hdr-Logging_and_Debugging)
- Support for calling Oracle Cloud Infrastructure services in the ca-toronto-1 region

## 3.4.0 - 2019-01-10
### Added 
- Support for device attributes on volume attachments in the Compute service
- Support for custom header rulesets in the Load Balancing service


## 3.3.0 - 2018-12-13
### Added 
- Support for Data Guard for VM shapes in the Database service
- Support for sparse disk groups for Exadata shapes in the Database service
- Support for a new field, isLatestForMajorVersion, when listing DB versions in the Database service
- Support for in-transit encryption for paravirtualized boot volume and data volume attachments in the Block Storage service
- Support for tagging DNS Zones in the DNS service
- Support for resetting credentials for SCIM clients associated with an Identity provider and updating user capabilities in the Identity service

## 3.2.0 - 2018-11-29
### Added 
- Support for getting bucket statistics in the Object Storage service

### Fixed
- Block Storage service for copying volume backups across regions is now enabled 
- Object storage `PutObject` and `UploadPart` operations now do not override the client's signer

## 3.1.0 - 2018-11-15
### Added
- Support for VCN transit routing in the Networking service 

## 3.0.0 - 2018-11-01
### Added
- Support for modifying the route table, DHCP options and security lists associated with a subnet in the Networking service.
- Support for tagging of File Systems, Mount Targets and Snapshots in the File Storage service.
- Support for nested compartments in the Identity service

### Notes
- The version is bumped due to breaking changes in previous release.

## 2.7.0 - 2018-10-18
### Added
- Support for cost tracking tags in the Identity service
- Support for generating and downloading wallets in the Database service
- Support for creating a standalone backup from an on-premises database in the Database service
- Support for db version and additional connection strings in the Autonomous Transaction Processing and Autonomous Data Warehouse resources of the Database service
- Support for copying volume backups across regions in the Block Storage service
- Support for deleting compartments in the Identity service
- Support for reboot migration for virtual machines in the Compute service
- Support for Instance Pools and Instance Configurations in the Compute service

### Fixed
- The signing algorithm does not lower case the header fields [Github issue 132](https://github.com/oracle/oci-go-sdk/issues/132)
- Raw configuration provider does not check for empty strings [Github issue 134](https://github.com/oracle/oci-go-sdk/issues/134)

### Breaking change
- DbDataSizeInMBs field in Backup and BackupSummary struct was renamed to DatabaseSizeInGBs and type changed from *int to *float64 
    - Before
    ```golang
    // Size of the database in megabytes (MB) at the time the backup was taken.
    DbDataSizeInMBs *int `mandatory:"false" json:"dbDataSizeInMBs"`
    ```

    - After

    ```golang
    // The size of the database in gigabytes at the time the backup was taken.
    DatabaseSizeInGBs *float64 `mandatory:"false" json:"databaseSizeInGBs"`
    ```
- Data type for DatabaseEdition in Backup and BackupSummary struct was changed from *string to BackupDatabaseEditionEnum
    - Before

    ```golang
    // The Oracle Database edition of the DB system from which the database backup was taken.
    DatabaseEdition *string `mandatory:"false" json:"databaseEdition"`
    ```

    - After

    ```golang
     // The Oracle Database edition of the DB system from which the database backup was taken.
     DatabaseEdition BackupDatabaseEditionEnum `mandatory:"false" json:"databaseEdition,omitempty"`
    ```

## 2.6.0 - 2018-10-04
### Added
- Support for trusted partner images through application listings and subscriptions in the Compute service
- Support for object lifecycle policies in the Object Storage service
- Support for copying objects across regions in the Object Storage service
- Support for network address translation (NAT) gateways in the Networking service

## 2.5.0 - 2018-09-27
### Added
- Support for paravirtualized launch mode when importing images in the Compute service
- Support for Key Management service
- Support for encrypting the contents of an Object Storage bucket using a Key Management service key
- Support for specifying a Key Management service key when launching a compute instance in the Compute service
- Support for specifying a Key Management service key when backing up or restoring a block storage volume in the Block Volume service

## 2.4.0 - 2018-09-06
### Added
- Added support for updating metadata fields on an instance in the Compute service

## 2.3.0 - 2018-08-23
### Added
- Support for fault domain in the Identity Service
- Support for Autonomous Data Warehouse and Autonomous Transaction Processing in the Database service
- Support for resizing an offline volume in the Block Storage service
- Nil interface when polymorphic json response object is null

## 2.2.0 - 2018-08-09
### Added
- Support for fault domains in the Compute service
- A sample showing how to use Search service from the SDK is available on [Github](https://github.com/oracle/oci-go-sdk/tree/master/example/example_resourcesearch_test.go)

## 2.1.0 - 2018-07-26
### Added
- Support for the Search service
- Support for specifying a backup policy when creating a boot volume in the Block Storage service

### Fixed
- OCI error is missing opc-request-id value [Github Issue 120](https://github.com/oracle/oci-go-sdk/issues/120)
- Include raw http response when service error occurred

## 2.0.0 - 2018-07-12
### Added
- Support for tagging Load Balancers in the Load Balancing service
- Support for export options in the File Storage service
- Support for retrieving compartment name and user name as part of events in the Audit service

### Fixed
- CreateKubeconfig function should not close http reponse body [Github Issue 116](https://github.com/oracle/oci-go-sdk/issues/116)

### Breaking changes
- Datatype changed from *int to *int64 for several request/response structs. Here is sample code that shows how to update your code to incorporate this change. 

    - Before

    ```golang
    // Update the impacted properties from common.Int to common.Int64.
    // Here is the updates for CreateBootVolumeDetails
    details := core.CreateBootVolumeDetails{
        SizeInGBs: common.Int(10),
    }
    ```

    - After

    ```golang
    details := core.CreateBootVolumeDetails{
        SizeInGBs: common.Int64(10),
    }
    ```

- Impacted packages and structs
    - core
        - BootVolume.(SizeInGBs, SizeInMBs)
        - BootVolumeBackup.(SizeInGBs, UniqueSizeInGBs)
        - CreateBootVolumeDetails.SizeInGBs
        - CreateVolumeDetails.(SizeInGBs, SizeInMBs)
        - Image.SizeInMBs
        - InstanceSourceViaImageDetails.BootVolumeSizeInGBs
        - Volume.(SizeInGBs, SizeInMBs)
        - VolumeBackup.(SizeInGBs, SizeInMBs, UniqueSizeInGBs, UniqueSizeInMbs)
        - VolumeGroup.(SizeInMBs, SizeInGBs)
        - VolumeGroupBackup.(SizeInMBs, SizeInGBs, UniqueSizeInMbs, UniqueSizeInGbs)
    - dns
        - GetDomainRecordsRequest.Limit
        - GetRRSetRequest.Limit
        - GetZoneRecordsRequest.Limit
        - ListZonesRequest.Limit
        - Zone.Serial
        - ZoneSummary.Serial
    - filestorage
        - ExportSet.(MaxFsStatBytes, MaxFsStatFiles)
        - FileSystem.MeteredBytes
        - FileSystemSummary.MeteredBytes
        - UpdateExportSetDetails.(MaxFsStatBytes, MaxFsStatFiles)
    - identity
        - ApiKey.InactiveStatus
        - AuthToken.InactiveStatus
        - Compartment.InactiveStatus
        - CustomerSecretKey.InactiveStatus
        - CustomerSecretKeySummary.InactiveStatus
        - DynamicGroup.InactiveStatus
        - Group.InactiveStatus
        - IdentityProvider.InactiveStatus
        - IdpGroupMapping.InactiveStatus
        - Policy.InactiveStatus
        - Saml2IdentityProvider.InactiveStatus
        - SmtpCredential.InactiveStatus
        - SmtpCredentialSummary.InactiveStatus
        - SwiftPassword.InactiveStatus
        - UiPassword.InactiveStatus
        - User.InactiveStatus
        - UserGroupMembership.InactiveStatus
    - loadbalancer
        - ConnectionConfiguration.IdleTimeout
        - ListLoadBalancerHealthsRequest.Limit
        - ListLoadBalancersRequest.Limit
        - ListPoliciesRequest 
        - ListProtocolsRequest.Limit
        - ListShapesRequest.Limit
        - ListWorkRequestsRequest.Limit
    - objectstorage
        - GetObjectResponse.ContentLength
        - HeadObjectResponse.ContentLength
        - MultipartUploadPartSummary.Size
        - ObjectSummary.Size
        - PutObjectRequest.ContentLength
        - UploadPartRequest.ContentLength

## 1.8.0 - 2018-06-28
### Added
- Support for service gateway management in the Networking service
- Support for backup and clone of boot volumes in the Block Storage service

## 1.7.0 - 2018-06-14
### Added
- Support for the Container Engine service. A sample showing how to use this service from the SDK is available [Github](https://github.com/oracle/oci-go-sdk/tree/master/example/example_containerengine_test.go)

### Fixed
- Empty string was send to backend service for optional enum if it's not set

## 1.6.0 - 2018-05-31
### Added
- Support for the "soft shutdown" instance action in the Compute service
- Support for Auth Token management in the Identity service
- Support for backup or clone of multiple volumes at once using volume groups in the Block Storage service
- Support for launching a database system from a backup in the Database service

### Breaking changes
- ``LaunchDbSystemDetails`` is renamed to ``LaunchDbSystemBase`` and the type changed from struct to interface in ``LaunchDbSystemRequest``. Here is sample code that shows how to update your code to incorporate this change. 

    - Before

    ```golang
    // create a LaunchDbSystemRequest
    // There were two ways to initialize the LaunchDbSystemRequest struct.
    // This breaking change only impact option #2
    request := database.LaunchDbSystemRequest{}

    // #1. explicity create LaunchDbSystemDetails struct (No impact)
    details := database.LaunchDbSystemDetails{}
    details.AvailabilityDomain = common.String(validAD())
    details.CompartmentId = common.String(getCompartmentID())
    // ... other properties
    request.LaunchDbSystemDetails = details

    // #2. use anonymous fields (Will break)
    request.AvailabilityDomain = common.String(validAD())
    request.CompartmentId = common.String(getCompartmentID())
    // ...
    ```

    - After

    ```golang
    // create a LaunchDbSystemRequest
    request := database.LaunchDbSystemRequest{}
    details := database.LaunchDbSystemDetails{}
    details.AvailabilityDomain = common.String(validAD())
    details.CompartmentId = common.String(getCompartmentID())
    // ... other properties

    // set the details to LaunchDbSystemBase
    request.LaunchDbSystemBase = details
    // ...
    ```

## 1.5.0 - 2018-05-17
### Added
- ~~Support for backup or clone of multiple volumes at once using volume groups in the Block Storage service~~
- Support for the ability to optionally specify a compartment filter when listing exports in the File Storage service
- Support for tagging virtual cloud network resources in the Networking service
- Support for specifying the PARAVIRTUALIZED remote volume type when creating a virtual image or launching a new instance in the Compute service
- Support for tilde in private key path in configuration files

## 1.4.0 - 2018-05-03
### Added
- Support for ``event_name`` in Audit Service
- Support for multiple ``hostnames`` for loadbalancer listener in LoadBalance service
- Support for auto-generating opc-request-id for all operations
- Add opc-request-id property for all requests except for Object Storage which use opc-client-request-id

## 1.3.0 - 2018-04-19
### Added
- Support for retry on Oracle Cloud Infrastructure service APIs. Example can be found on [Github](https://github.com/oracle/oci-go-sdk/tree/master/example/example_retry_test.go)
- Support for tagging DbSystem and Database resources in the Database Service
- Support for filtering by DbSystemId in ListDbVersions operation in Database Service

### Fixed
- Fixed a request signing bug for PatchZoneRecords API
- Fixed a bug in DebugLn

## 1.2.0 - 2018-04-05
### Added
- Support for Email Delivery Service. Example can be found on [Github](https://github.com/oracle/oci-go-sdk/tree/master/example/example_email_test.go)
- Support for paravirtualized volume attachments in Core Services
- Support for remote VCN peering across regions
- Support for variable size boot volumes in Core Services
- Support for SMTP credentials in the Identity Service
- Support for tagging Bucket resources in the Object Storage Service

## 1.1.0 - 2018-03-27
### Added
- Support for DNS service
- Support for File Storage service
- Support for PathRouteSets and Listeners in Load Balancing service
- Support for Public IPs in Core Services
- Support for Dynamic Groups in Identity service
- Support for tagging in Core Services and Identity service. Example can be found on [Github](https://github.com/oracle/oci-go-sdk/tree/master/example/example_tagging_test.go)
- Fix ComposingConfigurationProvider to not accept a nil ConfigurationProvider
- Support for passphrase configuration to FileConfiguration provider

## 1.0.0 - 2018-02-28 Initial Release
### Added
- Support for Audit service
- Support for Core Services (Networking, Compute, Block Volume)
- Support for Database service
- Support for IAM service
- Support for Load Balancing service
- Support for Object Storage service
