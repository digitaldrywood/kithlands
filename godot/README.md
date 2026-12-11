# The Old Mill prototype

Run `./scripts/old-mill.command` from the repository root on macOS with Go and Godot 4.7.2 available. The launcher imports the models and starts a single local encounter server on 127.0.0.1 port 18767. Close the game to stop it. No database or login is needed.

Use A/D, left/right, or click along the trail. Space, Enter or the button advances the walk and selects Attack on each turn. Replay resets the encounter. The server uses the existing Go combat implementation and shared class and monster records with a fixed random seed.

The Compatibility renderer keeps browser and Android in scope. Only the Mac editor runtime has been tested. Exported clients will need a reachable backend URL and platform-specific configuration. Movement is constrained to the bridge path. There is no inventory, progression, save, sound, interior or connection to a campaign.

## Source and verification

The three GLBs are original models. Rebuild from the repository root with Blender 4.2 and reimport with Godot.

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

Inspect the trail, walk, battle, strike and end PNGs plus the movie. Check that the hero remains visible, the bridge is clear, the camera transitions smoothly and the server result matches the HUD.
