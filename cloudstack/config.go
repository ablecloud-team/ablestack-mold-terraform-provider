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
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/ablecloud-team/ablestack-mold-go/v2/cloudstack"
	"github.com/go-ini/ini"
)

type Config struct {
	APIURL, APIKey, SecretKey string
	HTTPGETOnly               bool
	Timeout                   int64
	InsecureSkipVerify        bool
	CACertFile                string
}

// providerSettings keeps omitted values distinct from explicit false and zero.
type providerSettings struct {
	url, key, secret, file, profile, ca string
	getOnly, insecure                   *bool
	timeout                             *int64
}

func fallback(v, key string) string {
	if v != "" {
		return v
	}
	return os.Getenv(key)
}

func (s providerSettings) resolve() (Config, error) {
	var c Config
	if s.file != "" || s.profile != "" {
		if s.file == "" || s.profile == "" {
			return c, errors.New("config and profile must be provided together")
		}
		if s.url != "" || s.key != "" || s.secret != "" {
			return c, errors.New("config and profile conflict with explicit API credentials")
		}
		// Do not include INI parse errors: they can quote secret values.
		f, err := ini.Load(s.file)
		if err != nil {
			return c, errors.New("cannot read or parse CloudMonkey config")
		}
		section, err := f.GetSection(s.profile)
		if err != nil {
			return c, errors.New("CloudMonkey profile not found")
		}
		c.APIURL = section.Key("url").String()
		c.APIKey = section.Key("apikey").String()
		c.SecretKey = section.Key("secretkey").String()
	} else {
		c.APIURL = fallback(s.url, "CLOUDSTACK_API_URL")
		c.APIKey = fallback(s.key, "CLOUDSTACK_API_KEY")
		c.SecretKey = fallback(s.secret, "CLOUDSTACK_SECRET_KEY")
	}
	if c.APIURL == "" || c.APIKey == "" || c.SecretKey == "" {
		return Config{}, errors.New("provide api_url, api_key and secret_key or a complete CloudMonkey profile")
	}
	u, err := url.Parse(c.APIURL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return Config{}, errors.New("api_url must be an HTTP or HTTPS endpoint without credentials, query or fragment")
	}
	c.Timeout = 900
	if s.timeout != nil {
		c.Timeout = *s.timeout
	} else if v := os.Getenv("CLOUDSTACK_TIMEOUT"); v != "" {
		c.Timeout, err = strconv.ParseInt(v, 10, 64)
	}
	if err != nil || c.Timeout <= 0 {
		return Config{}, errors.New("timeout must be a positive decimal number of seconds")
	}
	if s.getOnly != nil {
		c.HTTPGETOnly = *s.getOnly
	} else if v := os.Getenv("CLOUDSTACK_HTTP_GET_ONLY"); v != "" {
		c.HTTPGETOnly, err = strconv.ParseBool(v)
		if err != nil {
			return Config{}, errors.New("CLOUDSTACK_HTTP_GET_ONLY must be a boolean")
		}
	}
	if s.insecure != nil {
		c.InsecureSkipVerify = *s.insecure
	}
	c.CACertFile = fallback(s.ca, "CLOUDSTACK_CA_CERT_FILE")
	if c.CACertFile != "" && (c.InsecureSkipVerify || u.Scheme != "https") {
		return Config{}, errors.New("ca_cert_file requires HTTPS with certificate verification enabled")
	}
	return c, nil
}

func (c *Config) NewClient() (*cloudstack.CloudStackClient, error) {
	var opts []cloudstack.ClientOption
	if c.CACertFile != "" {
		pem, err := os.ReadFile(c.CACertFile)
		if err != nil {
			return nil, errors.New("cannot read ca_cert_file")
		}
		roots, err := x509.SystemCertPool()
		if err != nil {
			return nil, errors.New("cannot load system trust store")
		}
		if !roots.AppendCertsFromPEM(pem) {
			return nil, errors.New("ca_cert_file must contain PEM certificates")
		}
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
		opts = append(opts, cloudstack.WithHTTPClient(&http.Client{Transport: transport, Timeout: 60 * time.Second}))
	}
	cs := cloudstack.NewAsyncClient(c.APIURL, c.APIKey, c.SecretKey, !c.InsecureSkipVerify, opts...)
	cs.HTTPGETOnly = c.HTTPGETOnly
	cs.AsyncTimeout(c.Timeout)
	return cs, nil
}

func (s providerSettings) client() (*cloudstack.CloudStackClient, error) {
	c, err := s.resolve()
	if err != nil {
		return nil, err
	}
	return c.NewClient()
}
