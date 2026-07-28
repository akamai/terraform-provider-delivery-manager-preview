// Copyright (c) 2026 Akamai Technologies, Inc.
// SPDX-License-Identifier: MPL-2.0

package client

import (
	"net/http"
	"os"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v12/pkg/session"
	"github.com/akamai/terraform-provider-delivery-manager-beta/pkg/meta"
)

type EdgegridClient struct {
	Session session.Session
	Host    string
}

func New(meta meta.Meta) *EdgegridClient {
	host, ok := os.LookupEnv("ENVIRONMENTS_DEMO_HOST")
	if !ok {
		host = ""
	}
	return &EdgegridClient{
		Session: meta.Session(),
		Host:    host,
	}
}

func (eg *EdgegridClient) Post(url string, requestBody map[string]interface{}) (*http.Response, error) {
	httpReq, err := http.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := eg.Session.Exec(httpReq, nil, requestBody)
	return httpResp, err
}

func (eg *EdgegridClient) Put(url string, requestBody map[string]interface{}) (*http.Response, error) {
	httpReq, err := http.NewRequest(http.MethodPut, url, nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := eg.Session.Exec(httpReq, nil, requestBody)
	return httpResp, err
}

func (eg *EdgegridClient) Get(url string) (*http.Response, error) {
	httpReq, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	httpResp, err := eg.Session.Exec(httpReq, nil, nil)
	return httpResp, err
}

func (eg *EdgegridClient) Delete(url string) (*http.Response, error) {
	httpReq, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, err
	}

	httpResp, err := eg.Session.Exec(httpReq, nil, nil)
	return httpResp, err
}
