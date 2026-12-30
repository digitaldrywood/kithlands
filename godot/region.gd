extends Node3D
# The server supplies the walkable rectangles and exact landmarks.
# Foliage and small stones are deterministic, renderer-only dressing.
const SURFACES := preload("res://region_materials.gd")
const SHELL_LAMP_MASK := 1 << 16
const MARKET := preload("res://settlement_architecture.gd")
const CELL := 13.0
const TABLES := preload("res://soil_contacts.gd").TABLES
const WOOD_JITTER := .8
const KIT := preload("res://assets/region.glb")
const ORIGINS := "res://assets/region_origins.glb"
const BASE := "res://assets/origin_base.scn"
const VAULT := preload("res://assets/region_vault.glb")
const LAND := preload("res://homeland_terrain.gd")
const VALLEY_TILES := "res://assets/valley_tiles.scn"
const EARTH := "res://assets/region_ground.glb"
const VALE_APPROACH := preload("res://world_packs.gd").VALE_APPROACH
const VALE_SCENERY := 190.
const FOREST := ["Alder", "Maple", "Fir", "Fir"]
const CANOPY := ["Alder", "Maple", "Silverleaf", "Rosewood", "Cinder", "Fir", "DatePalm"]
const VERGE := {
	"alden": "Clover",
	"rook": "Scoria",
	"mira": "Campion",
	"brin": "Pyrite",
	"kest": "Briar",
	"fenn": "Anemone",
	"vara": "Rime",
	"oren": "Briar",
	"sol": "Straw"
}
const TRADES := preload("res://homeland_trades.gd")
const TIMBER := [
	"TowSpan",
	"Capstan",
	"ScoutTrail",
	"Windfall",
	"WinterLoom",
	"RootSpan",
	"HeartSpring",
	"Elder",
	"Weirhouse",
	"Watch",
	"Ranger",
	"Eyrie",
	"Nesthouse",
	"Heartwood",
	"Bower",
	"Springhouse",
	"Lift",
	"Inn",
	"Smithy",
	"Lodge",
	"Bazaar",
	"Cabin",
	"Barn",
	"Apothecary",
	"Crossing",
	"PilgrimDial",
	"RavenCrest",
	"Banner",
	"Cache"
]
const TREES := [
	"Maple", "Alder", "Fir", "Fern", "Kelp", "Reeds", "Daisy", "Foxglove", "Tuft", "Wheat", "SunFan"
]
const LANDMARKS := {
	"chest": "Cache",
	"forge": "Anvil",
	"mine": "Ore",
	"recruit": "Banner",
	"cook": "Kettle",
	"alchemy": "Elixirs",
	"herbs": "Foxglove",
	"gather": "Shrooms"
}
const SPECIAL := {"apple": "Apples", "apiary": "Hive"}
const PEOPLE := {
	"warden": "Warden", "market": "Trader", "hermit": "Hermit", "shaft": "Miner", "farmer": "Weaver"
}
const GARDEN := preload("res://garden_plot.gd")
# ground, road, light, home, destination, canopy, understory, settlement ornament
const LANDMARK_ROOMS := {"mira": "room_2", "sol": "room_1"}
const BIOMES := {
	"alden": ["456538", "95693f", "ffab50", "Weirhouse", "Watch", "Alder", "Fern", "Beacon"],
	"rook": ["302634", "65403b", "ff6424", "Kiln", "MotherTree", "Cinder", "Basalt", "Ember"],
	"mira": ["6e9344", "c4a66c", "ffd490", "Bower", "Springhouse", "Rosewood", "Flax", "Spring"],
	"brin": ["424454", "7b7986", "5dccff", "Foundry", "Lift", "Slate", "Azurite", "Ore"],
	"kest": ["20432d", "725735", "ffa954", "Ranger", "Eyrie", "Fir", "Fern", "Banner"],
	"fenn": ["3c777c", "bba885", "5ffff9", "Glasshouse", "Dispensary", "Kelp", "Coral", "Fan"],
	"vara":
	["7591ac", "adc8d3", "cfabff", "IceCourt", "Clocktower", "Silverleaf", "Frost", "Column"],
	"oren": ["39582d", "7b6740", "baf87e", "Nesthouse", "Heartwood", "Alder", "Reeds", "Spirit"],
	"sol": ["687886", "c5a574", "ffc673", "Sanctuary", "Belltower", "Column", "Candles", "Spirit"]
}

# Geological treatment of the path beneath each settlement.
const FLOOR := {
	"alden": 1,
	"rook": 2,
	"mira": 3,
	"brin": 4,
	"kest": 3,
	"fenn": 5,
	"vara": 6,
	"oren": 7,
	"sol": 4
}
var orchard: Node3D
var watch_post
var _lesson_people := {}
var _watch_screen: MeshInstance3D
var _watch_motion: Tween
var _watch_stage := ""
const CliffMarketProps = preload("res://cliff_market.gd")
var cliff_market: CliffMarketProps
const ConcertProps = preload("res://concert_shell.gd")
var concert: ConcertProps
const TradePostsProps = preload("res://trade_posts.gd")
var trade_posts: TradePostsProps
const TestimonyProps = preload("res://testimony.gd")
var testimony: TestimonyProps
const ReedwayProps = preload("res://reedway.gd")
var reedway: ReedwayProps
const AssayProps = preload("res://assay.gd")
var assay: AssayProps
const RETURN_JOBS := {
	"side": preload("res://side.gd"),
	"flue": preload("res://flue.gd"),
	"swarm": preload("res://swarm.gd"),
	"quorum": preload("res://quorum.gd"),
	"lift": preload("res://lift.gd"),
	"choir": preload("res://choir.gd"),
	"hearing": preload("res://hearing.gd"),
	"wage": preload("res://wage.gd"),
	"grovewalk": preload("res://grovewalk.gd"),
}
const UTILITIES := {
	"springhead": preload("res://sheltercraft.gd"),
	"glasscase": preload("res://sheltercraft.gd"),
	"seedbed": preload("res://sheltercraft.gd"),
	"shelter": preload("res://sheltercraft.gd"),
	"sluice": preload("res://sluice.gd"),
	"print": preload("res://fieldcraft.gd"),
	"seam": preload("res://fieldcraft.gd"),
	"capstan": preload("res://ridgecraft.gd"),
	"beacon": preload("res://ridgecraft.gd"),
	"stag": preload("res://trailcraft.gd"),
	"floe": preload("res://trailcraft.gd"),
	"ballad": preload("res://trailcraft.gd"),
}
var utilities := {}
var return_jobs := {}
const YardProps = preload("res://splitstone.gd")
var yard: YardProps
const HivesProps = preload("res://briarwell_hives.gd")
var hives: HivesProps
const NurseryProps = preload("res://ash_nursery.gd")
var nursery: NurseryProps
var _river_watch := preload("res://river_watch.gd").new()
var residents := preload("res://region_residents.gd").new()
var millwheels: Array[MeshInstance3D] = []
var beds: Dictionary = {}
var _garden := GARDEN.new()
var prologues: Dictionary = {}
var story_patrols := {}
var river_bounds: Dictionary = _river_watch.bounds
var story_bounds := {}
var _trial_dials: MultiMeshInstance3D
var _gear_board := ""
var harvest: Dictionary = {}
var _fry_windows := {}
var _apiary: Node3D
var _pasture: Node3D
var quarry_cart: RefCounted
var _hoist := preload("res://quarry_hoist.gd").new("shaft")
var _lift_waiting := false
var _lift_motion: Tween
var _mill_cable: Node3D
var _rescue_line: MeshInstance3D
var _foreman_lamp: MeshInstance3D
var _inspection_until := {}
var _lids := {}
var _unopened := {}
var _chest_lights := {}
var _vault_bells := {}
var door_lights := {}
var cavern_bounds: Array[AABB] = []
var _hollow_lands := {}
const LOOT_LIGHTS := preload("res://loot_lights.gd")
const CHEST_REACH := .34
const COFFER := preload("res://hollow_coffer.gd")
var library: Dictionary = {}
var materials: Dictionary = {}
var batches: Dictionary = {}
const BRIDGE_LIGHTS := preload("res://bridge_lights.gd")
var bridge_lights: BRIDGE_LIGHTS
var _village_lamps: Dictionary[Light3D, float] = {}
var _street_power := 1.
const REEF := preload("res://reef_current.gd")
const SILK := preload("res://ash_silk.gd")
var silkmoths: SILK
var refuge_school: REEF.Refuge
var rng := RandomNumberGenerator.new()
var masks: Array[Rect2] = []
var _fishing_banks: Array[Rect2] = []
var scatter: Array[Rect2] = []

var _pearl_displays: Array[Transform3D] = []
var footing := preload("res://field_footing.gd").new()
var land_keys: Array[String] = []
var _active_land := ""
const SAMPLE_ACTIONS := {"Ore": "extract", "Bloom": "listen", "Fronds": "trace", "Flax": "reap"}
var _sample_action := ""
var _trace_light: OmniLight3D
var _trace_plume: MeshInstance3D
var _trace_fade: Tween
var _field_sample_site := ""
var _field_sample: MeshInstance3D
var _net_site := ""
var _net_ropes: MeshInstance3D
var _net_catch: MeshInstance3D
var _net_pose := {}
var _net_goal := 0.
var _net_speed := 0.
var renewal: MeshInstance3D
var _season := -1
var _orchard_coals := 0
var _tending := 0
var _landscape_root: Node3D
var _heritage: Node3D
var still_apparatus := false
var council_open := false
var _outposts := preload("res://homeland_outposts.gd").new()
var _hall: Node3D
var _workshop: Node3D
var _sky: Node3D
var _building_land := false
var _terrain_rasters := LAND.RasterCache.new()
var _floor_rows := []
var _floor_rooms: Array
var _floor_focus: Vector2
var _broad_scatter := false
signal landing_chime(at: Vector2, tone: float)

var _ferries := {}
var _signal_lamp
var _landing_clearance := Rect2()
var _signal_known := false
var _toll_site := Vector3.INF
var _vale_ground: Node3D
var _vale_scenery: Dictionary
var defer_vault := false
var _pending_vault: Array = []
var _pending_batches: Dictionary = {}
var _watch_gate := Vector3.INF
var _facades := {}
var _outdoor_floors := {}


func _terrain_materials(weather: Node3D, floors: Array) -> Array:
	for stone in ["Slate", "Stone"]:
		library[stone] = SURFACES.weathered_slate(library[stone])
	SURFACES.create(materials, weather)
	_facades.clear()
	for kind in ["Inn", "Smithy", "Lodge", "Bazaar", "Cabin", "Barn", "Apothecary"]:
		var facade: ShaderMaterial = materials.Vernacular.duplicate(false)
		var bounds: AABB = library[kind].get_aabb()
		facade.set_shader_parameter("house_size", bounds.size)
		facade.set_shader_parameter("house_center", bounds.get_center())
		_facades[kind] = facade
		weather.surfaces.append(facade)
	_outdoor_floors.clear()
	for kind in floors:
		var base: ShaderMaterial = materials.Deck if kind == "Planks" else materials[kind]
		var floor_finish: ShaderMaterial = base.duplicate(false)
		if kind == "Planks":
			floor_finish.set_shader_parameter("exterior_finish", true)
			floor_finish.set_shader_parameter("floor_lift", Vector2(.04, .04))
		elif kind == "Paving":
			floor_finish.set_shader_parameter("floor_lift", Vector2(.09, -.23))
		_outdoor_floors[kind] = floor_finish
		weather.surfaces.append(floor_finish)
	return _facades.values() + _outdoor_floors.values()


