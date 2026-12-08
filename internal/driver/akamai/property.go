// SPDX-FileCopyrightText: Copyright 2025 SAP SE or an SAP affiliate company
//
// SPDX-License-Identifier: Apache-2.0

package akamai

import (
	"context"
	"errors"
	"fmt"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v14/pkg/gtm"
	"github.com/apex/log"
	"github.com/go-openapi/swag/conv"

	"github.com/sapcc/andromeda/internal/driver"
	"github.com/sapcc/andromeda/internal/rpcmodels"
	"github.com/sapcc/andromeda/internal/utils"
	"github.com/sapcc/andromeda/models"
)

func (s *AkamaiAgent) DeleteProperty(domain *rpcmodels.Domain, trafficManagementDomain string) error {
	// Delete
	log.Infof("DeleteProperty(domain=%s, property=%s)", trafficManagementDomain, domain.GetFqdn())

	// Check if property exists
	if _, err := s.gtm.GetProperty(context.Background(), gtm.GetPropertyRequest{
		DomainName:   trafficManagementDomain,
		PropertyName: domain.GetFqdn(),
	}); err != nil {
		var gtmErr *gtm.Error
		if errors.As(err, &gtmErr) && gtmErr.StatusCode == 404 {
			return nil
		}
		return err
	}

	request := gtm.DeletePropertyRequest{
		DomainName:   trafficManagementDomain,
		PropertyName: domain.GetFqdn(),
	}
	ret, err := s.gtm.DeleteProperty(context.Background(), request)
	if err != nil {
		return err
	}

	log.Debugf("DeleteProperty response: %s", PrettyJson(ret))
	return nil
}

