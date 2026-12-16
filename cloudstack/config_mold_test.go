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
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMoldRequestSignature(t *testing.T) {
	const secret = "test-secret"
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		t.Run(method, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Error(err)
					http.Error(w, "invalid form", http.StatusBadRequest)
					return
				}
				p := r.Form
				if r.Method != method || p.Get("signatureversion") != "3" || p.Get("apiKey") != "TestKey" {
					t.Errorf("unexpected %s request or signing parameters", r.Method)
				}
				expires, err := time.Parse(time.RFC3339, p.Get("expires"))
				if err != nil || !expires.After(time.Now()) {
					t.Errorf("invalid expiry %q", p.Get("expires"))
				}
				// Reconstruct Mold's Java URLEncoder form independently of the SDK.
				signature := p.Get("signature")
				p.Del("signature")
				canonical := strings.NewReplacer("+", "%20", "%2A", "*", "~", "%7E").Replace(p.Encode())
				mac := hmac.New(sha256.New, []byte(secret))
				mac.Write([]byte(strings.ToLower(canonical)))
				if signature != base64.StdEncoding.EncodeToString(mac.Sum(nil)) {
					t.Error("request does not carry the expected HMAC-SHA256 signature")
				}
				if method == http.MethodGet {
					fmt.Fprint(w, `{"listzonesresponse":{"count":0,"zone":[]}}`)
				} else {
					http.Error(w, `{"errorresponse":{"errorcode":431,"errortext":"mock rejection"}}`, http.StatusBadRequest)
				}
			}))
			defer server.Close()
			cfg := Config{APIURL: server.URL, APIKey: "TestKey", SecretKey: secret}
			client, err := cfg.NewClient()
			if err != nil {
				t.Fatal(err)
			}
			if method == http.MethodGet {
				p := client.Zone.NewListZonesParams()
				p.SetName("Mold Zone~*+")
				if _, err := client.Zone.ListZones(p); err != nil {
					t.Fatal(err)
				}
			} else {
				vm := client.VirtualMachine
				_, err := vm.DeployVirtualMachine(vm.NewDeployVirtualMachineParams("offering", "image", "zone"))
				if err == nil || !strings.Contains(err.Error(), "mock rejection") {
					t.Fatalf("expected mock API error, got %v", err)
				}
			}
		})
	}
}

func TestMoldDeploymentError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.FormValue("command") {
		case "deployVirtualMachine":
			fmt.Fprint(w, `{"deployvirtualmachineresponse":{"jobid":"job-1"}}`)
		case "queryAsyncJobResult":
			fmt.Fprint(w, `{"queryasyncjobresultresponse":{"jobstatus":2,"jobresulttype":"object","jobresult":{"errorcode":530,"errortext":"Unable to start VM"}}}`)
		default:
			t.Errorf("unexpected command %q", r.FormValue("command"))
			http.Error(w, "unexpected request", 400)
		}
	}))
	defer server.Close()
	cfg := Config{APIURL: server.URL, APIKey: "test", SecretKey: "secret", Timeout: 3}
	client, err := cfg.NewClient()
	if err != nil {
		t.Fatal(err)
	}
	vm := client.VirtualMachine
	_, err = vm.DeployVirtualMachine(vm.NewDeployVirtualMachineParams("offering", "image", "zone"))
	if err == nil {
		t.Fatal("expected deployment failure")
	}
	got := instanceDeploymentError("probe", err).Error()
	if !strings.Contains(got, "Mold API error 530: Unable to start VM") || !strings.Contains(got, "before retrying") {
		t.Fatalf("unexpected diagnostic: %s", got)
	}
	for _, msg := range []string{"timeout", "Undefined error: invalid", "Undefined error: {}"} {
		cause := errors.New(msg)
		if !errors.Is(instanceDeploymentError("probe", cause), cause) {
			t.Errorf("lost original error %q", msg)
		}
	}
}
