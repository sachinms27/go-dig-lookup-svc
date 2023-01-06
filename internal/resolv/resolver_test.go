package resolv

import (
	"context"
	"github.com/miekg/dns"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/config"
	"os"
	"reflect"
	"testing"
)

func TestNewResolver(t *testing.T) {
	type args struct {
		envVars map[string]string
	}
	tests := []struct {
		name    string
		args    args
		want    *Resolver
		wantErr bool
	}{
		{
			name: "ValidEtcConf",
			args: args{
				envVars: map[string]string{
					"RESOLVER_CONF_FILE": "./test-resolv.conf",
				},
			},
			want: &Resolver{
				servers: []string{
					"8.8.8.8:53",
					"1.1.1.1:53",
				},
			},
		},
		{
			name: "ValidServerListFile",
			args: args{
				envVars: map[string]string{
					"RESOLVER_DOMAIN_NAMESERVER_FILES": "./test-apple.china.conf;./test-google.china.conf",
				},
			},
			want: &Resolver{
				servers: []string{
					"8.8.8.8:53",
					"1.1.1.1:53",
				},
			},
			wantErr: false,
		},
		{
			name: "InvalidEtcConf",
			args: args{
				envVars: map[string]string{
					"RESOLVER_CONF_FILE": "./dummy.conf",
				},
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		for k, v := range tt.args.envVars {
			_ = os.Setenv(k, v)
		}
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewResolver(context.Background(), config.Detect())
			if (err != nil) != tt.wantErr {
				t.Errorf("NewResolver() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(os.Getenv("RESOLVER_CONF_FILE")) > 0 && !reflect.DeepEqual(got.servers, tt.want.servers) {
				t.Errorf("NewResolver() got = %v, want %v", got, tt.want)
			}
			if !tt.wantErr && len(os.Getenv("RESOLVER_DOMAIN_NAMESERVER_FILES")) > 0 && len(got.domainServer.children) == 0 {
				t.Errorf("NewResolver() root tree path uninitialized")
			}
		})
		for k := range tt.args.envVars {
			_ = os.Unsetenv(k)
		}
	}
}

func TestResolver_Lookup(t *testing.T) {
	type args struct {
		net     ClientConnectionType
		domain  string
		recType uint16
	}
	tests := []struct {
		name        string
		envVars     map[string]string
		args        args
		wantMessage []dns.RR
		wantErr     bool
	}{
		{
			name: "ARecordValid",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE": "./test-resolv.conf",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "yahoo.com",
				recType: dns.TypeA,
			},
			wantErr: false,
		},
		{
			name: "AAAARecordValid",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE": "./test-resolv.conf",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "yahoo.com",
				recType: dns.TypeAAAA,
			},
			wantErr: false,
		},
		{
			name: "AnyRecordValid",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE": "./test-resolv.conf",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "adminui.netscalergateway.net",
				recType: dns.TypeANY,
			},
			wantErr: false,
		},
		{
			name: "CAARecordValid",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE": "./test-resolv.conf",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "yahoo.com",
				recType: dns.TypeCAA,
			},
			wantErr: false,
		},
		{
			name: "CNAMERecordValid",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE": "./test-resolv.conf",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "adminui.netscalergateway.net",
				recType: dns.TypeCNAME,
			},
			wantErr: false,
		},
		{
			name: "DNSKeyRecordValid",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE": "./test-resolv.conf",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "adminui.netscalergateway.net",
				recType: dns.TypeDNSKEY,
			},
			wantErr: false,
		},
		{
			name: "DSRecordValid",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE": "./test-resolv.conf",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "adminui.netscalergateway.net",
				recType: dns.TypeDS,
			},
			wantErr: false,
		},
		{
			name: "MXRecordValid",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE": "./test-resolv.conf",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "yahoo.com",
				recType: dns.TypeMX,
			},
			wantErr: false,
		},
		{
			name: "PTRRecordValid",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE": "./test-resolv.conf",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "adminui.netscalergateway.net",
				recType: dns.TypePTR,
			},
			wantErr: false,
		},
		{
			name: "SOARecordValid",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE": "./test-resolv.conf",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "yahoo.com",
				recType: dns.TypeSOA,
			},
			wantErr: false,
		},
		{
			name: "SRVRecordValid",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE": "./test-resolv.conf",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "adminui.netscalergateway.net",
				recType: dns.TypeSRV,
			},
			wantErr: false,
		}, {
			name: "TLSARecordValid",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE": "./test-resolv.conf",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "_443._tcp.mailbox.org",
				recType: dns.TypeTLSA,
			},
			wantErr: false,
		}, {
			name: "TXTRecordValid",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE": "./test-resolv.conf",
			},
			args: args{
				net:     ConnTypeTcp,
				domain:  "yahoo.com",
				recType: dns.TypeTXT,
			},
			wantErr: false,
		},
		{
			name: "EDNS0Lookup",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE":    "./test-resolv.conf",
				"RESOLVER_EDNS0_ENABLE": "true",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "adminui.netscalergateway.net",
				recType: dns.TypeANY,
			},
			wantErr: false,
		},
		{
			name: "LocalNameServer",
			envVars: map[string]string{
				"RESOLVER_CONF_FILE":               "./test-resolv.conf",
				"RESOLVER_DOMAIN_NAMESERVER_FILES": "./test-apple.china.conf;./test-google.china.conf",
			},
			args: args{
				net:     ConnTypeUdp,
				domain:  "cdn2.apple-mapkit.com",
				recType: dns.TypeANY,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		for k, v := range tt.envVars {
			_ = os.Setenv(k, v)
		}
		t.Run(tt.name, func(t *testing.T) {
			r, _ := NewResolver(context.Background(), config.Detect())
			m := new(dns.Msg)
			m.SetQuestion(dns.Fqdn(tt.args.domain), tt.args.recType)
			gotMessage, err := r.Lookup(context.Background(), tt.args.net, m)
			if (err != nil) != tt.wantErr {
				t.Errorf("Lookup() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && tt.args.recType != dns.TypeANY && len(gotMessage.Answer) <= 0 {
				t.Errorf("Lookup() gotMessage = %v, want atleast 1 A record answer", gotMessage.Answer)
			}
		})
		for k := range tt.envVars {
			_ = os.Unsetenv(k)
		}
	}
}