func (s *AkamaiAgent) SyncProperty(domain *rpcmodels.Domain, trafficManagementDomain string) (ProvRequests, error) {
	var provRequests ProvRequests
	var members []*rpcmodels.Member
	var monitors []*rpcmodels.Monitor

	pools := domain.GetPools()
	if len(pools) > 0 {
		// flatten Members and Monitors
		for _, pool := range pools {
			if pool.ProvisioningStatus == models.PoolProvisioningStatusPENDINGDELETE {
				provRequests = append(provRequests,
					driver.GetProvisioningStatusRequest(pool.Id, "POOL", "DELETED"))
				continue
			}
			members = append(members, pool.GetMembers()...)
			monitors = append(monitors, pool.GetMonitors()...)
			provRequests = append(provRequests,
				driver.GetProvisioningStatusRequest(pool.Id, "POOL", models.PoolProvisioningStatusACTIVE))
		}
	}

	// Create property
	property := gtm.Property{
		Name:                 domain.GetFqdn(),
		Type:                 PROPERTY_TYPE_MAP[domain.GetMode()],
		Comments:             domain.Id,
		ScoreAggregationType: "best",
		HandoutMode:          "all-live-ips",
		FailbackDelay:        0,
		FailoverDelay:        0,
		TrafficTargets:       []gtm.TrafficTarget{},
		LivenessTests:        []gtm.LivenessTest{},
	}
	if domain.GetMode() == models.DomainModeGEOGRAPHIC {
		if domain.GetGeomapId() == "" {
			return nil, fmt.Errorf("GEOGRAPHIC domain %s has no geomap_id assigned", domain.Id)
		}
		property.MapName = domain.GetGeomapId()
	}

	geographic := domain.GetMode() == models.DomainModeGEOGRAPHIC

	// Process Members
MEMBERLOOP:
	for _, member := range members {
		if member.ProvisioningStatus == models.MemberProvisioningStatusPENDINGDELETE {
			provRequests = append(provRequests,
				driver.GetProvisioningStatusRequest(member.Id, "MEMBER", "DELETED"))
			continue
		}

		datacenterUUID := member.GetDatacenterId()
		if len(datacenterUUID) == 0 {
			log.WithField("memberID", member.Id).Error("Member has no datacenter_id, skipping")
			continue
		}
		var datacenterID int
		var err error
		datacenterID, err = s.GetDatacenterMeta(datacenterUUID, domain.Datacenters)
		if err != nil {
			log.WithField("datacenterUUID", datacenterUUID).
				WithError(err).Error("Failed to get datacenter meta")
			continue
		}

		// check if we have already a traffic target for this datacenter
		for i := range property.TrafficTargets {
			if property.TrafficTargets[i].DatacenterID == datacenterID {
				if !geographic {
					property.TrafficTargets[i].Servers = append(property.TrafficTargets[i].Servers, member.Address)
				}
				provRequests = append(provRequests,
					driver.GetProvisioningStatusRequest(member.Id, "MEMBER", "ACTIVE"))
				continue MEMBERLOOP
			}
		}

		// Add new traffic target
		trafficTarget := gtm.TrafficTarget{
			Name:         member.GetDatacenterId(),
			Enabled:      member.GetAdminStateUp(),
			Weight:       50,
			DatacenterID: datacenterID,
		}
		if geographic {
			trafficTarget.HandoutCName = member.Address
		} else {
			trafficTarget.Servers = []string{member.Address}
		}
		property.TrafficTargets = append(property.TrafficTargets, trafficTarget)
		provRequests = append(provRequests,
			driver.GetProvisioningStatusRequest(member.Id, "MEMBER", "ACTIVE"))
	}

	// due shortcoming of individual liveness test per member, we have to replicate a monitor per unique member port
	// collect unique member ports
	uniquePorts := make(map[uint32]interface{})
	for _, member := range members {
		uniquePorts[member.GetPort()] = nil
	}

	// Add new Monitors
	for _, monitor := range monitors {
		if monitor.ProvisioningStatus == models.MonitorProvisioningStatusPENDINGDELETE {
			provRequests = append(provRequests,
				driver.GetProvisioningStatusRequest(monitor.Id, "MONITOR", "DELETED"))
			continue
		}

	monitorLoop:
		for testPort := range uniquePorts {
			livenessTest := gtm.LivenessTest{
				Name:               fmt.Sprintf("%s-%d", monitor.GetId(), testPort),
				TestObjectPort:     int(testPort),
				TestObjectProtocol: MONITOR_LIVENESS_TYPE_MAP[monitor.GetType()],
				TestInterval:       int(monitor.GetInterval()),
				TestTimeout:        float32(monitor.GetTimeout()),
				Disabled:           !monitor.GetAdminStateUp(),
			}

			switch monitor.GetType() {
			case rpcmodels.Monitor_HTTPS:
				fallthrough
			case rpcmodels.Monitor_HTTP:
				if monitor.GetSend() == "" {
					livenessTest.TestObject = "/"
				} else {
					livenessTest.TestObject = monitor.GetSend()
				}
				livenessTest.HTTPHeaders = []gtm.HTTPHeader{{Name: "Host", Value: domain.GetFqdn()}}
				if domainName := monitor.GetDomainName(); domainName != "" {
					livenessTest.HTTPHeaders = []gtm.HTTPHeader{{Name: "Host", Value: domainName}}
				}
				livenessTest.HTTPMethod = conv.Pointer(monitor.GetMethod().String())
			case rpcmodels.Monitor_TCP:
				livenessTest.RequestString = monitor.GetSend()
				livenessTest.ResponseString = monitor.GetReceive()
			default:
				// unsupported type
				log.Warnf("Unsupported monitor type: %s", monitor.GetType())
				provRequests = append(provRequests,
					driver.GetProvisioningStatusRequest(monitor.Id, "MONITOR", models.MonitorProvisioningStatusERROR))
				continue monitorLoop
			}
			property.LivenessTests = append(property.LivenessTests, livenessTest)
		}
		provRequests = append(provRequests,
			driver.GetProvisioningStatusRequest(monitor.Id, "MONITOR", models.MonitorProvisioningStatusACTIVE))
	}

	provRequests = append(provRequests,
		driver.GetProvisioningStatusRequest(domain.Id, "DOMAIN", models.DomainProvisioningStatusACTIVE))

	// For geographic properties, every datacenter referenced by the geomap must have an enabled
	// traffic target or Akamai rejects the property update. If any geomap datacenter has no
	// traffic targets yet (empty pool), skip the update silently — the domain stays in
	// PENDING_UPDATE and will be retried once all pools have members.
	if geographic {
		geomap, err := s.GetGeomap(domain.GetGeomapId())
		if err != nil {
			return nil, fmt.Errorf("failed fetching geomap %s for domain %s: %w", domain.GetGeomapId(), domain.Id, err)
		}
		allDatacenterUUIDs := make(map[string]struct{}, len(geomap.Assignment)+1)
		allDatacenterUUIDs[geomap.GetDefaultDatacenter()] = struct{}{}
		for _, a := range geomap.GetAssignment() {
			allDatacenterUUIDs[a.GetDatacenter()] = struct{}{}
		}
		trafficTargetByDC := make(map[int]struct{}, len(property.TrafficTargets))
		for _, tt := range property.TrafficTargets {
			trafficTargetByDC[tt.DatacenterID] = struct{}{}
		}
		for dcUUID := range allDatacenterUUIDs {
			dcID, err := s.GetDatacenterMeta(dcUUID, nil)
			if err != nil {
				log.WithField("datacenterUUID", dcUUID).WithError(err).Warn("Geomap datacenter not yet synced to Akamai, skipping domain update")
				return provRequests[:len(provRequests)-1], nil // drop the ACTIVE status update
			}
			if _, ok := trafficTargetByDC[dcID]; !ok {
				log.WithFields(log.Fields{
					"domainID":       domain.Id,
					"datacenterUUID": dcUUID,
				}).Info("Skipping geographic domain sync: geomap datacenter has no traffic targets yet")
				return provRequests[:len(provRequests)-1], nil // drop the ACTIVE status update
			}
		}
	}

	// Pre-Validation
	if len(property.TrafficTargets) == 0 {
		// Need traffictargets with datacenters before posting
		log.Infof("Skipping/Deleting Property '%s': No traffic targets", property.Name)
		return provRequests, s.DeleteProperty(domain, trafficManagementDomain)
	}

	request := gtm.GetPropertyRequest{
		PropertyName: property.Name,
		DomainName:   trafficManagementDomain,
	}
	existingProperty, err2 := s.gtm.GetProperty(context.Background(), request)
	if err2 != nil {
		log.Debugf("Property '%s' doesn't exist, creating...", property.Name)
	}

	fieldsToCompare := []string{
		"Name",
		"Type",
		"Comments",
		"HandoutMode",
		"MapName",
		"TrafficTargets",
		"ScoreAggregationType",
		"TrafficTargets.DatacenterId",
		"TrafficTargets.Enabled",
		"TrafficTargets.Weight",
		"TrafficTargets.Servers",
		"TrafficTargets.HandoutCName",
		//"TrafficTargets.Name", # bug in Akamai API
		"LivenessTests",
		"LivenessTests.Name",
		"LivenessTests.TestObject",
		"LivenessTests.TestObjectPort",
		"LivenessTests.TestInterval",
		"LivenessTests.TestTimeout",
		"LivenessTests.RequestString",
		"LivenessTests.ResponseString",
		"LivenessTests.TestObjectProtocol",
		"LivenessTests.HTTPMethod",
	}
	if utils.DeepEqualFields(&property, (*gtm.Property)(existingProperty), fieldsToCompare) {
		return provRequests, nil
	}

	// Update
	log.Infof("UpdateProperty(domain=%s, property=%s)", trafficManagementDomain, property.Name)
	updateRequest := gtm.UpdatePropertyRequest{
		Property:   &property,
		DomainName: trafficManagementDomain,
	}
	ret, err3 := s.gtm.UpdateProperty(context.Background(), updateRequest)
	if err3 != nil {
		return nil, fmt.Errorf("request %s: %w", PrettyJson(property), err3)
	}

	log.Debugf("Request: %s\nResponse: %s",
		PrettyJson(property),
		PrettyJson(ret))
	return provRequests, nil
}
