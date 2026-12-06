// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package mistapi

import (
	"context"
	"fmt"
)

var admins Admins

var adminsLogin AdminsLogin

var adminsLogout AdminsLogout

var adminsRecoverPassword AdminsRecoverPassword

var adminsLookup AdminsLookup

var adminsLoginOAuth2 AdminsLoginOAuth2

var installer Installer

var msPs MSPs

var msPsAdmins MSPsAdmins

var orgsSecIntelProfiles OrgsSecIntelProfiles

var sitesSecIntelProfiles SitesSecIntelProfiles

var sitesSecurityZones SitesSecurityZones

var msPsInventory MSPsInventory

var msPsLogo MSPsLogo

var msPsLogs MSPsLogs

var msPsLicenses MSPsLicenses

var msPsMarvis MSPsMarvis

var msPsOrgGroups MSPsOrgGroups

var msPsOrgs MSPsOrgs

var msPsSsoRoles MSPsSSORoles

var msPsSso MSPsSSO

var msPsTickets MSPsTickets

var orgs Orgs

var orgsAdmins OrgsAdmins

var orgsAlarms OrgsAlarms

var orgsAlarmTemplates OrgsAlarmTemplates

var orgsApTemplates OrgsAPTemplates

var orgsApiTokens OrgsAPITokens

var orgsAssets OrgsAssets

var orgsAssetFilters OrgsAssetFilters

var orgsCert OrgsCert

var orgsAntivirusProfiles OrgsAntivirusProfiles

var orgsClientsMarvis OrgsClientsMarvis

var orgsMarvisInvites OrgsMarvisInvites

var orgsClientsNac OrgsClientsNAC

var orgsClientsWan OrgsClientsWan

var orgsClientsWired OrgsClientsWired

var orgsClientsWireless OrgsClientsWireless

var orgsClientsSdk OrgsClientsSDK

var orgsIntegrationCradlepoint OrgsIntegrationCradlepoint

var orgsCrl OrgsCRL

var orgsDeviceProfiles OrgsDeviceProfiles

var orgsDevices OrgsDevices

var orgsDevicesSsr OrgsDevicesSSR

var orgsDevicesAoscx OrgsDevicesAOSCX

var orgsDevicesEdgeConnect OrgsDevicesEdgeConnect

var orgsEvpnTopologies OrgsEVPNTopologies

var orgsIntegrationJuniper OrgsIntegrationJuniper

var orgsDevicesOthers OrgsDevicesOthers

var orgsIntegrationZscaler OrgsIntegrationZscaler

var orgsScep OrgsSCEP

var orgsGatewayTemplates OrgsGatewayTemplates

var orgsGuests OrgsGuests

var orgsIdpProfiles OrgsIDPProfiles

var orgsInventory OrgsInventory

var orgsIntegrationJse OrgsIntegrationJSE

var orgsAdvancedAntiMalwareProfiles OrgsAdvancedAntiMalwareProfiles

var orgsIntegrationSkyAtp OrgsIntegrationSkyATP

var orgsJsi OrgsJSI

var orgsLicenses OrgsLicenses

var orgsLogs OrgsLogs

var orgsMarvis OrgsMarvis

var orgsMaps OrgsMaps

var orgsMxClusters OrgsMxClusters

var orgsMxEdges OrgsMxEdges

var orgsMxTunnels OrgsMxTunnels

var orgsNacidp OrgsNACIDP

var orgsNacFingerprints OrgsNACFingerprints

var orgsNacTags OrgsNACTags

var orgsNacPortals OrgsNACPortals

var orgsNaccrl OrgsNACCRL

var orgsStats OrgsStats

var orgsStatsAssets OrgsStatsAssets

var orgsStatsBgpPeers OrgsStatsBGPPeers

var orgsStatsDevices OrgsStatsDevices

var orgsStatsMarvisClients OrgsStatsMarvisClients

var orgsStatsMxEdges OrgsStatsMxEdges

var orgsStatsOspf OrgsStatsOspf

var orgsStatsOtherDevices OrgsStatsOtherDevices

var orgsStatsPorts OrgsStatsPorts

