extends SceneTree

const Region := preload("res://region.gd")
var failed := false
var world: Dictionary
var sites := {}
var eager_contacts := {}


class Probe extends Region:
	var builds := 0
	var rooms := 0
	var gates: Array[Vector3] = []
	var home_caches: Array[Vector2] = []

	func flush() -> void:
		for key in batches:
			if key[0] == "Cache" and _building_land:
				for pose: Transform3D in batches[key]:
					home_caches.append(Vector2(pose.origin.x, pose.origin.z))
			if key[0] == "LockGate":
				for pose: Transform3D in batches[key]:
					gates.append(pose.origin)
		super.flush()

	func dungeon(pieces: Array) -> void:
		builds += 1
		rooms = pieces.size()
		super.dungeon(pieces)


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, reason: String) -> void:
	if not ok:
		push_error(reason)
		failed = true


func _open(lazy: bool) -> Probe:
	var sky := preload("res://atmosphere.gd").new()
	var camera := Camera3D.new()
	var region := Probe.new()
	root.add_child(sky)
	sky.add_child(camera)
	sky.add_child(region)
	sky.setup(region, camera, true)
	if lazy:
		region.defer_vault = true
	region.setup(world, sky)
	if lazy:
		for key in region._pending_batches:
			for pose: Transform3D in region._pending_batches[key]:
				_check(pose.origin.x >= -Region.VALE_APPROACH, "Delayed starter object " + str(key))
		_check(region.builds == 0 and region.cavern_bounds.is_empty(), "Built vault on startup")
	region.residents.configure(world)
	if lazy:
		_check(region.residents.locals.is_empty(), "Built Vale residents before departure")
		_check(region.residents.circles.has("fenn"), "Deferred homeland metadata")
	return region


func _check_contacts(region: Probe) -> void:
	if RenderingServer.get_current_rendering_method() != "gl_compatibility":
		return
	for kind in ["FloodSetts", "ResinSetts"]:
		var material: ShaderMaterial = region.materials.get(kind)
		var map: Texture2D = material.get_shader_parameter("canopy_or_bed") if material else null
		var bed := map.get_image() if map else null
		if not bed or bed.is_empty():
			_check(false, "Missing contact map for " + kind)
		elif not region.defer_vault:
			eager_contacts[kind] = bed.get_data()
			print(kind, " reference bytes ", eager_contacts[kind].size())
		else:
			_check(eager_contacts.get(kind) == bed.get_data(), "Deferred floor contacts changed for " + kind)


func _ready_once(region: Probe) -> void:
	_check_contacts(region)
	var hosts := {}
	var workers := 0
	var instructors := 0
	for actor in region.residents.locals:
		if actor.get("talk_site", "") in Region.PEOPLE:
			var site: String = actor.talk_site
			_check(not hosts.has(site) and actor.role == Region.PEOPLE[site], "Incorrect Vale host at " + site)
			hosts[site] = actor.rig
		if actor.origin == "vale":
			workers += 1
		if actor.get("duty") == "vale":
			instructors += 1
	_check(hosts.size() == Region.PEOPLE.size() and workers == 2 and instructors == 1, "Missing or repeated Vale residents")
	_check(region.builds == 1 and region.rooms == world.vault.size(), "Missing or repeated dungeon build")
	_check(region.cavern_bounds.size() == 3 and region.batches.is_empty(), "Missing caverns or unflushed geometry")
	var lift: Dictionary = sites.amber_lock_lift
	_check(region.gates.any(func(p): return Vector2(p.x - lift.x, p.z - lift.z).length() < 2.), "Missing exterior lift")
	_check(region.door_lights.size() == 2 and region.orchard.fleet.boats.size() == 3, "Missing bells or lifeboats")


func _state(at: Dictionary) -> Dictionary:
	return {"leader": 1, "party": [sites.vault_exit, at], "combat": false, "rung_bells": ["dawn"]}


func _camp_return() -> void:
	var region := _open(true)
	var home: Vector2 = region.prologues.sol.center
	var camp := Vector3(sites.camp.x, 0., sites.camp.z)
	var first_ground: Node3D
	var first_host: Node3D
	for visit in 2:
		region.refresh(_state({"x": home.x, "z": home.y}))
		region.follow(Vector3(home.x, 0., home.y))
		_check(region._active_land == "sol" and region.builds == visit, "Unexpected vault build in Sol’s homeland")
		region.refresh(_state(sites.camp))
		_check(region.builds == 1 and region._pending_batches.is_empty(), "Camp snapshot left the Vale pending")
		region.follow(camp)
		_ready_once(region)
		_check(region._active_land.is_empty() and region._vale_scenery.is_empty(), "Incomplete camp crossing")
		if visit == 0:
			first_ground = region._vale_ground
			for actor in region.residents.locals:
				if actor.get("talk_site", "") in Region.PEOPLE:
					first_host = actor.rig
					break
			_check(is_instance_valid(first_ground) and is_instance_valid(first_host), "Missing camp scenery or host")
		else:
			_check(region._vale_ground == first_ground, "Rebuilt the Vale ground on return")
			_check(region.residents.locals.any(func(actor): return actor.rig == first_host), "Replaced the camp host on return")
	region.get_parent().free()


