// Package mistapi
// Copyright \xA9 2024 Juniper Networks, Inc. All rights reserved
package models

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
)

// SiteTemplate represents a SiteTemplate struct.
// Site template containing auto-upgrade settings, template variables, and optionally a collection of device-type template ids and sitegroups. When a site references a site template via its `sitetemplate_id`, each template id below that the site has not set itself is backfilled from the site template (the site's own assignment always wins), and the template `sitegroup_ids` are added to the site's sitegroup membership
type SiteTemplate struct {
	// Alarm Template ID backfilled to sites using this template
	AlarmtemplateId Optional[uuid.UUID] `json:"alarmtemplate_id"`
	// AP Template ID backfilled to sites using this template
	AptemplateId Optional[uuid.UUID] `json:"aptemplate_id"`
	// Automatic upgrade settings applied by a site template
	AutoUpgrade *SiteTemplateAutoUpgrade `json:"auto_upgrade,omitempty"`
	// Gateway Template ID backfilled to sites using this template
	GatewaytemplateId Optional[uuid.UUID] `json:"gatewaytemplate_id"`
	// Display name of the site template
	Name *string `json:"name,omitempty"`
	// Network Template ID backfilled to sites using this template
	NetworktemplateId Optional[uuid.UUID] `json:"networktemplate_id"`
	// RF Template ID backfilled to sites using this template
	RftemplateId Optional[uuid.UUID] `json:"rftemplate_id"`
	// Router Template ID backfilled to sites using this template
	RoutertemplateId Optional[uuid.UUID] `json:"routertemplate_id"`
	// SecPolicy ID backfilled to sites using this template
	SecpolicyId Optional[uuid.UUID] `json:"secpolicy_id"`
	// Site group identifiers for groups this site belongs to
	SitegroupIds []uuid.UUID `json:"sitegroup_ids,omitempty"`
	// Dictionary of name->value, the vars can then be used in Wlans. This can overwrite those from Site Vars
	Vars                 map[string]string      `json:"vars,omitempty"`
	AdditionalProperties map[string]interface{} `json:"_"`
}

// String implements the fmt.Stringer interface for SiteTemplate,
// providing a human-readable string representation useful for logging, debugging or displaying information.
func (s SiteTemplate) String() string {
	return fmt.Sprintf(
		"SiteTemplate[AlarmtemplateId=%v, AptemplateId=%v, AutoUpgrade=%v, GatewaytemplateId=%v, Name=%v, NetworktemplateId=%v, RftemplateId=%v, RoutertemplateId=%v, SecpolicyId=%v, SitegroupIds=%v, Vars=%v, AdditionalProperties=%v]",
		s.AlarmtemplateId, s.AptemplateId, s.AutoUpgrade, s.GatewaytemplateId, s.Name, s.NetworktemplateId, s.RftemplateId, s.RoutertemplateId, s.SecpolicyId, s.SitegroupIds, s.Vars, s.AdditionalProperties)
}

// MarshalJSON implements the json.Marshaler interface for SiteTemplate.
// It customizes the JSON marshaling process for SiteTemplate objects.
func (s SiteTemplate) MarshalJSON() (
	[]byte,
	error) {
	if err := DetectConflictingProperties(s.AdditionalProperties,
		"alarmtemplate_id", "aptemplate_id", "auto_upgrade", "gatewaytemplate_id", "name", "networktemplate_id", "rftemplate_id", "routertemplate_id", "secpolicy_id", "sitegroup_ids", "vars"); err != nil {
		return []byte{}, err
	}
	return json.Marshal(s.toMap())
}

