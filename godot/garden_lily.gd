extends "res://wild_carving.gd"

const LEAF := ["264630", "346444", "528449", "7aa74f", "abca6a"]
const PETALS := [
	["501633", "8d1a3b", "b91c40", "e23749", "ff9369"],
	["2c1754", "493495", "755bcd", "9286ec", "c9e6ff"],
	["922807", "b7440b", "dd7713", "f2a631", "ffe48d"]
]
const DUST := ["ff5838", "dcf9ff", "ffde51"]


func grow(stand: MeshInstance3D, n: int) -> MeshInstance3D:
	var dust := preload("res://wild_carving.gd").new("dust" + str(n))
	beam(-Y * .12, Y * 1.33, .135, LEAF[1], .076, 9)
	for i in 13:
		var d := X.rotated(Y, i * 2.4)
		_blade(Y * (.025 + i * .025), d, 1.46 - i * .052, .36 + i * .065, .29, .44, LEAF)
	for i in 7:
		_blade(Y * .61, X.rotated(Y, i * TAU / 7.), .71, .44, .25, .12, LEAF)
	var palette: Array = PETALS[n - 1]
	var count: int = [10, 6, 8][n - 1]
	for i in count * 2:
		var inner := i >= count
		var angle := TAU * (float(i) + (.5 if inner else 0.)) / count
		var d := X.rotated(Y, angle)
		var reach := (.78 if inner else 1.36) * rng.randf_range(.93, 1.06)
		var height := .72 if inner else .19
		var width := (.77 if inner else 1.) * 3.78 / count
		var arch := .23 if inner else .42
		if n == 2:
			height += .32
		elif n == 3:
			arch *= .76
		var start := Y * (1.18 if inner else 1.08)
		_blade(start, d, reach, height, width, arch, palette, n)
		if not inner and n == 1:
			for j in 5:
				var p := _vein(start, d, reach, height, arch, .69 + .055 * j)
				var edge := p + Y * .11
				beam(p, edge, .017, "fa8136", .012, 4)
				dust.crag(edge, Vector3(.057, .085, .057), ["db2b18", "fc5021", "ffac3f"], 5)
		if n == 2:
			for side in [-1., 1.]:
				var previous := start
				for j in range(1, 9):
					var t := j / 8.
					var p := _vein(start, d, reach, height, arch, t)
					p += d.cross(Y) * width * .46 * sin(t * PI) * side + Y * .065 * sin(t * PI)
					beam(previous, p, .012, "c7dcfe", .009, 4)
					previous = p
	if n == 2:
		_cocoon()
	if n == 3:
		beam(Y * 1.28, Y * 1.57, .21, "b4440c", .46, 20)
		beam(Y * 1.57, Y * 1.594, .45, "ffac24", .37, 20)
	for i in 12:
		var d := X.rotated(Y, i * TAU / 12.)
		var edge := d * (.46 if n == 3 else .25) + Y * (1.89 + .12 * sin(1.6 * i))
		var base := d * .24 + Y * 1.41
		beam(Y * 1.14, base, .034, palette[1], .027, 5)
		beam(base, edge, .027, palette[4], .018, 5)
		if n != 1:
			dust.crag(edge, Vector3(.062, .14, .062), [DUST[n - 1], palette[4]], 6)
	var velvet := StandardMaterial3D.new()
	velvet.vertex_color_use_as_albedo = true
	velvet.cull_mode = BaseMaterial3D.CULL_DISABLED
	velvet.roughness = .71
	velvet.backlight_enabled = true
	velvet.backlight = Color(.24, .31, .16)
	stand.mesh = finish()
	stand.material_override = velvet
	var pollen := MeshInstance3D.new()
	pollen.mesh = dust.finish()
	var gilding := velvet.duplicate() as StandardMaterial3D
	gilding.emission_enabled = true
	gilding.emission = Color(DUST[n - 1])
	gilding.emission_energy_multiplier = .32
	pollen.material_override = gilding
	pollen.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	pollen.visibility_range_end = stand.visibility_range_end
	stand.add_child(pollen)
	return pollen


func _vein(start: Vector3, d: Vector3, reach: float, height: float, arch: float, t: float) -> Vector3:
	return start + d * reach * t + Y * (height * t + arch * sin(t * PI))


func _blade(start: Vector3, d: Vector3, reach: float, height: float, width: float, arch: float, palette: Array, variety := 0) -> void:
	var last := PackedVector3Array()
	for i in 9:
		var t := i / 8.
		var center := _vein(start, d, reach, height, arch, t)
		var spread := .015 + .985 * pow(sin(t * PI), .73)
		if variety == 1:
			spread = .015 + .985 * pow(sin(t * PI), .37) * (.61 + .73 * t)
		elif variety == 3:
			spread *= 1. + .17 * cos(5. * PI * t)
		var row := PackedVector3Array()
		for j in 7:
			var u := (j - 3) / 3.
			var fold := .17 * absf(u) + .11 * u * u + .046 * sin(3. * j + i)
			var point := center + width * spread * (d.cross(Y) * u + Y * fold)
			if variety == 1:
				point += d * (.1 * sin(PI * absf(u)) - .19 * u * u) * t * t
				point.y += .043 * cos(6. * u) * t * t
			row.append(point)
		if i:
			for j in range(1, 7):
				var tint := clampi(int(t * 3.7) + int(j == 1 or j == 6), 0, 4)
				quad(last[j - 1], row[j - 1], row[j], last[j], palette[tint])
		last = row


func _cocoon() -> void:
	var top := Vector3(.56, 1.78, .97)
	var pivot := Vector3(.56, 1.14, .97)
	beam(top, pivot, .013, "c9e5f7", .009, 5)
	var last := PackedVector3Array()
	for i in 13:
		var t := i / 12.
		var row := PackedVector3Array()
		for j in 12:
			var p := pivot + Y * (.28 * cos(PI * t))
			row.append(p + X.rotated(Y, TAU * j / 12. + .38 * i) * .15 * sin(PI * t))
		if i:
			for j in 12:
				var shade: String = ["8c98bf", "c0dfef", "fff7ed"][(i + j) % 3]
				quad(last[j - 1], last[j], row[j], row[j - 1], shade)
		last = row
