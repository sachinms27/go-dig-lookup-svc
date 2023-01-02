package cache

import (
	"errors"
	"fmt"
	"github.com/miekg/dns"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/config"
)

type Type int

func (c Type) String() string {
	switch c {
	case TypeRedis:
		return "redis"
	case TypeInMemory:
		return "in-memory"
	}
	return "UNKNOWN"
}

const (
	TypeInMemory = iota
	TypeRedis
)

const (
	SettingInMemoryCacheSize = "cache.memory.size"
	SettingCacheBackend      = "cache.backend.type"
	SettingRedisHost         = "cache.redis.host"
	SettingRedisPort         = "cache.redis.port"
	SettingRedisPassword     = "cache.redis.password"
)

type Client interface {
	Get(key string) (msg *dns.Msg, err error)
	Set(key string, msg *dns.Msg) error
	Exists(key string) bool
	GetCacheType() string
}

func NewClient(c config.Configuration, db *DbConf) (Client, error) {
	cs, err := initCacheSettings(c, db)
	if err != nil {
		return nil, err
	}
	switch cs.Backend {
	case TypeInMemory:
		return NewInMemoryCache(cs.Maxcount), nil
	case TypeRedis:
		return NewRedisCache(cs.RemoteConfig)
	}
	return nil, errors.New(fmt.Sprintf("Invalid cache backend %s", cs.Backend))
}

func initCacheSettings(c config.Configuration, db *DbConf) (*Settings, error) {
	maxSize := config.GetSettingAsInt(c, SettingInMemoryCacheSize, 1e4)
	backend := getCacheType(c)

	s := &Settings{
		Backend:  backend,
		Maxcount: maxSize,
	}

	if backend == TypeRedis {
		s.RemoteConfig = db
	}
	return s, nil
}

func getCacheType(c config.Configuration) Type {
	b, _ := c.Setting(SettingCacheBackend, "")
	switch b {
	case "redis":
		return TypeRedis
	default:
		return TypeInMemory
	}
}

func InitDbConf(c config.Configuration) (*DbConf, error) {
	redisHost, _ := c.Setting(SettingRedisHost, "localhost")
	redisPort := config.GetValueAsInt(c, SettingRedisPort, 6379)
	redisPassword, ok := c.Secret(SettingRedisPassword)
	if !ok {
		return nil, errors.New("redis password empty")
	}
	return &DbConf{
		Host:     redisHost,
		Port:     redisPort,
		Password: redisPassword,
	}, nil
}
