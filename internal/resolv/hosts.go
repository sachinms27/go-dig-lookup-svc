package resolv

import (
	"bufio"
	"context"
	"github.com/sachinms27/go-dig-lookup-svc/internal/cache"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/config"
	logger "github.com/sachinms27/go-dig-lookup-svc/pkg/log"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/hoisie/redis"
)

const (
	SettingHostFileEnable      = "hosts.file.enable"
	SettingHostFileName        = "hosts.file.name"
	SettingHostFileRedisEnable = "hosts.redis.enable"
	SettingHostFileRedisKey    = "hosts.redis.key"
	SettingHostTTLSeconds      = "hosts.ttl.seconds"
	SettingHostRefreshSeconds  = "hosts.refresh.interval.seconds"
)

type Hosts struct {
	fileHosts       *FileHosts
	redisHosts      *RedisHosts
	refreshInterval time.Duration
	Settings        HostsSettings
}

func NewHosts(ctx context.Context, cfg config.Configuration, db *cache.DbConf) *Hosts {
	hs := initHostFileSettings(cfg)
	if !hs.Enable {
		return nil
	}
	fileHosts := &FileHosts{
		file:  hs.HostsFile,
		hosts: make(map[string]string),
	}

	var redisHosts *RedisHosts
	if hs.RedisEnable {
		rc := &redis.Client{Addr: db.Addr(), Db: 0, Password: db.Password}
		redisHosts = &RedisHosts{
			redis: rc,
			key:   hs.RedisKey,
			hosts: make(map[string]string),
		}
	}

	hosts := &Hosts{
		fileHosts,
		redisHosts,
		time.Second * time.Duration(hs.RefreshInterval),
		hs,
	}
	hosts.refresh(ctx)
	return hosts
}

func initHostFileSettings(cfg config.Configuration) HostsSettings {
	enable := config.GetValueAsBool(cfg, SettingHostFileEnable, false)
	file, _ := cfg.Setting(SettingHostFileName, "/etc/hosts")
	enableRedis := config.GetSettingAsBool(cfg, SettingHostFileRedisEnable, false)
	redisKey, _ := cfg.Setting(SettingHostFileRedisKey, "go-dig:hosts")
	ttl := config.GetSettingAsInt(cfg, SettingHostTTLSeconds, 600)
	refreshInterval := config.GetSettingAsInt(cfg, SettingHostRefreshSeconds, 5)
	return HostsSettings{
		Enable:          enable,
		HostsFile:       file,
		RedisEnable:     enableRedis,
		RedisKey:        redisKey,
		TTL:             uint32(ttl),
		RefreshInterval: uint32(refreshInterval),
	}
}

// Get Match local /etc/hosts file first, remote redis records second
func (h *Hosts) Get(domain string, family IpQueryType) ([]net.IP, bool) {

	var sips []string
	var ip net.IP
	var ips []net.IP

	sips, ok := h.fileHosts.Get(domain)
	if !ok {
		if h.redisHosts != nil {
			sips, ok = h.redisHosts.Get(domain)
		}
	}

	if sips == nil {
		return nil, false
	}

	for _, sip := range sips {
		switch family {
		case IpQueryV4:
			ip = net.ParseIP(sip).To4()
		case IpQueryV6:
			ip = net.ParseIP(sip).To16()
		default:
			continue
		}
		if ip != nil {
			ips = append(ips, ip)
		}
	}

	return ips, ips != nil
}

/*
Update hosts records from /etc/hosts file and redis per minute
*/
func (h *Hosts) refresh(ctx context.Context) {
	ticker := time.NewTicker(h.refreshInterval)
	go func() {
		for {
			h.fileHosts.Refresh(ctx)
			if h.redisHosts != nil {
				h.redisHosts.Refresh(ctx)
			}
			<-ticker.C
		}
	}()
}

type RedisHosts struct {
	redis *redis.Client
	key   string
	hosts map[string]string
	mu    sync.RWMutex
}

func (r *RedisHosts) Get(domain string) ([]string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	domain = strings.ToLower(domain)
	ip, ok := r.hosts[domain]
	if ok {
		return strings.Split(ip, ","), true
	}

	for host, ip := range r.hosts {
		if strings.HasPrefix(host, "*.") {
			if strings.HasSuffix(domain, strings.TrimPrefix(host, "*")) {
				return strings.Split(ip, ","), true
			}
		}
	}
	return nil, false
}

func (r *RedisHosts) Set(domain, ip string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.redis.Hset(r.key, strings.ToLower(domain), []byte(ip))
}

func (r *RedisHosts) Refresh(ctx context.Context) {
	log := logger.FromContext(ctx)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clear()
	err := r.redis.Hgetall(r.key, r.hosts)
	if err != nil {
		log.Error("Update hosts records from redis failed", logger.Error(err))
	} else {
		log.Debug("Update hosts records from redis")
	}
}

func (r *RedisHosts) clear() {
	r.hosts = make(map[string]string)
}

type FileHosts struct {
	file  string
	hosts map[string]string
	mu    sync.RWMutex
}

func (f *FileHosts) Get(domain string) ([]string, bool) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	domain = strings.ToLower(domain)
	ip, ok := f.hosts[domain]
	if ok {
		return []string{ip}, true
	}

	for host, ip := range f.hosts {
		if strings.HasPrefix(host, "*.") {
			if strings.HasSuffix(domain, strings.TrimPrefix(host, "*")) {
				return []string{ip}, true
			}
		}
	}

	return nil, false
}

func (f *FileHosts) Refresh(ctx context.Context) {
	log := logger.FromContext(ctx)
	buf, err := os.Open(f.file)
	if err != nil {
		log.Error("Update hosts records from file failed %s", logger.Error(err))
		return
	}
	defer func(buf *os.File) {
		_ = buf.Close()
	}(buf)

	f.mu.Lock()
	defer f.mu.Unlock()

	f.clear()

	scanner := bufio.NewScanner(buf)
	for scanner.Scan() {

		line := scanner.Text()
		line = strings.TrimSpace(line)
		line = strings.Replace(line, "\t", " ", -1)

		if strings.HasPrefix(line, "#") || line == "" {
			continue
		}

		sli := strings.Split(line, " ")

		if len(sli) < 2 {
			continue
		}

		ip := sli[0]
		if !isIP(ip) {
			continue
		}

		// Would have multiple columns of domain in line.
		// Such as "127.0.0.1  localhost localhost.domain" on linux.
		// The domains may not strict standard, like "local" so don't check with f.isDomain(domain).
		for i := 1; i <= len(sli)-1; i++ {
			domain := strings.TrimSpace(sli[i])
			if domain == "" {
				continue
			}

			f.hosts[strings.ToLower(domain)] = ip
		}
	}
	log.Debug("update hosts records. from %s, total %d records.", logger.String("file", f.file), logger.Int("total records", len(f.hosts)))
}

func (f *FileHosts) clear() {
	f.hosts = make(map[string]string)
}
