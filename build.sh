set -e
go test main.go scan.go engines.go ollama.go hardware.go scan_test.go engines_test.go ollama_test.go hardware_test.go
node test.js
node verify.js
node test_frost.js
node test_bench.js
node test_groups.js
node test_memory.js
node test_editor.js
node test_dialogues.js
[ -f engine/python.exe ] || python3 prepare.py
[ -f engine/repak.exe ] || python3 resources.py
python3 -B test_frost.py
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w -H windowsgui" -o SteamPod.exe main.go scan.go engines.go ollama.go hardware.go
mkdir -p dist
makensis -V2 setup.nsi
