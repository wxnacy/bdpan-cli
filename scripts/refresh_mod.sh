#!/bin/bash

# cd cmd/main && go build -o bdpan && mv bdpan $(go env GOPATH)/bin && cd --
# go build bdpan && mv bdpan $(go env GOPATH)/bin

go get github.com/wxnacy/go-tools@latest
go get github.com/wxnacy/go-tasker@latest
go get github.com/wxnacy/go-bdpan@latest
