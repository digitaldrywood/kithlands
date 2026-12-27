# Expedition source media and notices

Inventory counted 2026-12-27. Third-party notices reviewed 2026-12-15. The inventory covers 459 files in the Godot project, including shared Old Mill assets, and the original Kingfisher study in `art/web/`. The preserved Phaser client and generated build directories have separate pipelines. The counts below measure files in the source tree. They include duplicate texture data and cannot predict a player's download size.

## Run the audit

```sh
python3 scripts/expedition_assets.py
python3 scripts/expedition_assets.py --json > "$(mktemp -t kithlands-inventory)"
godot --headless --path godot --script "$PWD/scripts/field_credits_test.gd"
```

[The offline inventory](../scripts/expedition_assets.py) records each relative path, source, licensing status, size and SHA-256 digest. It checks names, generator paths, import sidecars, embedded image equality, external GLB buffers and SVG image references, the reviewed Cinzel checksums and the embedded font notice. It skips caches, scene and bus configuration, import metadata as standalone entries, Godot scripts and text documentation. The inventory counts standalone shader files and includes. Inline shader strings remain part of their host scripts. The 23 scripts with inline shaders contain 26 spatial declarations and one canvas item declaration. The file hashes identify the current tree. Only the font and its notice have pinned upstream review checks.

**Scope of licensing evidence.** For project media, a source path identifies a generator, capture step or editable asset. The project root has no separate license granting redistribution of this art. The audit makes no assertion of exclusive authorship or public reuse rights. It cannot prove that every input to a generator is cleared. No scanned-material provider attribution has been assigned without a corresponding asset and source record.

## Media register

