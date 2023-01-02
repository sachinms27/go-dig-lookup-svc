package cache

import (
	"crypto/md5"
	"fmt"
	"github.com/miekg/dns"
	"strconv"
)

type KeyNotFound struct {
	key string
}

func (e KeyNotFound) Error() string {
	return e.key + " " + "not found"
}

type KeyExpired struct {
	Key string
}

func (e KeyExpired) Error() string {
	return e.Key + " " + "expired"
}

type SerializerError struct {
	err error
}

func (e SerializerError) Error() string {
	return fmt.Sprintf("Serializer error: got %v", e.err)
}

type Question struct {
	qname  string
	qtype  string
	qclass string
}

func (q *Question) String() string {
	return q.qname + " " + q.qclass + " " + q.qtype
}

type Settings struct {
	Backend      Type
	Maxcount     int
	RemoteConfig *DbConf
}

func KeyGen(q dns.Question) string {
	h := md5.New()
	h.Write([]byte(q.String()))
	x := h.Sum(nil)
	key := fmt.Sprintf("%x", x)
	return key
}

type InMemorySettings struct {
	Size int
}

type DbConf struct {
	Host     string
	Port     int
	Password string
}

func (s DbConf) Addr() string {
	return s.Host + ":" + strconv.Itoa(s.Port)
}