// toMap converts the SiteTemplate object to a map representation for JSON marshaling.
func (s SiteTemplate) toMap() map[string]any {
	structMap := make(map[string]any)
	MergeAdditionalProperties(structMap, s.AdditionalProperties)
	if s.AlarmtemplateId.IsValueSet() {
		if s.AlarmtemplateId.Value() != nil {
			structMap["alarmtemplate_id"] = s.AlarmtemplateId.Value()
		} else {
			structMap["alarmtemplate_id"] = nil
		}
	}
	if s.AptemplateId.IsValueSet() {
		if s.AptemplateId.Value() != nil {
			structMap["aptemplate_id"] = s.AptemplateId.Value()
		} else {
			structMap["aptemplate_id"] = nil
		}
	}
	if s.AutoUpgrade != nil {
		structMap["auto_upgrade"] = s.AutoUpgrade.toMap()
	}
	if s.GatewaytemplateId.IsValueSet() {
		if s.GatewaytemplateId.Value() != nil {
			structMap["gatewaytemplate_id"] = s.GatewaytemplateId.Value()
		} else {
			structMap["gatewaytemplate_id"] = nil
		}
	}
	if s.Name != nil {
		structMap["name"] = s.Name
	}
	if s.NetworktemplateId.IsValueSet() {
		if s.NetworktemplateId.Value() != nil {
			structMap["networktemplate_id"] = s.NetworktemplateId.Value()
		} else {
			structMap["networktemplate_id"] = nil
		}
	}
	if s.RftemplateId.IsValueSet() {
		if s.RftemplateId.Value() != nil {
			structMap["rftemplate_id"] = s.RftemplateId.Value()
		} else {
			structMap["rftemplate_id"] = nil
		}
	}
	if s.RoutertemplateId.IsValueSet() {
		if s.RoutertemplateId.Value() != nil {
			structMap["routertemplate_id"] = s.RoutertemplateId.Value()
		} else {
			structMap["routertemplate_id"] = nil
		}
	}
	if s.SecpolicyId.IsValueSet() {
		if s.SecpolicyId.Value() != nil {
			structMap["secpolicy_id"] = s.SecpolicyId.Value()
		} else {
			structMap["secpolicy_id"] = nil
		}
	}
	if s.SitegroupIds != nil {
		structMap["sitegroup_ids"] = s.SitegroupIds
	}
	if s.Vars != nil {
		structMap["vars"] = s.Vars
	}
	return structMap
}

// UnmarshalJSON implements the json.Unmarshaler interface for SiteTemplate.
// It customizes the JSON unmarshaling process for SiteTemplate objects.
func (s *SiteTemplate) UnmarshalJSON(input []byte) error {
	var temp tempSiteTemplate
	err := json.Unmarshal(input, &temp)
	if err != nil {
		return err
	}
	additionalProperties, err := ExtractAdditionalProperties[interface{}](input, "alarmtemplate_id", "aptemplate_id", "auto_upgrade", "gatewaytemplate_id", "name", "networktemplate_id", "rftemplate_id", "routertemplate_id", "secpolicy_id", "sitegroup_ids", "vars")
	if err != nil {
		return err
	}
	s.AdditionalProperties = additionalProperties

	s.AlarmtemplateId = temp.AlarmtemplateId
	s.AptemplateId = temp.AptemplateId
	s.AutoUpgrade = temp.AutoUpgrade
	s.GatewaytemplateId = temp.GatewaytemplateId
	s.Name = temp.Name
	s.NetworktemplateId = temp.NetworktemplateId
	s.RftemplateId = temp.RftemplateId
	s.RoutertemplateId = temp.RoutertemplateId
	s.SecpolicyId = temp.SecpolicyId
	s.SitegroupIds = temp.SitegroupIds
	s.Vars = temp.Vars
	return nil
}

// tempSiteTemplate is a temporary struct used for validating the fields of SiteTemplate.
type tempSiteTemplate struct {
	AlarmtemplateId   Optional[uuid.UUID]      `json:"alarmtemplate_id"`
	AptemplateId      Optional[uuid.UUID]      `json:"aptemplate_id"`
	AutoUpgrade       *SiteTemplateAutoUpgrade `json:"auto_upgrade,omitempty"`
	GatewaytemplateId Optional[uuid.UUID]      `json:"gatewaytemplate_id"`
	Name              *string                  `json:"name,omitempty"`
	NetworktemplateId Optional[uuid.UUID]      `json:"networktemplate_id"`
	RftemplateId      Optional[uuid.UUID]      `json:"rftemplate_id"`
	RoutertemplateId  Optional[uuid.UUID]      `json:"routertemplate_id"`
	SecpolicyId       Optional[uuid.UUID]      `json:"secpolicy_id"`
	SitegroupIds      []uuid.UUID              `json:"sitegroup_ids,omitempty"`
	Vars              map[string]string        `json:"vars,omitempty"`
}
