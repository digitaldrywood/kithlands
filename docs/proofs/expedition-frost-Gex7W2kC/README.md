# Ice reader and bell founder

Each comparison shows the earlier scene on the left and the revision on the right. The upper row uses the play camera. The lower row shows the landmark at closer range.

| Landmark | Mac Metal | Chrome WebGL 2 |
| --- | --- | --- |
| Veiled Court | [Ice reader’s register](vara-mac.webp) | [Ice reader’s register](vara-chrome.webp) |
| Drowned Cloister | [Bell founder’s span](sol-mac.webp) | [Bell founder’s span](sol-chrome.webp) |

Vara’s ice scribes keep promises in frozen ledgers. The brass dial has a break in its lower rim. Eight inscribed tablets hang from pins in the ice. Two cords are empty. The dial echoes the clock in the story and does not change the main quest location.

Sol’s offering chest faces a bronze bell. Look for the clapper, green patina under the bronze bands, depth marks on the piers and a section of coping in the rubble below the broken span. Each landmark still uses one mesh surface. In the two-site Chrome comparison the normal views stayed at 238 and 254 draw calls respectively.

## Nine cache views

| Platform | Play camera | Detail | Short frame samples |
| --- | --- | --- | --- |
| M1 Max Metal | [HUD](metal-play.webp) | [Landmarks](metal-detail.webp) | [Log](metal.txt) |
| Chrome on the same Mac | [HUD](chrome-play.webp) | [Landmarks](chrome-detail.webp) | [Log](chrome.txt) |

Read left to right, starting with Alden, Rook and Mira. The middle row shows Brin, Kest and Fenn. The bottom row shows Vara, Oren and Sol. The Kest view still crops the nest at the top during play. The arch at Oren and the ship at Alden are darker in Chrome. The close-up camera now follows the actual landmark anchor.

These are disconnected 1280 × 720 render studies. Alden stands beside each real chest, with the local harvest sites in place. The HUD can retain the original camp prompt. The clean shot hides the HUD, leader and sky overlay, then moves the camera. The two-site close-ups use a fixed offset from the chest. The full tour uses the model origin. Each 430 ms sample is for visual review only. Several Mac samples overlapped another build. The initial nine-site Mac run reported 19 resources still in use on exit. A verbose repeat finished without that error. The cause remains unconfirmed.

## Checks and replay

Use a disposable export with FIELD_PROFILE=1. For Mac set FIELD_HOLLOW=all and PROFILE_OUT to an absolute filename prefix before starting scripts/expedition.command mac. For web open the profile build with the query ?hollow=all. Wait for PROFILE finished and check for two captures per homeland. The 0 suffix marks play and 1 marks detail. The original hollow=1 close-up mode remains separate.

[Terrain check](clearance.txt) covered 291,741 floor and slope positions, all 27 resource contacts and the walkable boundaries around the two revised landmarks. The ice reader mesh has 4,536 triangles and the bell founder mesh has 2,505.

The separate production web build used FIELD_PORT=20224 ./scripts/expedition.command build. A scratch copy of client/e2e/expedition-turn.mjs used Vara/frost and Sol/leech in place of the default pair. Both passed [walk, diagonal, run and stop](stride.webp) and [reversal](return.webp) in their starting squares. Under concurrent load Vara initially moved 1.611 units on reversal, above the 1.6 test limit. The unchanged check on repeat measured 0.632 for Vara and 0.613 for Sol. Full journeys from spawn to the caches and physical Android hardware remain unverified.
