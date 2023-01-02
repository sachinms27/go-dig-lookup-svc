package main

import (
	"context"
	pb "github.com/sachinms27/go-dig-lookup-svc/pkg/types"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
)

func main() {
	var dialOptions []grpc.DialOption
	cred := grpc.WithTransportCredentials(insecure.NewCredentials())
	dialOptions = append(dialOptions, cred)
	conn, err := grpc.Dial("localhost:5001", dialOptions...)
	if err != nil {
		log.Panicln(err)
	}

	client := pb.NewDnsServiceClient(conn)
	resp, err := client.Lookup(context.Background(), &pb.DnsRequest{
		DomainName: "yahoo.com",
		Type:       pb.RECORDTYPE_CNAME,
	})
	if err != nil {
		log.Println(err.Error())
		return
	}
	log.Println(resp.RawResponse)
}
