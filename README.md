# YuGiOh Master Duel all cards art

Extract card image data from "Yu-Gi-Oh! Master Duel" and
rename files from Konami card IDs to card names.

## Steps

### Download the game from Steam

[steampowered.com/app/YuGiOh_Master_Duel](https://store.steampowered.com/app/1449850/YuGiOh_Master_Duel/)

### Download AssetStudioModCLI

AssetStudioModCLI is the command-line build of AssetStudio for extracting Unity game assets.
Download from [github.com/aelurum/AssetStudio](https://github.com/aelurum/AssetStudio),
direct link to the version in use:
[AssetStudioModCLI_net472_win32_64.zip](https://github.com/aelurum/AssetStudio/releases/download/v0.19.0/AssetStudioModCLI_net472_win32_64.zip)

Expected path: `D:\opt\AssetStudioModCLI_net472_win32_64\AssetStudioModCLI.exe`

### Prepare Steam account assets

On my Windows, each Steam account has its own game assets, located in
`D:\game\SteamLibrary\steamapps\common\Yu-Gi-Oh!  Master Duel\LocalData`

A sibling `LocalSave` directory exists with the same account-folder structure,
but it holds only player progress data (a handful of tiny files, up to ~1 KB each)
and can be ignored for extraction.

```bash
cd "/d/game/SteamLibrary/steamapps/common/Yu-Gi-Oh!  Master Duel/LocalData"
ls -lh --time-style=+%Y-%m-%d
# Output:
# 70102374 minahdao, English card art
# 2509bcbc bixuzofa, Japanese card art
```

### Check which account has new assets

`scripts/check_latest_asset_time.go` walks each account
and reports the newest file found anywhere below it,
which the directory timestamp from `ls` above does not reflect.

Run it after a Master Duel update to confirm each account actually downloaded it:

```bash
go run scripts/check_latest_asset_time.go
# Output:
# D:\game\SteamLibrary\steamapps\common\Yu-Gi-Oh!  Master Duel\LocalData
#
# 2509bcbc  2026-07-28 13:32     38883 files   12.60 GiB  0000/32/32782cb5
# 70102374  2026-07-27 21:28     38805 files   12.56 GiB  0000/32/32782cb5
```

Both rows land on or after the 2026-07-27 update, so both accounts are ready to extract.
An earlier run showed `2509bcbc` still at 2026-07-23:
new assets download in-game, into the logged-in account only,
so that account needed the game launched before it caught up.

Point `--input` at the output tree for the other half of the comparison:

```bash
go run scripts/check_latest_asset_time.go --input 'D:\tmp_process_MD_file_by_path\assets'
```

## Extract game assets

`scripts/extract_md_assets_chunks.ps1` drives AssetStudioModCLI
once per hex bucket of the `LocalData` store.
The default run extracts the Japanese OCG account (`2509bcbc`):

```powershell
cd "$HOME\go\src\github.com\daominah\yugioh_master_duel_card_art"
powershell -ExecutionPolicy Bypass -File .\scripts\extract_md_assets_chunks.ps1
```

## Extract game assets: second account (English TCG art)

To also pick up cards that only exist in the English account,
run again pointing at `70102374`:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\extract_md_assets_chunks.ps1 `
  -InputRoot 'D:\game\SteamLibrary\steamapps\common\Yu-Gi-Oh!  Master Duel\LocalData\70102374\0000'
```

The CLI skips any file that already exists by name,
so OCG art from the first run is kept as-is.
Only cards missing from the OCG account are added.

## Extraction details

Each invocation loads only one bucket (about 150 bundles),
exports, then exits and frees all memory before the next bucket,
so peak RAM stays small.

Key points, all set as defaults at the top of the script:

- `-t tex2d,sprite,textAsset,audio,mesh`: every type present in the data
  except MonoBehaviour and Animator.
- `-g container`: keeps the output tree organized by container path
  (the path comes from each bundle's container metadata, not the bucket).
- `--max-export-tasks`: concurrent texture decodes,
  defaults to the number of logical processors.
  We skip `--decompress-to-disk`: per-bucket loading already bounds memory,
  so keeping decompression in RAM is faster.
- No `-r` flag, so files that already exist are skipped.
  This makes the run resumable,
  and pointing `OutputDir` at an existing extraction
  fills only the assets a previous crashed run missed.
- Each run ends by deleting the byte-identical copies it just wrote.
  AssetStudio appends `_#{pathID}` when two assets share a container name,
  and that number changes between runs,
  so the skip-by-name check alone lets a re-run write the same bytes
  under a new suffix: about 250 files per repeat of the `data.unity3d` pass.
  Only files the run itself wrote are deleted, never what was already there.
- `OutputDir` defaults to `D:\tmp_process_MD_file_by_path` (the parent of `assets`),
  not `...\assets`.
  The CLI container paths already begin with `assets/`,
  so the script writes a single `assets\resources\card\...` tree.
  Pointing it at `...\assets` would nest a redundant `assets\assets\...` level.

The game keeps assets in three stores, and the script covers all three:

- `LocalData\{account}\0000\`: the main store (about 13 GB),
  downloaded and updated over time, processed one hex bucket per run.
- `masterduel_Data\StreamingAssets\AssetBundle\`: a small bootstrap set
  (about 100 MB) shipped with the game for the tutorial/first run.
  It also holds card art, under an `assets/resources/card/...` container,
  and is exported in one final pass after the buckets.
- `masterduel_Data\data.unity3d`: the store built into the Unity player
  (about 122 MB), holding what the game needs before any bundle loads,
  mostly shared user interface textures.
  Its assets carry no container path, so they export flat:
  the pass writes them into a `data_unity3d\` subfolder of the output
  instead of scattering about 1800 loose files over the `assets\...` tree.
  The sibling `resources.resource` holds the streamed texture bytes,
  and AssetStudio picks it up on its own because it sits next to `data.unity3d`.

### Card type frames

The blank card templates (colored border, name box, art window, effect box)
live only in `data.unity3d`,
as `card_frame00` through `card_frame19` plus `card_frame_ext`.
Indices 04, 05, 06 and 11 do not exist.
The two that a `LocalData` bundle happens to re-reference,
`card_frame03` and `card_frame09`,
also land under `assets/resourcesassetbundle/prefabs/carddecoder/effect/`.

Each frame ships at 704 by 1024 and at 480 by 700.
The 480 by 700 copy has a dark placeholder painted into the art window,
so the 704 by 1024 one is the usable template.

Card type of each `card_frame{index}`:

- **Monster:** 00 normal, 01 effect, 02 ritual.
- **Extra deck monster:** 03 fusion, 10 synchro, 12 xyz, 18 link.
- **Pendulum:** 13 normal, 14 effect, 15 xyz, 16 synchro, 17 fusion, 19 ritual.
- **Other:** 07 spell, 08 trap, 09 token.
- **`card_frame_ext`:** no counterpart in the Card Editor set.

The mapping comes from matching each frame against
`yugioh_card_editor_database\web\card_frame\`:
every one of those 16 files matches its game texture
to within a mean absolute pixel difference of about 1.1 out of 255,
so the Card Editor frames are these textures upscaled to 1180 by 1720.

## Konami ID to card name

We will use script `cmd\rename_from_extracted\rename.go`
to rename PNG files from Konami card ID to card name.

Make sure the input and output directories in the code are correct before running it,
they look like this on Windows:

```
dirSourceBase = `D:\tmp_process_MD_file_by_path`
dirTargetBase = `D:\tmp_process_MD_file`
```

IDs with no known card name land in `MD_token_monster`, including every new alt art.
To review them, and to skip the IDs already confirmed not alt arts,
see [alt_art_review.md](alt_art_review.md).

The other script `cmd\mix_dir_card_id\mix_dir_card_id.go`
copies card art named by Konami card ID to `D:\tmp_process_MD_file\card_id`,
then they are uploaded to [mdygo.daominah.uk](https://mdygo.daominah.uk/) (by WinSCP)
to serve the Card Editor on [daominah.github.io](https://daominah.github.io/).

## Compare and copy new arts to the final directory

After the renaming script, the output are in `D:\tmp_process_MD_file`,
we want to update the final output in `D:\syncthing\Master_Duel_art_full`.

We use [Meld](https://meldmerge.org/) to compare the two directories,
only copy the new updated arts to the final directory (avoid re-sync old arts).

```bash

# on Windows:

cd /d/syncthing/Master_Duel_art_full

# meld MD_art_renamed/ /d/tmp_process_MD_file/MD_art_renamed/
meld MD_different_censored/ /d/tmp_process_MD_file/MD_different_censored/
# meld MD_token_monster/ /d/tmp_process_MD_file/MD_token_monster/


# on Linux:

# cd /media/tungdt/WindowsData/syncthing/Master_Duel_art_full

# meld MD_art_renamed /media/tungdt/WindowsData/tmp_process_MD_file/MD_art_renamed
# meld MD_different_censored /media/tungdt/WindowsData/tmp_process_MD_file/MD_different_censored
# meld MD_token_monster /media/tungdt/WindowsData/tmp_process_MD_file/MD_token_monster

```

## Remove the SAMPLE watermark from Instagram art

Card art on the Instagram page
[yugioh_cardgame_official_jpn](https://www.instagram.com/yugioh_cardgame_official_jpn)
has a semi-transparent "SAMPLE" overlay.

`cmd/remove_yugiohjpn_watermark` removes it:

- It finds the overlay in each image.
- It undoes the overlay pixel by pixel, so the art underneath comes back.
- Images without the overlay are copied unchanged.

Details are in [cmd/remove_yugiohjpn_watermark/README.md](cmd/remove_yugiohjpn_watermark/README.md).

## Make a video of OCG and TCG differences

`cmd/make_ocg_tcg_video` makes a video from a directory of OCG and TCG image pairs.
Each pair blinks between the two arts, so the changed part flickers:

- Pairs are sorted by card ID, newest first, and OCG is shown before TCG.
- The time per pair, the number of blinks, the frame rate and the quality are configurable.
- Background music is optional: several files are played one after another,
  a bit faster or slower so they end together with the video.
  A switch next to the music paths plays one other file instead:
  repeated at normal speed, and cut when the video ends.
  The music files are in the same directory as the code.
- An image without its counterpart stops the program with an error.

It needs [ffmpeg](https://ffmpeg.org/).
Edit the input directory, the ffmpeg path, the music paths and the settings above
at the top of the code, then run from the repo root:

```bash
go run ./cmd/make_ocg_tcg_video
```

The default output is next to the range directory, for example `r_21489_23170.mp4`.
A text file with the same name is ready to paste on YouTube:
the video title is on the first line (replace the "n" when posting),
the description is below it.
The description lists when each card appears, between a beginning and an ending text:

```
Yu-Gi-Oh! OCG and TCG card art differences (part n)

OCG artwork differences vs censored TCG

00:00 Unchained Oni of Shara (cardID 23170)
00:05 Witchcrafter Distortion (cardID 23169)
```

## YouTube transcripts

`youtube_analysis/` holds notes on Yu-Gi-Oh! YouTube videos,
one directory per creator or series.
`youtube_analysis/youtube_transcript.py` saves the raw transcript of a video,
the starting point for a note:

```bash
pip install -r youtube_analysis/requirements.txt
# set VIDEO_URL and OUTPUT at the top of the script first
python youtube_analysis/youtube_transcript.py
```

Details are in
[youtube_analysis/youtube_transcript_guide.md](youtube_analysis/youtube_transcript_guide.md).

## Card text and effects

Card names and effect text are not in the images.
They are stored as `TextAsset` (`.bytes`) files under
`assets/resourcesassetbundle/card/data/{hash}/{locale}/`,
with one folder per locale (`en-us`, `ja-jp`, and a `md` metadata locale).

The `extract_md_assets_chunks.ps1` run already covers them through the `textAsset` type,
so excluding MonoBehaviour loses none of the card text.

The main files:

| File                    | Holds                                                      |
|-------------------------|------------------------------------------------------------|
| `CARD_Name`             | card names                                                 |
| `CARD_Desc`             | card effect / description text                             |
| `CARD_Indx`             | byte offsets that split Name/Desc blobs into per-card text |
| `CARD_Prop`             | properties: type, attribute, level, ATK/DEF                |
| `CARD_Genre`            | genre / archetype tags                                     |
| `CARD_Link`             | link arrows                                                |
| `CARD_RubyName`         | furigana reading of names                                  |
| `CARD_Same`             | alias / same-name card ids                                 |
| `WORD_Text`, `DLG_Text` | keyword glossary and tutorial dialog text                  |

The `.bytes` are obfuscated, not plain text.
Opening `CARD_Desc.bytes` directly shows garbage.
To read a card you de-obfuscate the `Name` and `Desc` blobs,
then use `CARD_Indx` offsets to slice out the string for each card id.

## Card image resolutions

The card illustration you collect has a single resolution per card:
`card/images/illust/{common,ocg,tcg}/{id}.png`, about 512 by 512 pixels.
There is no high or low variant inside the illust tree.

The game does keep lower-resolution copies of card faces named `{id}Low.png`,
but those live outside the illust tree,
embedded in the gameplay bundles that render a card small
(`cardfile`, `duel/effects`, `duel/timeline`, deck boxes).
They are a different crop and aspect (for example 128 by 256),
not a quality variant of the illustration,
so they are not part of the art set.

## Animations

There are several unrelated kinds of animation, stored and exported differently:

- **Monster cut-in:** played when a monster is summoned, the one you usually want (Spine 2D).
- **Card effect animation:** played when certain cards activate, not collected.
- **Generic 3D effects:** a separate Unity system,
  exported as FBX by `scripts/extract_md_animator.ps1`, not used here.

### Monster cut-in (Spine 2D)

The summon cut-in animations are not Unity animators,
they are Spine 2D skeletal animations,
so they do not appear in the FBX export.
They are captured by the `textAsset` and `tex2d` types of the image extraction.

Location: `resourcesassetbundle/duel/timeline/duel/monstercutin/{region}/p{id}/`,
where `{region}` is `ocg` or `tcg`.
Each card ships two quality tiers, `highend_hd` and `sd`;
this guide only covers `highend_hd`, the best quality.
See `scripts/gather_monster_cutin_by_id.sh` for the on-disk layout
of the skeleton, atlas, and texture page files within a tier.

`monster_cutin.md` at the repo root lists every card id that ships a cut-in,
with its name and `ocg`/`tcg` availability,
generated from `konami_db.json` and `alt_arts.json`.
Check it before gathering a card's assets,
since most cards have no cut-in at all.

The skeleton stores a native canvas size,
for example Centur-Ion Legatia (19375) is 4155 by 4178 at 60 fps.
The texture ships downscaled (card 19375 `highend_hd` tier at scale 0.56),
so the sharpest real detail is around 2327 by 2340,
and rendering at full native upscales the textures.

To view and screenshot a cut-in, use Skeleton Viewer, not the Official Spine editor trial:
the trial always installs the latest Spine version, incompatible with this data's Spine 4.2.20.

1. Gather one card's assets into one editor-ready folder:
   `scripts/gather_monster_cutin_by_id.sh --card <card_id>`
   (or `--all` for every extracted card,
   named from `monster_cutin.md`, so add new cards to that table first;
   see the script header for the `--region`, `--tier`, and `--force` options).
   By default it gathers `highend_hd`,
   falling back to `sd` when a card has no `highend_hd` cut-in,
   and skips a card whose output folder already exists
   (so an interrupted `--all` run resumes cheaply; pass `--force` to re-gather).
   It also resizes textures that ship at another size than their atlas declares,
   which would otherwise render as scrambled fragments.
   This needs Python with Pillow (`pip install pillow`).
2. Open the result in Skeleton Viewer (free, playback only, no Spine license needed).

- It needs Java 9 or newer; if missing, install a runtime first,
  for example Eclipse Temurin: click the Download button at `https://adoptium.net/`
  (it serves the matching installer for your operating system and architecture,
  a new install today is likely version 2x, which works fine).
- **Download a version matching the data's Spine version** (4.2.20), for example
  `https://esotericsoftware.com/files/sv/skeletonViewer-4.2.40.jar`.
  If that version is gone, pick another from the list at
  `https://esotericsoftware.com/spine-skeleton-viewer#Download`.
- **Run it** with `java -jar scripts/skeletonViewer-4.2.40.jar`,
  then Open the `.json` file from the gathered folder
  (named after the folder itself, for example `centur_ion_legatia_p19375.json`).
- Alternatively, this repo bundles a custom-built jar at `scripts/spine-skeletonviewer.jar`,
  source and releases at
  [yugioh_spine_skeleton_viewer](https://github.com/daominah/yugioh_spine_skeleton_viewer).
  It adds cut-in-specific features:
  a Pause button and frame counter, keyframe-jump buttons,
  and an Export PNG button that writes the current frame
  as an auto-framed, transparent-background square PNG.
  Run it with `java -jar scripts/spine-skeletonviewer.jar` instead.

3. Click the animation's name in the left Animation panel to play it,
   it loops automatically.
   To pause on a frame, set the speed control to `0.0x`
   (or, in the fork's jar, click a keyframe button).
4. Capture a frame with PrintScreen (or, in the fork's jar, click Export PNG).

To make a 2048 by 2048 transparent shot of every gathered card at once,
run the batch exporter of the same fork (build it with its `build_batch_exporter.sh`).
It reads `D:\tmp_process_MD_view_monster_cutin`, writes to `D:\tmp_process_MD_file\monster_cutin`,
and overwrites existing shots:

```bash
java -jar ../yugioh_spine_skeleton_viewer/spine-libgdx/spine-skeletonviewer/build/libs/spine-skeletonviewer-batch-exporter.jar
```

A few cut-ins are layered images without a Spine skeleton, so they get no shot:
Nibiru (14741), and the alt arts of Dark Magician (23487) and Dark Magician Girl (23488).

Example, a captured frame for Centur-Ion Legatia (19375):

![Centur-Ion Legatia monster cut-in](monster_cutin_p19375_centur_ion_legatia.png)

### Card effect animation (not collected)

Some cards, mostly spells, traps and hand traps, play their own animation when activated,
for example Dark Magical Curtain (22692), Raigeki (4343) and Monster Reborn (4842).
These are not monster cut-ins.

Location: `resourcesassetbundle/duel/timeline/card/{region}/ef{id}/`,
where `{id}` is the Konami card ID padded to 5 digits, for example `ef04343`.

The image extraction only gets loose parts (body parts, cloth, sparkles) and some meshes.
There is no Spine skeleton to put them together,
so Skeleton Viewer and the cut-in scripts cannot handle them.
The only exception is Ultimate Slayer (17469), which is in Spine format.

We accept not collecting these animations.

### Mates

Mate companions are the characters that appear in your duel room,
stored as 3D models under `assets/resourcesassetbundle/mate/`.
Folders are named `m{id}/` for monster-based mates (keyed by Konami card ID)
or `v{id}/` for non-card mates (v00001 through v00014).

#### Screenshot from the pre-rendered icon (simplest)

Each mate folder has an `iconimage/` subfolder with a 256 × 256 PNG,
the same image the game shows in its mate selection screen.
No 3D tools needed.

#### Screenshot from the 3D mesh in Blender (higher quality)

The mesh and textures are enough for a static render; no animation clips needed.

- **File > Import > Wavefront (.obj)**, not File > Open
  (File > Open only shows `.blend` files)
- Navigate to the mate folder, for example `mate\m13587` (Ghost Belle),
  and select the mesh parts (`body.obj`, `face.obj`);
  you can select multiple files at once in the file browser.
- Delete the default startup cube if still present: select it, press **X > Delete**.
- Press **A** to select all imported parts, then **Numpad .** to frame them in view.
- Apply the texture to each mesh part (both `body.obj` and `face.obj` share the same texture):
  - Select the mesh, open the **Material Properties** tab (sphere icon in the Properties panel)
  - Click **New** to create a material
  - Next to **Base Color**, click the small yellow dot on its left
  - Choose **Image Texture** from the popup
  - Click **Open** and load `M13587_tex.png`
- Press **Z** and choose **Material Preview** to see the result

Current result (body only, face not yet resolved):

![Ghost Belle mate body in Blender](mate_ghost_belle_m13587.png)

The face mesh (`face.obj`) contains 5 groups: `face`, `face_0` through `face_3`.
Blender imports each group as a separate object (`face`, `face.001`, etc.).
`face_0` through `face_3` are expression morph targets with no UV data
and may occlude the main face when imported together.
Next step: investigate importing only the `face` group,
or hiding `face.001` and above in the Outliner before rendering.

## Wallpapers

Master Duel wallpapers are stored under
`assets/resourcesassetbundle/wallpaper/wallpaper{number}/{region}/`.
The number is a sequential index
(0001 to 0176 with gaps, plus 1001 and the 2001 collaboration block),
not a Konami card ID: it is the tail of the item ID, so `wallpaper0076` is item `1130076`.

The game does not ship a finished wallpaper image.
It composites one at runtime from a transparent art layer,
the shared effect textures in `wallpaper/common/`, and a background gradient.
The art layer is the piece worth collecting:
it holds the foreground subject, cut out of its background.

Run `cmd\collect_wallpaper\collect_wallpaper.go`
to copy every art layer to `D:\tmp_process_MD_file\MD_wallpaper`,
named `{number}_{layer}_{card_name}_{cardID}[_alt{altArtID}]_{region}.png`,
for example `0017_1_dark_magician_4041_alt3863_tcg.png`.
The name, card ID and `_alt` suffix follow `cmd\rename_from_extracted\rename.go`,
so a wallpaper carries the same label as the card art it was cut from.
Both regions are collected because OCG and TCG do not always ship the same art.

### Where the wallpaper names come from

In-game names are unreachable:
`texts/{lang}/IDS_ITEM.bytes` keys every name by a hash of an internal ID,
and the hash function is unknown.

Since a wallpaper is almost always one card's illustration with the background cut away,
each art layer was matched against the extracted card art
(`D:\tmp_process_MD_file\card_id`, see `cmd\mix_dir_card_id\mix_dir_card_id.go`)
with ORB features plus a RANSAC check, which separates cleanly:
a wallpaper and its source card share 66 to 526 inlier points,
while an unrelated pair never exceeds 11.
The matched ID then gives the name from `konami_db.json` and `alt_arts.json`,
and the nine wallpapers matching could not reach were named by hand.
The result is the `wallpaperCards` map in the script,
so a new pack is named by re-running the matcher.

## Result

All arts result are published at:

* https://mdygo.daominah.uk/  (powered by Cloudflared Tunnel)
* https://mdygo2048.daominah.uk/
* [Google Drive daominah@gmail.com](https://drive.google.com/drive/folders/1PVaWUaullSjaSKwbOi3Q1Xj024Qzq4YD?usp=share_link) (not updated frequently)

Example a card, `Ryzeal Detonator`,  
game file `20578.png`,  
renamed to `ryzeal_detonator_20578.png`.

## References

* [Guide from Reddit](https://www.reddit.com/r/masterduel/comments/uszzul/guide_to_create_card_art_replacement_file_pc/)
* [Konami official cards database](https://www.db.yugioh-card.com/yugiohdb/card_search.action?ope=2&cid=4007&request_locale=en)
* [ygocdb.com for search YuGiOh card ID](https://ygocdb.com/)
* [Install Golang](https://golang.org/doc/install)
* [OCG art uncensored](https://www.youtube.com/watch?v=hXGVXXHT6us)

## Deprecated

### Keep different variants across accounts (`-KeepDifferentVariants`)

By default, the CLI skips an output file whenever one of the same name exists,
regardless of content.
That hides the case where a second account has different art for the same card id,
for example a censored versus an uncensored illustration.

Run with `-KeepDifferentVariants` to compare by content instead:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\extract_md_assets_chunks.ps1 `
  -InputRoot 'D:\game\SteamLibrary\steamapps\common\Yu-Gi-Oh!  Master Duel\LocalData\70102374\0000' `
  -KeepDifferentVariants
```

Each bucket exports to a staging folder,
then reconciles into the output tree by file content:

- output missing: moved in as is.
- identical bytes: skipped.
- same path, different bytes: kept as `{name}_dYYYYMMDD{ext}`
  (for example `19375_d20260611.png`), so the new art sits next to the first.
  A same-day rerun that finds yet another distinct version adds a `_1`, `_2` suffix.

This relies on AssetStudio encoding the same texture to identical bytes each run,
which it does, so only genuinely different art produces a variant.
The mode re-extracts every file each run,
so it is slower than the default file-name skip.
Use it for cross-account comparison runs,
then review the `_dYYYYMMDD` files to see which cards differ between accounts.

### AssetStudio GUI extraction

The original approach used the AssetStudio GUI,
now superseded by `scripts/extract_md_assets_chunks.ps1` and the CLI build.

Download the GUI from one of the following URLs:

- [github.com/aelurum/AssetStudio](https://github.com/aelurum/AssetStudio)
- [github.com/Perfare/AssetStudio](https://github.com/Perfare/AssetStudio/releases) (original, archived)

Default .NET version on Windows is v4.x

The GUI loads every account under `LocalData` at once,
so keep only the two accounts (Japanese and English) there
to avoid extracting duplicated card art.

#### Load folder

Start `AssetStudio` (probably as administrator, so it has less memory errors).

File: Load folder: `D:\game\SteamLibrary\steamapps\common\Yu-Gi-Oh!  Master Duel`

This takes about 30 minutes and uses almost all the computer remaining memory.

#### Export

* Options: Export options: Group exported assets by: container path
* Filter Type: choose all EXCEPT the following types:
  - MonoBehaviour (a lot of human unreadable files)
  - Animator (probably they cause exporting errors)
* Export: Filtered assets: choose output to `D:\tmp_process_MD_file_by_path`
  (make sure the directory exists and empty).

This takes about 3 hours,
occasionally show errors and stuck, require human to click OK.

The result card arts as PNG, named as Konami card ID,
most are in dir `assets/resources/card/images/illust/common`.

## Disclaimer

This is an unofficial, non-commercial fan project,
not affiliated with or endorsed by Konami.
Yu-Gi-Oh! card names, artwork, music and other game assets
belong to Konami and their respective owners.
They are not used here to earn money.
The [BSD 2-Clause License](LICENSE) covers only the source code of this repo.
