package app

import (
	"context"
	"errors"
	"github.com/miekg/dns"
	"github.com/sachinms27/go-dig-lookup-svc/internal/cache"
	"github.com/sachinms27/go-dig-lookup-svc/internal/resolv"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/log"
	pb "github.com/sachinms27/go-dig-lookup-svc/pkg/types"
	"google.golang.org/protobuf/types/known/structpb"
	"net"
)

const (
	_IP4Query = 1
	_IP6Query = 2
)

func (s *DNSServer) Lookup(ctx context.Context, req *pb.DnsRequest) (*pb.DnsResponse, error) {
	ctx = log.NewContext(ctx, s.logger)
	logger := log.FromContext(ctx)
	logger.Info("new DNS lookup query", log.String("domain", req.DomainName), log.String("type", req.Type.String()))

	if len(req.DomainName) == 0 {
		err := "invalid request. domain name cannot be empty"
		logger.Error(err)
		return nil, errors.New(err)
	}

	if req.Type == pb.RECORDTYPE_UNSPECIFIED {
		err := "invalid request. record type is unspecified empty"
		logger.Error(err)
		return nil, errors.New(err)
	}

	r := new(dns.Msg)
	r.SetQuestion(dns.Fqdn(req.DomainName), constructDnsQtype(req.Type))
	q := r.Question[0]
	ipQuery := resolv.IsIPQuery(q)

	// Query hosts
	if s.hosts != nil && ipQuery > 0 {
		logger.Info("looking for records in hosts file", log.String("query name", q.Name))
		if ips, ok := s.hosts.Get(resolv.UnFqdn(req.DomainName), ipQuery); ok {
			return s.getRecordFromHostsFile(ctx, r, ipQuery, ips)
		} else {
			logger.Info("didn't find record in hosts file", log.String("query name", q.Name))
		}
	}

	// Query cache
	key := cache.KeyGen(q)
	logger.Info("looking for records in cache", log.String("query name", q.Name), log.String("key", key), log.String("cache-type", s.cache.GetCacheType()))
	msg, err := s.cache.Get(key)
	if err != nil {
		if _, ok := err.(cache.KeyNotFound); ok {
			logger.Info("didn't find record in cache", log.String("query name", q.Name), log.String("key", key))
		} else {
			logger.Error("error accessing cache", log.String("query name", q.Name), log.String("key", key), log.Error(err))
		}
	} else {
		logger.Info("found record in cache", log.String("domain", q.Name), log.String("answer", msg.String()))
		return constructGrpcResponse(msg)
	}

	logger.Info("initiate recursive DNS lookup", log.String("query name", q.Name), log.String("connection type", "udp"))
	msg, err = s.resolver.Lookup(ctx, resolv.ConnTypeUdp, r)
	if err != nil {
		logger.Error("lookup failed", log.String("query name", q.Name), log.String("connection type", "udp"), log.Error(err))
		return nil, err
	}
	if msg.Truncated {
		logger.Info("dns over udp - message truncated; size limit exceeded", log.String("query name", q.Name), log.String("connection type", "udp"), log.Bool("EDNS0 setting", s.resolver.Config.SetEDNS0))
		if s.resolver.Config.SetEDNS0 == false {
			logger.Info("retry lookup over tcp", log.String("query name", q.Name), log.String("connection type", "tcp"), log.Bool("EDNS0 setting", s.resolver.Config.SetEDNS0))
			msg, err = s.resolver.Lookup(ctx, resolv.ConnTypeTcp, r)
			if err != nil {
				logger.Error("lookup failed", log.String("query name", q.Name), log.String("connection type", "tcp"), log.Error(err))
				return nil, err
			}
		}
	}

	resp, err := constructGrpcResponse(msg)
	if err != nil {
		logger.Error("failed to construct DNS response from cache", log.String("query name", q.Name), log.String("key", key), log.Error(err))
		return nil, err
	}

	logger.Debug("query resolved successfully", log.String("domain", q.Name), log.String("answer", msg.String()), log.Int("answer-length", len(msg.Answer)))
	if len(msg.Answer) > 0 && req.Type != pb.RECORDTYPE_ANY {
		logger.Info("insert result in cache", log.String("domain", q.Name), log.String("query type", req.Type.String()), log.String("cache-type", s.cache.GetCacheType()))

		if err = s.cache.Set(key, msg); err != nil {
			logger.Error("failed to cache DNS response in cache", log.String("query name", q.Name), log.String("key", key), log.String("cache-type", s.cache.GetCacheType()), log.Error(err))
		}
	}
	return resp, nil
}

