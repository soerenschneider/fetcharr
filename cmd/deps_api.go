package main

import (
	"github.com/soerenschneider/fetcharr/internal/apiserver"
	"github.com/soerenschneider/fetcharr/internal/config"
	"github.com/soerenschneider/fetcharr/internal/history"
)

// buildApiServer returns nil if the api is not configured.
func buildApiServer(conf *config.Config, historyReader history.Reader) (*apiserver.Server, error) {
	if len(conf.Api.Address) == 0 {
		return nil, nil
	}

	var opts []apiserver.ServerOpts

	if len(conf.Api.Secret) > 0 {
		opts = append(opts, apiserver.WithSecret(conf.Api.Secret))
	}

	if historyReader != nil {
		opts = append(opts, apiserver.WithHistory(historyReader))
	}

	if len(conf.Api.BaseUrl) > 0 {
		opts = append(opts, apiserver.WithBaseUrl(conf.Api.BaseUrl))
	}

	if len(conf.Api.TrustedProxies) > 0 {
		opts = append(opts, apiserver.WithTrustedProxies(conf.Api.TrustedProxies))
	}

	if len(conf.Api.TlsCertFile) > 0 && len(conf.Api.TlsKeyFile) > 0 {
		opts = append(opts, apiserver.WithTLS(conf.Api.TlsCertFile, conf.Api.TlsKeyFile))
	}

	return apiserver.New(conf.Api.Address, opts...)
}
