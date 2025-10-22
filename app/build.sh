#!/bin/bash


#env GOOS=linux GOARCH=arm64 go build -o binaries/linux/arm64/inkypens-linux-arm64
env GOOS=linux GOARCH=amd64 go build -o binaries/linux/amd64/inkypens-linux-amd64
#env GOOS=windows GOARCH=amd64 go build -o binaries/windows/inkypens-windows-amd64.exe
#env GOOS=darwin GOARCH=arm64 go build -o binaries/darwin/arm64/inkypens-darwin-arm64
#env GOOS=darwin GOARCH=amd64 go build -o binaries/darwin/amd64/inkypens-darwin-amd64




