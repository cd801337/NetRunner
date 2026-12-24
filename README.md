# NetRunner
```
Netrunner v1.0.0 (multipurpose socket tool) ~by 0xcd80
listen:  netrunner -l PORT [-e]
connect: netrunner HOST PORT [-e]
-l PORT      Listen for connections
-e COMMAND   Execute commands
```
## Compile
### Linux 64bits
```
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o netrunner.elf netrunner.go
```
### Windows 64bits
```
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o netrunner.exe netrunner.go
```