func (s *DNSServer) getRecordFromHostsFile(ctx context.Context, reply *dns.Msg, ipQuery resolv.IpQueryType, ips []net.IP) (*pb.DnsResponse, error) {
	logger := log.FromContext(ctx)
	m := new(dns.Msg)
	m.SetReply(reply)
	q := reply.Question[0]

	switch ipQuery {
	case _IP4Query:
		rrHeader := dns.RR_Header{
			Name:   q.Name,
			Rrtype: dns.TypeA,
			Class:  dns.ClassINET,
			Ttl:    s.hosts.Settings.TTL,
		}
		for _, ip := range ips {
			a := &dns.A{Hdr: rrHeader, A: ip}
			m.Answer = append(m.Answer, a)
		}
	case _IP6Query:
		rrHeader := dns.RR_Header{
			Name:   q.Name,
			Rrtype: dns.TypeAAAA,
			Class:  dns.ClassINET,
			Ttl:    s.hosts.Settings.TTL,
		}
		for _, ip := range ips {
			aaaa := &dns.AAAA{Hdr: rrHeader, AAAA: ip}
			m.Answer = append(m.Answer, aaaa)
		}
	}
	res, err := constructGrpcResponse(m)
	if err != nil {
		logger.Error("error parsing response", log.Error(err))
		return nil, err
	}
	logger.Debug("found record in hosts file", log.String("domain", q.Name), log.String("answer", res.String()))
	return res, nil
}

func constructDnsQtype(rpcType pb.RECORDTYPE) uint16 {
	switch rpcType {
	case pb.RECORDTYPE_A:
		return dns.TypeA
	case pb.RECORDTYPE_AAAA:
		return dns.TypeAAAA
	case pb.RECORDTYPE_ANY:
		return dns.TypeANY
	case pb.RECORDTYPE_CAA:
		return dns.TypeCAA
	case pb.RECORDTYPE_CNAME:
		return dns.TypeCNAME
	case pb.RECORDTYPE_DNSKEY:
		return dns.TypeDNSKEY
	case pb.RECORDTYPE_DS:
		return dns.TypeDS
	case pb.RECORDTYPE_MX:
		return dns.TypeMX
	case pb.RECORDTYPE_NS:
		return dns.TypeNS
	case pb.RECORDTYPE_PTR:
		return dns.TypePTR
	case pb.RECORDTYPE_SOA:
		return dns.TypeSOA
	case pb.RECORDTYPE_SRV:
		return dns.TypeSRV
	case pb.RECORDTYPE_TLSA:
		return dns.TypeTLSA
	case pb.RECORDTYPE_TSIG:
		return dns.TypeTSIG
	case pb.RECORDTYPE_TXT:
		return dns.TypeTXT
	}
	return dns.TypeNone
}

func constructGrpcResponse(msg *dns.Msg) (*pb.DnsResponse, error) {
	answer, err := constructGrpcResponseAnswers(msg.Answer)
	if err != nil {
		return nil, err
	}
	return &pb.DnsResponse{
		RawResponse: msg.String(),
		Id:          uint32(msg.Id),
		Opcode:      dns.OpcodeToString[msg.Opcode],
		Rcode:       dns.RcodeToString[msg.Rcode],
		IsUpdate:    resolv.FlagsFromMsgHeader(msg.MsgHdr),
		Questions:   constructGrpcResponseQuestions(msg.Question),
		Answers:     answer,
	}, nil
}

func constructGrpcResponseQuestions(q []dns.Question) []*pb.DnsQuestion {
	var res []*pb.DnsQuestion
	for _, question := range q {
		res = append(res, &pb.DnsQuestion{
			Name:  question.Name,
			Type:  dns.Type(question.Qtype).String(),
			Class: dns.Type(question.Qclass).String(),
		})
	}
	return res
}

func constructGrpcResponseAnswers(a []dns.RR) ([]*pb.DnsAnswer, error) {
	var res []*pb.DnsAnswer
	for _, answer := range a {
		data, err := constructGrpcResponseAnswerData(answer)
		if err != nil {
			return nil, err
		}
		res = append(res, &pb.DnsAnswer{
			Type: dns.Type(answer.Header().Rrtype).String(),
			Ttl:  answer.Header().Ttl,
			Data: data,
		})
	}

	return res, nil
}

