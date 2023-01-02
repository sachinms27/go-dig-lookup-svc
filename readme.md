## Lookup Service

This repository contains all the source code files that form the Lookup Service component in the project [go-dig](https://github.com/sachinms27/go-dig).

The lookup service implements a full DNS recursive resolver written in Go. Below are the objectives of this microservice:

* Expose gRPC endpoint to allow users to perform non-authoritative DNS lookup/dig.
* Implement a recursive resolver with the help of [miekg/dns](https://github.com/miekg/dns) package.  
* Implements a configurable in-memory/redis caching layer to cache DNS answers.
* Serve requests directly from the cache if TTL is not expired by auto-adjusting the remaining TTL. 
* Cached DNS answers auto-expire as per the DNS record TTL.
* Support for widely popular DNS Record Types such as A, AAAA, CNAME etc. Refer the [protobuf](./pkg/types/dns.proto) file for all supported types.
* DNS lookups are performed via the [lookup-service](https://github.com/sachinms27/lookup-svc) component in the project [go-dig](https://github.com/sachinms27/go-dig).
* Follow clean architecture REST Api implementation by implementing dependency injection for all packages across the source code as needed.
* Structured logging using [zap](https://github.com/uber-go/zap)
* App settings exposed via the [settings.json](./settings.json) file.

### Run

Follow instructions on the [README](https://github.com/sachinms27/go-dig) page of the go-dig project to run the go-workspace end-to-end. 
