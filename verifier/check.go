package verifier

import (
	"context"
	"net"
	"time"
)

var cloudflareResolver = &net.Resolver{
	PreferGo: true,
	Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		d := net.Dialer{
			Timeout: time.Second * 5,
		}
		return d.DialContext(ctx, "udp", "1.1.1.1:53")
	},
}

func (d *DomainInfo) Check() {
	now := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	records, err := cloudflareResolver.LookupTXT(ctx, d.Domain)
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
