package resolv

import (
	"github.com/miekg/dns"
	"net"
	"regexp"
	"strings"
)

func isDomain(domain string) bool {
	if isIP(domain) {
		return false
	}
	match, _ := regexp.MatchString(`^([a-zA-Z0-9*]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,6}$`, domain)
	return match
}

func isIP(ip string) bool {
	return net.ParseIP(ip) != nil
}

func UnFqdn(s string) string {
	if dns.IsFqdn(s) {
		return s[:len(s)-1]
	}
	return s
}

func IsIPQuery(q dns.Question) IpQueryType {
	if q.Qclass != dns.ClassINET {
		return NotIPQuery
	}

	switch q.Qtype {
	case dns.TypeA:
		return IpQueryV4
	case dns.TypeAAAA:
		return IpQueryV6
	default:
		return NotIPQuery
	}
}

func FlagsFromMsgHeader(m dns.MsgHdr) string {
	var s string
	if m.Response {
		s += " QR"
	}
	if m.Authoritative {
		//ignore authoritative flag until we support Zone files
	}
	if m.Truncated {
		s += " TC"
	}
	if m.RecursionDesired {
		s += " RD"
	}
	if m.RecursionAvailable {
		s += " RA"
	}
	if m.Zero { // Hmm
		s += " Z"
	}
	if m.AuthenticatedData {
		s += " AD"
	}
	if m.CheckingDisabled {
		s += " CD"
	}

	return strings.TrimSpace(s)
}
