# The flock at Sunspool Farm

The farm follows completed quests in the company journal. Accepting a lead or reaching the kill count leaves the scene unchanged. The animals are scenery and cannot be targeted.

| Save restored in headless Chrome | What to look for beside Tess’s lodge |
| --- | --- |
| [Before The tainted shallows](dry-rest.webp) | The ewe and lamb wait beside the dry channel. |
| [After turning in The tainted shallows](waterline-arrival.webp) | Water fills the channel. [The pair approach and drink.](waterline-drink.webp) |
| [After A road for the flock](drovers-drink.webp) | The second pair join them. |
| [After The second toll](levy-rest.webp) | Three wool bales are stamped for market. |

From server/cmd/mill_preview run KITHLANDS_PASTURE_DIR=/path/to/new-empty-directory go test . -run '^TestSoloDroverRoad$' -count=1 using a private directory you created. From the repository root use the same environment variable with node client/e2e/expedition-turn.mjs 22415 --pasture=waterline on the web export. The four inputs are dry, waterline, drovers and levy. The fixture walks and fights through the route. The browser checks each saved journal and captures three moments with the normal gameplay camera. These views show different arrival positions and weather. They are not matched benchmark views.
