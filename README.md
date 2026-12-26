# NetRunner
```
Netrunner v1.1.0 (multipurpose socket tool) ~by 0xcd80
listen:  netrunner -l PORT [-e COMMAND] [-u]
connect: netrunner HOST PORT [-e COMMAND] [-u]
-l PORT      Listen for connections
-e COMMAND   Execute commands
-u           UDP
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
