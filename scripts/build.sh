#!/bin/bash
export GO111MODULE=on GOPRIVATE=*.kingsoft.net GONOSUMDB=*.kingsoft.net GOPROXY=http://mirrors.wps.cn/go/ GOSUMDB=off CGO_ENABLED=0

go build -trimpath -mod=mod -v -o user-service/user-service log_trace_demo/user-service
go build -trimpath -mod=mod -v -o product-service/product-service log_trace_demo/product-service
go build -trimpath -mod=mod -v -o order-service/order-service log_trace_demo/order-service
go mod tidy
