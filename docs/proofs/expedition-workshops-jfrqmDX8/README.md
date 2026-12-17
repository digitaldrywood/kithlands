# What comes back when the roads are safe?

Accept the local hunt, clear both types of patrol and walk back to the quest giver. Press F to speak and choose Complete quest. Look beside the quest giver while the receipt is still open. The change stays when you return.

| Hunt | Before payment | Receipt | After payment | Reload |
| --- | --- | --- | --- | --- |
| Candlefen · Before the nets go out | [Torn net](brine-before.webp) | [Tavi](brine-paid.webp) | [First catch](brine-after.webp) | [Net](brine-reloaded.webp) |
| Hartwood · Honey on the road | [Split wheel](rowan-before.webp) | [Perrin](rowan-paid.webp) | [Covered cart](rowan-after.webp) | [Cart](rowan-reloaded.webp) |
| Sootscar · The charcoal run | [Empty rack](clinker-before.webp) | [Enna](clinker-paid.webp) | [Fuel delivery](clinker-after.webp) | [Rack](clinker-reloaded.webp) |
| Cloudbreak · Silence on the ridge | [Empty bell ropes](rime-before.webp) | [Neri](rime-paid.webp) | [Three bells](rime-after.webp) | [Bells](rime-reloaded.webp) |

Each row starts with a separate save from TestWildJourney. In isolated headless Chrome at 1087 × 843, each turn-in sent one completion request. The browser test checked the saved completion mark, reloaded the page and captured the result. The outer views use H to hide the interface. Compare the Cloudbreak portrait [before](../expedition-courier-nAEgFo7a/portrait624.webp) and [after](../expedition-courier-nAEgFo7a/portrait627.webp) the camera fix. Native captures remain pending.

TestHuntWorkshopAccess checks paths from every arrival and restores a character saved inside each new obstacle. TestWildDistrictHunts checks the ending in the conversation and journal and prevents a second payout. Run scripts/field_road_test.gd with Godot headless and shared/field_wilderness.json to check placement, geometry and replacement on a change of state.
