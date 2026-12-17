# Keeping an accepted companion quest after replay

Alden completed the first story without an opening pledge, accepted Water on credit from Tess, gathered one wild sage and replayed the story to choose the second pledge. Previously the replay exposed bond_alden_1 and hid the accepted quest. The [reloaded journal in Chrome](journal.webp) now shows Water on credit pinned with one of three wild sage and the original reward. The replay pledge remains recorded.

TestMemorySurvivesLatePledge starts with a completed chapter count, accepts the quest through Tess, replays the council step, leaves and reloads. It gathers the remaining sage, investigates the well and completes the original delivery. TestMemoryLegacyBranchPriority checks older saves with progress but no acceptance marker and the precedence of completed openings.
