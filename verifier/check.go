package verifier

import (
	"context"
	"net"
	"os"
	"time"
)

var dnsResolver = &net.Resolver{
	PreferGo: true,
	Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		d := net.Dialer{
			Timeout: time.Second * 5,
		}
		return d.DialContext(ctx, "udp", os.Getenv("DNS_SERVER_ADDRESS"))
	},
}

func (d *DomainInfo) Check() {
	now := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	records, err := dnsResolver.LookupTXT(ctx, d.Domain)
	if err != nil {
		d.Status = StatusFailed
		d.LastCheckedAt = &now
		return
	}

	verified := false
	for _, record := range records {
		if record == d.Token {
			verified = true
			break
		}
	}

	if verified {
		d.Status = StatusVerified
	} else {
		d.Status = StatusFailed
	}
	d.LastCheckedAt = &now
}
