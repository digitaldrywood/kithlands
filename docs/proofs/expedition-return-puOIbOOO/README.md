# Turning before departure

[Five matched browser poses](turn.webp) show the previous instructor above and the updated one below. At 60 Hz the columns sample frames 32, 56, 80, 100 and 193. In the final column both actors have begun moving right. Only the lower actor has finished turning. The scene centers each actor on the same incline for comparison. This isolated Chrome study uses the nighttime lantern and the Alden model.

The instructor now turns during the last 2.4 seconds of the existing scheduled pause. Accepting a lesson while the instructor is at home or returning gives them 2.4 seconds to face the route before walking. An instructor already heading to the lesson continues immediately. Joining at the destination still lets the player train there. The player never moves automatically.

## Checks

- Run `nice -n 15 godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd"`. The return test alternates position update intervals of 100, 67, 133 and 100 ms with a visitor directly behind the direction of travel. [Readings](readings.txt) show the sum of backward displacement projected onto the actor’s forward axis after departure. The maximum across nine lineages at 30, 60 and 120 Hz fell from 0.447 m to 0.000 m at the recorded precision. The largest distance behind the last reported position was 0.383 m.
- From server, run `go test ./cmd/mill_preview -run '^Test(GuildRounds|Round|Pattern|MillInstructor)' -count=1`. TestRoundDepartures checks both scheduled headings against the next quarter metre of the actual route in 40 shifts. It also checks lessons joined at home, outbound and returning. TestGuildRounds reloads the first lesson during the turn after switching watches in each of ten settlements and checks arrival, local interaction and payment.

The simulation covers irregular updates on a straight return. It does not measure lateral foot slip at corners, packet loss or native rendering.
