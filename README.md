# SteamPod
Windows x64. Run SteamPod-Setup.exe and use the desktop shortcut. A local browser window connects to a random loopback port. Use خروج to stop the local process.
Install Ollama separately and run ollama pull qwen3:4b once. Keep Ollama running. No API key is needed.
Build from this directory on Linux with Go 1.24, Node 24 and NSIS 3.11 using bash build.sh.
The scanner matches language markers in SRT and VTT paths. Close the game and review the paths before applying. Keep .bazbak files for restoration. ASS export is separate from game installation. It embeds Vazirmatn and drops inline styling. For redistribution keep OFL.txt with the font.
Design references: da3m0nz/RoozPod src/theme.h and src/design.h. Independent adaptation of Persian direction and digit behavior from da3m0nz/WebPod src/shared/text.ts and src/modules/rtl.

## Windows releases

[Download SteamPod-Setup.exe](https://github.com/da3m0nz/SteamPod/releases/latest/download/SteamPod-Setup.exe) · [Build history](https://github.com/da3m0nz/SteamPod/actions/workflows/windows.yml)

Each push and pull request builds the x64 installer and tests installation and removal on Windows. To release, change VERSION (for example 0.1.1) and add docs/releases/v0.1.1.md in the same push to main. Existing public releases are preserved. Manual dispatch on main can retry publication.