func setup(world: Dictionary, weather: Node3D) -> void:
	_sky = weather
	add_child(residents)
	nursery = NurseryProps.new()
	add_child(nursery)
	hives = HivesProps.new()
	add_child(hives)
	yard = YardProps.new()
	add_child(yard)
	for kind in UTILITIES:
		utilities[kind] = UTILITIES[kind].new()
		utilities[kind].ground = footing
		add_child(utilities[kind])
	for kind in RETURN_JOBS:
		return_jobs[kind] = RETURN_JOBS[kind].new()
		return_jobs[kind].ground = footing
		add_child(return_jobs[kind])
	assay = AssayProps.new()
	add_child(assay)
	reedway = ReedwayProps.new()
	add_child(reedway)
	testimony = TestimonyProps.new()
	add_child(testimony)
	trade_posts = TradePostsProps.new()
	add_child(trade_posts)
	concert = ConcertProps.new()
	add_child(concert)
	cliff_market = CliffMarketProps.new()
	add_child(cliff_market)
	residents.defer_vale = defer_vault and not world.get("vault", []).is_empty()
	footing.configure(world, residents)
	orchard = preload("res://amber_court.gd").new()
	add_child(orchard)
	for patrol in world.get("patrols", []):
		if patrol.id.begins_with("origin_"):
			story_patrols[patrol.id] = patrol
	for story in world.get("origins", []):
		prologues[story.id] = _outposts.chapter(story)
	var common: PackedScene = load(ORIGINS if ResourceLoader.exists(ORIGINS) else BASE)
	const SPECIMENS := preload("res://assets/specimens.glb")
	for pack in [KIT, VAULT, common, preload("res://assets/verge.glb"), SPECIMENS]:
		var templates: Node = pack.instantiate()
		for item in templates.find_children("*", "MeshInstance3D", true, false):
			library[str(item.name)] = item.mesh
		templates.free()
	for note in world.get("material_notes", {}).values():
		if note.has("also") and library.has(note.plate):
			var timber := preload("res://homeland_farms.gd").new(note.plate).deadfall()
			var plant: ArrayMesh = library[note.plate].duplicate()
			plant.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, timber.surface_get_arrays(0))
			library[note.plate] = plant
	var exposed := _terrain_materials(weather, ["Paving"])
	for rock in [materials.Boulder, materials.Boulder.next_pass]:
		rock.set_meta("exterior", true)
		rock.set_shader_parameter("exterior_finish", true)
		exposed.append(rock)
	for id in FLOOR:
		var paving: ShaderMaterial = (
			(materials.Reef if id == "fenn" else materials.Ground).duplicate()
		)
		paving.set_shader_parameter("habitat", FLOOR[id])
		paving.set_shader_parameter("limestone", id == "sol")
		# Grass and loose fragments never occur on the same floor.
		if id in ["fenn", "rook"]:
			paving.set_shader_parameter("scatter", preload("res://surfaces/strandline.png"))
		paving.set_meta("homeland", id)
		weather.surfaces.append(paving)
		materials[id] = paving
	weather.set_look(weather.current)
	materials.Ground.set_shader_parameter("vale", true)
	materials.Ground.set_meta("exposed", exposed)
	for zone in world.areas:
		if zone.get("wild", false):
			continue
		var extent := Vector2(zone.w, zone.d)
		var rect := Rect2(Vector2(zone.x, zone.z) - extent / 2, extent)
		if zone.has("story"):
			prologues[zone.story].rooms.append(
				{"key": zone.id.trim_prefix(zone.story + "_"), "rect": rect}
			)
		elif zone.x < 150:
			masks.append(rect.grow(0.58))
	for block in world.blocks:
		var extent := Vector2(block.w, block.d)
		scatter.append(Rect2(Vector2(block.x, block.z) - extent / 2, extent))
	for entry in world.get("decor", []):
		var pose := place(
			entry.kind, entry.x, entry.z, entry.get("size", 1.0), deg_to_rad(entry.get("angle", 0))
		)
		if entry.kind == "StarfallShaft":
			_mount_line(pose)
		elif entry.kind == "Crossing":
			place("PilgrimDial" if entry.z < 0 else "RavenCrest", entry.x, entry.z, 1., 0.)
	for site in world.sites:
		if site.get("wild", false):
			continue
		if site.id == "farmer":
			_pasture = preload("res://sunspool_flock.gd").new()
			_pasture.position = Vector3(site.x - 3.85, 0., site.z + 1.42)
			_pasture.set_process(false)
			_scenery(_pasture)
		if site.kind == "fish":
			_fishing_banks.append(Rect2(-4.8, site.z - 3.5, 9.6, 9.5))
		if site.id == "ferry_roost":
			_mount_landing(site)
		if site.kind == "ferry":
			var ferry := preload("res://vale_ferry.gd").new()
			ferry.position = Vector3(0, 0, site.z)
			ferry.setup(false)
			_scenery(ferry)
			_ferries[site.id] = ferry
			continue
		if site.id in ["barley_ford", "reed_bend", "quarry_road", "ferry_bank"]:
			var carving := preload("res://patrol_cargo.gd").new(site.id)
			var cargo := carving.mount(site, materials.Wood)
			if site.id == "quarry_road":
				quarry_cart = carving
			cargo.position.y = footing.height(cargo.position)
			_scenery(cargo)
		if site.id == "toll_road":
			_toll_site = Vector3(site.x, 0., site.z)
			for prop_data in world.get("decor", []):
				var at := Vector3(prop_data.x, 0., prop_data.z)
				if prop_data.kind == "Arch" and at.distance_to(_toll_site) < 10.:
					_watch_gate = at
					break
		if site.id == "roads":
			place("Banner", site.x - 1, site.z - 1, 1, 0)
			place("Bushel", site.x + 1, site.z - 1, 1, 0)
			lamp(site.x - 1, site.z, Color("f6c466"), 3)
			continue
		if site.kind == "aid":
			residents.fellow.record(site)
			if site.prop == "npc":
				story_site(site)
			continue
		if site.kind == "legacy":
			if site.has("handle"):
				site.work_spot = Vector3(site.handle.x, 0., site.handle.z)
			var land: Dictionary = prologues[site.story]
			if not land.has("consoles"):
				land.consoles = []
			land.consoles.append(site)
			continue
		if site.get("workshop", false):
			var chapter: Dictionary = prologues[site.story]
			if site.kind == "merchant":
				chapter.residents.append(site.merged({"model": "Trader"}))
			elif site.kind != "rest":
				chapter.bench = site
			continue
		if site.has("spring"):
			prologues[site.story].springs.append(site)
			continue
		if site.has("hollow"):
			prologues[site.story].hollows.append(site)
			continue
		if site.kind == "roost":
			cliff_market.place(site, materials.Wood)
			continue
		if site.kind == "conch":
			concert.place(site, materials.Wood)
			continue
		if site.kind in ["ward_marker","work_order"]:
			if site.get("prop") == "npc":
				residents.vale_host(site, site.model)
			else:
				trade_posts.place(site, materials.Wood)
			continue
		if site.kind == "testimony":
			if site.prop == "npc":
				story_site(site)
			testimony.place(site, materials.Wood)
			continue
		if site.kind == "reedway":
			reedway.place(site, materials.Wood)
			continue
		if site.kind == "assay":
			assay.place(site, materials.Wood)
			if site.id == "assay_board":
				story_site({"id":"assay_tav","kind":"return","prop":"npc","model":"Hermit","story":"sol","x":site.x-1.5,"z":site.z})
			continue
		if site.kind == "utility":
			utilities[site.id.get_slice("_", 1)].place(site, materials.Wood)
			continue
		if site.kind in return_jobs:
			if site.get("prop") == "npc":
				if not site.get("story"):
					residents.vale_host(site, site.model)
					continue
				story_site(site)
				if site.id in ["side_cinder_market", "side_cinder_baths"]:
					var stove: Dictionary = site.duplicate()
					stove.x += 2.15 if site.id == "side_cinder_baths" else -2.15
					return_jobs[site.kind].place(stove, materials.Craft)
			else:
				return_jobs[site.kind].place(site, materials.Wood)
			continue
		if site.kind == "plumb":
			yard.place(site, materials.Wood)
			continue
		if site.kind == "apiary":
			if site.prop == "npc":
				story_site(site)
			else:
				hives.place(site, materials.Wood)
			continue
		if site.kind == "nursery":
			nursery.place(site, materials.Wood)
			continue
		if site.kind == "toll":
			if site.prop == "npc":
				residents.vale_host(site, site.model)
				if site.id in ["toll_pier_ember_hut", "toll_pier_ember_flue"]:
					add_child(_river_watch.works(site, materials.Wood))
				elif site.id == "toll_pier_bloom_keeper":
					add_child(_river_watch.apiary(site, materials.Wood))
			else:
				add_child(_river_watch.marker(site, materials.Wood))
			continue
		if site.kind == "shift":
			if site.prop == "npc":
				story_site(site)
			elif site.id in ["shift_lantern", "shift_pier", "shift_gull", "shift_signpost", "shift_chalk", "shift_trail", "shift_ropewalk"]:
				add_child(_river_watch.marker(site, materials.Wood))
			else:
				prologues[site.story].get_or_add("shift_caches", []).append(site)
			continue
		if site.kind == "detour_work":
			prologues[site.story].worksites.append(site)
			continue
		if site.kind == "detour":
			prologues[site.story].outposts.append(site)
			continue
		if site.kind == "story":
			if site.prop == "npc":
				story_site(site)
			else:
				if site.has("solid"):
					site.work_spot = Vector3(site.solid.x, 0., site.solid.z)
				if site.id == "origin_alden_6":
					site.work_spot = Vector3(site.x, 0., site.z - 1.36)
				if site.id == "origin_rook_2":
					var bed := preload("res://caldera_plaza.gd").BLOOM_OFFSET
					site.work_spot = Vector3(site.x, 0., site.z) + bed
				prologues[site.story].evidence.append(site)
			continue
		if site.kind == "plant":
			beds[site.id] = _garden.mount(self, site)
			continue
		if site.kind == "dial" or site.id.begins_with("amber_"):
			orchard.site(self, site)
			continue
		if site.get("tone", 0.) > 0.:
			_mount_bell(site)
			continue
		if site.kind == "sigil":
			place("Bell", site.x, site.z - 0.4, 1.0, 0)
			lamp(site.x, site.z + 0.57, Color("ffba59"), 4)
			continue
		if site.id in ["vault_exit", "vault_return", "vault_seal"]:
			var x: float = site.x + (0.92 if site.id == "vault_return" else 0.0)
			place("Prism", x, site.z, 1.0, 0)
			place("Seal", x, site.z, 0.52, 0, 0.016)
			lamp(x, site.z, Color("4bdcff"), 3.25)
			continue
		if site.id == "mint":
			continue
		if site.id == "warden":
			var post := Vector3(site.x + .9, 0., site.z - 1.95)
			post.y = footing.height(post)
			watch_post = preload("res://lantern_window.gd").new("Watch post")
			watch_post.watch(self, post)
		if PEOPLE.has(site.id):
			residents.vale_host(site, PEOPLE[site.id])
		elif site.kind == "npc" and site.get("model"):
			residents.vale_host(site, site.model)
		var kind: String = SPECIAL.get(site.id, LANDMARKS.get(site.kind, ""))
		if site.get("resource"):
			var specimen: String = world.get("specimens", {}).get(site.id, site.id)
			if library.has(specimen):
				kind = specimen
		if kind.is_empty():
			continue
		if site.kind in ["mine", "chest", "herbs", "gather", "plant"]:
			harvest[site.id] = prop(kind, site.x, site.z - 0.46)
			if site.kind == "chest":
				_watch_chest(site.id, harvest[site.id])
			preload("res://harvest_contact.gd").attach(harvest[site.id])
			if site.id == "apiary":
				_apiary = preload("res://honeyhill.gd").new()
				_scenery(_apiary)
				_apiary.position = harvest[site.id].position
				_apiary.build(materials.Wood)
		else:
			place(kind, site.x, site.z - 0.46, 1, 0)
	_vale_scenery = {"areas": world.areas, "sites": world.sites}
	if world.has("vault"):
		if defer_vault and not world.vault.is_empty():
			_pending_vault = world.vault
			_pending_batches = batches
			batches = {}
			return
		dungeon(world.vault)
	flush()


func _approach_vault(x: float) -> void:
	if _pending_vault.is_empty() or x < -VALE_APPROACH:
		return
	residents.populate_vale()
	var rooms := _pending_vault
	_pending_vault = []
	var current := batches
	batches = _pending_batches
	dungeon(rooms)
	flush()
	batches = current


func _bank_heat(_transforms: Array) -> PackedFloat32Array:
	return PackedFloat32Array()