func constructGrpcResponseAnswerData(answer dns.RR) (*structpb.Struct, error) {
	var res *structpb.Struct
	var err error
	switch answer.(type) {
	case *dns.A:
		res, err = structpb.NewStruct(map[string]interface{}{
			"Ip": answer.(*dns.A).A.String(),
		})
	case *dns.AAAA:
		res, err = structpb.NewStruct(map[string]interface{}{
			"Ip": answer.(*dns.AAAA).AAAA.String(),
		})
	case *dns.CAA:
		res, err = structpb.NewStruct(map[string]interface{}{
			"Flag":  uint(answer.(*dns.CAA).Flag),
			"Tag":   answer.(*dns.CAA).Tag,
			"Value": answer.(*dns.CAA).Value,
		})
	case *dns.CNAME:
		res, err = structpb.NewStruct(map[string]interface{}{
			"Target": answer.(*dns.CNAME).Target,
		})
	case *dns.DNSKEY:
		res, err = structpb.NewStruct(map[string]interface{}{
			"Flags":     uint(answer.(*dns.DNSKEY).Flags),
			"Protocol":  uint(answer.(*dns.DNSKEY).Protocol),
			"Algorithm": uint(answer.(*dns.DNSKEY).Algorithm),
		})
	case *dns.DS:
		res, err = structpb.NewStruct(map[string]interface{}{
			"KeyTag":     uint(answer.(*dns.DS).KeyTag),
			"Algorithm":  uint(answer.(*dns.DS).Algorithm),
			"DigestType": uint(answer.(*dns.DS).DigestType),
			"Digest":     answer.(*dns.DS).Digest,
		})
	case *dns.MX:
		res, err = structpb.NewStruct(map[string]interface{}{
			"Preference": uint(answer.(*dns.MX).Preference),
			"Mx":         answer.(*dns.MX).Mx,
		})
	case *dns.NS:
		res, err = structpb.NewStruct(map[string]interface{}{
			"Ip": answer.(*dns.NS).Ns,
		})
	case *dns.PTR:
		res, err = structpb.NewStruct(map[string]interface{}{
			"Ip": answer.(*dns.PTR).Ptr,
		})
	case *dns.SOA:
		res, err = structpb.NewStruct(map[string]interface{}{
			"Ns":      answer.(*dns.SOA).Ns,
			"Mbox":    answer.(*dns.SOA).Mbox,
			"Serial":  uint(answer.(*dns.SOA).Serial),
			"Refresh": uint(answer.(*dns.SOA).Refresh),
			"Retry":   uint(answer.(*dns.SOA).Retry),
			"Expire":  uint(answer.(*dns.SOA).Expire),
			"Minttl":  uint(answer.(*dns.SOA).Minttl),
		})
	case *dns.SRV:
		res, err = structpb.NewStruct(map[string]interface{}{
			"Priority": uint(answer.(*dns.SRV).Priority),
			"Weight":   uint(answer.(*dns.SRV).Weight),
			"Port":     uint(answer.(*dns.SRV).Port),
			"Target":   answer.(*dns.SRV).Target,
		})
	case *dns.TLSA:
		res, err = structpb.NewStruct(map[string]interface{}{
			"Usage":        uint(answer.(*dns.TLSA).Usage),
			"Selector":     uint(answer.(*dns.TLSA).Selector),
			"MatchingType": uint(answer.(*dns.TLSA).MatchingType),
			"Certificate":  answer.(*dns.TLSA).Certificate,
		})
	case *dns.TSIG:
		res, err = structpb.NewStruct(map[string]interface{}{
			"Algorithm":  answer.(*dns.TSIG).Algorithm,
			"TimeSigned": uint(answer.(*dns.TSIG).TimeSigned),
			"Fudge":      uint(answer.(*dns.TSIG).Fudge),
			"MACSize":    uint(answer.(*dns.TSIG).MACSize),
			"MAC":        answer.(*dns.TSIG).MAC,
			"OrigId":     uint(answer.(*dns.TSIG).OrigId),
			"Error":      uint(answer.(*dns.TSIG).Error),
			"OtherLen":   uint(answer.(*dns.TSIG).OtherLen),
			"OtherData":  answer.(*dns.TSIG).OtherData,
		})
	case *dns.TXT:
		//var txtRecs []interface{}
		//for _, rec := range answer.(*dns.TXT).Txt {
		//	txtRecs = append(txtRecs, rec)
		//}
		//var list *structpb.ListValue
		//list, err = structpb.NewList(txtRecs)
		//if err != nil {
		//	res, err = structpb.NewStruct(map[string]interface{}{
		//		"Txt": list,
		//	})
		//}
		res, err = structpb.NewStruct(map[string]interface{}{
			"Txt": answer.(*dns.TXT).Txt[0],
		})
	}
	return res, err
}