var orgsStatsSites OrgsStatsSites

var orgsStatsTunnels OrgsStatsTunnels

var orgsStatsVpnPeers OrgsStatsVPNPeers

var orgsStatsVtepPeers OrgsStatsVTEPPeers

var orgsNacRules OrgsNACRules

var orgsNetworkTemplates OrgsNetworkTemplates

var orgsNetworks OrgsNetworks

var orgsOAuth2 OrgsOAuth2

var orgsPremiumAnalytics OrgsPremiumAnalytics

var orgsPsks OrgsPsks

var orgsPskPortals OrgsPskPortals

var orgsReports OrgsReports

var orgsRfTemplates OrgsRFTemplates

var orgsSdkInvites OrgsSDKInvites

var orgsSdkTemplates OrgsSDKTemplates

var orgsSecurityPolicies OrgsSecurityPolicies

var orgsSecurityZones OrgsSecurityZones

var orgsServices OrgsServices

var orgsServicePolicies OrgsServicePolicies

var orgsSetting OrgsSetting

var orgsSitegroups OrgsSitegroups

var orgsSites OrgsSites

var orgsSiteTemplates OrgsSiteTemplates

var orgsSlEs OrgsSLEs

var orgsSsoRoles OrgsSSORoles

var orgsSso OrgsSSO

var orgsWlanTemplates OrgsWLANTemplates

var orgsTickets OrgsTickets

var orgsUserMaCs OrgsUserMACs

var orgsVars OrgsVars

var orgsVpNs OrgsVPNs

var orgsWebhooks OrgsWebhooks

var orgsWlans OrgsWlans

var orgsWxRules OrgsWxRules

var orgsWxTags OrgsWxTags

var orgsWxTunnels OrgsWxTunnels

var orgsZonePolicies OrgsZonePolicies

var sitesSpectrumAnalysis SitesSpectrumAnalysis

var sites Sites

var sitesAlarms SitesAlarms

var sitesApTemplates SitesAPTemplates

var sitesApplications SitesApplications

var sitesAutoMapAssignment SitesAutoMapAssignment

var sitesAssetFilters SitesAssetFilters

var sitesAssets SitesAssets

var sitesBeacons SitesBeacons

var sitesClientsNac SitesClientsNAC

var sitesClientsWan SitesClientsWan

var sitesClientsWired SitesClientsWired

var sitesClientsWireless SitesClientsWireless

var sitesDevices SitesDevices

var sitesDevicesWireless SitesDevicesWireless

var sitesDevicesOthers SitesDevicesOthers

var sitesDevicesWired SitesDevicesWired

var sitesDevicesWiredVirtualChassis SitesDevicesWiredVirtualChassis

var sitesDevicesWanCluster SitesDevicesWANCluster

var sitesDeviceProfiles SitesDeviceProfiles

var orgsEvents OrgsEvents

var sitesEvents SitesEvents

var sitesEvpnTopologies SitesEVPNTopologies

var sitesGatewayTemplates SitesGatewayTemplates

var sitesIdpProfiles SitesIDPProfiles

var sitesAdvancedAntiMalwareProfiles SitesAdvancedAntiMalwareProfiles

var sitesAntivirusProfiles SitesAntivirusProfiles

var sitesGuests SitesGuests

var sitesInsights SitesInsights

var sitesJse SitesJSE

var sitesLicenses SitesLicenses

var sitesLocation SitesLocation

var sitesMaps SitesMaps

var sitesMapsAutoPlacement SitesMapsAutoPlacement

var sitesMapsAutoZone SitesMapsAutoZone

var sitesMapStacks SitesMapStacks

var sitesMarvisConfigs SitesMarvisConfigs

var sitesMxEdges SitesMxEdges

var sitesNetworkTemplates SitesNetworkTemplates

var sitesNetworks SitesNetworks

var sitesPsks SitesPsks

var sitesRfTemplates SitesRFTemplates

var sitesRfdiags SitesRfdiags

var sitesRogues SitesRogues

var sitesRrm SitesRRM

var sitesRssiZones SitesRSSIZones

var sitesServices SitesServices

var sitesServicePolicies SitesServicePolicies

