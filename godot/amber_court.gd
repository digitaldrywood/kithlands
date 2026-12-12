extends Node3D
## Living amber lamps follow the server puzzle mask. Dormant trees still have
## an unlit prism, so a player without colour vision can read the change.
var lamps := {}


func site(region: Node, s: Dictionary) -> void:
	var x: float = s.x
	var z: float = s.z
	if s.kind == "dial":
		var bit := ["elm_key", "ash_key", "yew_key"].find(s.id)
		region.place("Seal", x, z, .72, 0, .015)
		region.place("Prism", x, z - .36, .68, 0)
		var beacon: MeshInstance3D = region.prop("Ember", x, z - .36)
		beacon.material_override = null
		beacon.position.y = 1.46
		beacon.scale = Vector3.ONE * .85
		lamps[bit] = beacon
		region.lamp(x, z, Color("e79736"), 2.2)
	else:
		for side in [-1, 1]:
			region.place("Column", x + side * 1.4, z - .6, .9, 0)
			region.place("Ember", x + side * 1.4, z - .6, .9, 0, 2.37)
		region.place("Sun", x, z, 1.2, 0, .01)
		region.lamp(x, z, Color("f8bb61"), 4)


func refresh(state: Dictionary) -> void:
	var mask := int(state.get("lights", 0))
	for bit in lamps:
		lamps[bit].visible = (mask & (1 << bit)) != 0


func garden(region: Node, room: Dictionary) -> void:
	var rng := RandomNumberGenerator.new()
	rng.seed = hash(room.id)
	var ashen: bool = room.kind == "ash"
	var x: float = room.x
	var z: float = room.z
	region.lamp(x, z, Color("e27943") if ashen else Color("ffc065"), 2.7, 3.7)
	region.place("Crown" if ashen else "Sun", x, z, 1.65, 0, .015)
	for side in [-1, 1]:
		for depth in [-1, 1]:
			var px: float = x + side * 5.2
			var pz: float = z + depth * 5.3
			region.place("Stone", px, pz, 1.32, side)
			if depth < 0:
				region.place("Fir" if ashen else "Maple", px, pz, .87, side)
			region.place("Ember", px, pz, .72, 0, 1.04)
			region.lamp(px, pz, Color("ed7333") if ashen else Color("a6eca2"), 3)
			for i in 14:
				var vx: float = px + rng.randf_range(-1.4, 1.4)
				var vz: float = pz + rng.randf_range(-1.4, 1.4)
				region.place(
					"Slate" if ashen and i % 3 == 0 else "Fern",
					vx,
					vz,
					rng.randf_range(.42, 1.0),
					rng.randf() * TAU
				)
	for i in 55:
		region.place(
			"Litter",
			x + rng.randf_range(-6, 6),
			z + rng.randf_range(-6, 6),
			1,
			rng.randf() * TAU,
			.012
		)


static func guide(hud: Node, w: float) -> void:
	if hud.info.get("court", "") and hud.foe.is_empty() and w > 855:
		var extent := minf(520, w - 558)
		var row := Rect2((w - extent) / 2, 70, extent, 24)
		var text := str(hud.info.court).split("   •   ", true, 1)
		hud._box(
			Rect2(
				row.position - Vector2(8, 4), Vector2(extent + 16, 80 if text.size() > 1 else 32)
			),
			hud.BRASS
		)
		hud._text(row, text[0], 16, hud.GOLD)
		if text.size() > 1:
			for line in hud._lines(text[1], extent, 15):
				row.position.y += 22
				hud._text(row, line, 15, hud.LIGHT)


func undercroft() -> void:
	var bed := MeshInstance3D.new()
	var slab := PlaneMesh.new()
	slab.size = Vector2(236, 180)
	var darkness := StandardMaterial3D.new()
	darkness.albedo_color = Color("060913")
	slab.material = darkness
	bed.mesh = slab
	bed.position = Vector3(288, -1.1, 0)
	add_child(bed)
