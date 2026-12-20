package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type graphics struct {
	Name string
	MiB  int
}
type hardware struct {
	RAM       int
	GPU       graphics
	Suggested string
}

func recommend(ram, vram int) string {
	switch {
	case ram >= 16 && vram >= 7900:
		return "qwen3:8b"
	case ram >= 12 && vram >= 3900 || ram >= 16:
		return "qwen3:4b-instruct"
	default:
		return "qwen3:1.7b"
	}
}

// Win32_VideoController.AdapterRAM is a DWORD, so prefer the driver's
// 64-bit value and NVIDIA's physical-memory query when available.
const detectScript = `
[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
$ram=[math]::Round((Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory / 1GB)
$adapters=@(Get-CimInstance Win32_VideoController | Where-Object {$_.ConfigManagerErrorCode -eq 0} | ForEach-Object {
 $v = [double]$_.AdapterRAM
 $key = (Get-ItemProperty -LiteralPath ("HKLM:\SYSTEM\CurrentControlSet\Enum\"+$_.PNPDeviceID) -ErrorAction SilentlyContinue).Driver
 if($key){
 $n=(Get-ItemProperty -LiteralPath ("HKLM:\SYSTEM\CurrentControlSet\Control\Class\"+$key) -ErrorAction SilentlyContinue).'HardwareInformation.qwMemorySize'
 if($n -is [long] -and $n -gt 0){ $v=$n }
 }
 [pscustomobject]@{Name=$_.Name;MiB=[math]::Round($v/1MB)}
})
foreach($tool in @("$env:SystemRoot\System32\nvidia-smi.exe","$env:ProgramFiles\NVIDIA Corporation\NVSMI\nvidia-smi.exe")){
 if(Test-Path -LiteralPath $tool){
 foreach($line in (& $tool --query-gpu=name,memory.total --format=csv,noheader,nounits 2>$null)){
 if($line -match '^(.+),\s*(\d+)$'){$adapters += [pscustomobject]@{Name=$Matches[1];MiB=[int]$Matches[2]}}
 }
 break
 }
}
[pscustomobject]@{RAM=$ram;GPU=($adapters|Sort-Object MiB -Descending|Select-Object -First 1)}|ConvertTo-Json -Compress
`

func detectHardware() hardware {
	var h hardware
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	exe := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if filepath.IsAbs(exe) {
		raw, e := exec.CommandContext(ctx, exe, "-NoProfile", "-NonInteractive", "-Command", detectScript).Output()
		if e == nil {
			json.Unmarshal(raw, &h)
		}
	}
	h.Suggested = recommend(h.RAM, h.GPU.MiB)
	return h
}