var sitesSetting SitesSetting

var sitesSiteTemplates SitesSiteTemplates

var sitesSkyatp SitesSkyatp

var sitesSyntheticTests SitesSyntheticTests

var sitesUiSettings SitesUISettings

var orgsUiSettings OrgsUISettings

var sitesVBeacons SitesVBeacons

var sitesVpNs SitesVPNs

var sitesWanUsages SitesWANUsages

var sitesWebhooks SitesWebhooks

var sitesWlans SitesWlans

var sitesWxRules SitesWxRules

var sitesWxTags SitesWxTags

var sitesWxTunnels SitesWxTunnels

var sitesZones SitesZones

var sitesZonePolicies SitesZonePolicies

var sitesStats SitesStats

var sitesStatsApps SitesStatsApps

var sitesStatsAssets SitesStatsAssets

var sitesStatsBeacons SitesStatsBeacons

var sitesStatsBgpPeers SitesStatsBGPPeers

var sitesStatsCalls SitesStatsCalls

var sitesStatsClientsWireless SitesStatsClientsWireless

var sitesStatsClientsSdk SitesStatsClientsSDK

var sitesStatsDevices SitesStatsDevices

var sitesStatsMxEdges SitesStatsMxEdges

var sitesStatsOspf SitesStatsOspf

var sitesStatsPorts SitesStatsPorts

var sitesStatsVtepPeers SitesStatsVTEPPeers

var sitesStatsWxRules SitesStatsWxRules

var sitesStatsZones SitesStatsZones

var sitesStatsDiscoveredSwitches SitesStatsDiscoveredSwitches

var sitesStatsIoTEndpoints SitesStatsIoTEndpoints

var constantsDefinitions ConstantsDefinitions

var constantsEvents ConstantsEvents

var constantsModels ConstantsModels

var selfAccount SelfAccount

var selfApiToken SelfAPIToken

var selfMfa SelfMFA

var selfAlarms SelfAlarms

var selfAuditLogs SelfAuditLogs

var utilitiesCommon UtilitiesCommon

var utilitiesWan UtilitiesWAN

var utilitiesLan UtilitiesLAN

var utilitiesWiFi UtilitiesWiFi

var utilitiesPcaPs UtilitiesPCAPs

var utilitiesLocation UtilitiesLocation

var utilitiesMxEdge UtilitiesMxEdge

var utilitiesUpgrade UtilitiesUpgrade

