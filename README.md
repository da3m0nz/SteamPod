# SteamPod
Windows x64. Run SteamPod-Setup.exe and use the desktop shortcut. A local browser window connects to a random loopback port. Use خروج to stop the local process.
Select a model and click the setup button. SteamPod checks localhost, installs Ollama for the current user if missing and pulls only missing models. Initial setup requires internet. Ollama and its models remain installed after removing SteamPod. No API key is needed.
Build from this directory on Linux with Go 1.24, Node 24 and NSIS 3.11 using bash build.sh.
The scanner matches language markers in SRT and VTT paths. Close the game and review the paths before applying. Keep .bazbak files for restoration. ASS export is separate from game installation. It embeds Vazirmatn and drops inline styling. For redistribution keep OFL.txt with the font.
Design references: da3m0nz/RoozPod src/theme.h and src/design.h. Independent adaptation of Persian direction and digit behavior from da3m0nz/WebPod src/shared/text.ts and src/modules/rtl.

## Windows releases

[Download SteamPod-Setup.exe](https://github.com/da3m0nz/SteamPod/releases/latest/download/SteamPod-Setup.exe) · [Build history](https://github.com/da3m0nz/SteamPod/actions/workflows/windows.yml)

Each push and pull request builds the x64 installer and tests installation and removal on Windows. To release, change VERSION (for example 0.1.1) and add docs/releases/v0.1.1.md in the same push to main. Existing public releases are preserved. Manual dispatch on main can retry publication.

## Frostpunk (Windows, Steam 323190, experimental)

Select Frostpunk with English active, exit the game and choose automatic translation. SteamPod searches for common and localizations IDX/DAT pairs, reads english.lang and checks known version 9 bitmap fonts. It makes one local Ollama request per distinct translatable entry and checkpoints every 100 rows in %LOCALAPPDATA%/SteamPodCache. The English slot is replaced only after staging and reading back both new archives. Keep free space at least equal to both archives plus overhead. Originals remain under .steampod-frost until restored. Restore before updating or uninstalling. If Steam changes the archives, restore refuses to overwrite different data.

Persian visual ordering is computed per explicit line and markup segment. Dynamic wrapping, alignment, interpolated values, markup and actual font selection need in-game testing. No game files are included. Archive references: Mystik738/frostract and Master1C8/frostpunk-localization on GitHub. No executable patches.
Run python prepare.py once before building on Windows. The installer includes Python 3.12.10, python-bidi 0.4.2, six and arabic-reshaper, with licenses in engine. Recreate engine/vazir.z with atlas.py (Pillow, fontTools, scipy, numpy).

## Game compatibility

SteamPod infers the engine from installed files. The library reports translation support independently. Search by game or engine and filter to compatible or experimental entries. A match means at least one readable English resource, without a guarantee of complete coverage or Persian rendering. Review the listed paths before applying. Loose files use adjacent .bazbak backups and can be restored if unmodified.

The scanner accepts UTF-8 files up to 8 MiB. English-marked SRT, WebVTT, ASS, SSA, SBV and LRC files use cue-aware extraction. Inside language folders it also accepts direct string values in English JSON objects, simple unescaped properties and single-line CSV/TSV tables with an explicit English column after the first field. Only identified text spans are rewritten. Archives need game-specific support. A detected engine does not grant archive support.

## Experimental Unity and Unreal archives

Steam app IDs 1054490 (Wingspan) and 1601580 (Frostpunk 2) select the Unity and Unreal readers. The archive action is separate from loose-file translation. It requires English text and a compatible font. Close the game, set English and use the archive action. Restore before updating. Compatibility with these two titles is unconfirmed. Keep an independent copy of important files.

* UnityPy reads serialized assets and bundles up to 768 MiB each. The adapter targets selected English JSON and multilingual CSV TextAssets, readable Unity Localization StringTables and I2 tables. It reshapes explicit lines and replaces recognized embedded font data with Vazirmatn. Static TMP atlases, stripped MonoBehaviour layouts, external catalogs and runtime text wrapping can require per-game work. Originals are stored in .steampod-archives.
* repak lists standard readable PAKs and extracts English LocRes v1–3 and matching raw font files. SteamPod writes a separate Content/Paks/~mods/SteamPod_P.pak (V11), with logical Unicode and right-to-left marks for Slate. Restore removes the generated package after a hash check. Games must load override PAKs. Cooked fonts, encrypted packages and IoStore are outside this reader.
* Checkpoint storage is local. No original game content is bundled. One compatible table or font is insufficient evidence of complete coverage. UI alignment, line wrapping and coverage need in-game verification.

Build preparation downloads [UnityPy](https://github.com/K0lb3/UnityPy) and [repak](https://github.com/trumank/repak) with their licenses. The reference for the LocRes format is [UnrealLocres](https://github.com/akintos/UnrealLocres). On Linux, test_archives.py requires UnityPy 1.23.0 and REPAK pointing to the Linux repak CLI.

## Hardware and speed

On Windows, SteamPod queries installed RAM and active video controllers with CIM, driver memory fields and NVIDIA's nvidia-smi if present. No device metadata is sent to a remote service. Selection is a memory heuristic. A 32 GiB RAM / 4 GiB GTX 1050 Ti configuration suggests qwen3:4b-instruct. This explicit tag avoids the thinking-only model currently resolved by qwen3:4b. Setup downloads a selected model only when needed.

Open the speed test to compare installed models without downloading others. It warms up each model and times 12 sequential English-to-Persian requests, including prompt handling. Only models that preserve all markers, avoid newlines and finish within 128 tokens enter the format-valid ranking. Read the translations to judge meaning. Enter an English word count for a rough extrapolation. During archive translation the remaining time is estimated from the observed rate on unique uncached strings.

To reproduce the benchmark with a local Ollama server, install the models and run python benchmark/run.py 1.7b 4b-instruct 8b. Run python benchmark/score.py with sacrebleu installed for the optional single-reference chrF comparison. The samples are original test lines, not extracted game content.

## Dialogue batches and TranslateGemma

The default is TranslateGemma 4B with two lines per request. Hardware suggestions apply only when selected. Choose one, two or four lines per request. Groups use numbered lines and a 650-character soft cap. SteamPod separates replies by line ID and retries individual requests if the numbering, count, placeholders or numeric values fail validation. It stops the file if a retry fails. Existing archive caches stay separate per model and group size. Enable review before installation to edit multi-marker entries. Validation cannot detect all semantic changes.

TranslateGemma 4B uses Ollama's English-to-Persian translation prompt. SteamPod then converts selected Persian words to spoken forms and renders a small set of exact Hold and Spend commands from their source argument roles. Other text can still be formal or inaccurate. The model does not consume the game glossary. Set RAW_TG=1 for the baseline in benchmark/groups.js. Model weights are downloaded separately by Ollama. See https://ollama.com/library/translategemma for model details and terms.

In the local speed panel, selecting two or four also tests single requests. Timings include retries. For raw results with the same UI parser, launch SteamPod and run Node 24 from the repository:

    node benchmark/groups.js "<local SteamPod URL ending in />" translategemma:4b 1 2 4

Replace the model with qwen3:4b-instruct for comparison. Set DIALOGUE=1 for the second dataset and use a different RESULT_DIR for each set. Keep the local URL private.

## Per-game terminology and translation memory

For a named manual import, installed Steam resources or supported archives, SteamPod stores English source lines, exact Persian translations and glossary pairs locally in `%LOCALAPPDATA%\SteamPodCache\memory-v1`. Clear that folder with the app closed to forget those pairs. Archive progress is stored separately. Storage is scoped by game name, import route, model and batch size. Use the bypass checkbox for ambiguous dialogue or a clean run. Leave manual game name blank for session-only translation.

The scanner checks all readable English lines in a job before translating. It detects repeated English capitalized names in distinct lines and proposes up to 128 new entries per pass, plus built-in terminology for Frostpunk, Frostpunk 2 and Wingspan. Excluded tokens are not learned. Open the glossary disclosure for the actual pairs. SteamPod keeps full sentences visible to the translator, normalizes supported alternatives and retries unresolved lines with the Persian terms in place. A remaining mismatch blocks the current file. Names, grammatical forms, context and ambiguous words still need review. The same source string in different scenes can have different meanings.

To reproduce the terminology benchmark start SteamPod with an isolated LOCALAPPDATA, then run `node benchmark/memory.js <loopback-url> baseline cold warm` with an empty result directory in RESULT_DIR and a new TM_KEY per trial. The twelve synthetic English lines use a Frostpunk profile. The timer includes glossary extraction, lookup, local storage, inference and retries. Model loading, file discovery and game installation are excluded.

## Editing glossary terms

Select the game and open **ویرایش فرهنگ بازی انتخاب‌شده**, or use the manual editor with the same game name. Close the game before applying. SteamPod saves the preferred equivalent across local translation profiles. Changes use the English source and the previous Persian word or phrase, protecting markup, longer terms and unrelated lines. The editor makes no translation requests. Ambiguous matches, missing archive checkpoints and externally changed files can block a change.

Loose resources are reconstructed against the verified English backup. For supported installed archives SteamPod stages a rebuild from the original resources with cached translated rows. The original restoration backups remain in place. Archive staging needs additional temporary disk space. Previous installations with multiple conflicting caches may need a restore and reinstall from memory. Save open manual outputs again to export the updated file. Previously downloaded copies are outside the app's control.

## Dialogue editor

Close the game, select it and choose **ویرایش دیالوگ‌ها**. Search either language, edit any number of rows across pages and apply once. The editor validates placeholders and numbers. Installed loose files require their original backups. Supported archives require a matching local translation checkpoint and temporary disk space for rebuilding. No model calls are made by the editor.

Explicit edits are stored by game name, import route, file, position, optional localization key and English text. This keeps identical lines in different scenes independent. Changing a file's name, source or row order may prevent reuse. For a named manual import, edit the open translated output and export it again. The editor cannot modify previously exported copies.
