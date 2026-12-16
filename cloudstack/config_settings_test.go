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
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestMoldSettings(t *testing.T) {
	for key, value := range map[string]string{
		"CLOUDSTACK_API_URL": "https://mold.example.com/client/api", "CLOUDSTACK_API_KEY": "example", "CLOUDSTACK_SECRET_KEY": "example",
		"CLOUDSTACK_TIMEOUT": "", "CLOUDSTACK_HTTP_GET_ONLY": "", "CLOUDSTACK_CA_CERT_FILE": "",
	} {
		t.Setenv(key, value)
	}
	settings := providerSettings{}
	cfg, err := settings.resolve()
	if err != nil || cfg.Timeout != 900 || cfg.HTTPGETOnly || cfg.InsecureSkipVerify {
		t.Fatal("bad defaults", err)
	}
	t.Setenv("CLOUDSTACK_HTTP_GET_ONLY", "true")
	t.Setenv("CLOUDSTACK_TIMEOUT", "010")
	cfg, err = settings.resolve()
	if err != nil || cfg.Timeout != 10 || !cfg.HTTPGETOnly {
		t.Fatal("bad decimal timeout or GET flag", err)
	}
	for _, v := range []string{"0", "-2", "invalid", "1.5"} {
		t.Setenv("CLOUDSTACK_TIMEOUT", v)
		if _, err = settings.resolve(); err == nil {
			t.Errorf("accepted timeout %q", v)
		}
	}
	n, b := int64(420), false
	settings.timeout, settings.getOnly = &n, &b
	cfg, err = settings.resolve()
	if err != nil || cfg.Timeout != 420 || cfg.HTTPGETOnly {
		t.Fatal("explicit override ignored", err)
	}
	settings.timeout = nil
	t.Setenv("CLOUDSTACK_TIMEOUT", "")
	t.Setenv("CLOUDSTACK_CA_CERT_FILE", "root.pem")
	insecure := true
	settings.insecure = &insecure
	if _, err = settings.resolve(); err == nil {
		t.Error("accepted insecure verification with a CA")
	}
	settings.insecure = nil
	settings.profile = "lab"
	if _, err = settings.resolve(); err == nil {
		t.Fatal("accepted incomplete profile")
	}
	settings.file = filepath.Join(t.TempDir(), "test.ini")
	if err := os.WriteFile(settings.file, []byte("[lab]\nurl=https://lab.example.com/client/api\napikey=fixture\nsecretkey=fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err = settings.resolve()
	if err != nil || cfg.APIKey != "fixture" || cfg.SecretKey != "fixture" || cfg.APIURL != "https://lab.example.com/client/api" {
		t.Fatal("profile did not override environment", err)
	}
	settings.key = "other"
	if _, err = settings.resolve(); err == nil {
		t.Fatal("accepted mixed config")
	}
	settings.key = ""
	settings.profile = "missing"
	if _, err = settings.resolve(); err == nil {
		t.Fatal("accepted missing section")
	}
}

func TestMoldTLSAndUserData(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("name") != "web" || r.FormValue("projectid") != "p1" {
			t.Error("missing API filters")
		}
		fmt.Fprint(w, `{"listuserdataresponse":{"count":2,"userdata":[{"name":"other","id":"u1","projectid":"p1"},{"name":"web","id":"u2","projectid":"p1","userdata":"aGk="}]}}`)
	}))
	defer server.Close()
	cfg := Config{APIURL: server.URL, APIKey: "fixture", SecretKey: "fixture"}
	read := func(project string) (*schema.ResourceData, error) {
		d := schema.TestResourceDataRaw(t, dataSourceCloudstackUserData().Schema, map[string]interface{}{"filter": []interface{}{
			map[string]interface{}{"name": "name", "value": "web"}, map[string]interface{}{"name": project, "value": "p1"},
		}})
		client, err := cfg.NewClient()
		if err != nil {
			return d, err
		}
		return d, dataSourceCloudstackUserDataRead(d, client)
	}
	if _, err := read("project_id"); err == nil {
		t.Fatal("trusted an unknown TLS certificate")
	}
	cfg.CACertFile = filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(cfg.CACertFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	d, err := read("project_id")
	if err != nil || d.Id() != "u2" || d.Get("name") != "web" || d.Get("userdata") != "hi" {
		t.Fatal("verified read failed", err)
	}
	if _, err := read("invalid"); err == nil {
		t.Fatal("accepted unknown filter")
	}
}
