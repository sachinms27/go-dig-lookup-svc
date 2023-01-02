package resolv

import (
	"bufio"
	"context"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/config"
	logger "github.com/sachinms27/go-dig-lookup-svc/pkg/log"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"
)

type ClientConnectionType int

func (c ClientConnectionType) String() string {
	if c == ConnTypeTcp {
		return "tcp"
	}
	return "udp"
}

const (
	ConnTypeUdp ClientConnectionType = iota
	ConnTypeTcp
)

const (
	SettingResolverNameServerFiles     = "resolver.domain.nameserver.files"
	SettingResolverConfFile            = "resolver.conf.file"
	SettingResolverTimeout             = "resolver.default.timeout.seconds"
	SettingConcurrentRecursiveInterval = "resolver.concurrent.recursive.interval.milliseconds"
	SettingEnableEdns0                 = "resolver.edns0.enable"
)

func NewResolver(ctx context.Context, cfg config.Configuration) (*Resolver, error) {
	log := logger.FromContext(ctx)
	c := initResolverSettings(cfg)
	r := &Resolver{
		servers:      []string{},
		domainServer: newSuffixTreeRoot(),
		Config:       c,
	}

	if len(c.ServerListFile) > 0 {
		r.ReadServerListFile(c.ServerListFile)
	}

	if len(c.ResolvFile) > 0 {
		clientConfig, err := dns.ClientConfigFromFile(c.ResolvFile)
		if err != nil {
			log.Error("invalid resolv.conf file", logger.String("resolv-conf-file", c.ResolvFile), logger.Error(err))
			return nil, err
		}
		for _, server := range clientConfig.Servers {
			nameserver := net.JoinHostPort(server, clientConfig.Port)
			r.servers = append(r.servers, nameserver)
		}
	}

	return r, nil
}

func initResolverSettings(c config.Configuration) *Settings {
	timeout := config.GetSettingAsInt(c, SettingResolverTimeout, 5)
	interval := config.GetSettingAsInt(c, SettingConcurrentRecursiveInterval, 5)
	enableEdns := config.GetSettingAsBool(c, SettingEnableEdns0, false)
	serverListFile, _ := c.Setting(SettingResolverNameServerFiles, "")
	confFile, _ := c.Setting(SettingResolverConfFile, "/etc/resolv.conf")
	return &Settings{
		Timeout:        timeout,
		Interval:       interval,
		SetEDNS0:       enableEdns,
		ServerListFile: serverListFile,
		ResolvFile:     confFile,
	}
}

func (r *Resolver) parseServerListFile(buf *os.File) {
	scanner := bufio.NewScanner(buf)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		if !strings.HasPrefix(line, "server") {
			continue
		}

		sli := strings.Split(line, "=")
		if len(sli) != 2 {
			continue
		}

		line = strings.TrimSpace(sli[1])

		tokens := strings.Split(line, "/")
		switch len(tokens) {
		case 3:
			domain := tokens[1]
			ip := tokens[2]

			if !isDomain(domain) || !isIP(ip) {
				continue
			}
			r.domainServer.sInsert(strings.Split(domain, "."), ip)
		case 1:
			srvPort := strings.Split(line, "#")
			if len(srvPort) > 2 {
				continue
			}

			ip := ""
			if ip = srvPort[0]; !isIP(ip) {
				continue
			}

			port := "53"
			if len(srvPort) == 2 {
				if _, err := strconv.Atoi(srvPort[1]); err != nil {
					continue
				}
				port = srvPort[1]
			}
			r.servers = append(r.servers, net.JoinHostPort(ip, port))
		}
	}

}

func (r *Resolver) ReadServerListFile(path string) {
	files := strings.Split(path, ";")
	for _, file := range files {
		buf, err := os.Open(file)
		if err != nil {
			panic("Can't open " + file)
		}
		r.parseServerListFile(buf)
		_ = buf.Close()
	}
}

// Lookup will ask each nameserver in top-to-bottom fashion, starting a new request
// in every second, and return as early as possbile (have an answer).
// It returns an error if no request has succeeded.
func (r *Resolver) Lookup(ctx context.Context, net ClientConnectionType, req *dns.Msg) (message *dns.Msg, err error) {
	log := logger.FromContext(ctx)
	c := &dns.Client{
		Net:          net.String(),
		ReadTimeout:  r.Timeout(),
		WriteTimeout: r.Timeout(),
	}

	if net == ConnTypeUdp && r.Config.SetEDNS0 {
		req = req.SetEdns0(65535, true)
	}

	qname := req.Question[0].Name

	res := make(chan *RResp, 1)
	var wg sync.WaitGroup
	lookup := func(nameserver string) {
		defer wg.Done()
		r, rtt, err := c.Exchange(req, nameserver)
		if err != nil {
			log.Error("socket error", logger.String("domain", qname), logger.String("name-server", nameserver), logger.Error(err))
			return
		}
		// If SERVFAIL happen, should return immediately and try another upstream resolv.
		// However, other Error code like NXDOMAIN is an clear response stating
		// that it has been verified no such domain existas and ask other resolvers
		// would make no sense. See more about #20
		if r != nil && r.Rcode != dns.RcodeSuccess {
			log.Warn("failed to get a valid answer", logger.String("domain", qname), logger.String("name-server", nameserver))
			if r.Rcode == dns.RcodeServerFailure {
				return
			}
		}
		re := &RResp{r, nameserver, rtt}
		select {
		case res <- re:
		default:
		}
	}

	ticker := time.NewTicker(time.Duration(r.Config.Interval) * time.Millisecond)
	defer ticker.Stop()
	// Start lookup on each nameserver top-down, in every second
	nameservers := r.Nameservers(ctx, qname)
	for _, nameserver := range nameservers {
		wg.Add(1)
		go lookup(nameserver)
		// but exit early, if we have an answer
		select {
		case re := <-res:
			log.Debug("resolve success", logger.String("domain", UnFqdn(qname)), logger.String("name-server", re.nameserver), logger.Int64("rtt_mil_seconds", re.rtt.Milliseconds()))
			return re.msg, nil
		case <-ticker.C:
			continue
		}
	}
	// wait for all the namservers to finish
	wg.Wait()
	select {
	case re := <-res:
		log.Debug("resolv success", logger.String("domain", UnFqdn(qname)), logger.String("name-server", re.nameserver), logger.Int64("rtt_mil_seconds", re.rtt.Milliseconds()))
		return re.msg, nil
	default:
		return nil, Error{qname, net.String(), nameservers}
	}
}

// Namservers return the array of nameservers, with port number appended.
// '#' in the name is treated as port separator, as with dnsmasq.

func (r *Resolver) Nameservers(ctx context.Context, qname string) []string {
	log := logger.FromContext(ctx)
	queryKeys := strings.Split(qname, ".")
	queryKeys = queryKeys[:len(queryKeys)-1] // ignore last '.'

	var ns []string
	if v, found := r.domainServer.search(queryKeys); found {
		log.Debug("%s be found in domain server list, upstream: %v", logger.String("domain", qname), logger.String("upstream", v))
		server := v
		nameserver := net.JoinHostPort(server, "53")
		ns = append(ns, nameserver)
		//Ensure query the specific upstream nameserver in async Lookup() function.
		return ns
	}

	for _, nameserver := range r.servers {
		ns = append(ns, nameserver)
	}
	return ns
}

func (r *Resolver) Timeout() time.Duration {
	return time.Duration(r.Config.Timeout) * time.Second
}
