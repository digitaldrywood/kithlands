# Transform Kithlands into a visually exceptional, substantial, polished,
playable 3D fantasy RPG with professional-quality rendering, immersive
environments, detailed characters, deep equipment progression and engaging
real-time party combat.

Treat this as a multi-hour autonomous game development initiative. Continue
working through all phases until the acceptance criteria are satisfied.
Do not stop after completing an individual milestone, producing a plan,
implementing scaffolding, or demonstrating a single feature.

Use parallel sub-agents extensively throughout the project. Coordinate their
work, review their output, integrate changes, resolve conflicts, continuously
playtest and assign additional work as agents finish.

Take ownership of both implementation and visual quality. Be critical of
your own work. If something looks mediocre, improve it before considering
it complete.

============================================================
1. RESEARCH AND TECHNOLOGY
============================================================

Research current best practices for high-quality, performant 3D game
development using freely available and open-source technology.

Investigate Theo's T3 Slopwater / Fishslop Astra 6.3 demonstration and
published game, particularly its procedural shaders, terrain, atmospheric
lighting, bloom, underwater effects and exceptional visual presentation.

Use those techniques as inspiration for original Kithlands rendering.

Retain Godot, Blender and the authoritative Go backend unless concrete
visual and performance experiments demonstrate a compelling reason
to change technologies.

Research, evaluate and install appropriate trustworthy free tools, plugins,
MCP integrations and Codex skills for:

- [ ] Godot development
- [ ] Blender automation
- [ ] Procedural 3D modeling
- [ ] Character modeling and rigging
- [ ] Skeletal animation
- [ ] GLSL and Godot shaders
- [ ] Physically based rendering
- [ ] Procedural terrain
- [ ] Vegetation generation
- [ ] Texture generation and processing
- [ ] Asset optimization and compression
- [ ] Visual benchmarking
- [ ] Automated gameplay testing
- [ ] Game UI and UX
- [ ] Performance profiling

Use AI-assisted asset creation and procedural generation wherever they
improve quality.

Use properly licensed free assets and scanned materials from sources
such as Poly Haven and ambientCG where appropriate.

Maintain an asset provenance and licensing manifest.

Do not introduce paid subscriptions, mandatory cloud dependencies,
unauthorized copyrighted assets or unnecessary proprietary dependencies.

============================================================
2. ESTABLISH AN EXCEPTIONAL VISUAL BENCHMARK
============================================================

Before expanding the number of worlds, establish two exceptional,
fully playable visual benchmark environments.

FIRST BENCHMARK — GLASSHOUSE HOLLOW

Create a breathtaking aquatic fantasy environment featuring:

- [ ] Detailed underwater terrain
- [ ] Procedurally blended sand, rock, coral and sediment
- [ ] Animated water caustics
- [ ] Bioluminescent vegetation
- [ ] Schools of moving fish
- [ ] Floating organic particles
- [ ] Light shafts penetrating the water
- [ ] Atmospheric depth and underwater scattering
- [ ] Flowing aquatic vegetation
- [ ] Ancient submerged architecture
- [ ] Glowing magical artifacts
- [ ] Detailed aquatic inhabitants and enemies
- [ ] Environmental storytelling
- [ ] A visually impressive combat encounter
- [ ] An adjustable cinematic gameplay camera
- [ ] A compelling starting quest

SECOND BENCHMARK — ASHFALL ORCHARD

Create a dramatic volcanic fantasy environment featuring:

- [ ] Flowing molten lava
- [ ] Procedural volcanic rock and obsidian
- [ ] Emissive cracks and cooling lava
- [ ] Dynamic illumination from lava
- [ ] Drifting embers and ash
- [ ] Heat distortion
- [ ] Smoke and atmospheric scattering
- [ ] Volcanic vegetation
- [ ] Distinctive architecture
- [ ] Detailed volcanic inhabitants and enemies
- [ ] Environmental storytelling
- [ ] A visually impressive combat encounter
- [ ] A compelling starting quest