func flush() -> void:
	var verge_kinds := VERGE.values()
	var bank_kinds := TRADES.BANKS.values()
	for key in batches:
		var transforms: Array = batches[key]
		var kind: String = key[0]
		var instance := MultiMeshInstance3D.new()
		var mm := MultiMesh.new()
		mm.transform_format = MultiMesh.TRANSFORM_3D
		var kiln_torch := _building_land and _active_land == "rook" and kind == "Ember"
		var fire_bowl := kind in ["VaultFire", "VaultWisp"] or (not _building_land and kind in ["Ember", "Spirit"])
		mm.mesh = library["Ember" if fire_bowl else ("KilnTorch" if kiln_torch else kind)]
		var heat := _bank_heat(transforms) if kind in ["Basalt", "Slate"] else PackedFloat32Array()
		mm.use_custom_data = not heat.is_empty()
		mm.use_colors = mm.use_custom_data
		mm.instance_count = transforms.size()
		for i in transforms.size():
			mm.set_instance_transform(i, transforms[i])
			if mm.use_custom_data:
				mm.set_instance_color(i, Color.WHITE)
				mm.set_instance_custom_data(i, Color(heat[i], 0., 0.))
		instance.multimesh = mm
		instance.material_override = (
			materials.Plant
			if kind in TREES
			else materials.Wood if kind in TIMBER else materials.Rock
		)
		if _building_land:
			var styles: Array = BIOMES[_active_land]
			var span: String = TRADES.SPANS[_active_land]
			if kind.begins_with(span) and _active_land in ["fenn", "rook"]:
				instance.material_override = materials.LitSpan
			elif kind.begins_with(span):
				instance.material_override = (
					materials.SpanWood if span in TIMBER else materials.SpanRock
				)
			elif _active_land == "fenn" and kind in ["Glasshouse", "Dispensary"]:
				instance.material_override = materials.Conservatory
			elif _active_land == "rook" and kind == "Kiln":
				instance.material_override = materials.Furnace
			elif kind == styles[3] or kind == styles[4]:
				instance.material_override = SURFACES.expose(materials, instance.material_override)
		instance.visibility_range_end = 56.0 if kind == "SunArch" else 38.0
		instance.visibility_range_end_margin = 4
		if kind in _facades:
			instance.material_override = _facades[kind]
		elif kind == "StarfallShaft":
			instance.material_override = materials.Market
		elif kind in ["FloodSetts", "FloodTrim", "ResinSetts", "ResinTrim"]:
			instance.material_override = materials.get(kind, materials.Rock)
		elif fire_bowl:
			_outposts.light_bowls(instance, transforms, kind in ["VaultWisp", "Spirit"])
			_outposts.still_flames(still_apparatus)
		elif not _building_land and kind in _outdoor_floors:
			instance.material_override = _outdoor_floors[kind]
		elif kind == "Planks":
			instance.material_override = (
				materials.ExteriorDeck if _building_land else materials.Deck
			)
		elif kind in SURFACES.COURSE:
			instance.material_override = (
				materials["Exterior" + kind]
				if _building_land and kind in ["Flag2", "Paving"]
				else materials[kind]
			)
		elif kind == "StreetLamp":
			instance.material_override = materials.Market
			if _active_land == "fenn":
				instance.layers = SHELL_LAMP_MASK
		elif kind.ends_with("Hearth"):
			instance.material_override = materials.Hearth
		elif "Trace" in kind:
			instance.material_override = materials.Tabletop if kind in TABLES else materials.Craft
		elif _building_land and _active_land == "rook" and kind in ["Ember", "Coal"]:
			_outposts.kindle_batch(instance, transforms, kind == "Coal")
		elif not heat.is_empty():
			instance.material_override = materials["Bank" + kind]
		elif kind == "Basalt" and _active_land == "rook":
			instance.material_override = materials.HotBasalt
		elif kind in ["Slate", "Stone"]:
			instance.material_override = materials.Boulder
		elif kind in ["Kelp", "Cinder", "Spring", "Basalt"]:
			instance.material_override = materials[kind]
		elif kind in CANOPY:
			instance.material_override = materials.get("Crown", materials.Plant)
		elif kind in ["Elder", "Caldera", "Atoll"] or kind in bank_kinds:
			if kind == "Elder":
				instance.material_override = materials.Grove
			elif kind == "Caldera":
				instance.material_override = materials.Caldera
			elif kind == "Atoll":
				instance.material_override = materials.Atoll
			elif kind == "Pollard":
				instance.material_override = materials.Thicket
			instance.lod_bias = 0.53
			instance.visibility_range_end = 31
		elif kind in ["fennVista", "fennPost", "Scallop"]:
			instance.material_override = materials.Nursery
		elif kind in ["Fan", "Coral"]:
			instance.material_override = materials.Colony
		elif kind in verge_kinds or kind == "WatchFescue":
			instance.material_override = (
				materials.Rock if kind in ["Scoria", "Pyrite"] else materials.Plant
			)
			instance.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
			instance.visibility_range_end = 20
			instance.visibility_range_end_margin = 2
			instance.lod_bias = 0.56
		elif kind in ["Tuft", "Pebbles", "Litter", "Fern", "Foxglove", "Daisy"]:
			instance.visibility_range_end = 25
			instance.lod_bias = 0.7
			instance.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		_scenery(instance)
		if kind in ["Embers", "Starfish"]:
			preload("res://graphics_profile.gd").bind_scatter(instance)
	batches.clear()


func place(
	kind: String, x: float, z: float, size: float, angle: float, h := 0.0, depth_scale := 1.,
	grade := Vector2.ZERO
) -> Transform3D:
	# Cheap fixed meshes can share a broader cell at short view distances.
	var large := _broad_scatter and kind in ["Starfish", "Slate", "Stone", "Kelp", "Embers"]
	var cell := CELL * 2.0 if large else CELL
	var key := [
		kind,
		roundi(x / cell) if large else floori(x / cell),
		roundi(z / cell) if large else floori(z / cell)
	]
	var t := Transform3D(Basis(Vector3.UP, angle).scaled(Vector3.ONE * size), Vector3(x, h, z))
	if depth_scale != 1.:
		t.basis.z *= depth_scale
	if grade != Vector2.ZERO:
		t.basis.x.y = grade.dot(Vector2(t.basis.x.x, t.basis.x.z))
		t.basis.z.y = grade.dot(Vector2(t.basis.z.x, t.basis.z.z))
	return footing.add(batches, key, library.get(kind), t, _building_land)


func contains(rects: Array[Rect2], p: Vector2) -> bool:
	for rect in rects:
		if rect.has_point(p):
			return true
	return false


# Only rectangles touching this column can contain a sample. Keep the
# exact point checks and random draws in their original order.
func _column(rects: Array[Rect2], center: float) -> Array[Rect2]:
	var candidates: Array[Rect2] = []
	# Round the bounds to the same precision as the sampled Vector2.
	var limits := Vector2(center - WOOD_JITTER, center + WOOD_JITTER)
	for rect in rects:
		if rect.position.x <= limits.y and rect.end.x >= limits.x:
			candidates.append(rect)
	return candidates


func woods() -> void:
	for a in range(-44, 45):
		var blocks := _column(scatter, a * 2.)
		var rooms := _column(masks, a * 2.)
		for b in range(-39, 40):
			var x := a * 2.0 + rng.randf_range(-WOOD_JITTER, WOOD_JITTER)
			var z := b * 2.0 + rng.randf_range(-WOOD_JITTER, WOOD_JITTER)
			if absf(x) < 1.95 or contains(blocks, Vector2(x, z)):
				continue
			var yaw := rng.randf() * TAU
			var n := rng.randf()
			if contains(rooms, Vector2(x, z)):
				var kind: String = "Litter" if n < 0.53 else "Tuft" if n < 0.77 else "Pebbles"
				place(kind, x, z, rng.randf_range(0.4, 1.05), yaw, 0)
				continue
			var quarry := x - z > 48
			var scale_factor := rng.randf_range(0.7, 1.37)
			var landing := _landing_clearance.has_point(Vector2(x, z))
			if n < (0.76 if quarry else 0.38):
				place(
					"Slate" if quarry else "Stone",
					x,
					z,
					scale_factor * (.21 if landing else (2.4 if quarry else 1.14)),
					yaw
				)
			else:
				var tree: String = FOREST[rng.randi() % 4]
				if z < -23.0 and x > 0:
					tree = "Fir"
				if x < -12 and z < -10:
					tree = "Maple"
				if landing or contains(_fishing_banks, Vector2(x, z)):
					tree = "Fern"
				place(tree, x, z, scale_factor, yaw)
			var herb: String = "Fern" if n > 0.44 else "Foxglove" if n < 0.2 else "Daisy"
			place(herb, x + 0.43, z + 0.13, scale_factor, yaw)
			place("Tuft", x - 0.5, z + 0.61, scale_factor, yaw)
	for i in 470:
		var x := rng.randf_range(-13, 13)
		var z := rng.randf_range(-7, 7)
		if absf(x) < 1.8 or absf(z) < 1.25 or contains(scatter, Vector2(x, z)):
			continue
		var kind: String = ["Tuft", "Fern", "Foxglove", "Litter"][rng.randi() % 4]
		place(kind, x, z, rng.randf_range(0.33, 0.87), rng.randf() * TAU)


func _roadside(areas: Array) -> void:
	var verge := RandomNumberGenerator.new()
	verge.seed = 3819
	var lanes: Array[Rect2] = []
	var widths := PackedFloat32Array()
	for area in areas:
		if area.has("story") or area.get("wild", false) or area.x >= 150:
			continue
		var half := Vector2(area.w, area.d) * .5
		var origin := Vector2(area.x, area.z)
		if half.x > half.y or minf(half.x, half.y) > 6.:
			var road := Vector2(half.x, 1.94)
			lanes.append(Rect2(origin - road, road * 2.))
			widths.append(half.y)
		if half.y > half.x or minf(half.x, half.y) > 6.:
			var road := Vector2(1.94, half.y)
			lanes.append(Rect2(origin - road, road * 2.))
			widths.append(half.x)
	for index in lanes.size():
		var lane := lanes[index]
		var center := lane.get_center()
		var width := widths[index]
		if width < 2.8 or center.x - center.y > 53.:
			continue
		var along_x := lane.size.x > lane.size.y
		var length := maxf(lane.size.x, lane.size.y) * .5
		var axis := Vector2.RIGHT if along_x else Vector2.DOWN
		var across := Vector2.DOWN if along_x else Vector2.RIGHT
		for i in int(length * 2.6):
			var point := center + axis * verge.randf_range(-length, length)
			var bend := .42 * sin(point.x * .5 if along_x else point.y * .47)
			var bank := verge.randf_range(2.27, minf(3.3, width - .25)) - bend
			point += across * bank * (-1. if i % 2 else 1.)
			if absf(point.x) < 2.35 or contains(scatter, point) or contains(lanes, point):
				continue
			if absf(point.x + 34.) < 12. and absf(point.y) < 6.:
				continue
			if point.distance_squared_to(Vector2(_toll_site.x, _toll_site.z)) < 190.:
				continue
			var direction := verge.randf() * TAU
			for j in verge.randi_range(2, 5):
				var offset := Vector2.from_angle(direction + j * 2.4) * j * .19
				var p := point + offset
				var scale_factor := verge.randf_range(.46, 1.07) * (1. - .1 * j)
				place("Tuft", p.x, p.y, scale_factor, direction + j)


func _riverbed(sites: Array) -> void:
	var shallows: Array[Vector3] = []
	for site in sites:
		if site.kind == "fish":
			shallows.append(_shoal_position(Vector3(site.x, 0., site.z)))
	for i in range(-240, 241):
		var z := i * 0.31
		if absf(z) < 1.53 or absf(absf(z) - 36) < 2.35:
			continue
		for side in [-1, 1]:
			if side == 1 and z < -2.4 and z > -5.7:
				continue
			var x: float = side * rng.randf_range(1.29, 1.63)
			var scale_at_bank := 1.
			for pool in shallows:
				if x * pool.x > 0.:
					scale_at_bank = minf(scale_at_bank, lerpf(.34, 1., smoothstep(.85, 1.85, absf(pool.z - z))))
			place("Stone", x, z, rng.randf_range(0.28, 0.76) * scale_at_bank, rng.randf() * TAU, -0.36)
			if i % 3 == 0:
				place("Fern", x * 1.17, z, 0.79 * scale_at_bank, rng.randf() * TAU)
		if i % 9 == 0:
			place(
				"Slate",
				rng.randf_range(-1.07, 1.07),
				z,
				rng.randf_range(0.19, 0.6),
				rng.randf() * TAU,
				-0.57
			)


func _scenery(node: Node3D) -> void:
	if _building_land:
		_landscape_root.add_child(node)
	else:
		add_child(node)


# Only one homeland needs live terrain, lights, villagers and instance buffers.
# Keep shared templates resident so repeat visits don't require another import.
func _load_kit(id: String) -> void:
	for key in land_keys:
		library.erase(key)
	land_keys.clear()
	var file := "res://homelands/" + id + ".scn"
	if id.is_empty() or not FileAccess.file_exists(file):
		return
	var templates: Node = load(file).instantiate()
	for item in templates.get_children():
		library[str(item.name)] = item.mesh
		land_keys.append(str(item.name))
	templates.free()


