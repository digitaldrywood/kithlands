# The Old Mill

From this checkout on macOS, double-click `scripts/old-mill.command` or run it in Terminal. The launcher needs Go and Godot 4.7.2 on PATH. It builds the local Go server, imports the models and opens the game. Close the game to shut down the server on 127.0.0.1 port 18767.

For a browser panel, install the matching Godot Web export templates and run `./scripts/old-mill-web.command`. Leave the server running and open [The Old Mill](http://127.0.0.1:18767/) in Codex. Use **Reconnect** if the initial request times out. Stop the server with Ctrl+C before switching launchers. Both use the same port and local save.

The server saves after each accepted action, including mid-fight, to `~/Library/Application Support/Kithlands/old-mill.json`. Position, formation, lighting and selected leader are local presentation choices and reset on launch. To play a fresh run without changing the default adventure, choose a separate file with `MILL_SAVE="$(mktemp -d)/run.json" ./scripts/old-mill.command`. No database or account is required.

## First expedition

1. Plant flax at the camp garden and gather mint across the trail. Two camp chores or one victory ripens the crop.
2. Hunt the Mill Bat. Use Attack and watch for the warning to Guard. A potion treats the most injured living ally.
3. Recruit Rook, harvest flax and weave gear. Each weave consumes a mint and a flax. The first five strengthen Alden's armor and power. Each craft also brews a potion.
4. Rest to restore the company and regrow mint. Beat the Rafter Stalker and recruit Mira.
5. Hunt the Belfry Queen. Alden holds the front line while standing, Rook casts Spark and Mira heals automatically. Repeat the hunt for stronger drops. Loot upgrades equip automatically.

## Controls

- Walk along the trail with WASD, the arrow keys or a ground click. Click stations or use the action bar to walk over and interact. Space or Enter selects the highlighted action.
- Select a party card or press Tab to change the walking leader. Use F or the formation button to alternate between wedge and column. Combat uses fixed role positions.
- Use 1, 2 and 3 for After the Rain, Autumn in Cadott and Enchanted Twilight. H toggles the interface. M toggles sound cues.

This single-player prototype covers one trail between camp and the mill. The Go preview uses the existing combat, magic and equipment data with separate preview progression in `shared/mill_preview.json`. It does not connect to the Phaser campaign. The browser version runs locally on the Mac. Remote hosting and Android still require a reachable backend and platform testing.

## Source and verification

The GLBs are original models. The mill generator loads the sibling architecture.py. Keep baked mesh names stable for the material assignments in atmosphere.gd. Rebuild from the repository root with Blender 4.2.

```sh
for source in actors companions camp mill; do
  blender -b --factory-startup --python-exit-code 1 --python "art/$source.py"
done
godot --headless --path godot --import
```

Run the scripted gameplay tour with a graphical display. Proof mode always uses a temporary save.

```sh
out=$(mktemp -d)
MILL_PROOF="$out/mill" ./scripts/old-mill.command --write-movie "$out/play.avi" --fixed-fps 30 --quit-after 3200
echo "$out"
```

Look for OLD MILL COMPLETE and three wins. Inspect the camp, crops, crafted gear, recruits, formation, boss, victory and movie. Confirm a clean path, distinct party members, readable health bars and the correct equipped loot.