func _reef_exit() -> void:
	var region := _open(true)
	var climate := preload("res://field_climate.gd").new()
	region.get_parent().add_child(climate)
	climate.environment = region._sky
	climate.add_child(climate.daylight)
	climate.add_child(climate.ground_weather)
	var report := {"minute": 720, "weather": "Fair", "look": "sun"}
	var reef: Vector2 = region.prologues.fenn.center
	var start := Vector3(reef.x, 0., reef.y)
	region.refresh(_state({"x": reef.x, "z": reef.y}))
	climate.update(start, "fenn", true, false, report)
	region.follow(start)
	_check(region.builds == 0 and region.materials.Rock.get_shader_parameter("reef_weight") == 1., "Missing active reef")
	var at := Vector3(sites.vault_exit.x, 0., sites.vault_exit.z)
	region.refresh(_state(sites.vault_exit))
	climate.update(at, "", true, false, report)
	region.follow(at)
	_ready_once(region)
	for key in ["ResinSetts", "FloodSetts", "ResinTrim", "FloodTrim"]:
		_check(region.materials[key].get_shader_parameter("reef_weight") == 0., "Reef lighting leaked onto " + key)
	region.get_parent().free()


func _run() -> void:
	var args := OS.get_cmdline_user_args()
	if args.is_empty():
		push_error("Pass a disposable field init frame after --")
		quit(1)
		return
	world = JSON.parse_string(FileAccess.get_file_as_string(args[0])).world
	for site in world.sites:
		sites[site.id] = site
	var eager := _open(false)
	_ready_once(eager)
	var complete := eager.find_children("*", "", true, false).size()
	eager.get_parent().free()

	var region := _open(true)
	var initial := region.find_children("*", "", true, false).size()
	_check(initial < complete, "No scene nodes deferred")
	print("Initial region nodes ", initial, " vs ", complete, " with the dungeon")
	var homelands := 0
	for area in world.areas:
		if area.id.ends_with("_refuge") and area.has("story"):
			region.refresh(_state(area))
			homelands += 1
	_check(homelands == 9 and region.builds == 0, "Starter refresh did not defer all nine homelands")
	var edge := -Region.VALE_APPROACH
	region.follow(Vector3(edge - 1., 0., 0.))
	_check(region.builds == 0, "Camera triggered vault before the Vale approach")
	var refuge: Vector2 = region.prologues.alden.center
	region.follow(Vector3(refuge.x, 0., refuge.y))
	for actor in region.residents.locals:
		_check(actor.origin == "alden", "Vale resident present at homeland start")
	_check(region._active_land == "alden" and region.builds == 0, "Alden loaded dungeon geometry")
	for id in ["shift_locker", "shift_oven"]:
		var cache := Vector2(sites[id].x, sites[id].z)
		_check(region.home_caches.any(func(at): return cache.is_equal_approx(at)), "Missing starter cache " + id)
	region.follow(Vector3(edge, 0., 0.))
	_ready_once(region)
	region.refresh(_state(sites.amber_lock_lift))
	region.follow(Vector3(refuge.x, 0., refuge.y))
	region.refresh(_state(sites.vault_exit))
	region.follow(Vector3(sites.vault_exit.x, 0., sites.vault_exit.z))
	_ready_once(region)
	region.get_parent().free()
	_camp_return()

	if RenderingServer.get_current_rendering_method() == "gl_compatibility":
		_reef_exit()

	for id in ["amber_lock_lift", "vault_return", "amber_return", "amber_lock_dock"]:
		region = _open(true)
		var at: Dictionary = sites[id]
		var frame := _state(at)
		if id == "amber_return":
			frame.court = "hound"
			frame.combat = true
			var arena := Vector3(at.x, 0., at.z)
			var bounds := region.footing.cast_bounds(arena)
			_check(bounds == Vector4(343., -51., 357., -37.), "Cold Hound cast did not respect walls")
		if id == "amber_lock_dock":
			frame.flotilla = {"phase": "tow", "site": id, "arrived": 1, "barge": at}
		region.refresh(frame)
		_ready_once(region)
		_check(region.door_lights.dawn.visible and not region.door_lights.dusk.visible, "Lost initial bell state")
		if id == "amber_return":
			_check(region.footing.cast_bounds(region.orchard.den) == Vector4(343., -51., 357., -37.), "Lost Hound cast bounds")
			_check(is_instance_valid(region.orchard.roots), "Lost the den on direct entry")
		if id == "amber_lock_dock":
			var fleet = region.orchard.fleet
			_check(fleet.active and fleet.vessel.visible and fleet.boats[0].visible and not fleet.boats[1].visible, "Lost initial tow")
		region.follow(Vector3(at.x, 0., at.z))
		region.refresh(frame)
		_ready_once(region)
		region.get_parent().free()
	if not failed:
		print("Verified eager setup, nine deferred homelands, Vale approach, Sol camp visits, reentry, exterior lift and three direct dungeon saves")
	quit(int(failed))
