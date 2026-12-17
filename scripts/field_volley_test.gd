extends SceneTree
## Sample the equipped grip, moving arc and both animated wrists in the same
## frame. Also guard against the casting arc crossing the face across
## all career pairings. Contact checks include a low render rate.
const CAREERS := preload("field_career_data.gd")
const ACTOR := preload("res://field_actor.gd")
const FIT := preload("res://headwear.gd").FIT
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, message: String) -> void:
	if not ok:
		push_error(message)
		failed = true


func _run() -> void:
	var roster := CAREERS.roster()
	var paths := CAREERS.classes(roster)
	var builds := 0
	var archers := 0
	for hero in roster:
		for path in hero.paths:
			_swing(hero.id, paths[path])
			builds += 1
			if paths[path].starter_prop == "Longbow":
				archers += 1
	_check(builds == 38 and archers == 7, "Missing career combinations")
	quit(1 if failed else 0)


func _swing(id: String, card: Dictionary) -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.spawn({"hero_id": id, "id": "0", "x": 0., "z": 0.}, false)
	actor.set_process(false)
	actor.attire.refresh(
		[],
		card.role,
		card.title,
		{
			"starter_armor": card.get("starter_armor", card.armor_type),
			"starter_prop": card.starter_prop
		}
	)
	var relics = actor.attire.relics
	var volley = relics.volley
	var hand: MeshInstance3D = relics.hand
	var support := actor.rig.find_child("WristL", true, false) as Node3D
	var head := actor.rig.find_child("Cowl", true, false) as Node3D
	var fit: Vector3 = FIT[actor.kind]
	var closest := 99.
	var tick := 0
	var slip := 0.
	var label: String = id + " " + card.title
	var hunter: bool = card.starter_prop == "Longbow"
	_check(volley.active == hunter, label + " equipped arc")
	actor.facing_target = true
	actor.aim = Vector3.BACK * 4.
	var vertices := PackedVector3Array()
	for i in hand.mesh.get_surface_count():
		vertices.append_array(hand.mesh.surface_get_arrays(i)[Mesh.ARRAY_VERTEX])
	var releases: Array[Vector3] = []
	actor.spell_release.connect(func(at: Vector3, _tint: Color): releases.append(at))
	var tests := [60, 24, 120] if hunter else [60]
	for hz in tests:
		for frame in 22:
			actor._process(1. / hz)
		releases.clear()
		actor.attack = 1.
		var count := 0
		var draws := 0
		var checked := false
		for frame in hz:
			actor._process(1. / hz)
			# The test steps animation on demand without a normal render pass.
			for link in actor.bones._links:
				link.on_skeleton_update()
			actor.bones._apply()
			var at := head.global_transform.affine_inverse() * hand.global_transform
			if hz == 60:
				var center := Vector3.UP * fit.x
				for i in range(0, vertices.size(), 4):
					var radius := (at * vertices[i] - center).length()
					if radius < closest:
						closest = radius
						tick = frame
			if hunter and volley._arrow.visible:
				var nock: Vector3 = hand.to_global(volley._nock)
				var tip: Vector3 = volley._arrow.to_global(Vector3.LEFT * volley.LENGTH)
				var axis := (tip - nock).normalized()
				var rest: Vector3 = hand.to_global(volley.REST)
				_check(volley._arrow.global_position.distance_to(nock) < .0001, label + " loose arrow")
				_check((rest - nock).cross(axis).length() < .015, label + " missed arrow rest")
				_check(axis.dot(Vector3.BACK) > .985 and tip.z > rest.z + .15, label + " short draw")
				draws += 1
			if hunter and releases.size() == 1 and not checked:
				var tip: Vector3 = hand.to_global(volley.tip())
				_check(not volley._arrow.visible, label + " retained shaft")
				_check(tip.distance_to(releases[0]) < .0001, label + " missed handoff")
				checked = true
			if not hunter or actor.attack < .49 or actor.attack > .77:
				continue
			var point := hand.to_global(volley._nock)
			var palm := support.to_global(Vector3(-.024, -.323, .132))
			slip = maxf(slip, palm.distance_to(point))
			count += 1
			for line: Node3D in volley._strings:
				_check(
					line.to_global(Vector3.DOWN * .5).distance_to(point) < .0001,
					label + " split arc"
				)
		if hunter:
			_check(
				releases.size() == 1 and releases[0].is_finite(),
				label + " expected one release at %d Hz" % hz
			)
			_check(draws >= 3 and checked, label + " incomplete draw")
			_check(count >= 2 and slip < .0001, label + " lost palm contact")
			_check(volley._nock == volley.CENTER and not volley._wisp.visible, label + " rest")
	if hunter:
		actor.attack = .6
		actor._process(1. / 60.)
		_check(volley._arrow.is_visible_in_tree(), label + " missing before class change")
		relics.fit({"prop": "Stonecut"}, "Tank")
		_check(not volley._arrow.visible, label + " arrow on class change")
		for line: Node3D in volley._strings:
			_check(not line.visible, label + " arc on class change")
	_check(
		closest > fit.y * 1.18 and closest < 20., label + " face clearance on frame " + str(tick)
	)
	if hunter or card.title == "Fen Druid":
		print(label, " clearance ", closest, " tick ", tick, " palm drift ", slip)
	actor.free()