// init is an initialization function that sets up the controllers.
// It creates a configuration from the environment with a specified HTTP configuration and initializes the client.
// Then, it assigns the different controllers from the client to the corresponding variables for further use.
func init() {

	config := CreateConfigurationFromEnvironment(
		WithHttpConfiguration(
			CreateHttpConfiguration(
				WithTimeout(30),
			),
		),
	)

	client := NewClient(config)

	ctx := context.Background()

	oauth2Token, err := client.Oauth2Manager().FetchToken(ctx, "authorizationCode")
	if err != nil {
		fmt.Println(err)
		return
	}

	client = client.CloneWithConfiguration(
		WithOauth2Credentials(
			config.Oauth2Credentials().
				WithOAuthToken(oauth2Token),
		),
	)
	admins = *client.Admins()
	adminsLogin = *client.AdminsLogin()
	adminsLogout = *client.AdminsLogout()
	adminsRecoverPassword = *client.AdminsRecoverPassword()
	adminsLookup = *client.AdminsLookup()
	adminsLoginOAuth2 = *client.AdminsLoginOAuth2()
	installer = *client.Installer()
	msPs = *client.MSPs()
	msPsAdmins = *client.MSPsAdmins()
	orgsSecIntelProfiles = *client.OrgsSecIntelProfiles()
	sitesSecIntelProfiles = *client.SitesSecIntelProfiles()
	sitesSecurityZones = *client.SitesSecurityZones()
	msPsInventory = *client.MSPsInventory()
	msPsLogo = *client.MSPsLogo()
	msPsLogs = *client.MSPsLogs()
	msPsLicenses = *client.MSPsLicenses()
	msPsMarvis = *client.MSPsMarvis()
	msPsOrgGroups = *client.MSPsOrgGroups()
	msPsOrgs = *client.MSPsOrgs()
	msPsSsoRoles = *client.MSPsSSORoles()
	msPsSso = *client.MSPsSSO()
	msPsTickets = *client.MSPsTickets()
	orgs = *client.Orgs()
	orgsAdmins = *client.OrgsAdmins()
	orgsAlarms = *client.OrgsAlarms()
	orgsAlarmTemplates = *client.OrgsAlarmTemplates()
	orgsApTemplates = *client.OrgsAPTemplates()
	orgsApiTokens = *client.OrgsAPITokens()
	orgsAssets = *client.OrgsAssets()
	orgsAssetFilters = *client.OrgsAssetFilters()
	orgsCert = *client.OrgsCert()
	orgsAntivirusProfiles = *client.OrgsAntivirusProfiles()
	orgsClientsMarvis = *client.OrgsClientsMarvis()
	orgsMarvisInvites = *client.OrgsMarvisInvites()
	orgsClientsNac = *client.OrgsClientsNAC()
	orgsClientsWan = *client.OrgsClientsWan()
	orgsClientsWired = *client.OrgsClientsWired()
	orgsClientsWireless = *client.OrgsClientsWireless()
	orgsClientsSdk = *client.OrgsClientsSDK()
	orgsIntegrationCradlepoint = *client.OrgsIntegrationCradlepoint()
	orgsCrl = *client.OrgsCRL()
	orgsDeviceProfiles = *client.OrgsDeviceProfiles()
	orgsDevices = *client.OrgsDevices()
	orgsDevicesSsr = *client.OrgsDevicesSSR()
	orgsDevicesAoscx = *client.OrgsDevicesAOSCX()
	orgsDevicesEdgeConnect = *client.OrgsDevicesEdgeConnect()
	orgsEvpnTopologies = *client.OrgsEVPNTopologies()
	orgsIntegrationJuniper = *client.OrgsIntegrationJuniper()
	orgsDevicesOthers = *client.OrgsDevicesOthers()
	orgsIntegrationZscaler = *client.OrgsIntegrationZscaler()
	orgsScep = *client.OrgsSCEP()
	orgsGatewayTemplates = *client.OrgsGatewayTemplates()
	orgsGuests = *client.OrgsGuests()
	orgsIdpProfiles = *client.OrgsIDPProfiles()
	orgsInventory = *client.OrgsInventory()
	orgsIntegrationJse = *client.OrgsIntegrationJSE()
	orgsAdvancedAntiMalwareProfiles = *client.OrgsAdvancedAntiMalwareProfiles()
	orgsIntegrationSkyAtp = *client.OrgsIntegrationSkyATP()
	orgsJsi = *client.OrgsJSI()
	orgsLicenses = *client.OrgsLicenses()
	orgsLogs = *client.OrgsLogs()
	orgsMarvis = *client.OrgsMarvis()
	orgsMaps = *client.OrgsMaps()
	orgsMxClusters = *client.OrgsMxClusters()
	orgsMxEdges = *client.OrgsMxEdges()
	orgsMxTunnels = *client.OrgsMxTunnels()
	orgsNacidp = *client.OrgsNACIDP()
	orgsNacFingerprints = *client.OrgsNACFingerprints()
	orgsNacTags = *client.OrgsNACTags()
	orgsNacPortals = *client.OrgsNACPortals()
	orgsNaccrl = *client.OrgsNACCRL()
	orgsStats = *client.OrgsStats()
	orgsStatsAssets = *client.OrgsStatsAssets()
	orgsStatsBgpPeers = *client.OrgsStatsBGPPeers()
	orgsStatsDevices = *client.OrgsStatsDevices()
	orgsStatsMarvisClients = *client.OrgsStatsMarvisClients()
	orgsStatsMxEdges = *client.OrgsStatsMxEdges()
	orgsStatsOspf = *client.OrgsStatsOspf()
	orgsStatsOtherDevices = *client.OrgsStatsOtherDevices()
	orgsStatsPorts = *client.OrgsStatsPorts()
	orgsStatsSites = *client.OrgsStatsSites()
	orgsStatsTunnels = *client.OrgsStatsTunnels()
	orgsStatsVpnPeers = *client.OrgsStatsVPNPeers()
	orgsStatsVtepPeers = *client.OrgsStatsVTEPPeers()
	orgsNacRules = *client.OrgsNACRules()
	orgsNetworkTemplates = *client.OrgsNetworkTemplates()
	orgsNetworks = *client.OrgsNetworks()
	orgsOAuth2 = *client.OrgsOAuth2()
	orgsPremiumAnalytics = *client.OrgsPremiumAnalytics()
	orgsPsks = *client.OrgsPsks()
	orgsPskPortals = *client.OrgsPskPortals()
	orgsReports = *client.OrgsReports()
	orgsRfTemplates = *client.OrgsRFTemplates()
	orgsSdkInvites = *client.OrgsSDKInvites()
	orgsSdkTemplates = *client.OrgsSDKTemplates()
	orgsSecurityPolicies = *client.OrgsSecurityPolicies()
	orgsSecurityZones = *client.OrgsSecurityZones()
	orgsServices = *client.OrgsServices()
	orgsServicePolicies = *client.OrgsServicePolicies()
	orgsSetting = *client.OrgsSetting()
	orgsSitegroups = *client.OrgsSitegroups()
	orgsSites = *client.OrgsSites()
	orgsSiteTemplates = *client.OrgsSiteTemplates()
	orgsSlEs = *client.OrgsSLEs()
	orgsSsoRoles = *client.OrgsSSORoles()
	orgsSso = *client.OrgsSSO()
	orgsWlanTemplates = *client.OrgsWLANTemplates()
	orgsTickets = *client.OrgsTickets()
	orgsUserMaCs = *client.OrgsUserMACs()
	orgsVars = *client.OrgsVars()
	orgsVpNs = *client.OrgsVPNs()
	orgsWebhooks = *client.OrgsWebhooks()
	orgsWlans = *client.OrgsWlans()
	orgsWxRules = *client.OrgsWxRules()
	orgsWxTags = *client.OrgsWxTags()
	orgsWxTunnels = *client.OrgsWxTunnels()
	orgsZonePolicies = *client.OrgsZonePolicies()
	sitesSpectrumAnalysis = *client.SitesSpectrumAnalysis()
	sites = *client.Sites()
	sitesAlarms = *client.SitesAlarms()
	sitesApTemplates = *client.SitesAPTemplates()
	sitesApplications = *client.SitesApplications()
	sitesAutoMapAssignment = *client.SitesAutoMapAssignment()
	sitesAssetFilters = *client.SitesAssetFilters()
	sitesAssets = *client.SitesAssets()
	sitesBeacons = *client.SitesBeacons()
	sitesClientsNac = *client.SitesClientsNAC()
	sitesClientsWan = *client.SitesClientsWan()
	sitesClientsWired = *client.SitesClientsWired()
	sitesClientsWireless = *client.SitesClientsWireless()
	sitesDevices = *client.SitesDevices()
	sitesDevicesWireless = *client.SitesDevicesWireless()
	sitesDevicesOthers = *client.SitesDevicesOthers()
	sitesDevicesWired = *client.SitesDevicesWired()
	sitesDevicesWiredVirtualChassis = *client.SitesDevicesWiredVirtualChassis()
	sitesDevicesWanCluster = *client.SitesDevicesWANCluster()
	sitesDeviceProfiles = *client.SitesDeviceProfiles()
	orgsEvents = *client.OrgsEvents()
	sitesEvents = *client.SitesEvents()
	sitesEvpnTopologies = *client.SitesEVPNTopologies()
	sitesGatewayTemplates = *client.SitesGatewayTemplates()
	sitesIdpProfiles = *client.SitesIDPProfiles()
	sitesAdvancedAntiMalwareProfiles = *client.SitesAdvancedAntiMalwareProfiles()
	sitesAntivirusProfiles = *client.SitesAntivirusProfiles()
	sitesGuests = *client.SitesGuests()
	sitesInsights = *client.SitesInsights()
	sitesJse = *client.SitesJSE()
	sitesLicenses = *client.SitesLicenses()
	sitesLocation = *client.SitesLocation()
	sitesMaps = *client.SitesMaps()
	sitesMapsAutoPlacement = *client.SitesMapsAutoPlacement()
	sitesMapsAutoZone = *client.SitesMapsAutoZone()
	sitesMapStacks = *client.SitesMapStacks()
	sitesMarvisConfigs = *client.SitesMarvisConfigs()
	sitesMxEdges = *client.SitesMxEdges()
	sitesNetworkTemplates = *client.SitesNetworkTemplates()
	sitesNetworks = *client.SitesNetworks()
	sitesPsks = *client.SitesPsks()
	sitesRfTemplates = *client.SitesRFTemplates()
	sitesRfdiags = *client.SitesRfdiags()
	sitesRogues = *client.SitesRogues()
	sitesRrm = *client.SitesRRM()
	sitesRssiZones = *client.SitesRSSIZones()
	sitesServices = *client.SitesServices()
	sitesServicePolicies = *client.SitesServicePolicies()
	sitesSetting = *client.SitesSetting()
	sitesSiteTemplates = *client.SitesSiteTemplates()
	sitesSkyatp = *client.SitesSkyatp()
	sitesSyntheticTests = *client.SitesSyntheticTests()
	sitesUiSettings = *client.SitesUISettings()
	orgsUiSettings = *client.OrgsUISettings()
	sitesVBeacons = *client.SitesVBeacons()
	sitesVpNs = *client.SitesVPNs()
	sitesWanUsages = *client.SitesWANUsages()
	sitesWebhooks = *client.SitesWebhooks()
	sitesWlans = *client.SitesWlans()
	sitesWxRules = *client.SitesWxRules()
	sitesWxTags = *client.SitesWxTags()
	sitesWxTunnels = *client.SitesWxTunnels()
	sitesZones = *client.SitesZones()
	sitesZonePolicies = *client.SitesZonePolicies()
	sitesStats = *client.SitesStats()
	sitesStatsApps = *client.SitesStatsApps()
	sitesStatsAssets = *client.SitesStatsAssets()
	sitesStatsBeacons = *client.SitesStatsBeacons()
	sitesStatsBgpPeers = *client.SitesStatsBGPPeers()
	sitesStatsCalls = *client.SitesStatsCalls()
	sitesStatsClientsWireless = *client.SitesStatsClientsWireless()
	sitesStatsClientsSdk = *client.SitesStatsClientsSDK()
	sitesStatsDevices = *client.SitesStatsDevices()
	sitesStatsMxEdges = *client.SitesStatsMxEdges()
	sitesStatsOspf = *client.SitesStatsOspf()
	sitesStatsPorts = *client.SitesStatsPorts()
	sitesStatsVtepPeers = *client.SitesStatsVTEPPeers()
	sitesStatsWxRules = *client.SitesStatsWxRules()
	sitesStatsZones = *client.SitesStatsZones()
	sitesStatsDiscoveredSwitches = *client.SitesStatsDiscoveredSwitches()
	sitesStatsIoTEndpoints = *client.SitesStatsIoTEndpoints()
	constantsDefinitions = *client.ConstantsDefinitions()
	constantsEvents = *client.ConstantsEvents()
	constantsModels = *client.ConstantsModels()
	selfAccount = *client.SelfAccount()
	selfApiToken = *client.SelfAPIToken()
	selfMfa = *client.SelfMFA()
	selfAlarms = *client.SelfAlarms()
	selfAuditLogs = *client.SelfAuditLogs()
	utilitiesCommon = *client.UtilitiesCommon()
	utilitiesWan = *client.UtilitiesWAN()
	utilitiesLan = *client.UtilitiesLAN()
	utilitiesWiFi = *client.UtilitiesWiFi()
	utilitiesPcaPs = *client.UtilitiesPCAPs()
	utilitiesLocation = *client.UtilitiesLocation()
	utilitiesMxEdge = *client.UtilitiesMxEdge()
	utilitiesUpgrade = *client.UtilitiesUpgrade()
}
