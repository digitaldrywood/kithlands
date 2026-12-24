extends Node3D
## The manifest, hoists and returned boats share the buried stone kit. The
## server supplies every moving target and resets the clutch if a hero slips.
const SIGNS := {"clinic": "LockRemedy", "foundry": "LockHoist", "records": "LockLedger"}
const SEA := Color("5adff5")
const LANTERN := Color("ffc16a")
var sites: Array[Dictionary] = []
var center: Vector3
var berth: Vector3
var vessel: MeshInstance3D
var wheel: MeshInstance3D
var buoy: MeshInstance3D
var beacon: MeshInstance3D
var boats: Array[MeshInstance3D] = []
var pedals: Array[MeshInstance3D] = []
var flames: Array[MeshInstance3D] = []
var goal := Vector3.ZERO
var destination := Vector3.ZERO
var active := false


static func staff(residents: Node, site: Dictionary) -> void:
	match site.id:
		"amber_lock_dock":
			residents.townsfolk("Warden", Vector3(site.x - .41, 0, site.z - 1.57), site.id)
			residents.locals.back().portrait_site = "amber_lock_lift"
		"amber_lock_records":
			residents.townsfolk("Clerk", Vector3(site.x + .47, 0, site.z - 1.73), site.id)


func furnish(region: Node) -> void:
	if sites.is_empty():
		return
	var x: float
	var z: float
	for site in sites:
		x = site.x
		z = site.z
		var key: String = site.id.trim_prefix("amber_lock_")
		match key:
			"lift", "exit":
				region.place("LockGate", x, z - .51, 1, 0)
				region.place("Treadle", x, z, 1.14, 0)
				region.place("Spirit", x, z - .26, .8, 0, 2.21)
			"dock":
				center = Vector3(x, 0, z)
				region.place("Manifest", x, z - .67, 1, 0)
				staff(region.residents, site)
				for n in 3:
					var boat: MeshInstance3D = region.prop("Lifeboat", x + 5.57, z + (n - 1) * 3.87)
					boat.hide()
					boats.append(boat)
				for end in [-1, 1]:
					region.place("Bushel", x - 4.61, z + end * 3.03, 1, .28)
					region.place("Cache", x - 5.38, z + end * 3.82, .89, .51)
			"foundry":
				region.place("Anvil", x, z - 1.24, 1.13, 0)
				wheel = region.prop("LockWheel", x, z - .73)
				wheel.position.y = 1.24
				for n in 2:
					pedals.append(region.prop("Treadle", x, z))
					flames.append(region.prop("Spirit", x, z))
					flames.back().material_override = null
			"clinic":
				berth = Vector3(x, 0, z)
				vessel = region.prop("Lifeboat", x, z)
				buoy = region.prop("Spirit", x, z)
				buoy.material_override = null
				buoy.scale = Vector3.ONE * .34
				for side in [-1, 1]:
					region.place("Elixirs", x + 1.65 * side, z - 2.7, 1, 0)
					region.place("Kettle", x + 3.06 * side, z - 2.3, 1, 0)
			"records":
				region.place("Manifest", x, z - .56, 1, .23)
				staff(region.residents, site)
				for side in [-1, 1]:
					region.place("Cache", x + side * 2.55, z - 1.91, .8, .53)
					region.place("Manifest", x + side * 3.21, z - 2.81, .92, side * .6)
			"steward":
				region.place("LockGate", x, z - 1.16, 1.35, 0)
				region.place("LockWheel", x, z - .84, .91, 0, 1.61)
				region.place("Treadle", x, z, .94, 0)
			_:
				region.place("Bell", x, z - .64, .84, 0)
		region.lamp(x, z + .36, SEA if key in ["clinic", "lift", "exit"] else LANTERN, 3.4, 2.74)
		if key not in ["lift", "exit", "dock"]:
			var sign_mesh: String = SIGNS.get(key.trim_suffix("_cross"), "LockWheel")
			for side in [-1, 1]:
				region.place("LockGate", x + side * 3.82, z - 6.04, 1, 0)
				region.place(sign_mesh, x + side * 3.82, z - 5.77, .82, 0, 1.39)
				region.place("Cache", x + side * 4.51, z - 4.74, .72, side * .27)
	beacon = region.prop("Ember", center.x, center.z)
	beacon.material_override = null
	beacon.scale = Vector3.ONE * .48
	destination = berth
	vessel.rotation.y = atan2(center.x - berth.x, center.z - berth.z)
	_sleep()


func _sleep() -> void:
	active = false
	set_process(false)
	for item in boats + pedals + flames + [beacon, vessel, buoy]:
		item.hide()


func refresh(state: Dictionary) -> void:
	if not vessel:
		return
	var run: Dictionary = state.get("flotilla", {})
	if not run:
		if active:
			_sleep()
		return
	active = true
	set_process(true)
	for i in boats.size():
		boats[i].visible = i < run.arrived
	var tow: bool = run.phase == "tow"
	vessel.visible = tow or run.site.ends_with("_clinic")
	buoy.visible = tow
	destination = Vector3(run.barge.x, 0, run.barge.z) if tow else berth
	if vessel.position.distance_to(destination) > 2:
		vessel.position = destination
	var latches: Array = run.get("latches", [])
	var travel: float = run.get("pressure", 0)
	wheel.rotation.z = -TAU * travel
	for j in pedals.size():
		var deployed := latches.size() > j
		pedals[j].visible = deployed
		flames[j].visible = deployed
		if deployed:
			var plate: Dictionary = latches[j]
			pedals[j].position = Vector3(plate.x, 0, plate.z)
			flames[j].position = pedals[j].position + Vector3.UP * (.18 + 1.67 * travel)
			flames[j].scale = Vector3.ONE * (.24 + .11 * travel)
	for site in sites:
		if site.id == run.site:
			goal = Vector3(site.x, 2.41, site.z - .37)
			beacon.visible = not state.combat and not tow and run.phase != "winch"
			break


func _process(delta: float) -> void:
	var t := Time.get_ticks_msec() * .001
	beacon.position = goal + Vector3.UP * sin(t * 2.77) * .144
	if vessel.visible:
		vessel.position = vessel.position.move_toward(destination, delta * 5.89)
		vessel.rotation.z = .026 * sin(t * 1.83)
		buoy.position = vessel.position + Vector3.UP * (2.17 + .097 * sin(t * 2.1))
