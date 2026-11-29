package pcloud_v2

import (
	"fmt"
	"strings"

	"github.com/alist-org/alist/v3/drivers/base"
	"github.com/go-resty/resty/v2"
)

const (
	apiServerUS = "https://api.pcloud.com/getapiserver"
	apiServerEU = "https://eapi.pcloud.com/getapiserver"

	pcloudOrigin  = "https://my.pcloud.com"
	pcloudReferer = "https://my.pcloud.com/"
)

func apiServerURL(region string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(region)) {
	case APIRegionUS, "":
		return apiServerUS, nil
	case APIRegionEU:
		return apiServerEU, nil
	default:
		return "", fmt.Errorf("invalid api_region %q: only us and eu are supported", region)
	}
}

func (d *PCloudV2) discoverAPIHost() (string, error) {
	endpoint, err := apiServerURL(d.APIRegion)
	if err != nil {
		return "", err
	}

	var resp APIServerResp
	_, err = base.RestyClient.R().
		SetHeader("Accept", "application/json").
		SetHeader("Origin", pcloudOrigin).
		SetHeader("Referer", pcloudReferer).
		SetHeader("User-Agent", d.userAgent()).
		SetResult(&resp).
		Get(endpoint)
	if err != nil {
		return "", fmt.Errorf("failed to discover pCloud API server: %w", err)
	}
	if err := resp.Err(); err != nil {
		return "", err
	}

	for _, host := range resp.API {
		host = strings.TrimSpace(host)
		if host != "" {
			return host, nil
		}
	}
	return "", fmt.Errorf("pCloud getapiserver returned no api host")
}

func (d *PCloudV2) userAgent() string {
	if strings.TrimSpace(d.UserAgent) != "" {
		return d.UserAgent
	}
	return DefaultUserAgent
}

func (d *PCloudV2) apiURL(endpoint string) string {
	return "https://" + d.apiHost + endpoint
}

func (d *PCloudV2) newRequest() *resty.Request {
	return base.RestyClient.R().
		SetQueryParam("auth", d.AuthCode).
		SetHeader("Accept", "application/json").
		SetHeader("Origin", pcloudOrigin).
		SetHeader("Referer", pcloudReferer).
		SetHeader("User-Agent", d.userAgent())
}
