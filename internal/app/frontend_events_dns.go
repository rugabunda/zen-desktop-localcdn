package app

import "github.com/rugabunda/zen-desktop-localcdn/internal/dns/resolver"

const dnsStatusChannel = "dns:status"

func (e *frontendEvents) OnDNSStatus(status resolver.Status) {
	e.emit(dnsStatusChannel, status)
}
