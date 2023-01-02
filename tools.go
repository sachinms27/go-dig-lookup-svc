//go:build tools
// +build tools

package main

import (
	_ "github.com/golang/mock/mockgen"
	_ "github.com/hoisie/redis"
	_ "github.com/kenshinx/godns"
	_ "github.com/miekg/dns"
	_ "github.com/smartystreets/goconvey/convey"
	_ "github.com/swaggo/swag/cmd/swag"
	_ "google.golang.org/grpc"
	_ "google.golang.org/protobuf/types/known/structpb"
	_ "google.golang.org/protobuf/types/known/wrapperspb"
)
