package resolv

import (
	"fmt"
	"github.com/miekg/dns"
	"strings"
	"time"
)

type IpQueryType int

const (
	NotIPQuery IpQueryType = iota
	IpQueryV4
	IpQueryV6
)

type Error struct {
	qname, net  string
	nameservers []string
}

func (e Error) Error() string {
	errmsg := fmt.Sprintf("%s resolv failed on %s (%s)", e.qname, strings.Join(e.nameservers, "; "), e.net)
	return errmsg
}

type RResp struct {
	msg        *dns.Msg
	nameserver string
	rtt        time.Duration
}

type Resolver struct {
	servers      []string
	domainServer *suffixTreeNode
	Config       *Settings
}

type Settings struct {
	Timeout        int
	Interval       int
	SetEDNS0       bool
	ServerListFile string
	ResolvFile     string
}

type HostsSettings struct {
	Enable          bool
	HostsFile       string
	RedisEnable     bool
	RedisKey        string
	TTL             uint32
	RefreshInterval uint32
}