func _stream_homeland(point: Vector3) -> void:
	var next := ""
	if point.x < -150:
		for id in prologues:
			if absf(prologues[id].center.x - point.x) < 48:
				next = id
				break
	if _active_land == next:
		return
	if _active_land != "":
		materials[_active_land].set_shader_parameter("canopy_or_bed", null)
		materials.Pool.set_shader_parameter("canopy_or_bed", null)
		for span in [materials.SpanRock, materials.LitSpan]:
			span.set_shader_parameter("canopy_or_bed", null)
			span.set_shader_parameter("ground_spill", false)
		footing.unload()
		residents.unload(_active_land)
		for site in prologues[_active_land].hollows + prologues[_active_land].springs:
			harvest.erase(site.id)
			_lids.erase(site.id)
			_unopened.erase(site.id)
			_chest_lights.erase(site.id)
			_hollow_lands.erase(site.id)
			_inspection_until.erase(site.id)
		story_bounds.clear()
		_trial_dials = null
		_gear_board = ""
		millwheels.clear()
		_trace_light = null
		_trace_plume = null
		_trace_fade = null
		_field_sample = null
		_field_sample_site = ""
		_net_site = ""
		_net_ropes = null
		_net_catch = null
		_net_pose = {}
		renewal = null
		_season = -1
		bridge_lights = null
		_village_lamps.clear()
		library.erase("StreetLamp")
		_street_power = 1.
		silkmoths = null
		refuge_school = null
		_landscape_root.queue_free()
		_landscape_root = null
		_sky.motes.visible = true
	_active_land = next
	var timber_light := Vector2(-.23, -.08) if next == "alden" else Vector2.ZERO
	materials.SpanWood.set_shader_parameter("floor_lift", timber_light)
	var rock_light: Vector2 = {
		"alden": Vector2(0., -.4),
		"kest": Vector2(0., -.15),
		"sol": Vector2(-.22, -.28),
	}.get(next, Vector2.ZERO)
	for rock in [materials.Boulder, materials.Boulder.next_pass]:
		rock.set_shader_parameter("floor_lift", rock_light)
		rock.set_shader_parameter("frosted_outcrop", next == "vara")
	_load_kit(next)
	if next != "":
		_landscape_root = Node3D.new()
		_landscape_root.name = "Homeland_" + next
		add_child(_landscape_root)
		_building_land = true
		_broad_scatter = preload("res://graphics_profile.gd").lean_surface(get_viewport())
		landscape(next, prologues[next])
		TRADES.clear_decks(self, next)
		if next == "brin":
			_sky.quarry_banks(_landscape_root, batches)
		if next == "fenn":
			const Shelves := preload("res://homeland_shelves.gd")
			Shelves.clear_displays(batches, _pearl_displays)
			Shelves.fit_kelp(batches, library.Atoll, library.Kelp, library.Scallop)
			_pearl_displays.clear()
		if next in ["fenn", "rook"]:
			residents.speaker_clearance(batches, library)
		preload("res://soil_contacts.gd").apply(self, next, prologues[next].center, batches)
		for key in ["bed_area", "canopy_or_bed"]:
			materials.Pool.set_shader_parameter(key, materials[next].get_shader_parameter(key))
		materials.LitSpan.set_shader_parameter("wagon_span", next == "rook")
		if next in ["fenn", "rook", "sol"]:
			var crossing: ShaderMaterial = materials.SpanRock if next == "sol" else materials.LitSpan
			for key in ["bed_area", "canopy_or_bed", "ground_spill"]:
				crossing.set_shader_parameter(key, materials[next].get_shader_parameter(key))
		flush()
		_broad_scatter = false
		_building_land = false


func indoors() -> bool:
	return (
		not _active_land.is_empty()
		and is_instance_valid(_hall)
		and (
			_hall.inside
			or (is_instance_valid(_heritage) and _heritage.inside)
			or (is_instance_valid(_workshop) and _workshop.inside)
		)
	)


func _shade_village(dt: float) -> void:
	var target := 0. if indoors() else 1.
	if target == _street_power:
		return
	_street_power = move_toward(_street_power, target, dt * 6.)
	for light in _village_lamps:
		light.light_energy = _village_lamps[light] * _street_power
		light.visible = _street_power > 0.


func follow(point: Vector3, visitors: Array[Rect2] = []) -> void:
	_approach_vault(point.x)
	if not _vale_ground and absf(point.x) <= VALE_APPROACH:
		var terrain := load(VALLEY_TILES if ResourceLoader.exists(VALLEY_TILES) else EARTH) as PackedScene
		_vale_ground = terrain.instantiate()
		add_child(_vale_ground)
		for mesh in _vale_ground.find_children("*", "MeshInstance3D", true, false):
			mesh.material_override = materials.Ground
			mesh.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	_stream_homeland(point)
	if not _vale_scenery.is_empty() and absf(point.x) <= VALE_SCENERY:
		rng.seed = 507
		woods()
		_roadside(_vale_scenery.areas)
		_riverbed(_vale_scenery.sites)
		settlements()
		flush()
		_vale_scenery.clear()
	# Load once on the approach. The other homelands do not pay the
	# geometry cost of the Vale crossing during initial scene assembly.
	if _toll_site.is_finite() and point.distance_squared_to(_toll_site) < 54. * 54.:
		preload("res://broken_watch.gd").new("Raven crossing").build(self, _toll_site, _watch_gate)
		_toll_site = Vector3.INF
		flush()
	if _pasture:
		_pasture.approach(point, materials.Craft)
	if _apiary and point.distance_squared_to(_apiary.position) < 20. * 20.:
		_apiary.swarm.pollinate(Time.get_ticks_msec() * .001)
	residents.follow(point, _sky.current == 2, visitors)
	if not still_apparatus and not (_lift_motion and _lift_motion.is_valid()):
		_hoist.rest(point)
	if refuge_school:
		refuge_school.follow()
	if _active_land and is_instance_valid(_hall):
		_hall.follow(point)
		_heritage.follow(point)
		if is_instance_valid(_workshop):
			_workshop.follow(point)
		_sky.motes.visible = not indoors()
		_shade_village(get_process_delta_time())
	if silkmoths:
		silkmoths.follow(point, get_process_delta_time())
	if bridge_lights:
		bridge_lights.follow(point, indoors(), get_process_delta_time())

	var t := Time.get_ticks_msec() * 0.001
	for wheel in millwheels:
		wheel.rotation.z = t * 0.27


func prop(kind: String, x: float, z: float) -> MeshInstance3D:
	var item := MeshInstance3D.new()
	item.mesh = library[kind]
	item.material_override = materials.Rock
	item.position = Vector3(x, 0, z)
	item.position.y += footing.height(item.position)
	item.visibility_range_end = 30
	_scenery(item)
	return item


func _mount_landing(site: Dictionary) -> void:
	var at := Vector3(site.x - 4.6, 0., site.z + 1.15)
	at.y = footing.height(at)
	_landing_clearance = Rect2(at.x - 2.55, at.z - 2.4, 5.1, 8.1)
	_signal_lamp = preload("res://lantern_window.gd").new("Ferry signals")
	var rack: MeshInstance3D = _signal_lamp.landing(self, at)
	_hang_bell(rack, "bank", Vector3(-.79, 2.66, 0.), .47, "62d3ca")
	_hang_bell(rack, "landing", Vector3(.79, 2.66, 0.), .39, "f0ae46")


func _refresh_landing(rows: Array) -> void:
	for row in rows:
		if row.id != "night_ferry":
			continue
		var objective_ready: bool = row.get("ready", false)
		var ring: bool = _signal_known and objective_ready and not _signal_lamp.second.visible
		_signal_known = true
		_signal_lamp.kindle(objective_ready or row.get("done", false))
		if ring:
			_sound_landing()
		return


func _sound_landing() -> void:
	for id in ["bank", "landing"]:
		if id == "landing":
			await get_tree().create_timer(.56).timeout
		if not _signal_lamp.second.visible or not is_visible_in_tree():
			return
		ring_bell(id)
		var at: Vector3 = _vault_bells[id].shell.global_position
		landing_chime.emit(Vector2(at.x, at.z), .56 if id == "bank" else .75)


func _mount_bell(site: Dictionary) -> void:
	const Casting = preload("res://rime_chimes.gd")
	var radius := .6 if site.tone > .4 else .72
	var tint := "f7ac3e" if site.tone > .4 else "60dce1"
	var frame := MeshInstance3D.new()
	frame.mesh = Casting.new(site.id).vault_frame(tint)
	var offset := Vector3(1.1, 0., .45) if site.z > 0. else Vector3(0., 0., -.4)
	frame.position = Vector3(site.x, 0., site.z) + offset
	site.work_spot = frame.position
	_scenery(frame)
	_hang_bell(frame, site.id, Vector3.UP * 1.98, radius, tint)
	lamp(frame.position.x, frame.position.z + .97, Color(tint), 4.)


func _mount_line(pose: Transform3D) -> void:
	const Fittings = preload("res://mine_fittings.gd")
	var frame := _hoist.mount(materials.Wood)
	frame.transform = pose.translated_local(Vector3(-5.2, 0., .2))
	_scenery(frame)
	_rescue_line = MeshInstance3D.new()
	_rescue_line.mesh = Fittings.new("splice").rescue_line()
	_rescue_line.transform = pose
	_rescue_line.hide()
	_scenery(_rescue_line)
	_hang_bell(_rescue_line, "shaft", Vector3(-1.53, 1.54, 2.91), .33, "f7ac3e")
	_foreman_lamp = MeshInstance3D.new()
	_foreman_lamp.mesh = Fittings.new("foreman").foreman_lamp()
	_foreman_lamp.material_override = materials.Market
	_foreman_lamp.visibility_range_end = 36.
	_foreman_lamp.hide()
	_rescue_line.add_child(_foreman_lamp)


func _refresh_line(rows: Array, receipt = null) -> void:
	for row in rows:
		if row.id != "mine":
			continue
		var repaired: bool = row.get("done", false)
		_foreman_lamp.visible = repaired and row.get("discovery") != null
		if repaired != _rescue_line.visible:
			_rescue_line.visible = repaired
			if _lift_motion and _lift_motion.is_valid():
				_lift_motion.kill()
			_lift_waiting = repaired and receipt != null and receipt.get("selected") == "mine" and receipt.get("solved", false)
			_hoist.prepare(residents, repaired, _lift_waiting)
		break
	if still_apparatus and (_lift_waiting or (_lift_motion and _lift_motion.is_valid())):
		if _lift_motion:
			_lift_motion.kill()
		_lift_waiting = false
		_hoist.prepare(residents, true, false)
	elif _lift_waiting and receipt == null:
		_lift_waiting = false
		_lift_motion = _hoist.cage.create_tween()
		_lift_motion.tween_method(_hoist.set_lift, 0., 1., 2.4).set_trans(Tween.TRANS_SINE).set_ease(Tween.EASE_IN_OUT)
		_lift_motion.tween_method(_hoist.set_exit, 0., _hoist.EXIT, _hoist.EXIT)


func shaft_tones(receipt: Dictionary) -> Array[float]:
	if not _rescue_line or not _rescue_line.visible or not receipt.get("solved", false):
		return []
	match receipt.get("selected", ""):
		"mine":
			if _foreman_lamp.visible:
				return [.53]
			return [.53, .42]
		"bells":
			return [.31]
	return []


func _hang_bell(frame: MeshInstance3D, id: String, pivot: Vector3, radius: float, tint: String) -> void:
	const Casting = preload("res://rime_chimes.gd")
	var shell := MeshInstance3D.new()
	shell.mesh = Casting.new(id).vault_shell(radius, tint)
	shell.position = pivot
	frame.add_child(shell)
	var clapper := MeshInstance3D.new()
	clapper.mesh = Casting.new(id).vault_clapper(radius)
	clapper.position.y = -.13 - radius
	shell.add_child(clapper)
	for piece in [frame, shell, clapper]:
		piece.material_override = materials.Craft
		piece.visibility_range_end = 36.
	_vault_bells[id] = {"shell": shell, "clapper": clapper, "rate": sqrt(9.81 / radius)}


func ring_bell(id: String) -> void:
	if not _vault_bells.has(id):
		return
	var bell: Dictionary = _vault_bells[id]
	if bell.get("swing"):
		bell.swing.kill()
	var shell: MeshInstance3D = bell.shell
	var clapper: MeshInstance3D = bell.clapper
	if still_apparatus:
		shell.rotation.x = 0.
		clapper.rotation.x = 0.
		return
	var initial := shell.rotation.x
	var tongue := clapper.rotation.x
	var swing := shell.create_tween()
	bell.swing = swing
	swing.tween_method(func(t: float):
		var decay := exp(-1.1 * t) * (1. - smoothstep(3., 4., t))
		var angle: float = t * bell.rate
		shell.rotation.x = decay * (initial * cos(angle) + .52 * sin(angle))
		clapper.rotation.x = decay * (tongue * cos(angle) - .68 * sin(angle * 1.6))
	, 0., 4., 4.)


func _watch_chest(id: String, item: MeshInstance3D) -> void:
	if not library.has("WatchChest"):
		library.WatchChest = COFFER.new("watch").watch_body()
		library.WatchLid = COFFER.new("watch").watch_lid()
	item.mesh = library.WatchChest
	item.material_override = materials.Craft
	_chest_lights[id] = LOOT_LIGHTS.chest_light(item)
	_hinge(id, item, library.WatchLid)


func hollow_chest(id: String, item: MeshInstance3D, land: String) -> void:
	_chest_lights[id] = LOOT_LIGHTS.chest_light(item)
	_hollow_lands[id] = land


func _hinge(id: String, item: MeshInstance3D, mesh: Mesh) -> void:
	var lid := MeshInstance3D.new()
	lid.mesh = mesh
	lid.material_override = materials.Craft
	lid.position = COFFER.HINGE
	lid.visibility_range_end = item.visibility_range_end
	item.add_child(lid)
	_lids[id] = lid