| Media | Files | Provenance and review |
|---|---:|---|
| Expedition models | 55 GLB | [Blender recipe map](../scripts/rebuild_field_art.py) under `art/`, including character anatomy, equipment, enemies, world architecture and props. Use the [art rebuild instructions](EXPEDITION_ART.md) for independent off-tree comparisons. |
| Historic companions | 2 GLB | `art/companions.py` exports `dps` and `healer`. These stand-ins are outside the expedition rebuild comparison. |
| Extracted textures | 53 PNG | Every texture in `godot/assets/` matched the corresponding embedded PNG byte for byte, including handworked skin and clothing, woven links and relief. The staged export shares duplicate images through `scripts/expedition_mesh.py`. |
| Material data | 20 PNG | `art/surface_maps.py` oak and moraine, `riparian_maps.py` vegetation and swell, `finish_maps.py` ten character and creature finishes, `weathered_stone.py` cleft, `geology.py` fractures and ripples, `lithic.py` masonry, `strandline.py` shell fragments and basalt scree. `art/mill_reflections.gd` captures the millrace. |
| Runtime shader source | 68 shaders, 10 includes | The standalone shaders comprise 64 spatial, two sky and two canvas item shaders. `stream_bed.gdshaderinc` traces refracted rays against an approximate bed and reuses the local moraine surface. `selection.gdshader` draws outlined, notched targeting rings. `caldera.gd` stages lava and heat shimmer using `caldera.gdshader` and `caldera_air.gdshader`. `caldera_smoke.gdshader` animates the bank vapor and vent soot. `reef_current.gd` models swimming fish and light shafts. `shoal.gd` generates kelp animated by `ribbon_kelp.gdshader`. These effects use project geometry, procedural noise and existing maps. |
| Portraits | 25 PNG, 4 WebP | `art/creature_studies.gd` renders quarry, patrol and homeland portraits. `art/studio.gd` renders characters and equipment from the game rigs, including the `regalia.webp` atlas. |
| Kingfisher study | 1 WebP | The inventory retains [the original study](../art/web/kingfisher.webp) from `godot/expedition_tour.gd` for provenance. |
| Talent artwork | 2 WebP | `godot/gallery/talents.webp` and `talent_icons.webp` provide the tree backgrounds and ability icons. The inventory records the images themselves as sources. |
| Settlement backgrounds | 9 WebP | `godot/expedition_tour.gd` captures each homeland via `FIELD_GALLERY`. |
| Identification plates | 16 WebP | `scripts/field_specimens.gd` crops the in-game study captures. [Capture workflows](EXPEDITION_ART.md#homeland-portraits) include manual review. |
| Interface artwork | 109 SVG | 61 icons, 18 compass glyphs and 30 item drawings. The Sunken Vault bell panorama is an original project vector in `icons/vault_land.svg`. The Logging glyph is the project’s original cut branch and growth rings in `items/timber.svg`. Editable vectors in the repository. No external SVG links or embedded image elements found. Original upstream authorship beyond repository history remains unverified. |
| Score and ambience | 16 Ogg | `art/score.py` produces six exploration movements, a pursuit layer, a boss layer and three environmental loops for drizzle, wind and night. `art/soundscapes.py` synthesizes five regional beds. [Music notes](EXPEDITION_AUDIO.md) describe the mixer. |
| Effects | 67 WAV | `art/score.py` generates 44 effects. `uv run art/field_foley.py` generates twenty-three more from oscillators and filtered noise. These cover four garments, ash, ice, swimming, passing fish, thermal vents, three native creature warnings, focus navigation, herbs, gardening, smithing, alchemy, enemy wave and fracture attacks, and four mount cues for hooves and paws. The five trade and UI additions cost 30,643 bytes as imported Godot samples before archive compression. See the [audio audit](EXPEDITION_AUDIO_AUDIT.md) for playback tests. |
| Typeface and license | 2 TTF, 1 TXT | Kithlands Symbols and the Cinzel variable font with its SIL Open Font License 1.1. |

Kithlands Symbols supplies →, ✓, ● and ○ when the default font lacks them. Edit the outlines in `scripts/field_symbols.py` and run `uv run --with fonttools==4.69.1 python scripts/field_symbols.py` to rebuild the font. After importing it in Godot, run `godot --headless --path godot --script "$PWD/scripts/field_symbols_test.gd"` to check the characters without relying on system fonts.

The inventory counted 460 files totaling 172,131,260 bytes. Of 57 GLBs, 52 reported Khronos glTF Blender I/O v4.2.69 in their asset metadata. Five reported v5.3.43 (`civic`, `council_halls`, `menagerie`, `sentinels` and `wardrobe`). Metadata alone does not establish a reproducible rebuild. The checks above inspected the stored outputs without rerunning Blender or packaging the game.

## Rebuild homeland target portraits

After importing the enemy rigs, run these commands from the repository root. The renderer uses the same bone attachments as the game. Each row shows two patrols, their guardian and the rare hunt in that order. Inspect the temporary sheet before replacing the tracked copy. Check the eyes, tall crests and the shape of each head inside the circle.

```sh
studio=$(mktemp -d "$PWD/client/tmp/portraits-XXXXXXXX")
node --input-type=module -e 'import {enemyForms} from "./client/e2e/expedition-enemy-forms.mjs"; console.log(JSON.stringify(await enemyForms()))' > "$studio/forms.json"
STUDIO_OUT="$studio" STUDIO_TARGETS=homelands FIELD_ENEMY_ROSTER="$studio/forms.json" godot --embedded --debug --display-driver embedded --audio-driver Dummy --path godot --script "$PWD/art/creature_studies.gd"
STUDIO_OUT="$studio" STUDIO_TARGETS=hunts godot --embedded --debug --display-driver embedded --audio-driver Dummy --path godot --script "$PWD/scripts/field_target_test.gd"
```

The first render writes `homelands.webp` to the temporary directory. The second writes `plate.png` using the imported atlas in the project. Run it again after importing any replacement to check the live target layout.

## Third-party distribution notices

- **Cinzel** by The Cinzel Project Authors, copyright 2020. `godot/type/Cinzel.ttf` matched [Google Fonts Cinzel variable TTF](https://raw.githubusercontent.com/google/fonts/main/ofl/cinzel/Cinzel%5Bwght%5D.ttf) byte for byte with SHA-256 `f4d83d34d1f6c741193e4acf4b3dff9531e5a67b6aa65228d00a7db72a4e0f34`. [The local notice](../godot/type/OFL.txt) differs from the [Google Fonts OFL](https://raw.githubusercontent.com/google/fonts/main/ofl/cinzel/OFL.txt) only by one trailing space. `cinzel_notice.gd` embeds the notice in Credits. Web and Mac builds copy `Cinzel-OFL.txt` and Android QA verifies the bundled text.
- **Godot** uses the [MIT license](https://godotengine.org/license/). [Credits](../godot/expedition_credits.gd) reads the running engine's license, contributor copyright information and component license texts. See [Godot's distribution guidance](https://docs.godotengine.org/en/stable/about/complying_with_licenses.html). The headless credits test passed for the complete Godot and Cinzel texts. Inspect each platform's final build separately.
- **Mac launcher**. The inspected Apple Silicon launcher reported Go 1.26.5 and one external Go module, [google/uuid v1.6.0](https://raw.githubusercontent.com/google/uuid/v1.6.0/LICENSE). The compiler's vendored `golang.org/x/crypto`, `x/net` and `x/text` packages had identical licenses to the [Go toolchain](https://go.dev/LICENSE). The packager now copies `Go-LICENSE.txt`, `Go-PATENTS.txt` and `google-uuid-LICENSE.txt` into Contents/Resources before signing. It checks the binary module list for dependency changes. The copy and local signature checks passed on a disposable copy of an existing build. Rebuild archived applications before distributing them. See [Mac signing](EXPEDITION_SIGNING.md).
- **Production tools**. Blender, Python, NumPy, Pillow, SciPy, SoundFile and uv support asset production. The inventory identifies generated files and their source scripts. It does not license or redistribute these tools.

Verify the actual launcher and build dependency graph after compiler or dependency changes.

```sh
go version -m client/tmp/expedition-18768/Kithlands.app/Contents/MacOS/Kithlands
(cd server && go list -deps -f '{{if .Module}}{{.Module.Path}} {{.Module.Version}}{{else}}{{.ImportPath}}{{end}}' ./cmd/mill_preview | sort -u)
```

## Adding media

Record the author, original asset URL, exact version, download digest, license text and attribution requirements for each external input. Describe any transformations and map all outputs to the source. Include required notices in each applicable export. Update the inventory's explicit names and the recipe map as appropriate. For externally sourced files use a dedicated origin and license entry with a pinned hash. Run the audit and inspect the actual rendered or mixed result. Treat unexplained changes as pending review.
