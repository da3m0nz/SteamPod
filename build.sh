set -e
go test main.go scan.go scan_test.go
node test.js
node verify.js
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H windowsgui" -o SteamPod.exe main.go scan.go
mkdir -p dist
makensis -V2 setup.nsi