func reveal_contents(chest: MeshInstance3D, coins: bool) -> Tween:
	var key := "CoinParcel" if coins else "CacheParcel"
	if not library.has(key):
		library[key] = COFFER.new(key).contents(coins)
	var parcel := MeshInstance3D.new()
	parcel.mesh = library[key]
	parcel.material_override = materials.Craft
	parcel.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	chest.add_child(parcel)
	var reveal := parcel.create_tween()
	if still_apparatus:
		reveal.tween_interval(1.6)
	else:
		var spill := OmniLight3D.new()
		spill.position = Vector3(0., .71, .07)
		spill.light_color = Color("ffb956")
		spill.light_energy = 0.
		spill.light_specular = .52
		spill.omni_range = 2.85
		spill.omni_attenuation = 1.42
		spill.light_bake_mode = Light3D.BAKE_DISABLED
		spill.light_volumetric_fog_energy = 0.
		parcel.add_child(spill)
		reveal.tween_interval(CHEST_REACH)
		reveal.tween_property(spill, "light_energy", 2.25, .35).set_trans(Tween.TRANS_SINE)
		reveal.tween_property(spill, "light_energy", 0., .86).set_trans(Tween.TRANS_SINE)
	reveal.tween_callback(parcel.queue_free)
	return reveal


func _update_chests(active: Array, opened: Array, now: int) -> void:
	for id in _chest_lights:
		var light: MeshInstance3D = _chest_lights[id]
		var glow := light.material_override as ShaderMaterial
		if id in active and id not in opened:
			if glow.get_shader_parameter("still") != still_apparatus:
				glow.set_shader_parameter("still", still_apparatus)
			if _unopened.has(id):
				continue
			if _lids.has(id):
				_lids[id].rotation.x = 0.
			glow.set_shader_parameter("opening", 0.)
			light.show()
			_unopened[id] = true
			continue
		var taken := _unopened.erase(id)
		if not taken and (id not in opened or _inspection_until.has(id)):
			continue
		if not _lids.has(id):
			var land: String = _hollow_lands[id]
			var item: MeshInstance3D = harvest[id]
			item.mesh = COFFER.new(land).watch_body(land)
			_hinge(id, item, COFFER.new(land).watch_lid(land))
		var lid: MeshInstance3D = _lids[id]
		if not taken or still_apparatus:
			light.hide()
			lid.rotation.x = -1.94
		else:
			var lift := lid.create_tween()
			lift.tween_interval(CHEST_REACH)
			lift.tween_property(lid, "rotation:x", -1.94, .46).set_trans(Tween.TRANS_SINE)
			lift.parallel().tween_property(glow, "shader_parameter/opening", 1., 1.18)
			lift.tween_callback(light.hide)
		if taken:
			_inspection_until[id] = now + 1800


func ferry_hit(id: String, camera: Camera3D, mouse: Vector2) -> bool:
	return _ferries.has(id) and _ferries[id].hit(camera, mouse)


func show_bells(rung: Array) -> void:
	for id in door_lights:
		door_lights[id].visible = id in rung


func refresh(data: Dictionary) -> void:
	if not _pending_vault.is_empty() and data.has("party") and not data.party.is_empty():
		_approach_vault(data.party[int(data.leader)].x)
	var nine: Dictionary = data.get("nine", {})
	if nine.is_empty() or _active_land != "alden":
		if _mill_cable:
			_mill_cable.queue_free()
			_mill_cable = null
	else:
		if not _mill_cable:
			_mill_cable = preload("res://mill_cable.gd").new()
			add_child(_mill_cable)
			_mill_cable.configure(self, nine)
		_mill_cable.sync(nine)
	orchard.refresh(data)
	show_bells(data.get("rung_bells", []))
	if _rescue_line and (data.get("quests") != null or _lift_waiting or (still_apparatus and _lift_motion and _lift_motion.is_valid())):
		_refresh_line(data.quests if data.get("quests") != null else [], data.get("council") if council_open else null)
	if _signal_lamp and data.get("quests") != null:
		_refresh_landing(data.quests)
	if quarry_cart and data.get("quests") != null:
		quarry_cart.refresh(data, still_apparatus)
	if _pasture and data.get("quests") != null:
		_pasture.refresh(data.quests)
	if watch_post:
		watch_post.kindle(data.get("watch_lit", false))
	if not _ferries.is_empty():
		var patched := false
		for row in data.quests if data.get("quests") != null else []:
			if row.get("id") == "cloth":
				patched = row.get("done", false)
				break
		for id in _ferries:
			_ferries[id].set_open(id in data.get("open_ferries", []), patched)
	if _active_land == "rook":
		set_orchard_chapter(int(data.get("origin_step", 0)))
	if _trial_dials:
		_set_dials(data.get("gear_board", ""))
	if _trace_light:
		_refresh_trace(int(data.get("origin_step", 0)) == 0)
	if _field_sample:
		_field_sample.visible = int(data.get("origin_step", 0)) <= 6
	if _net_ropes:
		_lift_net(data)
	if renewal:
		restore_site(int(data.get("renewal", 0)), int(data.get("tending", 0)))
	residents.fellow.refresh(data, indoors())
	_lesson_people_update(data.get("lesson_actor", {}), data.get("lesson_partner", {}))
	_watch_update(data.get("watch_screen", {}))
	_river_watch.lease(data.get("willowbank", ""))
	_river_watch.planted(data.get("willow_bed", ""))
	_river_watch.bloom(data.get("honeyhill", ""))
	_river_watch.passage(data.get("knock_route", ""))
	for bank in _fry_windows:
		_fry_windows[bank].visible = bank == data.get("fry_bank", "")
	_river_watch.warmth(data.get("culvert", ""), int(data.get("vent_mask", 0)))
	nursery.refresh(data.get("nursery", {}), still_apparatus)
	cliff_market.refresh(data.get("roost", {}), still_apparatus)
	concert.refresh(data.get("conch", {}), still_apparatus)
	trade_posts.refresh(data, still_apparatus)
	testimony.refresh(data.get("testimony", {}), still_apparatus)
	reedway.refresh(data.get("reedway", {}), still_apparatus)
	residents.tav_home = data.get("assay", {}).get("returned", false)
	assay.refresh(data.get("assay", {}), still_apparatus)
	for kind in utilities:
		utilities[kind].sync(data.get("utility", {}))
	for kind in return_jobs:
		return_jobs[kind].refresh(data.get(kind, {}), still_apparatus)
	yard.refresh(data.get("plumb", {}), still_apparatus)
	hives.refresh(data.get("apiary", {}), still_apparatus)
	if _active_land and is_instance_valid(_heritage):
		_heritage.refresh(data.get("legacy", {}), data.combat, data.get("nursery", {}).get("task", ""))
		_outposts.refresh(data.get("detour", {}), still_apparatus, data.get("gathering", ""), data.party)
	else:
		_outposts.still_flames(still_apparatus)
	_refresh_harvest(data)
	_garden.refresh(beds, library, materials, data)


func _lesson_people_update(actor: Dictionary, partner: Dictionary) -> void:
	for key in _lesson_people:
		if key != actor.get("role", "") and key != partner.get("role", ""):
			_lesson_people[key].rescue_target = Vector3.INF
	_place_lesson_actor(actor)
	if not partner.is_empty():
		_place_lesson_actor(partner)


func _place_lesson_actor(actor: Dictionary) -> void:
	var role: String = actor.get("role", "")
	if not role:
		return
	var at := Vector3(actor.x, 0., actor.z)
	if not _lesson_people.has(role):
		residents.townsfolk(role, at)
		var person: Dictionary = residents.locals.back()
		var label := Label3D.new()
		label.layers = preload("res://field_sign.gd").HUD_MASK
		label.billboard = BaseMaterial3D.BILLBOARD_ENABLED
		label.font_size = 32
		label.outline_size = 8
		label.pixel_size = .006
		label.position.y = 2.28
		label.visibility_range_end = 28.
		person.rig.add_child(label)
		person.lesson_name = label
		_lesson_people[role] = person
	var entry: Dictionary = _lesson_people[role]
	entry.rescue_target = at
	_update_lesson_label(entry.lesson_name, actor)


static func _update_lesson_label(tag: Label3D, actor: Dictionary) -> void:
	tag.text = actor.name
	tag.modulate = Color("ffdc92")
	if actor.get("max_hp"):
		tag.text += "   %d / %d" % [actor.hp, actor.max_hp]
		tag.modulate = Color("a9f6b4") if actor.hp == actor.max_hp else Color("ffaf89")
	if actor.get("hint"):
		tag.text += "\n" + actor.hint
		var seconds := ceili(actor.get("seconds", 0.))
		if seconds > 0:
			tag.text += "  ·  %d s" % seconds
		tag.modulate = Color("b2ffca") if actor.get("can_tend") else Color("ff9b88") if actor.get("thorns") else Color("ffe4ac")


func _pier_screen() -> MeshInstance3D:
	var kit := preload("res://wild_carving.gd").new("pier_screen")
	for i in 9:
		var height := 1.15 - .013 * absf(i - 4.)
		kit.slab(Vector3((i - 4) * .165, .15 + height * .5, 0.), Vector3(.158, height, .075), "915733" if i % 2 else "aa7040")
	for side in [-1., 1.]:
		var x: float = side * .6
		kit.slab(Vector3(x, .08, 0.), Vector3(.12, .14, .72), "563626")
		kit.slab(Vector3(x, .68, -.09), Vector3(.105, 1.32, .105), "613821")
		kit.beam(Vector3(x, .1, -.32), Vector3(x, .65, -.1), .046, "704321")
		for y in [.28, 1.12]:
			kit.slab(Vector3(0., y, .055 * side), Vector3(1.51, .105, .042), "37424b")
			for nail in [-.61, 0., .61]:
				kit.beam(Vector3(nail, y, 0.), Vector3(nail, y, .09 * side), .026, "d6a958")
		kit.beam(Vector3(-.47, .53, .06 * side), Vector3(0., .89, .06 * side), .043, "f2cf86")
		kit.beam(Vector3(.47, .53, .06 * side), Vector3(0., .89, .06 * side), .043, "f2cf86")
	var piece := MeshInstance3D.new()
	piece.mesh = kit.finish()
	piece.material_override = materials.Wood
	piece.visibility_range_end = 41.
	add_child(piece)
	return piece


func _watch_update(screen: Dictionary) -> void:
	_river_watch.refresh(screen, residents)
	var stage: String = screen.get("stage", "")
	if stage == _watch_stage:
		return
	if _watch_motion and _watch_motion.is_valid():
		_watch_motion.kill()
	if stage:
		if not _watch_screen:
			_watch_screen = _pier_screen()
		_watch_screen.show()
		var at := Vector3(screen.x, 0., screen.z)
		if _watch_stage and stage != "returned":
			_watch_motion = create_tween().set_parallel().set_trans(Tween.TRANS_SINE).set_ease(Tween.EASE_IN_OUT)
			_watch_motion.tween_property(_watch_screen, "position", at, .56)
			var yaw := _watch_screen.rotation.y
			_watch_motion.tween_property(_watch_screen, "rotation:y", yaw + angle_difference(yaw, screen.yaw), .56)
		else:
			_watch_screen.position = at
			_watch_screen.rotation.y = screen.yaw
	elif _watch_screen:
		_watch_screen.hide()
	for resident in residents.locals:
		if resident.get("talk_site") in ["shift_screen", "shift_lantern"]:
			resident.talk_site = "shift_lantern" if stage == "returned" else "shift_screen"
			resident.rescue_target = Vector3(screen.fen.x, 0., screen.fen.z) if stage else resident.home
	_watch_stage = stage


func _refresh_harvest(data: Dictionary) -> void:
	var active: Array = data.get("available", [])
	var now := Time.get_ticks_msec()
	_update_chests(active, data.get("open_chests", []), now)
	for hit in data.get("events", []):
		if hit.kind == "inspect" and harvest.has(hit.target):
			_inspection_until[hit.target] = now + 1500
	for id in _inspection_until.keys():
		if now >= _inspection_until[id]:
			_inspection_until.erase(id)
	for id in harvest:
		var item: MeshInstance3D = harvest[id]
		item.visible = id in active or _inspection_until.has(id)


func lamp(x: float, z: float, tint: Color, energy: float = 1.4, height: float = 2.06) -> void:
	var at := Vector3(x, height, z)
	at.y += footing.height(at)
	_place_lamp(at, tint, energy)


func _place_lamp(at: Vector3, tint: Color, energy: float, street := false) -> Light3D:
	var glow: Light3D
	if street and RenderingServer.get_current_rendering_method() == "gl_compatibility":
		var hood := SpotLight3D.new()
		hood.rotation.x = -PI * .5
		hood.spot_angle = 82.
		hood.spot_angle_attenuation = .55
		glow = hood
	else:
		glow = OmniLight3D.new()
	glow.light_color = tint
	glow.light_energy = energy
	glow.set_param(Light3D.PARAM_RANGE, 5.7)
	glow.set_param(Light3D.PARAM_ATTENUATION, .9 if glow is SpotLight3D else 1.35)
	glow.position = at
	glow.distance_fade_enabled = true
	glow.distance_fade_begin = 22
	glow.distance_fade_length = 6
	_scenery(glow)
	return glow


