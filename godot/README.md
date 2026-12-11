# The Old Mill prototype

Run `./scripts/old-mill.command` from the repository root on macOS with Go and Godot 4.7.2 available. The launcher imports the models and starts a single local encounter server on 127.0.0.1 port 18767. Close the game to stop it. No database or login is needed.

Use A/D, left/right, or click along the trail. Space, Enter or the button advances the walk and selects Attack on each turn. Replay resets the encounter. The server uses the existing Go combat implementation and shared class and monster records with a fixed random seed.

Press **1** for After the Rain, **2** for Autumn in Cadott or **3** for Enchanted Twilight. The upper right button cycles through the three looks during exploration or combat. Press **H** to hide or restore the interface. Replay returns to After the Rain. These are manual previews of the same scene under different conditions.

The Compatibility renderer keeps browser and Android in scope. Only the Mac editor runtime has been tested. Exported clients will need a reachable backend URL and platform-specific configuration. Movement is constrained to the bridge path. There is no inventory, progression, save, sound, interior or connection to a campaign.

## Source and verification

The three GLBs are original models. The mill generator loads the local architecture.py alongside it. Keep the exported mesh names stable. Earth, Grove, Basalt, MillWorks and MillWheel use vertex colors with procedural surface detail. Lamplight uses emissive glass. Godot adds the current, mist, spray and particle effects at runtime. Rebuild from the repository root with Blender 4.2 and reimport with Godot.

```sh
blender -b --factory-startup --python art/actors.py
blender -b --factory-startup --python art/mill.py
godot --headless --path godot --import
```

To play through the encounter automatically and inspect the rendered output, run the following with a graphical display. Each run gets a new directory.

```sh
out=$(mktemp -d)
MILL_PROOF="$out/mill" ./scripts/old-mill.command --write-movie "$out/play.avi" --fixed-fps 30 --quit-after 540
echo "$out"
```

Inspect the trail, look0 through look2, walk, battle, strike and end PNGs plus the movie. Check that the hero remains visible, the bridge is clear, the camera transitions smoothly and the server result matches the HUD.