Capture identical before-and-after camera views with and without the HUD.

Inspect the screenshots yourself at full resolution.

Iterate repeatedly on composition, materials, lighting, geometry,
atmosphere and performance.

Compare native Mac and browser rendering.

These environments must demonstrate a substantial visual improvement
over the existing game before applying the rendering pipeline to the
remaining regions.

Do not accept recoloring, additional primitive geometry, increased
saturation or excessive glow as sufficient visual improvement.

============================================================
3. ADVANCED RENDERING ENGINE
============================================================

Develop a reusable rendering and shader library covering:

- [ ] Physically based materials
- [ ] Albedo, normal, roughness and ambient occlusion maps
- [ ] Procedural surface variation
- [ ] Terrain splat mapping and material blending
- [ ] Macro and micro texture detail
- [ ] Triplanar mapping where appropriate
- [ ] Height and slope-based material transitions
- [ ] Wetness, weathering, erosion and surface accumulation
- [ ] Dynamic lighting
- [ ] Selective bloom and emissive materials
- [ ] Local illumination from magical objects and environmental sources
- [ ] Contact shadows
- [ ] Ambient occlusion
- [ ] Atmospheric perspective
- [ ] Volumetric effects and efficient browser approximations
- [ ] Light shafts
- [ ] Water reflections and refraction
- [ ] Animated caustics
- [ ] Wind-responsive vegetation
- [ ] Environmental particles
- [ ] Cinematic tone mapping and color grading
- [ ] Day and night transitions
- [ ] Region-specific weather
- [ ] Rain, snow, fog, ash and storms
- [ ] Distance-based detail reduction

Ensure emissive objects affect their surroundings convincingly.

Make the world feel alive, grounded, atmospheric and cohesive.

Avoid flat surfaces, repetitive textures, excessively saturated colors,
plastic materials, obvious procedural repetition and primitive-looking
geometry.

Develop at least three configurable graphics profiles:

- [ ] Ultra — native Mac
- [ ] High — browser and capable tablets
- [ ] Performance — lower-powered devices

Preserve a consistent art direction across all profiles.

============================================================
4. CHARACTER AND CREATURE PRODUCTION
============================================================

Bring all playable races and enemy families to a substantially higher
visual standard.

Use Blender and appropriate procedural modeling workflows to create
original, detailed, production-quality 3D assets.

Improve:

- [ ] Anatomy and proportions
- [ ] Facial structure
- [ ] Eyes, hair, beards and expressions
- [ ] Hands, feet and extremities
- [ ] Skin, scales, bark, fur and other organic materials
- [ ] Anatomically appropriate joints
- [ ] Character silhouettes
- [ ] Race-specific anatomy
- [ ] Skeletal rigging
- [ ] Skin weighting
- [ ] Clothing deformation
- [ ] Equipment attachment
- [ ] Character customization
- [ ] Visible individuality between characters

Maintain a diverse set of original playable societies including aquatic,
volcanic, treant, human, dwarven, elven, ogre and frost-oriented peoples,
along with other established races.

Each race must have distinctive:

- [ ] Physical characteristics
- [ ] Movement
- [ ] Posture
- [ ] Cultural identity
- [ ] Architecture
- [ ] Clothing
- [ ] Equipment design
- [ ] Starting environment
- [ ] Racial traits
- [ ] Available classes
- [ ] Gathering or combat advantages

Preserve meaningful race and class restrictions.

Improve enemies with anatomically convincing models, distinct silhouettes,
behavior, animations and regional variations.

Include elite enemies, uncommon creatures and memorable bosses.

============================================================
5. ANIMATION AND MOVEMENT
============================================================

Implement convincing, smoothly blended animations for:

- [ ] Idle breathing and looking around
- [ ] Walking
- [ ] Running
- [ ] Turning
- [ ] Starting and stopping
- [ ] Basic attacks
- [ ] Class-specific attacks
- [ ] Spellcasting
- [ ] Blocking
- [ ] Dodging
- [ ] Taking damage
- [ ] Healing
- [ ] Death
- [ ] Revival
- [ ] Gathering
- [ ] Mining
- [ ] Fishing
- [ ] Crafting
- [ ] Interacting with objects
- [ ] Equipment inspection
- [ ] Celebration and emotes

Address sliding feet, clipping, stiffness, floating equipment,
unconvincing transitions and incorrect attachment positions.

Make movement feel weighted, responsive and physically grounded.

Develop appropriate movement for nonhuman races and creatures.

============================================================
6. DEEP EQUIPMENT AND ITEMIZATION
============================================================

Build a meaningful RPG equipment system with independent visible slots.

Include:

- [ ] Head
- [ ] Shoulders
- [ ] Chest
- [ ] Back and cloak
- [ ] Wrists
- [ ] Hands
- [ ] Waist
- [ ] Legs
- [ ] Feet
- [ ] Main hand
- [ ] Off hand
- [ ] Neck
- [ ] Rings
- [ ] Trinkets

Create physically distinct armor categories:

- [ ] Cloth
- [ ] Leather
- [ ] Mail
- [ ] Plate

These must have genuinely different geometry, construction, silhouettes,
materials, thickness and movement.

Changing classes on the same race must immediately and obviously change
the character's physical appearance.

Build modular equipment that visibly changes the character in gameplay,
character creation and the equipment inspection screen.

Develop:

- [ ] Class-specific armor proficiency
- [ ] Level requirements
- [ ] Item rarity
- [ ] Item levels
- [ ] Primary and secondary attributes
- [ ] Meaningful stat comparisons
- [ ] Equipment set bonuses
- [ ] Magical properties
- [ ] Crafted equipment
- [ ] Regional equipment styles
- [ ] Unique boss rewards
- [ ] Upgrade paths
- [ ] Enchantments
- [ ] Salvaging
- [ ] Appearance customization
- [ ] Equipment tooltips
- [ ] Loot inspection
- [ ] Inventory sorting and filtering

Make acquiring new equipment exciting and visibly rewarding.

Ensure starter characters begin at level one with genuinely basic,
appropriate equipment.

============================================================
7. WORLD DEVELOPMENT
============================================================

Apply the approved benchmark rendering quality to every existing
starter region.

Each region must feel like a distinct civilization with its own:

- [ ] Geography
- [ ] Climate
- [ ] Lighting
- [ ] Architecture
- [ ] Vegetation
- [ ] Wildlife
- [ ] Resources
- [ ] Economy
- [ ] Settlements
- [ ] History
- [ ] Customs
- [ ] NPCs
- [ ] Enemies
- [ ] Music and environmental sound
- [ ] Quest themes
- [ ] Regional crafting specializations

Develop substantial, explorable regions containing:

- [ ] Villages and settlements
- [ ] Roads and trails
- [ ] Rivers and lakes
- [ ] Mountains and valleys
- [ ] Caves
- [ ] Ruins
- [ ] Hidden paths
- [ ] Treasure
- [ ] Gathering locations
- [ ] Farms
- [ ] Workshops
- [ ] Environmental puzzles
- [ ] Rare encounters
- [ ] Regional bosses
- [ ] Interesting landmarks

Use handcrafted world composition combined with controlled procedural
variation.

Develop replayable dungeons with seeded layouts, meaningful room
variation, encounters, puzzles, treasure and bosses.

Prevent procedural generation from producing empty, repetitive or
incoherent environments.

Provide meaningful travel between regions and eventually a connected
world.

============================================================
8. CHARACTER CREATION AND PROGRESSION
============================================================

Create a polished zero-state experience for completely new players.

Support:

