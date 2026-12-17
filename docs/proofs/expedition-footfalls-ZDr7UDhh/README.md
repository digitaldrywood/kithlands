# Courier ground contact

[Six matched frames](courier.webp) from an isolated 1280 × 720 Godot Web scene in headless Chrome. The top row shows the courier after the stop fix at 4729cfdc. The lower row shows the ankle and stride changes. The samples use frames 86, 92, 97, 103, 110 and 118 of the same outbound route at 60 Hz. Look at the lower edge of the trailing boot in columns four and five.

Each three-metre crossing now has six half-metre steps with a shorter swing as the courier departs and arrives. The supporting leg bends to keep the foot on the ground while the other swings through. The footwear uses the existing hero boot weights, and the contact shadow follows the articulated sole.

The old 60 Hz probe found up to 0.0813 local units of penetration at Rook’s boot. [Updated readings](contacts.txt) come from scripts/field_civic_test.gd in headless Godot. The worst absolute contact error at heel and toe was 0.0039 local units across all 24 trials. The maximum horizontal heel speed during the planted portion was 0.053 world units per second. Measurements use the contact markers, not every mesh vertex. The test covers level ground at the ordinary daytime pace. Slopes, weather speed changes, turning in place and the rest of the NPC routines still need review.
