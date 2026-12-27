# Expedition systems audit · December 12, 2026

December 27 update. [Start fresh now opens another page after nine saves](EXPEDITION_PROGRESS.md#december-27--a-tenth-adventure). The old company stays playable in its own slot. The [Adventures menu](EXPEDITION.md#play-from-this-checkout) now supports exact-name deletion of solo saves. Starting fresh still requires an empty slot. The findings below describe December 12.

Reviewed [the expedition checklist](EXPEDITION_GOAL.md) at `f93eb7ea` on `codex/old-mill-3d`. This is a review of the Godot expedition, Go field service, shared data and existing proof. The older Phaser and turn-based equipment screens do not count here. Go filenames below are under [server/cmd/mill_preview](../server/cmd/mill_preview). No new simulation, export or player-save mutation was needed for the audit.

**Of 15 open lines in sections 6, 8, 9 and 10, eight have an implementation, five need narrower wording or further acceptance, and two lack the requested behavior.** One already checked item, gear level requirements, needs reopening. This review leaves the primary checklist unchanged. A working mechanism alone cannot establish that the whole presentation is polished.

## 6 · Equipment

| Open line | Finding | Evidence and remaining test |
|---|---|---|
| Item levels | Implemented | `field_economy.go` assigns company level on a roll and scales power or armor. [Ornaments](../godot/field_ornaments.gd) gain detail at 4 and 8. The inspected trinket screen shows Level 7. This is a rolled item level. |
| Primary and secondary attributes | Partial | `gearStats` and five affixes affect power, armor and mana regeneration. Set thresholds, trinket triggers and talent effects exist. There is no distinct primary-to-derived attribute model or second family of item ratings. Decide which extra tradeoffs matter before adding more numbers. |
| Regional equipment styles | Implemented as style families | Seven sets in [the economy catalog](../shared/field_economy.json) have distinct livery, hem cuts and family-specific geometry in `field_armor.gd` and `field_ornaments.gd`. The styles overlap classes and homelands. A guaranteed locally identifiable outfit per homeland is unproven. Compare pieces on the same wearer at the same rarity, level and camera angle. |
| Enchantments | Implemented | `field_artifice.go` quotes station costs, checks applicability, consumes resources and saves the applied enchant. `TestArtificeLifecycle` and `TestWorkbenchAlternativesAndStaleOrder` cover the treatment flow. Trinkets pair a block or dodge trigger with a socket reward. |
| Equipment tooltips | Partial | [Satchel rows](../godot/satchel.gd) expose a name and short hint. Slot hover shows the name and possible upgrade. Full numbers, set thresholds, exclusions, modifiers and comparisons require selection. Test a consistent detailed preview on hover, keyboard focus and touch hold. |
| Loot inspection | Implemented after acquisition | Satchel → Inspect gear opens [the equipment view](../godot/equipment.gd), with try-on, comparison, treatment and lock controls. Journal receipts record loot text. An immediate jump from the drop notice or receipt to that exact roll would improve discovery, especially for duplicate names. |
| Inventory sorting and filtering | Implemented | The bag cycles arrival, name, rarity and value. `equipment.gd::bag_filter` separates equipment, other goods, equipped pieces, hero packs, locks and upgrades. Check retained selection and scroll position after a sale, salvage or equip. |

**Reopen level requirements.** [The equip check](../server/cmd/mill_preview/armor.go) checks pack ownership, role and armor proficiency. It does not compare required wearer level to the hero’s trained level. A positive item level on load and recipe profession requirements do not enforce wearable level. Add a separately defined minimum if intended. Verify the same low-level reserve hero gets a clear rejection on equip and kit swap, can equip at the threshold, and can reload an older kit without losing it. Avoid silently making existing high-level company drops unusable.

**Keep the slot and armor work under visual review.** The base catalog has 15 slots including two rings, 78 equipment templates, six rarities and seven sets. `TestEveryCareerCanFillEverySlot`, `TestEquipmentOwnership`, `TestSetThresholdsAndRings` and `TestGearChangeMatchesActualStats` cover mechanics. The 27-path starter comparison in [the progress log](EXPEDITION_PROGRESS.md) covers starter looks. It does not establish every equipped piece survives running, swimming and casting without clipping. Compare identical heroes before and after a single slot change in the field and on the inspection stage. Check wrists, rings, cloak and tail attachments first. The reviewed browser image `client/tmp/gemcheck-1797094465784-trinket.png` shows all slot controls, a levelled trinket, its trigger and reward, and the treatment row. Several slots are empty.

Named board rewards, trophy hunts and class-fitted prizes exist. Ordinary boss kills can also roll from the shared pool. `TestHuntFromBoss` and `TestHuntContractChampion` establish dedicated rewards without implying every boss has exclusive equipment.

## 8 · Character creation and progression

| Open line | Finding | Evidence and remaining test |
|---|---|---|
| Character management | Implemented within a company | Roster, class changes, reserve swaps, per-hero equipment and packs, restyling, talent choices and profiles are present. F8 manages nine independent company slots with copying into free slots. See `classes.go`, `shelf.go`, `TestCopyAdventure` and [the company shelf](../godot/company_shelf.gd). Companions retain authored names. There is one hero identity per recruit in a company. |
| Clear, deliberate reset | Missing for occupied companies | An empty slot starts a fresh founder. Creation Reset changes the appearance draft. Copy current needs a free destination. There is no confirmed, recoverable restart for an occupied slot, especially once all nine fill. Test identification of the exact company, cancel, recovery copy, restart, restore and unaffected neighboring slots on disposable files only. |

[54 completed starter runs](RECRUITMENT_AND_RECOVERY.md) covered all 27 valid hero/class pairs as both founder and recruit, including cold reload. New starters begin at level one. Party levels synchronize through ten after recruitment. Personal training then matters. `roster.go::signatures` requires company level four and a trio outside solo mode. `lessons.go` selects instructor lessons by class. The runs used guided puzzle solutions and two recruiting founders. They establish completion, but leave unaided discovery and whether each opening teaches its specific class to a new player open. [The migration soak](SAVE_MIGRATION_SOAK.md) separately covers 856 archived saves, 64 resumed story checkpoints and 18 turn-based fixtures.

## 9 · Combat and party control

| Open line | Finding | Evidence and remaining test |
|---|---|---|
| Clear enemy targeting | Partial acceptance | Click or tap, engage, cycle, clear, focus readout and selection rings exist. [The pointer handler](../godot/expedition.gd) chooses the nearest projected actor center inside a radius. Server cycling sorts living candidates in range by distance. Test two same-name enemies at different depths, a partially occluded caster, camera rotation, target death and touch selection. Inspect the ring, target frame and actual recipient together. |
| Global cooldowns where appropriate | No explicit shared recovery timer | `field_combat.go::readinessAt` has skill cooldowns and cast locks. Basic attacks have separate recovery. Instant actions do not have a general shared lock. Decide whether rapid instant sequences are a problem. If warranted, test a per-hero window with explicit interrupt rules, simultaneous companion actions and F1–F3 handoffs. Preserve real-time party control. |
| Visually satisfying spell effects | Partial acceptance | [The progress log](EXPEDITION_PROGRESS.md) records live hazard frames and an isolated projectile. The reviewed Chrome frame `client/tmp/storm-1797097824467-0.png` shows two separated zones, the target cast and a different personal impact timer. It does not establish readability of overlapping heals, projectiles, control effects and allied casts on dark and bright terrain. |
| Appropriate combat audio | Partial acceptance | [Audio audit](EXPEDITION_AUDIO_AUDIT.md) covers routing, creature calls, impacts, throttling, bus capture and score transitions. Verify a real fight by ear on both desktop and browser with music and ambience enabled. Check a warning, interrupt, guard, damage, heal and defeat without relying on the HUD. |
| Support | Implemented in the healer slot | With a saved active profile and healing enabled, a Field Alchemist can shield a threatened party before impact. It checks timing and existing guard. A support-only profile suppresses automatic Mirror ward damage. |
| Hybrid | Implemented in the healer slot | A Fen Druid can spend surplus mana on an engaged pack or elite. It checks every affected foe’s threat again at impact and can withhold damage while healing. The damage switch also covers Graft. |

[Support and hybrid tests](SUPPORT_AND_HYBRID.md) recorded 30 proactive wards and 15 offensive blooms over 18 successful veteran runs. These are alternate jobs in the existing trio. The active roster still permits one defender, one damage dealer and one healer. A class change cannot create a second simultaneous healer or damage dealer.

**Action bar.** F9 → Action keys remaps nine bindings. Animated remaining time, hovered or held skill information and unlock requirements exist in `field_hud.gd`. Skill order itself stays fixed. A direct rearrangement test only makes sense if slot movement is intended beyond rebinding.

**Balance remains open.** The [full profile pilgrimage](SUPPORT_AND_HYBRID.md) reached camp across 289 Normal encounters with no downs and minimum HP 33%. In the [108-attempt veteran comparison](STORMBREAK.md), the level-ten column cleared 27/27 Normal boards and 18/27 Tempest boards. Spread and evasive orders cleared 27/27 Tempest. The new patrol opening lowered the column’s median minimum HP from 44% to 31% while its clear count held steady. Prepared veterans also cleared 27/27. Challenge is sensitive to positioning, but skilled automation still coasts on several routes. Compare a less coordinated controller and multiple earned gear levels before increasing pressure. Count simultaneous wipes even if camp recovery occurs in the same tick.

## 10 · Gathering, professions and economy

All checklist lines are marked complete. [Trade projects](CRAFT_PROJECTS.md), [the pilgrimage](PILGRIMAGE.md), `TestGuildProjects`, `TestWorkshopHarvest`, `TestFieldGarden`, `TestFieldTradeAtMastery`, `TestFieldTradeLoop` and `TestSurveyPerCompany` support a connected loop. Twelve trade tracks include the requested eleven plus Weaving. The base economy file lists eight before the other data is assembled. The progress log records the later twelve-project route. Earlier eleven-project evidence alone is insufficient for Logging.

- **Storage scope.** `fieldBank.Goods` saves shared quantities. Hero lockers manage equipment. No separate deposit and withdrawal flow for materials was found. Shared storage satisfies persistence. A physical storehouse would be an additional feature.
- **Finding resources.** Learned trade, guild rank or a matching active hero passive enables a filter. The overlay defaults off. `field_survey.go::surveySite` omits solo stories, contracts and rescue journeys. Test whether players understand that exception. With tracking off, find one plant, ore seam, timber source and fishing location by sight at normal zoom. Repeat at night and in rain. Resource naming should appear on deliberate inspection or interaction.
- **Crafted value.** Project perks, quality rolls, provisions, merchant trade and tool progression exist. The route evidence does not compare an earned crafted item with natural drops at equal progression across all careers. Compare time, material cost, actual net stat gain, consumable use and resale at early, middle and veteran milestones. The focused trade route in `PILGRIMAGE.md` recorded roughly 30% waiting for resources, crops and shifts. Recheck with mixed questing before altering timers.

## Suggested order

1. Resolve the wearable level rule and specify safe restart behavior before changing saved data.
2. Test crowded targeting and simultaneous spell and audio cues on desktop and touch. Use the same encounter for each comparison.
3. Compare item and gathering readability in the field, then test veteran crafting value against dropped equipment.
4. Decide whether a shared recovery window or a deeper attribute model improves those observed play problems. Keep existing controller handoffs, difficulty choices and old saves in the regression set.