- [ ] New game
- [ ] Character creation
- [ ] Race selection
- [ ] Class selection
- [ ] Character naming
- [ ] Appearance customization
- [ ] Rotatable, zoomable 3D character preview
- [ ] Class-specific equipment previews
- [ ] Racial trait explanations
- [ ] Class difficulty and playstyle descriptions
- [ ] Character management
- [ ] Multiple characters
- [ ] Save and continue
- [ ] Clear, deliberate reset options

All new characters begin at level one.

Characters start with minimal basic abilities and progressively earn
additional attacks, spells, talents and utility abilities.

Area-of-effect abilities and advanced combat mechanics should become
available later as encounter complexity increases.

Develop meaningful talent choices, class specializations and progression.

Each starter campaign should introduce its race, culture, class mechanics
and homeland before unlocking that character for the broader party.

Allow players to recruit and combine characters from completed starter
campaigns.

============================================================
9. REAL-TIME COMBAT AND PARTY MANAGEMENT
============================================================

Develop responsive, satisfying real-time combat inspired by established
fantasy RPG mechanics.

Include:

- [ ] Automatic engagement within appropriate range
- [ ] Clear enemy targeting
- [ ] Target selection indicators
- [ ] Intelligent movement into attack range
- [ ] Visible movement paths
- [ ] Obstacle-aware pathfinding
- [ ] Threat and aggro
- [ ] Enemy awareness and pursuit
- [ ] Enemy leashing
- [ ] Melee and ranged combat
- [ ] Interruptible abilities
- [ ] Cast times
- [ ] Cooldowns
- [ ] Global cooldowns where appropriate
- [ ] Buffs and debuffs
- [ ] Status effects
- [ ] Damage over time
- [ ] Healing over time
- [ ] Area-of-effect attacks
- [ ] Telegraphs for dangerous abilities
- [ ] Meaningful movement during combat
- [ ] Visually satisfying spell effects
- [ ] Distinct impact feedback
- [ ] Appropriate combat audio

Provide a configurable action bar with visible, animated cooldowns,
hotkeys, tooltips and unlock requirements.

Implement intelligent party members with distinct roles:

- [ ] Tank
- [ ] Melee damage
- [ ] Ranged damage
- [ ] Healer
- [ ] Hunter
- [ ] Support
- [ ] Hybrid

Support party selection, group movement, individual commands,
formations, focus targeting, defensive behavior and tactical control.

Make difficult areas require meaningful party composition and coordination.

Investigate and correct the current balance issue where automated
campaigns can complete hundreds of encounters without a character
being knocked down.

Do not artificially inflate difficulty through health increases alone.

============================================================
10. GATHERING, CRAFTING AND ECONOMY
============================================================

Build a connected, rewarding profession and economy system.

Include:

- [ ] Herbalism
- [ ] Mining
- [ ] Logging
- [ ] Fishing
- [ ] Farming
- [ ] Cooking
- [ ] Alchemy
- [ ] Blacksmithing
- [ ] Leatherworking
- [ ] Tailoring
- [ ] Enchanting

Implement:

- [ ] Profession progression
- [ ] Profession-specific tools
- [ ] Resource rarity
- [ ] Region-specific materials
- [ ] Resource respawning
- [ ] Crafting recipes
- [ ] Recipe discovery
- [ ] Crafting quality
- [ ] Rare ingredients
- [ ] Crafting stations
- [ ] Equipment creation
- [ ] Consumables
- [ ] Trading
- [ ] Merchants
- [ ] Selling and buying
- [ ] Resource storage
- [ ] Farming plots
- [ ] Plant growth and harvesting

Gathering resources must be visually recognizable in the world without
permanent floating text labels.

Allow players with appropriate professions to enable resource tracking
on the minimap.

Make crafted equipment and consumables genuinely useful throughout
progression.

============================================================
11. USER INTERFACE AND EXPERIENCE
============================================================

Redesign and polish the interface into a cohesive, professional fantasy
RPG experience.

Improve:

- [ ] Character creation
- [ ] Main menu
- [ ] HUD
- [ ] Action bars
- [ ] Party frames
- [ ] Target frames
- [ ] Inventory
- [ ] Equipment inspection
- [ ] Talent selection
- [ ] Spellbook
- [ ] Quest journal
- [ ] Crafting
- [ ] Trading
- [ ] Loot windows
- [ ] Dialogue
- [ ] World map
- [ ] Tooltips
- [ ] Settings
- [ ] Loading screens

Create a beautiful circular minimap with:

- [ ] Adjustable transparency
- [ ] Adjustable scale
- [ ] High-quality icons
- [ ] Party members
- [ ] Direction indicators
- [ ] Optional quest tracking
- [ ] Profession-based resource tracking
- [ ] Class-specific tracking abilities
- [ ] Zoom controls
- [ ] No default monster radar

Reduce visual clutter, excessive labels and oversized panels.

Allow players to appreciate the world.

Provide adjustable camera zoom, rotation, appropriate collision handling,
HUD visibility controls and a screenshot/photo mode.

Support keyboard, mouse and touch interaction.

============================================================
12. AUDIO AND ATMOSPHERE
============================================================

Develop a cohesive audio experience using appropriately licensed,
original or procedurally generated audio.

Include:

- [ ] Region-specific ambient sound
- [ ] Dynamic environmental audio
- [ ] Footsteps appropriate to terrain
- [ ] Equipment movement
- [ ] Combat impacts
- [ ] Spell effects
- [ ] Creature sounds
- [ ] Gathering and crafting sounds
- [ ] UI feedback
- [ ] Exploration music
- [ ] Combat music
- [ ] Boss music
- [ ] Smooth transitions between audio states

Provide independent volume settings and accessible audio controls.

============================================================
13. PERFORMANCE, COMPRESSION AND DISTRIBUTION
============================================================

Research and implement appropriate optimization techniques including:

- [ ] Mesh optimization
- [ ] Level-of-detail models
- [ ] Geometry instancing
- [ ] Texture atlases
- [ ] GPU texture compression
- [ ] Efficient normal maps
- [ ] Shared materials
- [ ] Occlusion culling
- [ ] Frustum culling
- [ ] Shader optimization
- [ ] Asset streaming
- [ ] Region-based loading
- [ ] Lazy loading
- [ ] Compressed web delivery
- [ ] Efficient animation storage
- [ ] Memory management
- [ ] Shader prewarming

Investigate KTX2, Basis Universal, mesh compression and other suitable
techniques where compatible with the actual Godot pipeline.

Measure performance instead of assuming improvements.

Target:

- [ ] 60 FPS on the native Mac at an appropriate quality setting
- [ ] 30–60 FPS in supported browsers
- [ ] Playable performance on Android tablets
- [ ] Reasonable initial downloads
- [ ] Short startup and region transition times
- [ ] Stable memory consumption

Maintain:

- [ ] Native Apple Silicon Mac build
- [ ] Browser-playable build
- [ ] Android-compatible build
- [ ] Stable browser preview address
- [ ] Reliable save persistence

Investigate and prevent the macOS damaged-Godot warning encountered
during temporary Android testing.

Preserve macOS security protections.

Prepare proper Mac signing and notarization support, documenting any
credentials or developer-account requirements that need my involvement.

============================================================
14. CONTINUOUS PLAYTESTING AND QUALITY ASSURANCE
============================================================

Actively play the game throughout development.

Use available browser automation, native Godot testing, screenshots,
visual inspection, simulations and profiling.

Test real gameplay flows including:

- [ ] Starting with no characters
- [ ] Creating every available race and class combination
- [ ] Switching classes and inspecting physical equipment differences
- [ ] Entering every starter region
- [ ] Completing starter quests
- [ ] Unlocking companions
- [ ] Forming a party
- [ ] Fighting enemies
- [ ] Completing difficult encounters
- [ ] Gathering
- [ ] Crafting
- [ ] Equipping upgrades
- [ ] Exploring dungeons
- [ ] Trading
- [ ] Saving
- [ ] Reloading
- [ ] Switching characters
- [ ] Recovering from defeat

