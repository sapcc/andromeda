


# Andromeda
Platform agnostic GSLB frontend

```
# SPDX-FileCopyrightText: Copyright 2025 SAP SE or an SAP affiliate company
#
# SPDX-License-Identifier: Apache-2.0
```
  

## Informations

### Version

1.1.1

## Tags

  ### Domains

Domains are the highest level of entities defining DNS endpoints to be load balanced.

  ### Pools

Pools are logical collections of datacenters hosting target applications.

  ### Datacenters

Datacenter are collections of Members that share the same geographical location.

  ### Members

Members are IP/Port endpoints of the applications to be load balanced.

  ### Monitors

Monitors are health checks that influce load balancing decisions.

  ### Administrative

Administrative API

## Content negotiation

### URI Schemes
  * http

### Consumes
  * application/json

### Produces
  * application/json

## All endpoints

###  administrative

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| DELETE | /v1/quotas/{project_id} | [delete quotas project ID](#operation-deletequotasprojectid) | Reset all Quota of a project |
| GET | /v1/cidr-blocks | [get CIDR blocks](#operation-getcidrblocks) | List CIDR blocks of a service |
| GET | /v1/quotas | [get quotas](#operation-getquotas) | List Quotas |
| GET | /v1/quotas/defaults | [get quotas defaults](#operation-getquotasdefaults) | Show Quota Defaults |
| GET | /v1/quotas/{project_id} | [get quotas project ID](#operation-getquotasprojectid) | Show Quota detail |
| GET | /v1/services | [get services](#operation-getservices) | List Services |
| POST | /v1/sync | [post sync](#operation-postsync) | Enqueue a full sync |
| PUT | /v1/quotas/{project_id} | [put quotas project ID](#operation-putquotasprojectid) | Update Quota |
  


###  datacenters

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| DELETE | /v1/datacenters/{datacenter_id} | [delete datacenters datacenter ID](#operation-deletedatacentersdatacenterid) | Delete a datacenter |
| GET | /v1/datacenters | [get datacenters](#operation-getdatacenters) | List datacenters |
| GET | /v1/datacenters/{datacenter_id} | [get datacenters datacenter ID](#operation-getdatacentersdatacenterid) | Show datacenter detail |
| POST | /v1/datacenters | [post datacenters](#operation-postdatacenters) | Create new datacenter |
| PUT | /v1/datacenters/{datacenter_id} | [put datacenters datacenter ID](#operation-putdatacentersdatacenterid) | Update a datacenter |
  


###  domains

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| DELETE | /v1/domains/{domain_id} | [delete domains domain ID](#operation-deletedomainsdomainid) | Delete a domain |
| GET | /v1/domains | [get domains](#operation-getdomains) | List domains |
| GET | /v1/domains/{domain_id} | [get domains domain ID](#operation-getdomainsdomainid) | Show domain detail |
| POST | /v1/domains | [post domains](#operation-postdomains) | Create new domain |
| PUT | /v1/domains/{domain_id} | [put domains domain ID](#operation-putdomainsdomainid) | Update a domain |
  


###  geographic_maps

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| DELETE | /v1/geomaps/{geomap_id} | [delete geomaps geomap ID](#operation-deletegeomapsgeomapid) | Delete a geographic map |
| GET | /v1/geomaps | [get geomaps](#operation-getgeomaps) | List geographic maps |
| GET | /v1/geomaps/{geomap_id} | [get geomaps geomap ID](#operation-getgeomapsgeomapid) | Show geographic map detail |
| POST | /v1/geomaps | [post geomaps](#operation-postgeomaps) | Create new geographic map |
| PUT | /v1/geomaps/{geomap_id} | [put geomaps geomap ID](#operation-putgeomapsgeomapid) | Update a geographic map |
  


###  members

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| DELETE | /v1/members/{member_id} | [delete members member ID](#operation-deletemembersmemberid) | Delete a member |
| GET | /v1/members | [get members](#operation-getmembers) | List members |
| GET | /v1/members/{member_id} | [get members member ID](#operation-getmembersmemberid) | Show member detail |
| POST | /v1/members | [post members](#operation-postmembers) | Create new member |
| PUT | /v1/members/{member_id} | [put members member ID](#operation-putmembersmemberid) | Update a member |
  


###  monitors

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| DELETE | /v1/monitors/{monitor_id} | [delete monitors monitor ID](#operation-deletemonitorsmonitorid) | Delete a monitor |
| GET | /v1/monitors | [get monitors](#operation-getmonitors) | List monitors |
| GET | /v1/monitors/{monitor_id} | [get monitors monitor ID](#operation-getmonitorsmonitorid) | Show monitor detail |
| POST | /v1/monitors | [post monitors](#operation-postmonitors) | Create new monitor |
| PUT | /v1/monitors/{monitor_id} | [put monitors monitor ID](#operation-putmonitorsmonitorid) | Update a monitor |
  


###  pools

| Method  | URI     | Name   | Summary |
|---------|---------|--------|---------|
| DELETE | /v1/pools/{pool_id} | [delete pools pool ID](#operation-deletepoolspoolid) | Delete a pool |
| GET | /v1/pools | [get pools](#operation-getpools) | List pools |
| GET | /v1/pools/{pool_id} | [get pools pool ID](#operation-getpoolspoolid) | Show pool detail |
| POST | /v1/pools | [post pools](#operation-postpools) | Create new pool |
| PUT | /v1/pools/{pool_id} | [put pools pool ID](#operation-putpoolspoolid) | Update a pool |
  


## Paths

### Operation: DeleteDatacentersDatacenterID

Delete a datacenter (*DeleteDatacentersDatacenterID*)

```
DELETE /v1/datacenters/{datacenter_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| datacenter_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the datacenter |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [204](#deletedatacentersdatacenterid-204) | No Content | Resource successfully deleted. |  | [schema](#deletedatacentersdatacenterid-204-schema) |
| [400](#deletedatacentersdatacenterid-400) | Bad Request | Bad request |  | [schema](#deletedatacentersdatacenterid-400-schema) |
| [404](#deletedatacentersdatacenterid-404) | Not Found | Not Found |  | [schema](#deletedatacentersdatacenterid-404-schema) |
| [default](#deletedatacentersdatacenterid-default) | | Unexpected Error |  | [schema](#deletedatacentersdatacenterid-default-schema) |

#### Responses


##### DeleteDatacentersDatacenterID 204

Resource successfully deleted.

Status: No Content

###### DeleteDatacentersDatacenterID 204 schema

##### DeleteDatacentersDatacenterID 400

Bad request

Status: Bad Request

###### DeleteDatacentersDatacenterID 400 schema
   
  

[Error](#model-error)

##### DeleteDatacentersDatacenterID 404

Not Found

Status: Not Found

###### DeleteDatacentersDatacenterID 404 schema
   
  

[Error](#model-error)

##### DeleteDatacentersDatacenterID default

Unexpected Error

###### DeleteDatacentersDatacenterID default schema

  

[Error](#model-error)

### Operation: DeleteDomainsDomainID

Delete a domain (*DeleteDomainsDomainID*)

```
DELETE /v1/domains/{domain_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| domain_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the domain |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [204](#deletedomainsdomainid-204) | No Content | Resource successfully deleted. |  | [schema](#deletedomainsdomainid-204-schema) |
| [404](#deletedomainsdomainid-404) | Not Found | Not Found |  | [schema](#deletedomainsdomainid-404-schema) |
| [409](#deletedomainsdomainid-409) | Conflict | Conflict |  | [schema](#deletedomainsdomainid-409-schema) |
| [default](#deletedomainsdomainid-default) | | Unexpected Error |  | [schema](#deletedomainsdomainid-default-schema) |

#### Responses


##### DeleteDomainsDomainID 204

Resource successfully deleted.

Status: No Content

###### DeleteDomainsDomainID 204 schema

##### DeleteDomainsDomainID 404

Not Found

Status: Not Found

###### DeleteDomainsDomainID 404 schema
   
  

[Error](#model-error)

##### DeleteDomainsDomainID 409

Conflict

Status: Conflict

###### DeleteDomainsDomainID 409 schema
   
  

[Error](#model-error)

##### DeleteDomainsDomainID default

Unexpected Error

###### DeleteDomainsDomainID default schema

  

[Error](#model-error)

### Operation: DeleteGeomapsGeomapID

Delete a geographic map (*DeleteGeomapsGeomapID*)

```
DELETE /v1/geomaps/{geomap_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| geomap_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the geomap |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [204](#deletegeomapsgeomapid-204) | No Content | Resource successfully deleted. |  | [schema](#deletegeomapsgeomapid-204-schema) |
| [404](#deletegeomapsgeomapid-404) | Not Found | Not Found |  | [schema](#deletegeomapsgeomapid-404-schema) |
| [default](#deletegeomapsgeomapid-default) | | Unexpected Error |  | [schema](#deletegeomapsgeomapid-default-schema) |

#### Responses


##### DeleteGeomapsGeomapID 204

Resource successfully deleted.

Status: No Content

###### DeleteGeomapsGeomapID 204 schema

##### DeleteGeomapsGeomapID 404

Not Found

Status: Not Found

###### DeleteGeomapsGeomapID 404 schema
   
  

[Error](#model-error)

##### DeleteGeomapsGeomapID default

Unexpected Error

###### DeleteGeomapsGeomapID default schema

  

[Error](#model-error)

### Operation: DeleteMembersMemberID

Delete a member (*DeleteMembersMemberID*)

```
DELETE /v1/members/{member_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| member_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the member |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [204](#deletemembersmemberid-204) | No Content | Resource successfully deleted. |  | [schema](#deletemembersmemberid-204-schema) |
| [404](#deletemembersmemberid-404) | Not Found | Not Found |  | [schema](#deletemembersmemberid-404-schema) |
| [default](#deletemembersmemberid-default) | | Unexpected Error |  | [schema](#deletemembersmemberid-default-schema) |

#### Responses


##### DeleteMembersMemberID 204

Resource successfully deleted.

Status: No Content

###### DeleteMembersMemberID 204 schema

##### DeleteMembersMemberID 404

Not Found

Status: Not Found

###### DeleteMembersMemberID 404 schema
   
  

[Error](#model-error)

##### DeleteMembersMemberID default

Unexpected Error

###### DeleteMembersMemberID default schema

  

[Error](#model-error)

### Operation: DeleteMonitorsMonitorID

Delete a monitor (*DeleteMonitorsMonitorID*)

```
DELETE /v1/monitors/{monitor_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| monitor_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the monitor |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [204](#deletemonitorsmonitorid-204) | No Content | Resource successfully deleted. |  | [schema](#deletemonitorsmonitorid-204-schema) |
| [404](#deletemonitorsmonitorid-404) | Not Found | Not Found |  | [schema](#deletemonitorsmonitorid-404-schema) |
| [default](#deletemonitorsmonitorid-default) | | Unexpected Error |  | [schema](#deletemonitorsmonitorid-default-schema) |

#### Responses


##### DeleteMonitorsMonitorID 204

Resource successfully deleted.

Status: No Content

###### DeleteMonitorsMonitorID 204 schema

##### DeleteMonitorsMonitorID 404

Not Found

Status: Not Found

###### DeleteMonitorsMonitorID 404 schema
   
  

[Error](#model-error)

##### DeleteMonitorsMonitorID default

Unexpected Error

###### DeleteMonitorsMonitorID default schema

  

[Error](#model-error)

### Operation: DeletePoolsPoolID

Delete a pool (*DeletePoolsPoolID*)

```
DELETE /v1/pools/{pool_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| pool_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the pool |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [204](#deletepoolspoolid-204) | No Content | Resource successfully deleted. |  | [schema](#deletepoolspoolid-204-schema) |
| [404](#deletepoolspoolid-404) | Not Found | Not Found |  | [schema](#deletepoolspoolid-404-schema) |
| [409](#deletepoolspoolid-409) | Conflict | Conflict |  | [schema](#deletepoolspoolid-409-schema) |
| [default](#deletepoolspoolid-default) | | Unexpected Error |  | [schema](#deletepoolspoolid-default-schema) |

#### Responses


##### DeletePoolsPoolID 204

Resource successfully deleted.

Status: No Content

###### DeletePoolsPoolID 204 schema

##### DeletePoolsPoolID 404

Not Found

Status: Not Found

###### DeletePoolsPoolID 404 schema
   
  

[Error](#model-error)

##### DeletePoolsPoolID 409

Conflict

Status: Conflict

###### DeletePoolsPoolID 409 schema
   
  

[Error](#model-error)

##### DeletePoolsPoolID default

Unexpected Error

###### DeletePoolsPoolID default schema

  

[Error](#model-error)

### Operation: DeleteQuotasProjectID

Reset all Quota of a project (*DeleteQuotasProjectID*)

```
DELETE /v1/quotas/{project_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| project_id | `path` | string | `string` |  | ✓ |  | The ID of the project to query. |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [204](#deletequotasprojectid-204) | No Content | Resource successfully reseted. |  | [schema](#deletequotasprojectid-204-schema) |
| [404](#deletequotasprojectid-404) | Not Found | Not Found |  | [schema](#deletequotasprojectid-404-schema) |
| [default](#deletequotasprojectid-default) | | Unexpected Error |  | [schema](#deletequotasprojectid-default-schema) |

#### Responses


##### DeleteQuotasProjectID 204

Resource successfully reseted.

Status: No Content

###### DeleteQuotasProjectID 204 schema

##### DeleteQuotasProjectID 404

Not Found

Status: Not Found

###### DeleteQuotasProjectID 404 schema
   
  

[Error](#model-error)

##### DeleteQuotasProjectID default

Unexpected Error

###### DeleteQuotasProjectID default schema

  

[Error](#model-error)

### Operation: GetCIDRBlocks

List CIDR blocks of a service (*GetCIDRBlocks*)

```
GET /v1/cidr-blocks
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| provider | `query` | string | `string` |  |  |  | The provider to filter the CIDR blocks by. |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getcidrblocks-200) | OK | A JSON array of CIDR blocks |  | [schema](#getcidrblocks-200-schema) |
| [default](#getcidrblocks-default) | | Unexpected Error |  | [schema](#getcidrblocks-default-schema) |

#### Responses


##### GetCIDRBlocks 200

A JSON array of CIDR blocks

Status: OK

###### GetCIDRBlocks 200 schema
   
  

any

##### GetCIDRBlocks default

Unexpected Error

###### GetCIDRBlocks default schema

  

[Error](#model-error)

### Operation: GetDatacenters

List datacenters (*GetDatacenters*)

```
GET /v1/datacenters
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| datacenter_id | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Filter datacenters by datacenter ID |
| limit | `query` | integer | `int64` |  |  |  | Sets the page size. |
| marker | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Pagination ID of the last item in the previous list. |
| page_reverse | `query` | boolean | `bool` |  |  |  | Sets the page direction. |
| sort | `query` | string | `string` |  |  |  | Comma-separated list of sort keys, optinally prefix with - to reverse sort order. |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getdatacenters-200) | OK | A JSON array of datacenters |  | [schema](#getdatacenters-200-schema) |
| [400](#getdatacenters-400) | Bad Request | Bad request |  | [schema](#getdatacenters-400-schema) |
| [default](#getdatacenters-default) | | Unexpected Error |  | [schema](#getdatacenters-default-schema) |

#### Responses


##### GetDatacenters 200

A JSON array of datacenters

Status: OK

###### GetDatacenters 200 schema
   
  

[GetDatacentersOKBody](#model-getdatacentersokbody)

##### GetDatacenters 400

Bad request

Status: Bad Request

###### GetDatacenters 400 schema
   
  

[Error](#model-error)

##### GetDatacenters default

Unexpected Error

###### GetDatacenters default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetDatacentersOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| datacenters | [][Datacenter](#model-datacenter)| `[]*models.Datacenter` |  | |  |  |
| links | [][Link](#model-link)| `[]*models.Link` |  | |  |  |



### Operation: GetDatacentersDatacenterID

Show datacenter detail (*GetDatacentersDatacenterID*)

```
GET /v1/datacenters/{datacenter_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| datacenter_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the datacenter |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getdatacentersdatacenterid-200) | OK | Shows the details of a specific datacenter. |  | [schema](#getdatacentersdatacenterid-200-schema) |
| [404](#getdatacentersdatacenterid-404) | Not Found | Not Found |  | [schema](#getdatacentersdatacenterid-404-schema) |
| [default](#getdatacentersdatacenterid-default) | | Unexpected Error |  | [schema](#getdatacentersdatacenterid-default-schema) |

#### Responses


##### GetDatacentersDatacenterID 200

Shows the details of a specific datacenter.

Status: OK

###### GetDatacentersDatacenterID 200 schema
   
  

[GetDatacentersDatacenterIDOKBody](#model-getdatacentersdatacenteridokbody)

##### GetDatacentersDatacenterID 404

Not Found

Status: Not Found

###### GetDatacentersDatacenterID 404 schema
   
  

[Error](#model-error)

##### GetDatacentersDatacenterID default

Unexpected Error

###### GetDatacentersDatacenterID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetDatacentersDatacenterIDOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| datacenter | [Datacenter](#model-datacenter)| `models.Datacenter` |  | |  |  |



### Operation: GetDomains

List domains (*GetDomains*)

```
GET /v1/domains
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| domain_id | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Filter domains by domain ID |
| limit | `query` | integer | `int64` |  |  |  | Sets the page size. |
| marker | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Pagination ID of the last item in the previous list. |
| page_reverse | `query` | boolean | `bool` |  |  |  | Sets the page direction. |
| sort | `query` | string | `string` |  |  |  | Comma-separated list of sort keys, optinally prefix with - to reverse sort order. |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getdomains-200) | OK | A JSON array of domains |  | [schema](#getdomains-200-schema) |
| [400](#getdomains-400) | Bad Request | Bad request |  | [schema](#getdomains-400-schema) |
| [default](#getdomains-default) | | Unexpected Error |  | [schema](#getdomains-default-schema) |

#### Responses


##### GetDomains 200

A JSON array of domains

Status: OK

###### GetDomains 200 schema
   
  

[GetDomainsOKBody](#model-getdomainsokbody)

##### GetDomains 400

Bad request

Status: Bad Request

###### GetDomains 400 schema
   
  

[Error](#model-error)

##### GetDomains default

Unexpected Error

###### GetDomains default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetDomainsOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| domains | [][Domain](#model-domain)| `[]*models.Domain` |  | |  |  |
| links | [][Link](#model-link)| `[]*models.Link` |  | |  |  |



### Operation: GetDomainsDomainID

Show domain detail (*GetDomainsDomainID*)

```
GET /v1/domains/{domain_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| domain_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the domain |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getdomainsdomainid-200) | OK | Shows the details of a specific domain. |  | [schema](#getdomainsdomainid-200-schema) |
| [404](#getdomainsdomainid-404) | Not Found | Not Found |  | [schema](#getdomainsdomainid-404-schema) |
| [default](#getdomainsdomainid-default) | | Unexpected Error |  | [schema](#getdomainsdomainid-default-schema) |

#### Responses


##### GetDomainsDomainID 200

Shows the details of a specific domain.

Status: OK

###### GetDomainsDomainID 200 schema
   
  

[GetDomainsDomainIDOKBody](#model-getdomainsdomainidokbody)

##### GetDomainsDomainID 404

Not Found

Status: Not Found

###### GetDomainsDomainID 404 schema
   
  

[Error](#model-error)

##### GetDomainsDomainID default

Unexpected Error

###### GetDomainsDomainID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetDomainsDomainIDOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| domain | [Domain](#model-domain)| `models.Domain` |  | |  |  |



### Operation: GetGeomaps

List geographic maps (*GetGeomaps*)

```
GET /v1/geomaps
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| datacenter_id | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Filter geographic map by datacenter ID |
| default_datacenter_id | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Filter geographic map by default datacenter ID |
| limit | `query` | integer | `int64` |  |  |  | Sets the page size. |
| marker | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Pagination ID of the last item in the previous list. |
| page_reverse | `query` | boolean | `bool` |  |  |  | Sets the page direction. |
| sort | `query` | string | `string` |  |  |  | Comma-separated list of sort keys, optinally prefix with - to reverse sort order. |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getgeomaps-200) | OK | A JSON array of geographic maps |  | [schema](#getgeomaps-200-schema) |
| [400](#getgeomaps-400) | Bad Request | Bad request |  | [schema](#getgeomaps-400-schema) |
| [default](#getgeomaps-default) | | Unexpected Error |  | [schema](#getgeomaps-default-schema) |

#### Responses


##### GetGeomaps 200

A JSON array of geographic maps

Status: OK

###### GetGeomaps 200 schema
   
  

[GetGeomapsOKBody](#model-getgeomapsokbody)

##### GetGeomaps 400

Bad request

Status: Bad Request

###### GetGeomaps 400 schema
   
  

[Error](#model-error)

##### GetGeomaps default

Unexpected Error

###### GetGeomaps default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetGeomapsOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| geomaps | [][Geomap](#model-geomap)| `[]*models.Geomap` |  | |  |  |
| links | [][Link](#model-link)| `[]*models.Link` |  | |  |  |



### Operation: GetGeomapsGeomapID

Show geographic map detail (*GetGeomapsGeomapID*)

```
GET /v1/geomaps/{geomap_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| geomap_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the geomap |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getgeomapsgeomapid-200) | OK | Shows the details of a specific geomap. |  | [schema](#getgeomapsgeomapid-200-schema) |
| [404](#getgeomapsgeomapid-404) | Not Found | Not Found |  | [schema](#getgeomapsgeomapid-404-schema) |
| [default](#getgeomapsgeomapid-default) | | Unexpected Error |  | [schema](#getgeomapsgeomapid-default-schema) |

#### Responses


##### GetGeomapsGeomapID 200

Shows the details of a specific geomap.

Status: OK

###### GetGeomapsGeomapID 200 schema
   
  

[GetGeomapsGeomapIDOKBody](#model-getgeomapsgeomapidokbody)

##### GetGeomapsGeomapID 404

Not Found

Status: Not Found

###### GetGeomapsGeomapID 404 schema
   
  

[Error](#model-error)

##### GetGeomapsGeomapID default

Unexpected Error

###### GetGeomapsGeomapID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetGeomapsGeomapIDOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| geomap | [Geomap](#model-geomap)| `models.Geomap` |  | |  |  |



### Operation: GetMembers

List members (*GetMembers*)

```
GET /v1/members
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| limit | `query` | integer | `int64` |  |  |  | Sets the page size. |
| marker | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Pagination ID of the last item in the previous list. |
| page_reverse | `query` | boolean | `bool` |  |  |  | Sets the page direction. |
| pool_id | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Pool ID of the members to fetch |
| sort | `query` | string | `string` |  |  |  | Comma-separated list of sort keys, optinally prefix with - to reverse sort order. |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getmembers-200) | OK | A JSON array of members |  | [schema](#getmembers-200-schema) |
| [400](#getmembers-400) | Bad Request | Bad request |  | [schema](#getmembers-400-schema) |
| [default](#getmembers-default) | | Unexpected Error |  | [schema](#getmembers-default-schema) |

#### Responses


##### GetMembers 200

A JSON array of members

Status: OK

###### GetMembers 200 schema
   
  

[GetMembersOKBody](#model-getmembersokbody)

##### GetMembers 400

Bad request

Status: Bad Request

###### GetMembers 400 schema
   
  

[Error](#model-error)

##### GetMembers default

Unexpected Error

###### GetMembers default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetMembersOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| links | [][Link](#model-link)| `[]*models.Link` |  | |  |  |
| members | [][Member](#model-member)| `[]*models.Member` |  | |  |  |



### Operation: GetMembersMemberID

Show member detail (*GetMembersMemberID*)

```
GET /v1/members/{member_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| member_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the member |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getmembersmemberid-200) | OK | Shows the details of a specific member. |  | [schema](#getmembersmemberid-200-schema) |
| [404](#getmembersmemberid-404) | Not Found | Not Found |  | [schema](#getmembersmemberid-404-schema) |
| [default](#getmembersmemberid-default) | | Unexpected Error |  | [schema](#getmembersmemberid-default-schema) |

#### Responses


##### GetMembersMemberID 200

Shows the details of a specific member.

Status: OK

###### GetMembersMemberID 200 schema
   
  

[GetMembersMemberIDOKBody](#model-getmembersmemberidokbody)

##### GetMembersMemberID 404

Not Found

Status: Not Found

###### GetMembersMemberID 404 schema
   
  

[Error](#model-error)

##### GetMembersMemberID default

Unexpected Error

###### GetMembersMemberID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetMembersMemberIDOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| member | [Member](#model-member)| `models.Member` |  | |  |  |



### Operation: GetMonitors

List monitors (*GetMonitors*)

```
GET /v1/monitors
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| limit | `query` | integer | `int64` |  |  |  | Sets the page size. |
| marker | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Pagination ID of the last item in the previous list. |
| page_reverse | `query` | boolean | `bool` |  |  |  | Sets the page direction. |
| pool_id | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Pool ID of the monitors to fetch |
| sort | `query` | string | `string` |  |  |  | Comma-separated list of sort keys, optinally prefix with - to reverse sort order. |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getmonitors-200) | OK | A JSON array of monitors |  | [schema](#getmonitors-200-schema) |
| [400](#getmonitors-400) | Bad Request | Bad request |  | [schema](#getmonitors-400-schema) |
| [default](#getmonitors-default) | | Unexpected Error |  | [schema](#getmonitors-default-schema) |

#### Responses


##### GetMonitors 200

A JSON array of monitors

Status: OK

###### GetMonitors 200 schema
   
  

[GetMonitorsOKBody](#model-getmonitorsokbody)

##### GetMonitors 400

Bad request

Status: Bad Request

###### GetMonitors 400 schema
   
  

[Error](#model-error)

##### GetMonitors default

Unexpected Error

###### GetMonitors default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetMonitorsOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| links | [][Link](#model-link)| `[]*models.Link` |  | |  |  |
| monitors | [][Monitor](#model-monitor)| `[]*models.Monitor` |  | |  |  |



### Operation: GetMonitorsMonitorID

Show monitor detail (*GetMonitorsMonitorID*)

```
GET /v1/monitors/{monitor_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| monitor_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the monitor |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getmonitorsmonitorid-200) | OK | Shows the details of a specific monitor. |  | [schema](#getmonitorsmonitorid-200-schema) |
| [404](#getmonitorsmonitorid-404) | Not Found | Not Found |  | [schema](#getmonitorsmonitorid-404-schema) |
| [default](#getmonitorsmonitorid-default) | | Unexpected Error |  | [schema](#getmonitorsmonitorid-default-schema) |

#### Responses


##### GetMonitorsMonitorID 200

Shows the details of a specific monitor.

Status: OK

###### GetMonitorsMonitorID 200 schema
   
  

[GetMonitorsMonitorIDOKBody](#model-getmonitorsmonitoridokbody)

##### GetMonitorsMonitorID 404

Not Found

Status: Not Found

###### GetMonitorsMonitorID 404 schema
   
  

[Error](#model-error)

##### GetMonitorsMonitorID default

Unexpected Error

###### GetMonitorsMonitorID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetMonitorsMonitorIDOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| monitor | [Monitor](#model-monitor)| `models.Monitor` |  | |  |  |



### Operation: GetPools

List pools (*GetPools*)

```
GET /v1/pools
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| domain_id | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Filter pools by domain ID |
| limit | `query` | integer | `int64` |  |  |  | Sets the page size. |
| marker | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Pagination ID of the last item in the previous list. |
| page_reverse | `query` | boolean | `bool` |  |  |  | Sets the page direction. |
| pool_id | `query` | uuid (formatted string) | `strfmt.UUID` |  |  |  | Filter pools by pool ID |
| sort | `query` | string | `string` |  |  |  | Comma-separated list of sort keys, optinally prefix with - to reverse sort order. |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getpools-200) | OK | A JSON array of pools |  | [schema](#getpools-200-schema) |
| [400](#getpools-400) | Bad Request | Bad request |  | [schema](#getpools-400-schema) |
| [default](#getpools-default) | | Unexpected Error |  | [schema](#getpools-default-schema) |

#### Responses


##### GetPools 200

A JSON array of pools

Status: OK

###### GetPools 200 schema
   
  

[GetPoolsOKBody](#model-getpoolsokbody)

##### GetPools 400

Bad request

Status: Bad Request

###### GetPools 400 schema
   
  

[Error](#model-error)

##### GetPools default

Unexpected Error

###### GetPools default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetPoolsOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| links | [][Link](#model-link)| `[]*models.Link` |  | |  |  |
| pools | [][Pool](#model-pool)| `[]*models.Pool` |  | |  |  |



### Operation: GetPoolsPoolID

Show pool detail (*GetPoolsPoolID*)

```
GET /v1/pools/{pool_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| pool_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the pool |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getpoolspoolid-200) | OK | Shows the details of a specific pool. |  | [schema](#getpoolspoolid-200-schema) |
| [404](#getpoolspoolid-404) | Not Found | Not Found |  | [schema](#getpoolspoolid-404-schema) |
| [default](#getpoolspoolid-default) | | Unexpected Error |  | [schema](#getpoolspoolid-default-schema) |

#### Responses


##### GetPoolsPoolID 200

Shows the details of a specific pool.

Status: OK

###### GetPoolsPoolID 200 schema
   
  

[GetPoolsPoolIDOKBody](#model-getpoolspoolidokbody)

##### GetPoolsPoolID 404

Not Found

Status: Not Found

###### GetPoolsPoolID 404 schema
   
  

[Error](#model-error)

##### GetPoolsPoolID default

Unexpected Error

###### GetPoolsPoolID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetPoolsPoolIDOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| pool | [Pool](#model-pool)| `models.Pool` |  | |  |  |



### Operation: GetQuotas

List Quotas (*GetQuotas*)

```
GET /v1/quotas
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| project_id | `query` | string | `string` |  |  |  | The ID of the project to query. |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getquotas-200) | OK | A JSON array of quotas |  | [schema](#getquotas-200-schema) |
| [default](#getquotas-default) | | Unexpected Error |  | [schema](#getquotas-default-schema) |

#### Responses


##### GetQuotas 200

A JSON array of quotas

Status: OK

###### GetQuotas 200 schema
   
  

[GetQuotasOKBody](#model-getquotasokbody)

##### GetQuotas default

Unexpected Error

###### GetQuotas default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetQuotasOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| quotas | [][GetQuotasOKBodyQuotasItems0](#model-getquotasokbodyquotasitems0)| `[]*GetQuotasOKBodyQuotasItems0` |  | |  |  |



##### Model: GetQuotasOKBodyQuotasItems0


  


* composed type [Quota](#model-quota)
* inlined member (*AO1*)



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| project_id | string| `string` |  | | The ID of the project owning this resource. | `fa84c217f361441986a220edf9b1e337` |



### Operation: GetQuotasDefaults

Show Quota Defaults (*GetQuotasDefaults*)

```
GET /v1/quotas/defaults
```

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getquotasdefaults-200) | OK | Show the quota defaults configured for new projects. |  | [schema](#getquotasdefaults-200-schema) |
| [default](#getquotasdefaults-default) | | Unexpected Error |  | [schema](#getquotasdefaults-default-schema) |

#### Responses


##### GetQuotasDefaults 200

Show the quota defaults configured for new projects.

Status: OK

###### GetQuotasDefaults 200 schema
   
  

[GetQuotasDefaultsOKBody](#model-getquotasdefaultsokbody)

##### GetQuotasDefaults default

Unexpected Error

###### GetQuotasDefaults default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetQuotasDefaultsOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| quota | [Quota](#model-quota)| `models.Quota` |  | |  |  |



### Operation: GetQuotasProjectID

Show Quota detail (*GetQuotasProjectID*)

```
GET /v1/quotas/{project_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| project_id | `path` | string | `string` |  | ✓ |  | The ID of the project to query. |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getquotasprojectid-200) | OK | Shows the details of a specific monitor. |  | [schema](#getquotasprojectid-200-schema) |
| [404](#getquotasprojectid-404) | Not Found | Not Found |  | [schema](#getquotasprojectid-404-schema) |
| [default](#getquotasprojectid-default) | | Unexpected Error |  | [schema](#getquotasprojectid-default-schema) |

#### Responses


##### GetQuotasProjectID 200

Shows the details of a specific monitor.

Status: OK

###### GetQuotasProjectID 200 schema
   
  

[GetQuotasProjectIDOKBody](#model-getquotasprojectidokbody)

##### GetQuotasProjectID 404

Not Found

Status: Not Found

###### GetQuotasProjectID 404 schema
   
  

[Error](#model-error)

##### GetQuotasProjectID default

Unexpected Error

###### GetQuotasProjectID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetQuotasProjectIDOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| quota | [GetQuotasProjectIDOKBodyQuota](#model-getquotasprojectidokbodyquota)| `GetQuotasProjectIDOKBodyQuota` |  | |  |  |



##### Model: GetQuotasProjectIDOKBodyQuota


  


* composed type [Quota](#model-quota)
* composed type [QuotaUsage](#model-quotausage)

### Operation: GetServices

List Services (*GetServices*)

```
GET /v1/services
```

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [200](#getservices-200) | OK | A JSON array of services |  | [schema](#getservices-200-schema) |
| [default](#getservices-default) | | Unexpected Error |  | [schema](#getservices-default-schema) |

#### Responses


##### GetServices 200

A JSON array of services

Status: OK

###### GetServices 200 schema
   
  

[GetServicesOKBody](#model-getservicesokbody)

##### GetServices default

Unexpected Error

###### GetServices default schema

  

[Error](#model-error)

#### Inlined models

##### Model: GetServicesOKBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| services | [][Service](#model-service)| `[]*models.Service` |  | |  |  |



### Operation: PostDatacenters

Create new datacenter (*PostDatacenters*)

```
POST /v1/datacenters
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| datacenter | `body` | [PostDatacentersBody](#model-postdatacentersbody) | `PostDatacentersBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [201](#postdatacenters-201) | Created | Created datacenter. |  | [schema](#postdatacenters-201-schema) |
| [400](#postdatacenters-400) | Bad Request | Bad request |  | [schema](#postdatacenters-400-schema) |
| [404](#postdatacenters-404) | Not Found | Not Found |  | [schema](#postdatacenters-404-schema) |
| [default](#postdatacenters-default) | | Unexpected Error |  | [schema](#postdatacenters-default-schema) |

#### Responses


##### PostDatacenters 201

Created datacenter.

Status: Created

###### PostDatacenters 201 schema
   
  

[PostDatacentersCreatedBody](#model-postdatacenterscreatedbody)

##### PostDatacenters 400

Bad request

Status: Bad Request

###### PostDatacenters 400 schema
   
  

[Error](#model-error)

##### PostDatacenters 404

Not Found

Status: Not Found

###### PostDatacenters 404 schema
   
  

[Error](#model-error)

##### PostDatacenters default

Unexpected Error

###### PostDatacenters default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PostDatacentersBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| datacenter | [Datacenter](#model-datacenter)| `models.Datacenter` | ✓ | |  |  |



##### Model: PostDatacentersCreatedBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| datacenter | [Datacenter](#model-datacenter)| `models.Datacenter` |  | |  |  |



### Operation: PostDomains

Create new domain (*PostDomains*)

```
POST /v1/domains
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| domain | `body` | [PostDomainsBody](#model-postdomainsbody) | `PostDomainsBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [201](#postdomains-201) | Created | Created domain. |  | [schema](#postdomains-201-schema) |
| [400](#postdomains-400) | Bad Request | Bad request |  | [schema](#postdomains-400-schema) |
| [default](#postdomains-default) | | Unexpected Error |  | [schema](#postdomains-default-schema) |

#### Responses


##### PostDomains 201

Created domain.

Status: Created

###### PostDomains 201 schema
   
  

[PostDomainsCreatedBody](#model-postdomainscreatedbody)

##### PostDomains 400

Bad request

Status: Bad Request

###### PostDomains 400 schema
   
  

[Error](#model-error)

##### PostDomains default

Unexpected Error

###### PostDomains default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PostDomainsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| domain | [Domain](#model-domain)| `models.Domain` | ✓ | |  |  |



##### Model: PostDomainsCreatedBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| domain | [Domain](#model-domain)| `models.Domain` |  | |  |  |



### Operation: PostGeomaps

Create new geographic map (*PostGeomaps*)

```
POST /v1/geomaps
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| geomap | `body` | [PostGeomapsBody](#model-postgeomapsbody) | `PostGeomapsBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [201](#postgeomaps-201) | Created | Created geomap. |  | [schema](#postgeomaps-201-schema) |
| [400](#postgeomaps-400) | Bad Request | Bad request |  | [schema](#postgeomaps-400-schema) |
| [404](#postgeomaps-404) | Not Found | Not Found |  | [schema](#postgeomaps-404-schema) |
| [default](#postgeomaps-default) | | Unexpected Error |  | [schema](#postgeomaps-default-schema) |

#### Responses


##### PostGeomaps 201

Created geomap.

Status: Created

###### PostGeomaps 201 schema
   
  

[PostGeomapsCreatedBody](#model-postgeomapscreatedbody)

##### PostGeomaps 400

Bad request

Status: Bad Request

###### PostGeomaps 400 schema
   
  

[Error](#model-error)

##### PostGeomaps 404

Not Found

Status: Not Found

###### PostGeomaps 404 schema
   
  

[Error](#model-error)

##### PostGeomaps default

Unexpected Error

###### PostGeomaps default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PostGeomapsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| geomap | [Geomap](#model-geomap)| `models.Geomap` | ✓ | |  |  |



##### Model: PostGeomapsCreatedBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| geomap | [Geomap](#model-geomap)| `models.Geomap` |  | |  |  |



### Operation: PostMembers

Create new member (*PostMembers*)

```
POST /v1/members
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| member | `body` | [PostMembersBody](#model-postmembersbody) | `PostMembersBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [201](#postmembers-201) | Created | Created member. |  | [schema](#postmembers-201-schema) |
| [400](#postmembers-400) | Bad Request | Bad request |  | [schema](#postmembers-400-schema) |
| [404](#postmembers-404) | Not Found | Not Found |  | [schema](#postmembers-404-schema) |
| [default](#postmembers-default) | | Unexpected Error |  | [schema](#postmembers-default-schema) |

#### Responses


##### PostMembers 201

Created member.

Status: Created

###### PostMembers 201 schema
   
  

[PostMembersCreatedBody](#model-postmemberscreatedbody)

##### PostMembers 400

Bad request

Status: Bad Request

###### PostMembers 400 schema
   
  

[Error](#model-error)

##### PostMembers 404

Not Found

Status: Not Found

###### PostMembers 404 schema
   
  

[Error](#model-error)

##### PostMembers default

Unexpected Error

###### PostMembers default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PostMembersBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| member | [Member](#model-member)| `models.Member` | ✓ | |  |  |



##### Model: PostMembersCreatedBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| member | [Member](#model-member)| `models.Member` |  | |  |  |



### Operation: PostMonitors

Create new monitor (*PostMonitors*)

```
POST /v1/monitors
```

### F5 monitors

Andromeda pool monitors are mapped to [F5 monitors][f5-monitors] based on the `type` property as follows:

[f5-monitors]: <https://clouddocs.f5.com/products/extensions/f5-appsvcs-extension/latest/refguide/schemaref/Monitor.schema.json.html>

| Andromeda | F5             |
|-----------|----------------|
| `HTTP`    | `http`         |
| `HTTPS`   | `https`        |
| `ICMP`    | `gateway-icmp` |
| `TCP`     | `tcp`          |
| `UDP`     | `udp`          |

Andromeda monitor properties map to an F5 `GSLB_Monitor` as follows:

| Andromeda     | F5 `GSLB_Monitor` object | Comments                                       |
|---------------|--------------------------|------------------------------------------------|
| `domain_name` | -                        | Unsupported by F5/AS3                          |
| `http_method` | -                        | Unsupported by F5/AS3 (see caveats below)      |
| `interval`    | `interval`               |                                                |
| `receive`     | `receive`                | `HTTP` / `HTTPS` only                          |
| `send`        | `send`                   | `HTTP` / `HTTPS` only                          |
| `timeout`     | `probeTimeout`           |                                                |
| `type`        | `monitorType`            |                                                |

Caveats:

* For HTTP/S monitors, F5 decides on the HTTP method, URL path and HTTP version according to `Monitor.send`. For details please refer to the [Monitor_HTTP object][monitor-http-object].

[monitor-http-object]: <https://clouddocs.f5.com/products/extensions/f5-appsvcs-extension/latest/refguide/schemaref/Monitor.schema.json.html#monitor-http-object>

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| monitor | `body` | [PostMonitorsBody](#model-postmonitorsbody) | `PostMonitorsBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [201](#postmonitors-201) | Created | Created monitor. |  | [schema](#postmonitors-201-schema) |
| [400](#postmonitors-400) | Bad Request | Bad request |  | [schema](#postmonitors-400-schema) |
| [404](#postmonitors-404) | Not Found | Not Found |  | [schema](#postmonitors-404-schema) |
| [default](#postmonitors-default) | | Unexpected Error |  | [schema](#postmonitors-default-schema) |

#### Responses


##### PostMonitors 201

Created monitor.

Status: Created

###### PostMonitors 201 schema
   
  

[PostMonitorsCreatedBody](#model-postmonitorscreatedbody)

##### PostMonitors 400

Bad request

Status: Bad Request

###### PostMonitors 400 schema
   
  

[Error](#model-error)

##### PostMonitors 404

Not Found

Status: Not Found

###### PostMonitors 404 schema
   
  

[Error](#model-error)

##### PostMonitors default

Unexpected Error

###### PostMonitors default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PostMonitorsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| monitor | [Monitor](#model-monitor)| `models.Monitor` | ✓ | |  |  |



##### Model: PostMonitorsCreatedBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| monitor | [Monitor](#model-monitor)| `models.Monitor` |  | |  |  |



### Operation: PostPools

Create new pool (*PostPools*)

```
POST /v1/pools
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| pool | `body` | [PostPoolsBody](#model-postpoolsbody) | `PostPoolsBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [201](#postpools-201) | Created | Created pool. |  | [schema](#postpools-201-schema) |
| [400](#postpools-400) | Bad Request | Bad request |  | [schema](#postpools-400-schema) |
| [default](#postpools-default) | | Unexpected Error |  | [schema](#postpools-default-schema) |

#### Responses


##### PostPools 201

Created pool.

Status: Created

###### PostPools 201 schema
   
  

[PostPoolsCreatedBody](#model-postpoolscreatedbody)

##### PostPools 400

Bad request

Status: Bad Request

###### PostPools 400 schema
   
  

[Error](#model-error)

##### PostPools default

Unexpected Error

###### PostPools default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PostPoolsBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| pool | [Pool](#model-pool)| `models.Pool` | ✓ | |  |  |



##### Model: PostPoolsCreatedBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| pool | [Pool](#model-pool)| `models.Pool` |  | |  |  |



### Operation: PostSync

Enqueue a full sync (*PostSync*)

```
POST /v1/sync
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| domains | `body` | [PostSyncBody](#model-postsyncbody) | `PostSyncBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [202](#postsync-202) | Accepted | Full sync has been enqueued. |  | [schema](#postsync-202-schema) |
| [default](#postsync-default) | | Unexpected Error |  | [schema](#postsync-default-schema) |

#### Responses


##### PostSync 202

Full sync has been enqueued.

Status: Accepted

###### PostSync 202 schema

##### PostSync default

Unexpected Error

###### PostSync default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PostSyncBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| domains | []uuid (formatted string)| `[]strfmt.UUID` | ✓ | |  |  |



### Operation: PutDatacentersDatacenterID

Update a datacenter (*PutDatacentersDatacenterID*)

```
PUT /v1/datacenters/{datacenter_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| datacenter_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the datacenter |
| datacenter | `body` | [PutDatacentersDatacenterIDBody](#model-putdatacentersdatacenteridbody) | `PutDatacentersDatacenterIDBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [202](#putdatacentersdatacenterid-202) | Accepted | Updated datacenter. |  | [schema](#putdatacentersdatacenterid-202-schema) |
| [400](#putdatacentersdatacenterid-400) | Bad Request | Bad request |  | [schema](#putdatacentersdatacenterid-400-schema) |
| [404](#putdatacentersdatacenterid-404) | Not Found | Not Found |  | [schema](#putdatacentersdatacenterid-404-schema) |
| [default](#putdatacentersdatacenterid-default) | | Unexpected Error |  | [schema](#putdatacentersdatacenterid-default-schema) |

#### Responses


##### PutDatacentersDatacenterID 202

Updated datacenter.

Status: Accepted

###### PutDatacentersDatacenterID 202 schema
   
  

[PutDatacentersDatacenterIDAcceptedBody](#model-putdatacentersdatacenteridacceptedbody)

##### PutDatacentersDatacenterID 400

Bad request

Status: Bad Request

###### PutDatacentersDatacenterID 400 schema
   
  

[Error](#model-error)

##### PutDatacentersDatacenterID 404

Not Found

Status: Not Found

###### PutDatacentersDatacenterID 404 schema
   
  

[Error](#model-error)

##### PutDatacentersDatacenterID default

Unexpected Error

###### PutDatacentersDatacenterID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PutDatacentersDatacenterIDAcceptedBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| datacenter | [Datacenter](#model-datacenter)| `models.Datacenter` |  | |  |  |



##### Model: PutDatacentersDatacenterIDBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| datacenter | [Datacenter](#model-datacenter)| `models.Datacenter` | ✓ | |  |  |



### Operation: PutDomainsDomainID

Update a domain (*PutDomainsDomainID*)

```
PUT /v1/domains/{domain_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| domain_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the domain |
| domain | `body` | [PutDomainsDomainIDBody](#model-putdomainsdomainidbody) | `PutDomainsDomainIDBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [202](#putdomainsdomainid-202) | Accepted | Updated domain. |  | [schema](#putdomainsdomainid-202-schema) |
| [400](#putdomainsdomainid-400) | Bad Request | Bad request |  | [schema](#putdomainsdomainid-400-schema) |
| [404](#putdomainsdomainid-404) | Not Found | Not Found |  | [schema](#putdomainsdomainid-404-schema) |
| [409](#putdomainsdomainid-409) | Conflict | Conflict |  | [schema](#putdomainsdomainid-409-schema) |
| [default](#putdomainsdomainid-default) | | Unexpected Error |  | [schema](#putdomainsdomainid-default-schema) |

#### Responses


##### PutDomainsDomainID 202

Updated domain.

Status: Accepted

###### PutDomainsDomainID 202 schema
   
  

[PutDomainsDomainIDAcceptedBody](#model-putdomainsdomainidacceptedbody)

##### PutDomainsDomainID 400

Bad request

Status: Bad Request

###### PutDomainsDomainID 400 schema
   
  

[Error](#model-error)

##### PutDomainsDomainID 404

Not Found

Status: Not Found

###### PutDomainsDomainID 404 schema
   
  

[Error](#model-error)

##### PutDomainsDomainID 409

Conflict

Status: Conflict

###### PutDomainsDomainID 409 schema
   
  

[Error](#model-error)

##### PutDomainsDomainID default

Unexpected Error

###### PutDomainsDomainID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PutDomainsDomainIDAcceptedBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| domain | [Domain](#model-domain)| `models.Domain` |  | |  |  |



##### Model: PutDomainsDomainIDBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| domain | [Domain](#model-domain)| `models.Domain` | ✓ | |  |  |



### Operation: PutGeomapsGeomapID

Update a geographic map (*PutGeomapsGeomapID*)

```
PUT /v1/geomaps/{geomap_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| geomap_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the geomap |
| geomap | `body` | [PutGeomapsGeomapIDBody](#model-putgeomapsgeomapidbody) | `PutGeomapsGeomapIDBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [202](#putgeomapsgeomapid-202) | Accepted | Updated geomap. |  | [schema](#putgeomapsgeomapid-202-schema) |
| [400](#putgeomapsgeomapid-400) | Bad Request | Bad request |  | [schema](#putgeomapsgeomapid-400-schema) |
| [404](#putgeomapsgeomapid-404) | Not Found | Not Found |  | [schema](#putgeomapsgeomapid-404-schema) |
| [default](#putgeomapsgeomapid-default) | | Unexpected Error |  | [schema](#putgeomapsgeomapid-default-schema) |

#### Responses


##### PutGeomapsGeomapID 202

Updated geomap.

Status: Accepted

###### PutGeomapsGeomapID 202 schema
   
  

[PutGeomapsGeomapIDAcceptedBody](#model-putgeomapsgeomapidacceptedbody)

##### PutGeomapsGeomapID 400

Bad request

Status: Bad Request

###### PutGeomapsGeomapID 400 schema
   
  

[Error](#model-error)

##### PutGeomapsGeomapID 404

Not Found

Status: Not Found

###### PutGeomapsGeomapID 404 schema
   
  

[Error](#model-error)

##### PutGeomapsGeomapID default

Unexpected Error

###### PutGeomapsGeomapID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PutGeomapsGeomapIDAcceptedBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| geomap | [Geomap](#model-geomap)| `models.Geomap` |  | |  |  |



##### Model: PutGeomapsGeomapIDBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| geomap | [Geomap](#model-geomap)| `models.Geomap` | ✓ | |  |  |



### Operation: PutMembersMemberID

Update a member (*PutMembersMemberID*)

```
PUT /v1/members/{member_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| member_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the member |
| member | `body` | [PutMembersMemberIDBody](#model-putmembersmemberidbody) | `PutMembersMemberIDBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [202](#putmembersmemberid-202) | Accepted | Updated member. |  | [schema](#putmembersmemberid-202-schema) |
| [400](#putmembersmemberid-400) | Bad Request | Bad request |  | [schema](#putmembersmemberid-400-schema) |
| [404](#putmembersmemberid-404) | Not Found | Not Found |  | [schema](#putmembersmemberid-404-schema) |
| [default](#putmembersmemberid-default) | | Unexpected Error |  | [schema](#putmembersmemberid-default-schema) |

#### Responses


##### PutMembersMemberID 202

Updated member.

Status: Accepted

###### PutMembersMemberID 202 schema
   
  

[PutMembersMemberIDAcceptedBody](#model-putmembersmemberidacceptedbody)

##### PutMembersMemberID 400

Bad request

Status: Bad Request

###### PutMembersMemberID 400 schema
   
  

[Error](#model-error)

##### PutMembersMemberID 404

Not Found

Status: Not Found

###### PutMembersMemberID 404 schema
   
  

[Error](#model-error)

##### PutMembersMemberID default

Unexpected Error

###### PutMembersMemberID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PutMembersMemberIDAcceptedBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| member | [Member](#model-member)| `models.Member` |  | |  |  |



##### Model: PutMembersMemberIDBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| member | [Member](#model-member)| `models.Member` | ✓ | |  |  |



### Operation: PutMonitorsMonitorID

Update a monitor (*PutMonitorsMonitorID*)

```
PUT /v1/monitors/{monitor_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| monitor_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the monitor |
| monitor | `body` | [PutMonitorsMonitorIDBody](#model-putmonitorsmonitoridbody) | `PutMonitorsMonitorIDBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [202](#putmonitorsmonitorid-202) | Accepted | Updated monitor. |  | [schema](#putmonitorsmonitorid-202-schema) |
| [400](#putmonitorsmonitorid-400) | Bad Request | Bad request |  | [schema](#putmonitorsmonitorid-400-schema) |
| [404](#putmonitorsmonitorid-404) | Not Found | Not Found |  | [schema](#putmonitorsmonitorid-404-schema) |
| [default](#putmonitorsmonitorid-default) | | Unexpected Error |  | [schema](#putmonitorsmonitorid-default-schema) |

#### Responses


##### PutMonitorsMonitorID 202

Updated monitor.

Status: Accepted

###### PutMonitorsMonitorID 202 schema
   
  

[PutMonitorsMonitorIDAcceptedBody](#model-putmonitorsmonitoridacceptedbody)

##### PutMonitorsMonitorID 400

Bad request

Status: Bad Request

###### PutMonitorsMonitorID 400 schema
   
  

[Error](#model-error)

##### PutMonitorsMonitorID 404

Not Found

Status: Not Found

###### PutMonitorsMonitorID 404 schema
   
  

[Error](#model-error)

##### PutMonitorsMonitorID default

Unexpected Error

###### PutMonitorsMonitorID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PutMonitorsMonitorIDAcceptedBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| monitor | [Monitor](#model-monitor)| `models.Monitor` |  | |  |  |



##### Model: PutMonitorsMonitorIDBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| monitor | [Monitor](#model-monitor)| `models.Monitor` | ✓ | |  |  |



### Operation: PutPoolsPoolID

Update a pool (*PutPoolsPoolID*)

```
PUT /v1/pools/{pool_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| pool_id | `path` | uuid (formatted string) | `strfmt.UUID` |  | ✓ |  | The UUID of the pool |
| pool | `body` | [PutPoolsPoolIDBody](#model-putpoolspoolidbody) | `PutPoolsPoolIDBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [202](#putpoolspoolid-202) | Accepted | Updated pool. |  | [schema](#putpoolspoolid-202-schema) |
| [404](#putpoolspoolid-404) | Not Found | Not Found |  | [schema](#putpoolspoolid-404-schema) |
| [409](#putpoolspoolid-409) | Conflict | Conflict |  | [schema](#putpoolspoolid-409-schema) |
| [default](#putpoolspoolid-default) | | Unexpected Error |  | [schema](#putpoolspoolid-default-schema) |

#### Responses


##### PutPoolsPoolID 202

Updated pool.

Status: Accepted

###### PutPoolsPoolID 202 schema
   
  

[PutPoolsPoolIDAcceptedBody](#model-putpoolspoolidacceptedbody)

##### PutPoolsPoolID 404

Not Found

Status: Not Found

###### PutPoolsPoolID 404 schema
   
  

[Error](#model-error)

##### PutPoolsPoolID 409

Conflict

Status: Conflict

###### PutPoolsPoolID 409 schema
   
  

[Error](#model-error)

##### PutPoolsPoolID default

Unexpected Error

###### PutPoolsPoolID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PutPoolsPoolIDAcceptedBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| pool | [Pool](#model-pool)| `models.Pool` |  | |  |  |



##### Model: PutPoolsPoolIDBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| pool | [Pool](#model-pool)| `models.Pool` | ✓ | |  |  |



### Operation: PutQuotasProjectID

Update Quota (*PutQuotasProjectID*)

```
PUT /v1/quotas/{project_id}
```

#### Parameters

| Name | Source | Type | Go type | Separator | Required | Default | Description |
|------|--------|------|---------|-----------| :------: |---------|-------------|
| project_id | `path` | string | `string` |  | ✓ |  | The ID of the project to query. |
| quota | `body` | [PutQuotasProjectIDBody](#model-putquotasprojectidbody) | `PutQuotasProjectIDBody` | | ✓ | |  |

#### All responses
| Code | Status | Description | Has headers | Schema |
|------|--------|-------------|:-----------:|--------|
| [202](#putquotasprojectid-202) | Accepted | Updated quota for a project. |  | [schema](#putquotasprojectid-202-schema) |
| [default](#putquotasprojectid-default) | | Unexpected Error |  | [schema](#putquotasprojectid-default-schema) |

#### Responses


##### PutQuotasProjectID 202

Updated quota for a project.

Status: Accepted

###### PutQuotasProjectID 202 schema
   
  

[PutQuotasProjectIDAcceptedBody](#model-putquotasprojectidacceptedbody)

##### PutQuotasProjectID default

Unexpected Error

###### PutQuotasProjectID default schema

  

[Error](#model-error)

#### Inlined models

##### Model: PutQuotasProjectIDAcceptedBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| quota | [Quota](#model-quota)| `models.Quota` |  | |  |  |



##### Model: PutQuotasProjectIDBody


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| quota | [Quota](#model-quota)| `models.Quota` | ✓ | |  |  |



## Models

### Model: Datacenter

Spec name: `datacenter`


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| admin_state_up | boolean| `bool` |  | `true`| The administrative state of the resource, which is up (true) or down (false). Default is true. |  |
| city | string| `string` |  | |  | `Berlin` |
| continent | string| `string` |  | |  | `EU` |
| country | string| `string` |  | |  | `DE` |
| created_at | date-time (formatted string)| `strfmt.DateTime` |  | | The UTC date and timestamp when the resource was created. | `2020-05-11T17:21:34` |
| id | uuid (formatted string)| `strfmt.UUID` |  | | The id of the resource. |  |
| latitude | double (formatted number)| `float64` |  | `52.52`|  | `52.526055` |
| longitude | double (formatted number)| `float64` |  | `13.4`|  | `13.403454` |
| meta | integer| `int64` |  | |  |  |
| name | string| `string` |  | | Human-readable name of the resource. |  |
| project_id | string| `string` |  | | The ID of the project owning this resource. | `fa84c217f361441986a220edf9b1e337` |
| provider | string| `string` |  | | Provider driver for the backend solution | `akamai` |
| provisioning_status | string| `string` |  | |  |  |
| scope | string| `string` |  | `"private"`| Visibility of datacenter between different projects |  |
| state_or_province | string| `string` |  | |  | `Berlin` |
| updated_at | date-time (formatted string)| `strfmt.DateTime` |  | | The UTC date and timestamp when the resource was created. | `2020-09-09T14:52:15` |



### Model: Domain

Spec name: `domain`


> A representation of a domain
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| admin_state_up | boolean| `bool` |  | `true`| The administrative state of the resource, which is up (true) or down (false). Default is true. |  |
| aliases | []string (formatted string)| `[]string` |  | |  |  |
| cname_target | hostname (formatted string)| `strfmt.Hostname` |  | | If not empty, the backend created a CNAME target to be used for the FQDN. | `example.org.production.gtm.com` |
| created_at | date-time (formatted string)| `strfmt.DateTime` |  | | The UTC date and timestamp when the resource was created. | `2020-05-11T17:21:34` |
| fqdn | hostname (formatted string)| `strfmt.Hostname` |  | | Desired Fully-Qualified Host Name. | `example.org` |
| geomap_id | uuid (formatted string)| `strfmt.UUID` |  | | The ID of the geographic map to use. Required when mode is GEOGRAPHIC. |  |
| id | uuid (formatted string)| `strfmt.UUID` |  | | The id of the resource. |  |
| mode | string| `string` |  | `"ROUND_ROBIN"`| Load balancing method to use for the references pools. |  |
| name | string| `string` |  | | Human-readable name of the resource. |  |
| pools | []uuid (formatted string)| `[]strfmt.UUID` |  | |  |  |
| project_id | string| `string` |  | | The ID of the project owning this resource. | `fa84c217f361441986a220edf9b1e337` |
| provider | string| `string` |  | | Supported provider drivers | `akamai` |
| provisioning_status | string| `string` |  | |  |  |
| record_type | string| `string` |  | `"A"`| DNS Record type to use. |  |
| status | string| `string` |  | |  |  |
| updated_at | date-time (formatted string)| `strfmt.DateTime` |  | | The UTC date and timestamp when the resource was created. | `2020-09-09T14:52:15` |



### Model: Error

Spec name: `error`


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| code | integer| `int64` |  | | HTTP Error code | `404` |
| message | string| `string` |  | |  | `An example error message` |



### Model: Geomap

Spec name: `geomap`


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| assignments | [][GeomapAssignmentsItems0](#model-geomapassignmentsitems0)| `[]*GeomapAssignmentsItems0` |  | | Country to datacenter assignments. |  |
| created_at | date-time (formatted string)| `strfmt.DateTime` |  | | The UTC date and timestamp when the resource was created. | `2020-05-11T17:21:34` |
| default_datacenter | uuid (formatted string)| `strfmt.UUID` | ✓ | | Datacenter ID |  |
| id | uuid (formatted string)| `strfmt.UUID` |  | | The id of the resource. |  |
| name | string| `string` |  | | Human-readable name of the resource. |  |
| project_id | string| `string` |  | | The ID of the project owning this resource. | `fa84c217f361441986a220edf9b1e337` |
| provider | string| `string` |  | | Provider driver for the backend solution | `akamai` |
| provisioning_status | string| `string` |  | |  |  |
| scope | string| `string` |  | `"private"`| Visibility of datacenter between different projects |  |
| updated_at | date-time (formatted string)| `strfmt.DateTime` |  | | The UTC date and timestamp when the resource was created. | `2020-09-09T14:52:15` |



#### Inlined models

##### Model: GeomapAssignmentsItems0


> Assignment.
  





**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| country | string| `string` |  | | ISO 3166 2-Letter Country code. |  |
| datacenter | uuid (formatted string)| `strfmt.UUID` |  | | Datacenter ID |  |



### Model: Link

Spec name: `link`


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| href | uri (formatted string)| `strfmt.URI` |  | |  |  |
| rel | string| `string` |  | |  |  |



### Model: Member

Spec name: `member`


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| address | string| `string` |  | | Address to use. Can also be a domain name. | `1.2.3.4` |
| admin_state_up | boolean| `bool` |  | `true`| The administrative state of the resource, which is up (true) or down (false). Default is true. |  |
| created_at | date-time (formatted string)| `strfmt.DateTime` |  | | The UTC date and timestamp when the resource was created. | `2020-05-11T17:21:34` |
| datacenter_id | uuid (formatted string)| `strfmt.UUID` |  | | Datacenter assigned for this member. |  |
| id | uuid (formatted string)| `strfmt.UUID` |  | | The id of the resource. |  |
| name | string| `string` |  | | Human-readable name of the resource. |  |
| pool_id | uuid (formatted string)| `strfmt.UUID` |  | | pool id. |  |
| port | integer| `int64` |  | | Port to use for monitor checks. | `80` |
| project_id | string| `string` |  | | The ID of the project owning this resource. | `fa84c217f361441986a220edf9b1e337` |
| provisioning_status | string| `string` |  | |  |  |
| status | string| `string` |  | |  |  |
| updated_at | date-time (formatted string)| `strfmt.DateTime` |  | | The UTC date and timestamp when the resource was created. | `2020-09-09T14:52:15` |



### Model: Monitor

Spec name: `monitor`


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| admin_state_up | boolean| `bool` |  | `true`| The administrative state of the resource, which is up (true) or down (false). Default is true. |  |
| created_at | date-time (formatted string)| `strfmt.DateTime` |  | | The UTC date and timestamp when the resource was created. | `2020-05-11T17:21:34` |
| domain_name | hostname (formatted string)| `strfmt.Hostname` |  | | The domain name, which be injected into the HTTP Host Header to the backend server for HTTP health check. Only used for HTTP/S monitors. | `example.org` |
| http_method | string| `string` |  | `"GET"`| HTTP method to use for monitor checks. Only used for HTTP/S monitors. |  |
| id | uuid (formatted string)| `strfmt.UUID` |  | | The id of the resource. |  |
| interval | integer| `int64` |  | `60`| The interval, in seconds, between health checks. | `10` |
| name | string| `string` |  | | Human-readable name of the resource. |  |
| pool_id | uuid (formatted string)| `strfmt.UUID` |  | | ID of the pool to check members |  |
| project_id | string| `string` |  | | The ID of the project owning this resource. | `fa84c217f361441986a220edf9b1e337` |
| provisioning_status | string| `string` |  | |  |  |
| receive | string| `string` |  | | Specifies the text string that the monitor expects to receive from the target member. | `HTTP/1.` |
| send | string| `string` |  | | Specifies the text string that the monitor sends to the target member. For HTTP/S monitors, this is a GET request and must be a HTTP path, e.g. `/status`. | `/stats` |
| timeout | integer| `int64` |  | `10`| The time in total, in seconds, after which a health check times out. | `30` |
| type | string| `string` |  | `"ICMP"`| Type of the health check monitor. | `HTTP` |
| updated_at | date-time (formatted string)| `strfmt.DateTime` |  | | The UTC date and timestamp when the resource was created. | `2020-09-09T14:52:15` |



### Model: Pool

Spec name: `pool`


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| admin_state_up | boolean| `bool` |  | `true`| The administrative state of the resource, which is up (true) or down (false). Default is true. |  |
| created_at | date-time (formatted string)| `strfmt.DateTime` |  | | The UTC date and timestamp when the resource was created. | `2020-05-11 17:21:34` |
| domains | []uuid (formatted string)| `[]strfmt.UUID` |  | | Array of domains assigned to this pool |  |
| id | uuid (formatted string)| `strfmt.UUID` |  | | The id of the resource. |  |
| members | []uuid (formatted string)| `[]strfmt.UUID` |  | | Array of member ids that this pool uses for load balancing. |  |
| monitors | []uuid (formatted string)| `[]strfmt.UUID` |  | | Array of monitor ids that this pool uses health checks. |  |
| name | string| `string` |  | | Human-readable name of the resource. |  |
| project_id | string| `string` |  | | The ID of the project owning this resource. | `fa84c217f361441986a220edf9b1e337` |
| provisioning_status | string| `string` |  | |  |  |
| status | string| `string` |  | |  |  |
| updated_at | date-time (formatted string)| `strfmt.DateTime` |  | | The UTC date and timestamp when the resource was created. | `2020-09-09 14:52:15` |



### Model: Quota

Spec name: `quota`


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| datacenter | integer| `int64` |  | | The configured datacenter quota limit. A setting of null means it is using the deployment default quota. A setting of -1 means unlimited. | `5` |
| domain_akamai | integer| `int64` |  | | The configured domain quota limit for provider Akamai. A setting of null means it is using the deployment default quota. A setting of -1 means unlimited. | `5` |
| domain_f5 | integer| `int64` |  | | The configured domain quota limit for provider F5. A setting of null means it is using the deployment default quota. A setting of -1 means unlimited. | `5` |
| member | integer| `int64` |  | | The configured member quota limit. A setting of null means it is using the deployment default quota. A setting of -1 means unlimited. | `5` |
| monitor | integer| `int64` |  | | The configured monitor quota limit. A setting of null means it is using the deployment default quota. A setting of -1 means unlimited. | `5` |
| pool | integer| `int64` |  | | The configured pool quota limit. A setting of null means it is using the deployment default quota. A setting of -1 means unlimited. | `5` |



### Model: QuotaUsage

Spec name: `quota_usage`


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| in_use_datacenter | integer| `int64` |  | | The current quota usage of datacenter. | `5` |
| in_use_domain_akamai | integer| `int64` |  | | The current quota usage of domain (provider = Akamai). | `5` |
| in_use_domain_f5 | integer| `int64` |  | | The current quota usage of domain (provider = F5). | `5` |
| in_use_member | integer| `int64` |  | | The current quota usage of member. | `5` |
| in_use_monitor | integer| `int64` |  | | The current quota usage of monitor. | `5` |
| in_use_pool | integer| `int64` |  | | The current quota usage of pool. | `5` |



### Model: Service

Spec name: `service`


  



**Properties**

| Name | Type | Go type | Required | Default | Description | Example |
|------|------|---------|:--------:| ------- |-------------|---------|
| heartbeat | date-time (formatted string)| `strfmt.DateTime` |  | | The UTC date and timestamp when had the last heartbeat. | `2020-05-11 17:21:34` |
| host | hostname (formatted string)| `strfmt.Hostname` |  | | Hostname of the computer the service is running. | `example.host` |
| id | string| `string` |  | | ID of the RPC service. | `andromeda-agent-fbb49979-03f5-4a97-a334-1fd2c9f61e7e` |
| metadata | [any](#model-any)| `any` |  | |  |  |
| provider | string| `string` |  | | Provider this service supports. | `akamai` |
| rpc_address | string| `string` |  | | RPC Endpoint Address. | `_INBOX.VEfFxcAzZQ9iM9vwGH49It` |
| type | string| `string` |  | | Type of service. | `healthcheck` |
| version | string| `string` |  | | Version of the service. | `1.2.3` |


