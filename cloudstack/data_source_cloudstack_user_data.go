//
// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.
//

package cloudstack

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/ablecloud-team/ablestack-mold-go/v2/cloudstack"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceCloudstackUserData() *schema.Resource {
	return &schema.Resource{
		Read: dataSourceCloudstackUserDataRead,
		Schema: map[string]*schema.Schema{
			"filter": dataSourceFiltersSchema(),
			"name":   {Type: schema.TypeString, Computed: true},
			"account": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"account_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"domain": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"domain_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"project": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"project_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"userdata_id": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"userdata": {Sensitive: true,
				Type:     schema.TypeString,
				Computed: true,
			},
			"params": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
}

func dataSourceCloudstackUserDataRead(d *schema.ResourceData, meta interface{}) error {
	cs := meta.(*cloudstack.CloudStackClient)

	filters := map[string]string{}
	p := cs.User.NewListUserDataParams()
	for _, raw := range d.Get("filter").(*schema.Set).List() {
		f := raw.(map[string]interface{})
		key := strings.ReplaceAll(f["name"].(string), "_", "")
		value := f["value"].(string)
		if _, exists := filters[key]; exists || value == "" {
			return fmt.Errorf("use one nonempty value per user data filter")
		}
		switch key {
		case "name":
			p.SetName(value)
		case "id":
			p.SetId(value)
		case "account":
			p.SetAccount(value)
		case "domainid":
			p.SetDomainid(value)
		case "projectid":
			p.SetProjectid(value)
		default:
			return fmt.Errorf("unsupported user data filter %q", key)
		}
		filters[key] = value
	}
	list, err := cs.User.ListUserData(p)
	if err != nil {
		return fmt.Errorf("listing user data: %w", err)
	}
	var userdata *cloudstack.UserData
	for _, item := range list.UserData {
		fields := map[string]string{"id": item.Id, "name": item.Name, "account": item.Account, "domainid": item.Domainid, "projectid": item.Projectid}
		match := true
		for k, v := range filters {
			if fields[k] != v {
				match = false
				break
			}
		}
		if !match {
			continue
		}
		if userdata != nil {
			return fmt.Errorf("multiple user data entries match the filters")
		}
		userdata = item
	}
	if userdata == nil {
		return fmt.Errorf("no user data matches the filters")
	}
	d.SetId(userdata.Id)
	d.Set("name", userdata.Name)
	d.Set("account", userdata.Account)
	d.Set("account_id", userdata.Accountid)
	d.Set("domain", userdata.Domain)
	d.Set("domain_id", userdata.Domainid)
	d.Set("userdata_id", userdata.Id)
	d.Set("params", userdata.Params)

	d.Set("project", userdata.Project)
	d.Set("project_id", userdata.Projectid)
	if userdata.Userdata == "" {
		d.Set("userdata", "")
	} else {
		decoded, err := base64.StdEncoding.DecodeString(userdata.Userdata)
		if err != nil {
			d.Set("userdata", userdata.Userdata) // Fallback: use raw data
		} else {
			d.Set("userdata", string(decoded))
		}
	}
	return nil
}
