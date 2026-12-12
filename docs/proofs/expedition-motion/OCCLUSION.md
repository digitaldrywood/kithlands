# Camera occlusion trial

Keep occlusion culling disabled for this outdoor map. Opaque proxies
made the whole party vanish through the camera cutaway. Removing the
offending proxies restored the party in the sampled views, but saved
few draws and increased the CPU cost of drawing the viewport.

![Inn cutaway with no culling, opaque proxies and guarded proxies](inn-occlusion.webp)

The top row uses the shipping renderer. The second uses ten house boxes
inset 8 cm inside the walls, plus the actual triangles of 124 quarry
outcrops. The third disables any proxy whose bounds come within 2.5 m
of the camera or within 1.95 m of a ray from the eye to a party member.
Columns show the same bearing at default zoom, a low orbit and in close.
Without guards the close view drops from 168 to **three** visible draws.
Only shadows remain where the characters should be.

The cutaway shader in `sightline.gdshaderinc` deliberately discards
pixels near the camera and in front of party members. The CPU culler
has no access to those fragment decisions. Most settlement objects use
MultiMesh batches, so the experiment instantiates proxy geometry from
the actual batch transforms. Godot's [occlusion culling guide](https://docs.godotengine.org/en/stable/tutorials/3d/occlusion_culling.html)
explains the CPU and MultiMesh limitations.

## Measurements

Godot 4.7.2, Apple M1 Max, Metal Forward+, 1152 × 648. A private field
server loaded a disposable three-member save. After arrival the test
held game updates and moved the local actors together to the inn and
the quarry. It drove the real camera controller through four bearings
at each of the three lens and pitch combinations. Each view alternated
which setting was measured first, with five frames to settle and twelve
measured frames. For each row the draw and primitive counts sum one
visible-pass sample per view. CPU is the median across the twelve views
of the seventh ordered viewport CPU sample at each view, in ms.

| Area | Blockers | Draws | Primitives | CPU ms |
|---|---|---:|---:|---:|
| Inn | Off | 2,506 | 5,806,820 | 0.879 |
| Inn | Guarded | 2,459 | 5,728,242 | 1.232 |
| Quarry | Off | 2,431 | 5,054,113 | 0.748 |
| Quarry | Guarded | 2,389 | 4,993,511 | 1.104 |

![Quarry, shipping renderer above and guarded proxies below](quarry-occlusion.webp)

Guarding saved 1.9% of visible draws at the inn and 1.7% at the
quarry. CPU time rose by approximately 0.35 ms in both. The viewport
reported zero GPU timings here, so there is no GPU or whole-frame
speedup claim. Guarding cost during camera movement is excluded, as are
moving enemies or targets, other worlds, WebGL and Android. The
guarded proxy setup took 29 ms before the first orbit sample.

A separate exploratory run using all 201,600 terrain triangles, actual
mill and building meshes and quarry outcrops cost 71 ms to prepare.
Terrain alone increased median measured viewport CPU by 0.33–0.44 ms
across camp, village and quarry. That first pass used fixed test order
and still had streaming variation, so the table uses the smaller paired
experiment instead.

Retain the current range limits, engine frustum rejection, grouped
terrain patches and [off-camera animation throttling](README.md#patrols-outside-the-camera).
Revisit opaque occluders for enclosed interiors with solid partitions
that never cut away or open. Include targeting, moving camera and GPU
timing before enabling them.

## Repeat

In an imported Godot project, prepare a new save outside production.

```sh
out=$(mktemp -d "$PWD/client/tmp/occlusion-XXXXXXXX")
(cd server && KITHLANDS_PARTY_FIXTURE="$out/party.json" \
  go test -count=1 ./cmd/mill_preview -run '^TestPartyFixture$')
(cd server && go run ./cmd/mill_preview -field -save "$out/party.json" \
  -shared ../shared -port 0 -report-port)
```

With that disposable server running, set FIELD_PORT to the reported
number and run the following from the repository root in another shell.
Set UNGUARDED=1 to reproduce the missing party. Each invocation creates
a fresh capture directory. The harness is external to the shipped game.

```sh
capture=$(mktemp -d "$PWD/client/tmp/camera-XXXXXXXX")
OCCLUSION_OUT="$capture" FIELD_PORT="$FIELD_PORT" godot --path godot \
  --script "$PWD/scripts/field_occlusion_profile.gd" --resolution 1152x648 \
  --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy \
  --max-fps 50 >"$capture/game.log" 2>&1
```
