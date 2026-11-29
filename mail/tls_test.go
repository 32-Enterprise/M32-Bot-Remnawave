package mail

import (
	"crypto/tls"
	"crypto/x509"
)

type tlsCfg struct{ pool *x509.CertPool }

func (c *tlsCfg) config() *tls.Config {
	return &tls.Config{RootCAs: c.pool, MinVersion: tls.VersionTLS12}
}
