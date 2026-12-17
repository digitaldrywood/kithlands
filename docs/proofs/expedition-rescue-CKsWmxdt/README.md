# The guardian reward

[Rook’s rescue](rescue.webp) shows the unaided route above the guided one. Both started from the same isolated level-two save, with 32 XP before the first move. The first route used sixteen numbered inputs. The second used G for each move. The trial preview showed 19 XP on both routes and the mastery bonus cleared on the first guided move. The two runs finished at 51 XP with the restoration objective active. Only the unaided solution awarded five mastery.

[Alden’s victory](guardian.webp) used a separate save just before the last hit with three points of rested XP and two previous victories. Siltbell’s defeat raised XP from 25 to 38. The notice identified the three rested points within the total and the potion in the loot. The tracker showed the next task. The story text remains in the journal.

Inspected the trial and outcome in headless Chrome at 1280 × 720. TestGuardianVictoryNotice and TestGuardianAgreements failed before the fix in all nine homelands. Both passed after the fix, including hidden tracking, reward previews across a reload and a repeat settlement without a second payout. The trial input check and 46-scene export check passed headlessly. The native renderer and physical tablets were not used for this change.
