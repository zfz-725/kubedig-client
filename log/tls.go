// SPDX-License-Identifier: Apache-2.0
// Copyright 2021 Authors of KubeDig

// Package log connects and observes telemetry from KubeDig
package log

import (
	"crypto/tls"
	"fmt"
	"time"

	"github.com/zfz-725/KubeDig/KubeDig/cert"
	"github.com/zfz-725/kubedig-client/k8s"
	"google.golang.org/grpc/credentials"
	"k8s.io/client-go/kubernetes"
)

func loadTLSCredentials(client kubernetes.Interface, o Options) (credentials.TransportCredentials, error) {
	var secret, namespace string
	var clientCertCfg cert.CertConfig
	if o.ReadCAFromSecret {
		secret, namespace = k8s.GetKubeDigCaSecret(client)
		if secret == "" || namespace == "" {
			return credentials.NewTLS(&tls.Config{MinVersion: tls.VersionTLS12}), fmt.Errorf("error getting kubedig ca secret")
		}
	}
	if o.TlsCertProvider == SelfCertProvider {
		// create certificate configurations
		clientCertCfg = cert.DefaultKubeDigClientConfig
		clientCertCfg.NotAfter = time.Now().AddDate(1, 0, 0) //valid for 1 year
	}
	tlsConfig := cert.TlsConfig{
		CertCfg:              clientCertCfg,
		ReadCACertFromSecret: o.ReadCAFromSecret,
		Secret:               secret,
		Namespace:            namespace,
		K8sClient:            client.(*kubernetes.Clientset),
		CertPath:             cert.GetClientCertPath(o.TlsCertPath),
		CertProvider:         o.TlsCertProvider,
		CACertPath:           cert.GetCACertPath(o.TlsCertPath),
	}
	creds, err := cert.NewTlsCredentialManager(&tlsConfig).CreateTlsClientCredentials()
	if err != nil {
		fmt.Println(err.Error())
	}
	return creds, err
}