Perform extended campaign simulations with multiple seeds, party
compositions and play styles.

Look for exploits, progression blockers, trivial encounters, confusing
interfaces, broken animations, visual clipping, inaccessible locations
and performance regressions.

Fix problems discovered during testing.

Capture unique before-and-after screenshots and inspect them yourself.

Automated tests passing does not establish visual quality or enjoyable
gameplay.

============================================================
15. AUTONOMOUS DEVELOPMENT AND SUB-AGENTS
============================================================

Use parallel agents for independent workstreams wherever appropriate.

Maintain active workstreams covering:

- [ ] Rendering and shaders
- [ ] Blender and 3D asset production
- [ ] Characters and animation
- [ ] Equipment and itemization
- [ ] Environments and world building
- [ ] Combat and party intelligence
- [ ] Crafting and progression
- [ ] UI and UX
- [ ] Audio
- [ ] Performance and distribution
- [ ] Testing and visual quality assurance

Operate within available concurrency limits. Continuously assign the
next appropriate task as agents finish.

Maintain a persistent project roadmap and acceptance checklist in the
repository.

Track completed work, incomplete work, dependencies, visual evidence,
performance measurements and remaining problems.

Follow repository architecture and development requirements.

Preserve existing working functionality and user saves.

Commit and push coherent verified changes according to repository
instructions.

Do not overwrite unrelated work.

Make reasonable independent implementation decisions.

Do not repeatedly request approval for routine development decisions.

Only interrupt me for genuinely blocking decisions, paid dependencies,
required credentials, destructive operations or matters that require
my explicit authorization.

============================================================
16. DEFINITION OF DONE
============================================================

This goal is complete only when:

- [ ] Both benchmark regions demonstrate exceptional visual improvement.
- [ ] The improved rendering pipeline is applied consistently across all
  playable regions.
- [ ] Characters, equipment and enemies meet a cohesive visual standard.
- [ ] Cloth, leather, mail and plate are physically distinguishable.
- [ ] Character creation and progression work from a clean starting state.
- [ ] Every supported starter campaign is playable.
- [ ] Party recruitment and real-time combat are functional and engaging.
- [ ] Equipment, gathering, crafting and exploration form a meaningful
  interconnected gameplay loop.
- [ ] Dungeons and challenging encounters are playable.
- [ ] Interface and camera controls are polished.
- [ ] Audio contributes meaningfully to immersion.
- [ ] Mac and browser builds are tested and playable.
- [ ] Android compatibility has been validated to the extent available.
- [ ] Performance and download sizes have been measured and optimized.
- [ ] Extended testing demonstrates stable saves and progression.
- [ ] Critical defects and progression blockers are resolved.
- [ ] Visual evidence has been captured and personally inspected.
- [ ] Remaining limitations are honestly documented.

Do not declare success based solely on feature counts, generated asset
counts, code volume, automated test counts or simulated playtime.

If an implementation is technically functional but visually poor,
continue improving it.

If a workstream becomes blocked, continue all other independent
workstreams.

Do not silently reduce scope. Keep unfinished requirements visible
in the persistent checklist.

When complete, provide:

1. A playable browser preview opened in my panel.
2. A runnable native Mac application.
3. Android build and installation instructions.
4. Before-and-after visual comparisons.
5. Screenshots of every starter region.
6. Screenshots demonstrating equipment differences.
7. Gameplay and progression validation results.
8. Performance and download-size measurements.
9. A concise guide explaining how to play.
10. An honest assessment of remaining weaknesses.
11. Recommended next development priorities.

The guiding principle throughout this goal is:

Build a fantasy RPG that I genuinely want to spend hours playing,
exploring, progressing through and discovering.

Prioritize artistry, immersion, responsiveness, depth, visual quality
and fun.

Keep working, testing, reviewing and improving until the defined
acceptance criteria are met or a genuine external blocker prevents
further progress.