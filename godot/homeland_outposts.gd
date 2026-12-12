extends RefCounted
## Outlying villages and occupation-specific way stations. Each district
## shares its homeland's streamed kit and the main settlement's render batches.

var rows: Array
var lights: Array[MeshInstance3D] = []


func chapter(story: Dictionary) -> Dictionary:
	return {
		"center": Vector2(story.x, story.z),
		"rooms": [],
		"residents": [],
		"evidence": [],
		"outposts": []
	}


func auxiliary(key: String) -> bool:
	return (
		key.get_slice("_", 0)
		in [
			"trail",
			"cut",
			"landing",
			"terrace",
			"hall",
			"door",
			"shop",
			"porch",
			"gallery",
			"steps"
		]
	)


func build(region: Node3D, id: String, land: Dictionary, buildings: Array[Vector2]) -> void:
	lights.clear()
	rows = range(-21, 22)
	if land.outposts.is_empty():
		return
	var host: Dictionary = land.outposts[0]
	rows.append_array(range(-35, -21) if host.z < 0 else range(22, 36))
	region.residents.populate(id, [host], [])
	for room in land.rooms:
		if (
			room.key == "terrace_0"
			or (id in ["sol", "alden", "kest"] and room.key.begins_with("terrace_"))
		):
			region.neighborhood(id, room, land.rooms, buildings)
	for site in land.outposts:
		var p := Vector2(site.x, site.z)
		var n := int(site.index)
		var focus := p + (Vector2(-1.61, -1.4) if n == 0 else Vector2(0, -1.51))
		var size := clampf(2.34 / region.library[site.fixture].get_aabb().size.y, .57, 1.31)
		region.place(site.fixture, focus.x, focus.y, size, -.24)
		region.place("Tide" if id in ["oren", "fenn", "sol"] else "Sun", p.x, p.y, .64, 0, .009)
		region.lamp(focus.x, focus.y, Color(region.BIOMES[id][2]), 2.62, 1.67)
		_dress(region, id, p, n)
		var light: MeshInstance3D = region.prop(
			"Ember" if id in ["rook", "kest", "alden"] else "Spirit", p.x + 1.44, p.y - .45
		)
		light.scale = Vector3.ONE * .73
		light.visible = false
		lights.append(light)


func refresh(state: Dictionary) -> void:
	for i in lights.size():
		lights[i].visible = (
			state.get("complete", false)
			if i == 0
			else bool(int(state.get("lit", 0)) & (1 << (i - 1)))
		)


func _dress(r: Node3D, id: String, p: Vector2, n: int) -> void:
	var x := p.x
	var z := p.y
	match id:
		"alden":
			r.place("Capstan", x + 3.8, z - 2.9, .87, .45)
			for i in 6:
				r.place("Wheat", x - 3.1 - i % 2 * .58, z - 2.5 + (i / 2) * .64, 1.16, i * .45)
			r.place("Bushel", x - 2., z + .72, .91, -.32)
		"rook":
			for i in 7:
				var d := Vector2.from_angle(PI + i * PI / 6.)
				r.place("Basalt", x + 3.48 * d.x, z + 3.12 * d.y, .44 + absf(d.y) * .44, i * .83)
				r.place("Embers", x + 2.54 * d.x, z + 2.4 * d.y, 1., i)
		"mira":
			r.place("RainChimes", x + 3, z - 3, .91, -.45)
			for i in 20:
				var d := Vector2.from_angle(i * TAU / 20.) * (3.18 + sin(i * 1.2) * .52)
				r.place(
					"Daisy" if (i + n) % 3 == 0 else "Foxglove",
					x + d.x,
					z + d.y,
					.67 + .27 * absf(d.x),
					i * .34
				)
		"brin":
			for i in [-1, 1]:
				r.place("Slate", x + 3.32 * i, z - 2.94, 1.19, i * .7)
				r.place("Azurite", x + 3.03 * i, z - 1.68, 1.22, i * .48)
			r.place("Cache", x + 2.76, z + .69, .92, -.46)
		"kest":
			r.place("Roost", x + 3.76, z - 2., 1, .37)
			r.place("Fence", x - 3.15, z - 2.86, .94, .24)
			r.place("Banner", x - 2.42, z - 2., .85, -.61)
		"fenn":
			for i in 11:
				var d := Vector2.from_angle(i * .34 - PI - .2)
				r.place(
					"Coral" if i % 3 == 0 else "Fan",
					x + d.x * 3.8,
					z + d.y * 3.37,
					.87 + .38 * sin(i),
					.67 * i
				)
				r.place("Starfish", x + d.x * 2.77, z + d.y * 2.25, 1., i)
			r.place("Scallop", x + 2.73, z + 1.12, .92, .71)
		"vara":
			for i in [-1, 1]:
				r.place("Column", x + i * 2.67, z - 2.88, .95, 0)
				r.place("Frost", x + i * 3.32, z - 1.59, 1.06, .72 * i)
				r.place("Prism", x + i * 2.67, z - 2.88, .46, 0, 3.61)
		"oren":
			for i in 5:
				var d := Vector2.from_angle(PI + i * .785)
				r.place("Glowcaps", x + d.x * 3.9, z + d.y * 3.4, .72 + .22 * sin(i + n), .73 * i)
				r.place("Reeds", x + d.x * 2.82, z + d.y * 2.44, .79, .4 * i)
		"sol":
			for i in [-1, 1]:
				r.place("Column", x + i * 3.2, z - 3., 1., 0)
				r.place("Votive", x + i * 3.2, z - 1.7, .76, .23 * i)
				r.place("Candles", x + i * 2.4, z - .94, .74, i)