func settlements() -> void:
	for x in range(-50, -30):
		if x in range(-45, -37):
			continue
		for z in range(-43, -37):
			place("Wheat", x, z, rng.randf_range(0.83, 1.12), rng.randf() * TAU)
	for x in [-49, -47, -37, -35, -33, -31]:
		place("Fence", x, -37.5, 1.0, 0)
	for p in [Vector2(-44, -39), Vector2(-45, -39), Vector2(-52, -38)]:
		place("Hay", p.x, p.y, 0.94, 0.17)
	for p in [Vector2(-34.6, -5), Vector2(-35.4, -5.1), Vector2(-51.8, -37.2)]:
		place("Bushel", p.x, p.y, 0.92, 0)
	for x in range(-5, 5):
		for z in range(-4, 3):
			place("Paving", -34 + (x + 0.5) * 2.28, (z + 0.5) * 1.34, 1.0, 0)
	for x in [-43.6, -38.55, -30.3, -23.76, -56.5, -38.3]:
		var z: float = -5.34 if x > -50 and x != -38.3 else -37.6
		place("Beacon", x, z, 1, 0)
		lamp(x, z, Color("ff9b43"))
	for bridge in [-36, 36]:
		for side in [-2.4, 2.4]:
			place("Beacon", side, bridge - 1.93, 1, 0)
			lamp(side, bridge - 1.93, Color("ffa549"))
	for x in [59.3, 64.7]:
		place("Rune", x, -57.8, 0.85, 0)
		lamp(x, -57.1, Color("69e6ff"), 2.6)
	for i in range(3):
		place("Track", 46, -38.6 + i * 2.4, 1, 0, -.032)
	lamp(45.55, -37.29, Color("ff9b4c"), 2.35, 2.28)


func dungeon(pieces: Array) -> void:
	preload("res://buried.gd").build(self, pieces)
	for course in ["Wall", "Coping"]:
		var surface: ShaderMaterial = materials.Rock.duplicate(false)
		var height: float = library["Flood" + course].get_aabb().end.y
		surface.set_shader_parameter("parapet_height", height)
		_sky.surfaces.append(surface)
		for stone in ["Flood", "Resin"]:
			_facades[stone + course] = surface


func arcade(room: Dictionary) -> void:
	var center := Vector2(room.x, room.z)
	var along := Vector2.RIGHT if room.w > room.d else Vector2.DOWN
	var span := along.orthogonal()
	var yaw := PI * 0.5 if room.w > room.d else 0.0
	for end in [-1, 1]:
		var p := center + along * float(end) * (maxf(room.w, room.d) / 2 - 0.56)
		place("Arcade", p.x, p.y, 1, yaw)
		for side in [-1, 1]:
			var foot := p + span * float(side) * 2.49
			place("Column", foot.x, foot.y, 1, yaw)
	for side in [-1, 1]:
		var flame := center + span * float(side) * 2.5
		place("VaultFire", flame.x, flame.y, 1, 0, 0.89)
		lamp(flame.x, flame.y, Color("ff8a36"), 4.4, 2.57)
	place("Seal", center.x, center.y, 0.46, 0, 0.011)


func chamber(room: Dictionary) -> void:
	if room.kind in ["garden", "ash"]:
		orchard.garden(self, room)
		return
	var motifs := {
		"shrine": "Sun",
		"forge": "Forge",
		"cistern": "Tide",
		"vault": "Crown",
		"entrance": "Seal",
		"hall": "Sun"
	}
	var motif: String = motifs.get(room.kind, "Seal")
	place(motif, room.x, room.z, 1.56 if room.kind == "vault" else 1, 0, 0.007)
	var blue: bool = room.kind in ["cistern", "shrine", "vault"]
	var tint := Color("48dafa") if blue else Color("ff8639")
	for sx in [-1, 1]:
		for sz in [-1, 1]:
			var wall: float = room.z + sz * (room.d / 2 + 0.49)
			var x: float = room.x + sx * (room.w / 2 - 2)
			if sz < 0:
				place("Indigo" if blue else "Wine", room.x + sx * 3.15, wall + 0.432, 1, 0)
			var size := .58 if sz < 0 else .79
			var base := 1.13 if sz < 0 else .89
			var z := wall + .56 if sz < 0 else wall
			place("VaultWisp" if blue else "VaultFire", x, z, size, 0, base)
			lamp(x, z - sz * .24, tint, 5, base + size * 1.68)
			if sz < 0:
				place("Column", room.x + sx * (room.w / 2 + 0.49), wall, 1, 0)
			var edge: float = room.x + sx * (room.w / 2 + 0.49)
			place("Column", edge, room.z + sz * 4, 1, 0)


static func patrol_remains(site: Dictionary, patrol: Dictionary, grade: RefCounted) -> MeshInstance3D:
	var carving
	match site.story:
		"alden", "mira", "kest":
			carving = preload("res://mill_remains.gd").new(site.id)
		"rook", "brin", "vara":
			carving = preload("res://ember_remains.gd").new(site.id)
		"fenn", "oren", "sol":
			carving = preload("res://tide_remains.gd").new(site.id)
		_:
			return null
	carving.build(site.story, int(site.id.get_slice("_", 2)))
	var remains := MeshInstance3D.new()
	remains.name = site.id
	remains.mesh = carving.finish()
	remains.position = Vector3(site.x, grade.height(Vector2(site.x, site.z)), site.z)
	remains.rotation.y = -Vector2(patrol.to_x - patrol.x, patrol.to_z - patrol.z).angle()
	remains.visibility_range_end = 30.
	preload("res://harvest_contact.gd").attach(remains, grade)
	return remains


func _hang_net(site_id: String, evidence: String, pose: Transform3D) -> void:
	_net_site = site_id
	_net_pose = {}
	_net_speed = 0.
	var rack := Node3D.new()
	rack.transform = pose
	_scenery(rack)
	_net_ropes = MeshInstance3D.new()
	_net_catch = MeshInstance3D.new()
	for part in [_net_ropes, _net_catch]:
		part.mesh = library[evidence + ("Ropes" if part == _net_ropes else "Catch")]
		part.material_override = materials.Craft
		part.visibility_range_end = 31.
		rack.add_child(part)
		story_bounds[site_id] = story_bounds[site_id].merge(pose * part.mesh.get_aabb())
	if evidence == "aldenTrace6":
		var bounds: AABB = story_bounds[site_id]
		var waterline := Vector3(bounds.position.x, LAND.LEVEL, bounds.position.z)
		story_bounds[site_id] = AABB(waterline, bounds.end - waterline)


func _mount_field_sample(site_id: String, mesh: Mesh, pose: Transform3D, action: String) -> void:
	_sample_action = action
	_field_sample_site = site_id
	_field_sample = MeshInstance3D.new()
	_field_sample.mesh = mesh
	_field_sample.material_override = materials.Craft
	_field_sample.visibility_range_end = 31.
	_field_sample.transform = pose
	_scenery(_field_sample)
	story_bounds[site_id] = story_bounds[site_id].merge(pose * mesh.get_aabb())


func has_fieldwork_motion(site_id: String) -> bool:
	return not site_id.is_empty() and (site_id == _field_sample_site or site_id == _net_site)


func work_site(site: Dictionary) -> Dictionary:
	if _field_sample and _field_sample.visible and site.get("id", "") == _field_sample_site:
		var offset := Vector3(0., .76, .33) if _sample_action == "extract" else Vector3(0., .35, .31)
		return site.merged({"work_spot": _field_sample.global_position + offset, "field_action": _sample_action}, true)
	if not _net_ropes or site.get("id", "") != _net_site:
		return site
	if _net_pose.is_empty():
		_pose_net(0.)
	var target := site.duplicate()
	target.work_spot = _net_pose.knot
	target.haul_pose = _net_pose
	return target


func _lift_net(data: Dictionary) -> void:
	var lifted := int(data.get("origin_step", 0)) > 6
	var pull := 1. if lifted else 0.
	if not lifted and data.get("gathering", "") == _net_site and data.get("duration", 0.) > 0.:
		pull = smoothstep(0., 1., 1. - float(data.remaining) / float(data.duration))
	_net_catch.visible = not lifted
	_net_goal = pull
	if _net_pose.is_empty() or still_apparatus:
		_net_speed = 0.
		_pose_net(pull)


func advance_net(dt: float) -> void:
	if _net_pose.is_empty() or (_net_pose.pull == _net_goal and _net_speed == 0.):
		return
	var gap: float = _net_pose.pull - _net_goal
	var rate := 16. if gap > 0. else 28.
	var decay := exp(-rate * dt)
	var drift := (_net_speed + rate * gap) * dt
	var pull := _net_goal + (gap + drift) * decay
	_net_speed = (_net_speed - rate * drift) * decay
	if absf(pull - _net_goal) < .0001 and absf(_net_speed) < .002:
		pull = _net_goal
		_net_speed = 0.
	_pose_net(clampf(pull, 0., 1.))


func _pose_net(pull: float) -> void:
	_net_ropes.scale.y = 1. - .54 * pull
	_net_ropes.position.y = 1.594 * (1. - _net_ropes.scale.y)
	_net_catch.position.y = .45 * pull
	_net_pose.pull = pull
	_net_pose.knot = _net_ropes.to_global(Vector3(0., .15, .264))


func _mount_dials(pose: Transform3D, mesh: Mesh) -> void:
	var hands := MultiMesh.new()
	hands.transform_format = MultiMesh.TRANSFORM_3D
	hands.mesh = mesh
	hands.instance_count = 4
	_trial_dials = MultiMeshInstance3D.new()
	_trial_dials.multimesh = hands
	_trial_dials.material_override = materials.Craft
	_trial_dials.transform = pose * Transform3D(Basis(Vector3.RIGHT, -PI / 4.), Vector3.UP * .94)
	_trial_dials.visibility_range_end = 31.
	_trial_dials.hide()
	_scenery(_trial_dials)


func _set_dials(board: String) -> void:
	if board == _gear_board or board.length() != 4:
		return
	_gear_board = board
	for i in 4:
		_trial_dials.multimesh.set_instance_transform(i, dial_pose(i, int(board[i])))
	_trial_dials.show()


static func dial_pose(i: int, direction: int) -> Transform3D:
	var hub := Vector3((i % 2 - .5) * .56, (.5 - floori(i / 2.)) * .56, .06)
	return Transform3D(Basis(Vector3.BACK, -direction * PI / 2.), hub)


func _mount_trace(pose: Transform3D, draught: bool) -> void:
	var source := Vector3(.37, .81, .256) if draught else Vector3(0., .968, 0.)
	_trace_light = OmniLight3D.new()
	_trace_light.position = pose * source + Vector3.UP * .19
	_trace_light.light_color = Color("60bbff") if draught else Color("ff953c")
	_trace_light.omni_range = 3.1
	_trace_light.light_energy = .35
	_trace_light.distance_fade_enabled = true
	_trace_light.distance_fade_begin = 16.
	_trace_light.distance_fade_length = 6.
	_scenery(_trace_light)
	var paint := ShaderMaterial.new()
	paint.shader = preload("res://opening_trace.gdshader")
	paint.set_shader_parameter("draught", draught)
	var quad := QuadMesh.new()
	quad.size = Vector2(1., 1.32)
	_trace_plume = MeshInstance3D.new()
	_trace_plume.mesh = quad
	_trace_plume.position.y = .26 * quad.size.y - .19
	_trace_plume.material_override = paint
	_trace_plume.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	_trace_plume.visibility_range_end = 23.
	_trace_plume.hide()
	_trace_light.add_child(_trace_plume)


func _refresh_trace(active: bool) -> void:
	var paint := _trace_plume.material_override as ShaderMaterial
	if paint.get_shader_parameter("still") != still_apparatus:
		paint.set_shader_parameter("still", still_apparatus)
	if _trace_fade and _trace_fade.is_running():
		if not active and not still_apparatus:
			return
		_trace_fade.kill()
	elif active == _trace_plume.visible:
		return
	if active or still_apparatus:
		_trace_light.light_energy = 2.4 if active else .35
		paint.set_shader_parameter("intensity", 1. if active else 0.)
		_trace_plume.visible = active
	else:
		_trace_fade = _trace_light.create_tween()
		_trace_fade.tween_property(_trace_light, "light_energy", .35, .64)
		_trace_fade.parallel().tween_property(paint, "shader_parameter/intensity", 0., .64)
		_trace_fade.tween_callback(_trace_plume.hide)


