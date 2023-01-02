package cache

import (
	"errors"
	"github.com/hoisie/redis"
	"github.com/miekg/dns"
)

func NewRedisCache(rs *DbConf) (*RedisCache, error) {
	if rs == nil {
		return nil, errors.New("redis DB settings is empty")
	}
	rc := &redis.Client{Addr: rs.Addr(), Db: 0, Password: rs.Password}
	return &RedisCache{
		Backend: rc,
	}, nil
}

type RedisCache struct {
	Backend  *redis.Client
	settings *Settings
}

func (r *RedisCache) Get(key string) (*dns.Msg, error) {
	var msg dns.Msg
	item, err := r.Backend.Get(key)
	if err != nil {
		err = KeyNotFound{key}
		return nil, err
	}
	err = msg.Unpack(item)
	if err != nil {
		err = SerializerError{err}
		return nil, err
	}
	//update remaining TTL in DNS records
	for _, answer := range msg.Answer {
		ttl, _ := r.Backend.Ttl(key)
		answer.Header().Ttl = uint32(ttl)
	}
	return &msg, err
}

func (r *RedisCache) Set(key string, msg *dns.Msg) error {
	val, err := msg.Pack()
	if err != nil {
		err = SerializerError{err}
	}
	return r.Backend.Setex(key, int64(msg.Answer[0].Header().Ttl), val)
}

func (r *RedisCache) Exists(key string) bool {
	_, err := r.Backend.Get(key)
	if err != nil {
		return true
	}
	return false
}

func (r *RedisCache) Remove(key string) error {
	_, err := r.Backend.Del(key)
	return err
}

func (r *RedisCache) GetCacheType() string {
	return "redis"
}