func story_site(site: Dictionary) -> void:
	var x: float = site.x
	var z: float = site.z
	var color := Color(BIOMES[site.story][2])
	match site.prop:
		"gate":
			place(site.story + "Hearth", x, z, 1, 0)
			lamp(x, z, Color("54dafa"), 2.9)
		"npc":
			prologues[site.story].residents.append(site)
		"trail":
			if site.id == "origin_kest_3":
				var post := Vector2(x + 1.05, z - .64)
				place("Beacon", post.x, post.y, .7, 0.)
				lamp(post.x, post.y, color, 4.6, 1.49)
			if story_patrols.has(site.id):
				var remains := patrol_remains(site, story_patrols[site.id], footing.dressing)
				if remains:
					remains.material_override = materials.Craft
					_scenery(remains)
		_:
			var evidence: String = site.story + "Trace" + site.id.get_slice("_", 2)
			if library.has(evidence):
				var offset := -.66
				if site.has("work_spot"):
					x = site.work_spot.x
					z = site.work_spot.z
					offset = 0.
				const YAW := -.18
				var bounds := (library[evidence] as Mesh).get_aabb()
				if site.prop == "treasure" and site.has("solid"):
					var pivot := bounds.get_center().rotated(Vector3.UP, YAW)
					x -= pivot.x
					z -= pivot.z
				var pose := place(evidence, x, z + offset, 1, YAW)
				story_bounds[site.id] = pose * bounds
				if evidence == "brinTrace2":
					var siding := MeshInstance3D.new()
					siding.mesh = preload("res://mine_fittings.gd").new("siding").siding()
					siding.transform = pose
					siding.material_override = materials.Craft
					_scenery(siding)
				if evidence.ends_with("Trace6"):
					for suffix in SAMPLE_ACTIONS:
						if library.has(evidence + suffix):
							_mount_field_sample(site.id, library[evidence + suffix], pose, SAMPLE_ACTIONS[suffix])
							break
				if library.has(evidence + "Ropes") and library.has(evidence + "Catch"):
					_hang_net(site.id, evidence, pose)
				if evidence.ends_with("Trace2") and library.has(site.story + "Pointer"):
					_mount_dials(pose, library[site.story + "Pointer"])
				if evidence in ["rookTrace4", "fennTrace9"]:
					renewal = MeshInstance3D.new()
					renewal.name = "RestoredSite"
					renewal.transform = pose
					renewal.material_override = materials.Craft
					renewal.visibility_range_end = 31.
					renewal.hide()
					_scenery(renewal)
				if evidence in ["rookTrace0", "fennTrace0"]:
					_mount_trace(pose, evidence == "fennTrace0")
				else:
					lamp(x, z, color, 2.9)
				return
			var pieces := {"ore": "Ore", "flower": "Moon", "altar": "Prism", "treasure": "Cache"}
			var piece: String = pieces.get(site.prop, "Rune")
			var fallback := place(piece, x, z - 0.47, 1, 0)
			if library.has(piece):
				story_bounds[site.id] = fallback * (library[piece] as Mesh).get_aabb()
			lamp(x, z, color, 2.9)


func distance_to_floor(p: Vector2, rooms: Array) -> float:
	if not _floor_rows.is_empty() and is_same(rooms, _floor_rooms):
		var distance := LAND.floor_distance(p, _floor_focus, _floor_rows)
		if distance <= LAND.RIDGE_LIMIT:
			return distance
	var best := 100.0
	for room in rooms:
		var rect: Rect2 = room.rect
		var gap := (p - rect.get_center()).abs() - rect.size / 2
		best = minf(best, maxf(gap.x, gap.y))
	return best


static func council_entry(id: String, hall: Node3D, finish: Material) -> void:
	if id not in ["brin", "vara"] or not hall.walls.has("Door"):
		return
	var gate := MARKET.new(id + "-entry")
	if id == "brin":
		_foundry_gate(gate)
	else:
		_archive_vault(gate)
	var portal := MeshInstance3D.new()
	portal.mesh = gate.finish()
	portal.material_override = finish
	hall.walls.Door.add_child(portal)


static func _foundry_gate(gate: MARKET) -> void:
	for side: float in [-1., 1.]:
		for x: float in [1.84, 4.14]:
			var foot := Vector3(side * x, 0., 4.12)
			gate.slab(foot + Vector3.UP * 1.49, Vector3(.52, 3., .54), "394456")
			for h: float in [.16, .58, 2.34, 2.79]:
				gate.slab(foot + Vector3.UP * h, Vector3(.61, .16, .62), "986530")
				gate.beam(foot + Vector3(0., h, .29), foot + Vector3(0., h, .36), .069, MARKET.BRASS)
			gate.slab(foot + Vector3(0., 1.46, .28), Vector3(.13, 1.45, .05), MARKET.BRASS)
			gate.slab(foot + Vector3(0., 1.46, .31), Vector3(.21, .21, .04), "79f5ff", 0., PI / 4.)
		gate.beam(Vector3(side * 1.84, 1.98, 4.2), Vector3(side * 1.84, 2.98, 5.2), .16, MARKET.BAND, .16, 8)
	gate.slab(Vector3(0., 2.98, 4.47), Vector3(4.36, .32, 1.46), MARKET.BAND)
	gate.slab(Vector3(0., 3.13, 4.53), Vector3(4.55, .11, 1.53), MARKET.BRASS)
	var hub := Vector3(0., 3.38, 5.47)
	for i in 12:
		var angle := TAU * i / 12
		var spoke := Vector3.RIGHT.rotated(Vector3.BACK, angle)
		gate.slab(hub + spoke * .78, Vector3(.26, .2, .24), "986530", 0., angle)
		gate.slab(hub + spoke * .63, Vector3(.18, .38, .3), MARKET.BRASS, 0., angle)
		if i % 2 == 0:
			gate.beam(hub, hub + spoke * .68, .09, MARKET.BAND)
	gate.beam(hub - Vector3.BACK * .56, hub + Vector3.BACK * .23, .34, "986530", .34, 8)
	gate.beam(hub + Vector3.BACK * .22, hub + Vector3.BACK * .3, .23, "79f5ff", .13, 8)


static func _archive_vault(gate: MARKET) -> void:
	for side: float in [-1., 1.]:
		for x: float in [1.74, 4.13]:
			var p := Vector3(side * x, 0., 4.19)
			var height := 4.3 if x < 2. else 3.78
			gate.beam(p, p + Vector3.UP * height, .26, "7195b6", .11, 8)
			for h: float in [.24, 2.25, height]:
				gate.beam(p + Vector3.UP * (h - .16), p + Vector3.UP * h, .17, "bba88c", .29, 8)
			gate.beam(p + Vector3.UP * height, p + Vector3(side * .32, height + 1.13, .21), .25, "aed5eb", .014, 6)
		for wing in 3:
			var last := Vector3(side * 1.74, 1.92, 4.23)
			for step in range(1, 9):
				var t := step / 8.
				var rise := 1.69 * t + (.49 + wing * .48) * t * t
				var edge := Vector3(side * 1.74 * cos(t * PI / 2.), 1.92 + rise, 4.23 + .94 * t)
				gate.beam(last, edge, .086, "6d7a9c" if wing == 1 else "accfdf", .092, 6)
				last = edge
			var tip := Vector3(side * (2.32 + wing * .44), 3.55 + wing * .43, 4.86)
			gate.beam(Vector3(side * 1.74, 2.44, 4.25), tip, .165, "aed5eb", .014)
	gate.beam(Vector3(0., 4.1, 5.17), Vector3(0., 3.24, 5.17), .026, "bba88c")
	gate.beam(Vector3(0., 3.52, 5.17), Vector3(0., 3.18, 5.17), .024, "79f5ff", .19)
	gate.beam(Vector3(0., 3.18, 5.17), Vector3(0., 2.78, 5.17), .19, "79f5ff", .012)


func landscape(id: String, chapter: Dictionary) -> void:
	if id == "alden":
		_watch_stage = ""
	library.StreetLamp = MARKET.street_lamp(id)
	var styles: Array = BIOMES[id]
	var focus: Vector2 = chapter.center
	var rooms: Array = chapter.rooms
	var water := id in ["alden", "oren", "sol", "rook"]
	rng.seed = id.hash()
	_floor_rooms = rooms
	_floor_focus = focus
	var shore := LAND.build(self, id, chapter, water, _floor_rows)
	footing.dressing = footing.grade(Vector3(focus.x, 0, focus.y))
	for item in chapter.evidence:
		story_site(item)
	for site in chapter.get("shift_caches", []):
		place("Cache", site.x, site.z, 1, 0)
	var building: Array[Vector2] = []
	_hall = preload("res://council_house.gd").new()
	_scenery(_hall)
	_hall.furnish(id, rooms, library, materials)
	council_entry(id, _hall, materials.Market)
	_heritage = preload("res://heritage_house.gd").new()
	_scenery(_heritage)
	var gallery: Vector2 = _heritage.open(id, chapter, materials)
	building.append(gallery)
	var hall := Vector2(_hall.position.x, _hall.position.z)
	building.append(hall)
	var shop := hall
	if chapter.has("bench"):
		_workshop = preload("res://artisan_house.gd").new()
		_scenery(_workshop)
		shop = _workshop.open_shop(id, chapter, library, materials)
		building.append(shop)
	for roof in [
		_hall.roof, _heritage._roof, _workshop.roof if is_instance_valid(_workshop) else null
	]:
		if roof:
			roof.material_override = SURFACES.expose(materials, roof.material_override)
	TRADES.furnish(self, id, [_hall, _workshop])
	_outposts.build(self, id, chapter, building)
	preload("res://homeland_farms.gd").new(id + "-farm").mount(self, id, chapter, shore, building)
	for lane in residents.populate(id, chapter.residents, rooms):
		building.append(lane)
		for offset in [-1, 1]:
			var flooring: String = "Flag2" if id in ["rook", "brin", "sol", "vara"] else "Planks"
			if flooring == "Flag2":
				for i in [0.5, 1.5, 2.5]:
					place(flooring, lane.x + offset * i, lane.y, 1, 0, 0.023)
			else:
				place(flooring, lane.x + offset * 1.01, lane.y, 1.04, 0, -0.098)
	preload("res://homeland_vistas.gd").build(self, id, chapter, building)
	var roads := TRADES.new()
	for room in rooms:
		var rect: Rect2 = room.rect
		if _outposts.auxiliary(room.key):
			continue
		if minf(rect.size.x, rect.size.y) < 10:
			roads.byway(self, id, rect, rooms)
		else:
			neighborhood(id, room, rooms, building)
	footing.dressing = null
	const Shelves := preload("res://homeland_shelves.gd")
	if id != "rook":
		Shelves.build(self, id, chapter, shore, building)
	var clinkers := LAND.clinker_bases(library.Embers) if id == "rook" else PackedVector2Array()
	for i in range(-21, 22):
		for j in _outposts.rows:
			var p := (
				focus
				+ Vector2(
					i * 2.1 + rng.randf_range(-0.79, 0.79), j * 2.1 + rng.randf_range(-0.79, 0.79)
				)
			)
			var dist := distance_to_floor(p, rooms)
			if (
				p.distance_to(gallery) < 7.58
				or p.distance_to(hall) < 6.2
				or p.distance_to(shop) < 8.4
			):
				continue
			var a := rng.randf() * TAU
			var k := rng.randf_range(0.74, 1.32)
			var n := rng.randf()
			var floor_y := LAND.height_at(p - focus, shore)
			if dist < 0.8:
				# Keep the central path legible. Scatter shell and clinker near the banks.
				var scatter := 0.43
				if id in ["rook", "fenn"]:
					scatter = .065 if dist < .25 else .24
				if n < scatter:
					var litter: String = (
						{"rook": "Embers", "brin": "Pebbles", "fenn": "Starfish", "vara": "Pebbles"}
						. get(id, "Litter")
					)
					if floor_y >= -.044:
						var seat := floor_y + .018
						if litter == "Embers":
							seat = LAND.clinker_height(p - focus, shore, clinkers, k, a)
						if is_finite(seat):
							place(litter, p.x, p.y, k, a, seat)
				continue
			var blocked := false
			for other in building:
				if p.distance_to(other) < 3.14:
					blocked = true
			if blocked or (dist > 5.2 and n < .86):
				continue
			if id in TRADES.BANKS:
				if dist > 2.32 and n > 0.854:
					place(TRADES.BANKS[id], p.x, p.y, k, a, -.088 if water else floor_y - .07)
					continue
				if dist < 2.97 and n > 0.67:
					place(TRADES.EDGES[id], p.x, p.y, k, a, -0.196 if water else floor_y)
					continue
			if id == "oren" and dist <= 3.35 and n > 0.67:
				place("Lilies" if n > 0.82 else "Reeds", p.x, p.y, k, a, -0.22)
				continue
			if id == "oren" and dist > 3.35 and n > 0.84:
				place("Elder", p.x, p.y, k, a, -0.32)
				continue
			if id == "rook":
				if n < 0.12 and dist > 1.9:
					place("Caldera", p.x, p.y, k, a, -0.17)
				elif n < 0.34:
					place("Basalt", p.x, p.y, k * 0.87, a, -0.44)
				elif n > 0.74:
					place("Cinder", p.x, p.y, k, a, -0.27)
				continue
			if id == "fenn":
				if n > 0.84 and dist > 2.13:
					place("Atoll", p.x, p.y, k, a, floor_y - .122)
				elif n < 0.39:
					place("Kelp", p.x, p.y, k * 1.34, a, floor_y)
				elif n > 0.6:
					place("Coral" if n < 0.84 else "Fan", p.x, p.y, k * 1.38, a, floor_y)
				else:
					place("Slate", p.x, p.y, k, a, floor_y)
				if n < 0.12:
					place(
						"Scallop",
						p.x + 0.42,
						p.y + 0.55,
						k * 0.74,
						a,
						LAND.height_at(p - focus + Vector2(.42, .55), shore) + .018
					)
				continue
			if water and dist > 1.3 and n < 0.59:
				if n < 0.046 and id == "oren":
					place("Skiff", p.x, p.y, k, a, -0.24)
				elif n < 0.15:
					place("Lilies", p.x, p.y, k, a, -0.216)
				elif n < 0.34:
					place("Reeds", p.x, p.y, k, a, -0.29)
				continue
			if n > 0.67:
				if id in ["alden", "oren"] and dist > 0.8:
					place("Hummock", p.x, p.y, k, a)
				var root := .0 if id in ["alden", "oren"] else floor_y
				place(styles[5], p.x, p.y, k * (2.6 if id == "brin" else 1.04), a, root)
			elif n < 0.31:
				place(
					"Slate" if id in ["vara", "sol", "brin"] else "Stone",
					p.x,
					p.y,
					k * (2.13 if id == "brin" else 0.89),
					a,
					floor_y
				)
			if dist < 4 or n < 0.38:
				var height := 0.39 if id == "brin" and dist < 3.74 else 0.84
				var offset := Vector2(.51, .56)
				var low := LAND.height_at(p - focus + offset, shore)
				if low > -.12 or styles[6] == "Reeds":
					place(styles[6], p.x + offset.x, p.y + offset.y, k * height, a, maxf(low, -.29))
				var roots := LAND.height_at(p - focus - Vector2(.62, .55), shore)
				if roots > -.08:
					place("Daisy" if id == "mira" else "Tuft", p.x - 0.62, p.y - 0.55, k, a, roots)
	if id == "rook":
		Shelves.build(self, id, chapter, shore, building)
		preload("res://caldera_shores.gd").build(self, chapter, shore)
		var caldera := preload("res://caldera.gd").new()
		_scenery(caldera)
		caldera.setup(materials.Lava, focus, shore, batches)
	_floor_rows.clear()
	_floor_rooms = []


# Collect footprints after the road union is known. Doorways can then face
# any branch without placing a house across a walkable opening.
func neighborhood(id: String, room: Dictionary, rooms: Array, buildings: Array[Vector2]) -> void:
	var styles: Array = BIOMES[id]
	var rect: Rect2 = room.rect
	var plaza := rect.get_center()
	if room.key == "refuge":
		for light in MARKET.build(self, id, plaza):
			_village_lamps[light] = light.light_energy
	var village: bool = room.key in ["refuge", "summit"]
	if village:
		place(id + "Court", plaza.x, plaza.y, 1, 0)
	var built := 0
	for i in [0, -1, 1, -2, 2]:
		var angle: float = i * PI / 2.0 if absi(i) < 2 else 0.0
		var toward := Vector2.DOWN.rotated(angle)
		var along := Vector2.RIGHT.rotated(angle)
		var p := plaza - toward * 9.9
		if absi(i) == 2:
			p.x += signi(i) * 5.42
		if id == "sol":
			p -= toward * 1.24
		if distance_to_floor(p, rooms) < (3.55 if id == "sol" else 2.53):
			continue
		var ok := true
		for other in buildings:
			if p.distance_to(other) < 5.27:
				ok = false
		if not ok:
			continue
		var main: bool = room.key == LANDMARK_ROOMS.get(id, "summit") and built == 0
		var house: String = styles[4] if main else styles[3]
		var scale_factor := 0.86 if i != 0 else 1.0
		buildings.append(p)
		if id == "sol":
			scale_factor *= 1.42
		place(house, p.x, p.y, scale_factor, -angle)
		if id == "rook":
			for dx in [-1, 1]:
				place("Slate", p.x + dx, p.y, 2.24, 0, -1.55)
		if id in ["oren", "alden", "sol"]:
			for u in range(-2, 3):
				for v in [-1, 1]:
					place("Planks", p.x + v, p.y + u * 1.32, 1, 0, -0.132)
		var door := p + toward * (3.64 if id == "sol" else 2.42)
		lamp(door.x, door.y, Color(styles[2]), 3.5)
		var ornament := door + along * 1.77
		place(styles[7], ornament.x, ornament.y, 0.82, -angle)
		var accent := door - along * 1.6
		match id:
			"alden":
				if house == "Weirhouse":
					var axle := p + toward * 2.42 * scale_factor
					var wheel := prop("FamilyWheel", axle.x, axle.y)
					wheel.scale = Vector3.ONE * scale_factor
					wheel.position.y += 1.41 * scale_factor
					wheel.rotation.y = -angle
					millwheels.append(wheel)
			"rook":
				place("Coal", accent.x, accent.y, 0.87, 0)
				lamp(accent.x, accent.y, Color("ff7626"), 3.4, 1.1)
			"mira":
				place("Botanist", accent.x, accent.y, 0.86, -angle)
			"kest":
				place("Roost", accent.x, accent.y, 0.97, -angle)
			"brin":
				place("Anvil", accent.x, accent.y, 0.76, -angle)
			"fenn":
				accent += toward * .77
				_pearl_displays.append(place("Scallop", accent.x, accent.y, .81, -angle))
			"vara":
				place("Frost", accent.x, accent.y, 1, 0)
			"oren":
				place("Reeds", accent.x, accent.y, 0.93, 0)
			"sol":
				place("Ember", accent.x, accent.y, 0.88, 0)
		built += 1
		if built >= (3 if village else 1):
			break
	if village:
		var west := plaza + Vector2(-3.9, -3.95)
		var east := plaza + Vector2(4.8, 4.4)
		match id:
			"alden":
				place("Capstan", west.x, west.y, 1, 0.19)
				place("Hay", east.x, east.y, 0.84, 0.14)
			"rook":
				place("SapTap", west.x, west.y, 1, 0.26)
				place("Sapling", east.x, east.y, 1, 0.22)
				place("Bushel", east.x - 0.78, east.y + 0.1, 0.87, 0)
			"mira":
				place("RainChimes", west.x, west.y, 1, 0.17)
				place("Botanist", east.x, east.y, 0.83, -0.73)
			"brin":
				place("AbsentSeat", west.x, west.y, 1.1, 0.23)
				place("Anvil", east.x, east.y, 1, 0.32)
			"kest":
				place("Mews", west.x, west.y, 1, 0.17)
				place("Kettle", east.x, east.y, 1, 0)
				place("Fence", west.x, west.y - 0.59, 1, 0)
				place("Fir", east.x + 1, east.y + 0.84, 0.8, 0.5)
			"fenn":
				place("PearlBed", west.x, west.y, 1, 0.23)
				place("Coral", west.x - 0.84, west.y - 0.72, 0.92, 0)
				place("Fan", east.x, east.y, 0.88, -0.43)
			"vara":
				place("WinterLoom", west.x, west.y, 1.08, 0.13)
				place("Frost", east.x, east.y, 1, 0)
			"oren":
				place("HeartSpring", west.x, west.y, 1.1, 0.28)
				place("Reeds", west.x - 1, west.y - 0.16, 1, 0)
				place("Reeds", east.x, east.y, 1.4, 0)
			"sol":
				place("Votive", west.x, west.y, 1, 0)
				place("Banner", east.x, east.y, 0.98, 0)
		lamp(west.x + 0.66, west.y + 0.35, Color(styles[2]), 4, 1.94)
		lamp(east.x - 0.36, east.y - 0.35, Color(styles[2]), 2.8, 1.61)
	# Low floral borders and lamps frame the first view of a settlement.
	for side in [-1, 1]:
		var x: float = plaza.x + side * 5.7
		var z := plaza.y - 5.52
		if id == "rook" and room.key == "room_2" and side < 0:
			x = plaza.x - 3.45
			z = plaza.y - 6.43
		var deco: String = {
			"alden": "Banner",
			"rook": "Bushel",
			"mira": "Botanist",
			"brin": "Ore",
			"kest": "Roost",
			"fenn": "Kelp",
			"vara": "Frost",
			"oren": "Reeds",
			"sol": "Candles"
		}[id]
		place(deco, x, z, 0.87, side * 0.13)
		if village:
			var spirit := id in ["sol", "vara", "oren", "fenn"]
			var pose := place("StreetLamp", x + side * .76, z + .87, .91, 0)
			var bulb := pose * (Vector3.UP * MARKET.bulb_height(id))
			var glass := Color("48f2f7" if spirit else "ffb449")
			var street := _place_lamp(bulb, glass.lerp(Color(styles[2]), .78), 3., true)
			if id == "fenn":
				street.light_cull_mask &= ~SHELL_LAMP_MASK
			_village_lamps[street] = street.light_energy
		elif id == "kest" and plaza.is_equal_approx(_floor_focus) and side < 0:
			var post := Vector2(x + 1.42, z + .96)
			place("Beacon", post.x, post.y, .7, 0.)
			lamp(post.x, post.y, Color(styles[2]), 3.6, 1.49)
	for k in 105:
		var p := plaza + Vector2(rng.randf_range(-6.84, 6.84), rng.randf_range(-6.84, 6.84))
		if absf(p.x - plaza.x) < 2.73 or absf(p.y - plaza.y) < 2.73:
			continue
		var groundcover: String = "Tuft"
		match id:
			"mira":
				groundcover = ["Daisy", "Flax", "Sage", "Sunroot"][k % 4]
			"fenn":
				groundcover = ["Kelp", "Starfish", "Coral", "Scallop", "Fan"][k % 5]
			"vara", "brin", "sol":
				groundcover = "Pebbles"
			"rook":
				groundcover = "Embers" if k % 3 == 0 else "Pebbles"
			"oren":
				groundcover = "Moon" if k % 4 else "Reeds"
			"kest":
				groundcover = "Fern"
		var spread := rng.randf_range(0.38, 0.86)
		var yaw := rng.randf() * TAU
		if id == "rook" and rooms.any(func(area): return area.key.begins_with("cut_") and area.rect.has_point(p)):
			continue
		place(groundcover, p.x, p.y, spread, yaw)
	if id == "oren":
		for i in range(-1, 2):
			for j in range(-2, 3):
				place("Planks", plaza.x + i * 2.0, plaza.y + j * 1.33, 1, 0, -0.102)
		if plaza.is_equal_approx(_floor_focus):
			var landing := MeshInstance3D.new()
			landing.mesh = preload("res://tide_remains.gd").new("mooring").landing()
			landing.position = Vector3(plaza.x, 0., plaza.y)
			landing.position.y = footing.height(landing.position)
			landing.material_override = materials.Craft
			_scenery(landing)
	if id == "vara" and plaza.is_equal_approx(_floor_focus):
		return
	if id in ["sol", "vara", "brin", "alden"]:
		var kind: String = "Flag2" if id in ["sol", "vara", "brin"] else "Paving"
		for i in range(-2, 3):
			for j in range(-2, 3):
				# The clock court has chamfered corners. The west nave of
				# Sol instead meets its bridge with three rows of stone.
				if room.key == "refuge" and id == "vara" and absi(i) + absi(j) == 4:
					continue
				place(
					kind,
					plaza.x + i * (2.28 if kind == "Paving" else 1.0),
					plaza.y + j * (1.34 if kind == "Paving" else 1.0),
					1,
					0
				)


func _shoal_position(bank: Vector3) -> Vector3:
	var at := Vector3(signf(bank.x) * .45, -.255, bank.z)
	for ferry: Node3D in _ferries.values():
		var gap := at.z - ferry.position.z
		if absf(gap) < 3.2:
			at.z = ferry.position.z + (-3.2 if gap <= 0. else 3.2)
	return at


func add_fishing_pool(id: String, bank: Vector3) -> Vector3:
	var at := _shoal_position(bank)
	var pool := MeshInstance3D.new()
	var surface := PlaneMesh.new()
	surface.size = Vector2(1.58, 1.58)
	var paint := ShaderMaterial.new()
	paint.shader = preload("res://shoal.gdshader")
	surface.material = paint
	pool.mesh = surface
	pool.position = at
	pool.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	pool.visibility_range_end = 28
	add_child(pool)
	harvest[id] = pool
	if id in ["millrace", "crossing"]:
		var window := _river_watch.fry_window(id, materials.Wood)
		window.position = Vector3(bank.x * .55, at.y, at.z - .91)
		add_child(window)
		_fry_windows[id] = window
	return at


# The landscape owns the prop. Rebuild only on a chapter change. A loaded
# save should already show its changes without replaying the first bloom.
func set_orchard_chapter(step: int) -> void:
	var coals := clampi(step, 1, 3)
	if coals != _orchard_coals:
		_orchard_coals = coals
		materials.Firebrick.set_shader_parameter("orchard_coals", float(coals))


func restore_site(stage: int, tending := 0) -> void:
	if stage == _season and tending == _tending:
		return
	var animate := _season >= 0 and stage > _season
	_season = stage
	_tending = tending
	renewal.visible = stage > 0
	if stage == 0:
		return
	if _active_land == "rook":
		renewal.mesh = preload("res://orchard_renewal.gd").model(stage, tending)
	else:
		renewal.mesh = preload("res://reef_dispensary.gd").model(stage, tending)
	if animate:
		renewal.scale = Vector3.ONE * (.05 if stage == 1 else .88)
		renewal.create_tween().tween_property(renewal, "scale", Vector3.ONE, .85).set_trans(Tween.TRANS_SINE)
