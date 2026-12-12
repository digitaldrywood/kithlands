extends RefCounted
## Secondary equipment, composed in the local space of each animated joint.
## Part colors are authored in sRGB. The field shader treats UV.x as the finish.
const UP := Vector3.UP
const X := Vector3.RIGHT
const Z := Vector3.BACK
const STEEL := Color("889dad")
const DARK := Color("202633")
const HIDE := Color("583521")
const LINEN := Color("e7d7af")
const FABRIC := {"Cloth": "9c8a71", "Leather": "69412c", "Mail": "50616b", "Plate": "6f7a80"}
# Forward depth at the collar of each imported coat. The clasp shank reaches
# into the garment, while the visible bead and frame sit on the surface.
const CHEST := {"Cloth": .207, "Leather": .170, "Mail": .179, "Plate": .206}
# Dye, edge metal and vitreous inlay. Item rarity colors belong to the UI.
const LIVERIES := {
	"Weirguard": ["2b4651", "b48b53", "74949a"],
	"Ashwing": ["652f2d", "bd7845", "bd5331"],
	"Moondrop": ["375752", "bfb793", "8ab5ab"],
	"Pinewatch": ["344331", "9d7a4a", "899456"],
	"Tideglass": ["245253", "bc936b", "56a49e"],
	"Crag": ["403c3a", "b27b4c", "9a6644"],
	"Frostpine": ["354559", "9badb3", "7094b3"]
}
var tool := SurfaceTool.new()
var trim: Color
var stone: Color
var dye: Color
var shell: Color
var metallic: float
var quality: int
var tier: int
var enhanced: int
var woven: bool
var plated: bool
var surface_type: int
var enchanted: bool
var socketed: bool
var family: String
var rank: int


static func palette(item: Dictionary, fallback: Color) -> Array[Color]:
	var swatch: Array = LIVERIES.get(item.get("set_name", ""), [])
	if swatch.is_empty():
		return [fallback, Color("a28a66"), Color("647a7d")]
	return [Color(swatch[0]), Color(swatch[1]), Color(swatch[2])]


# A first-rank item has a plain mount. Later ranks earn folded filigree.
static func level_tier(item: Dictionary) -> int:
	var level := int(item.get("level", 1))
	return 2 if level >= 8 else 1 if level >= 4 else 0


func build(section: String, item: Dictionary, rarity: int, tint: Color, accent: Color) -> ArrayMesh:
	tool.begin(Mesh.PRIMITIVE_TRIANGLES)
	quality = rarity
	tier = level_tier(item)
	var material: String = item.get("armor_type", "")
	shell = Color(FABRIC.get(material, "4a5160"))
	plated = material == "Plate"
	surface_type = ["", "Cloth", "Leather", "Mail", "Plate"].find(material)
	woven = material == "Cloth"
	metallic = .22 if plated or material == "Mail" else 0.0
	enhanced = int(item.get("upgrade", 0))
	family = item.get("set_name", "")
	var swatch := palette(item, accent)
	rank = mini(4, tier + mini(2, quality) + int(enhanced >= 2))
	dye = swatch[0]
	trim = Color("776451").lerp(swatch[1], minf(1., rarity * .27 + tier * .15))
	stone = swatch[2].lerp(tint, .13)
	shell = shell.lerp(dye, (.21 if metallic else .37) + rank * .043)
	socketed = not str(item.get("gem", "")).is_empty()
	enchanted = not str(item.get("enchant", "")).is_empty()
	match section:
		"head":
			_coronet(item.role)
		"shoulders":
			_shoulder()
		"cloak":
			_cloak()
		"neck":
			_necklace()
		"hands":
			_glove()
		"ring_1", "ring_2":
			_ring()
		"waist":
			_sash()
		"legs":
			_cuisse()
		"apron":
			_panels()
		"feet":
			_greave()
		"slipper":
			_shoe()
		"tail":
			_fin(false)
		"fluke":
			_fin(true)
		"off_hand":
			match item.get("form", item.role):
				"Longbow":
					_plumes()
				"Craghammer", "Icebrand", "Nightfall":
					_disc(item.form)
				"Tideflask", "Briarhook":
					_lantern(item.form == "Briarhook")
				"Tank", "Stonecut":
					_shield()
				"Healer", "Linden":
					_grimoire()
				_:
					_focus()
		"main_hand":
			_relic(item.get("form", ""))
		"body":
			_coat(material)
		"charm":
			for j in tier:
				var p := Vector3(0, -.072 - j * .029, .014)
				_wand(p + UP * .026, p, .007, trim)
				_gem(p, X * .016, UP * .026, Z * .011, stone)
			_emblem(Vector3(0, -.04, .06), .023)
		"wrists":
			for j in tier:
				var p := Vector3(.069, -.093 - j * .078, .117 + j * .018)
				_gem(p, X * .018, Vector3(.021, -.061, .019), Z * .014, trim)
			_emblem(Vector3(.08, -.144, .123), .024)
	tool.index()
	return tool.commit()


func _triangle(a: Vector3, b: Vector3, c: Vector3, t: Color, finish: float) -> void:
	var normal: Vector3 = (b - a).cross(c - a).normalized()
	if normal.is_zero_approx():
		return
	tool.set_normal(normal)
	tool.set_color(t.srgb_to_linear())
	tool.set_uv(Vector2(finish, a.y * 6.))
	# Reserve the cloak UVs for embroidery and the remaining UVs for
	# the physical surface and polishing grade in field_attire.
	var facing := surface_type if t != trim and finish < .50 else 0
	tool.set_uv2(Vector2(facing, rank))
	tool.add_vertex(a)
	tool.add_vertex(b)
	tool.add_vertex(c)


func _quad(a: Vector3, b: Vector3, c: Vector3, d: Vector3, t: Color, finish := 0.) -> void:
	_triangle(a, b, c, t, finish)
	_triangle(c, d, a, t, finish)


# A section is an ellipse with independent cross axes. Shape lofts are also
# used for the slabs of the codex and the curved faces of the gorget.
func _section(p: Vector3, u: Vector3, v: Vector3) -> PackedVector3Array:
	var ring_points := PackedVector3Array()
	for i in 18:
		var a := TAU * i / 18.
		ring_points.append(p + sin(a) * u + cos(a) * v)
	return ring_points


func _join(a: PackedVector3Array, b: PackedVector3Array, t: Color, finish := 0.) -> void:
	for j in a.size():
		_quad(a[j - 1], a[j], b[j], b[j - 1], t, finish)


func _wand(a: Vector3, b: Vector3, r: float, t: Color, finish := .22, tip := -1.) -> void:
	var axis := (b - a).normalized()
	var u := axis.cross(Z if absf(axis.z) < .9 else UP).normalized()
	var v := axis.cross(u)
	var end := r if tip < 0. else tip
	for j in 7:
		var x := u * cos(TAU * j / 7.) + v * sin(TAU * j / 7.)
		var y := u * cos(TAU * (j + 1) / 7.) + v * sin(TAU * (j + 1) / 7.)
		_quad(a + x * r, a + y * r, b + y * end, b + x * end, t, finish)
		_triangle(b, b + x * end, b + y * end, t, finish)


func _gem(p: Vector3, rx: Vector3, ry: Vector3, axis: Vector3, t: Color, finish := .22) -> void:
	var last := p + rx
	for i in range(1, 9):
		var a := TAU * i / 8.
		var now := p + cos(a) * rx + sin(a) * ry
		_triangle(last, now, p + axis, t if i % 2 else t.lightened(.14), finish)
		_triangle(now, last, p - axis, t.darkened(.25), finish)
		last = now


# Unadorned gear uses a peened fastener, then a bezel, a shaped setting,
# individual upgrade rivets and an inset gem only when one is actually fitted.
func _emblem(p: Vector3, r: float) -> void:
	var width := r * (.56 if rank == 0 else .78 if rank == 1 else .91)
	if socketed:
		width = r
	var axial := Z * r
	_wand(p - axial * .68, p + axial * .04, width, trim, .21, width * .84)
	if rank == 0 and not socketed and not enhanced:
		_gem(p + axial * .02, X * width * .68, UP * width * .68, axial * .18, DARK, .2)
		return
	var enamel := stone if socketed else dye
	var shine := 1.17 if enchanted else .48 if socketed else .17
	_gem(p + axial * .06, X * width * .68, UP * width * .76, axial * .43, enamel, shine)
	var petals := 2 + tier
	if rank >= 2:
		for sign_x: float in [-1., 1.]:
			for i in petals:
				var a := -.53 + i * 1.06 / float(petals - 1)
				var d := Vector3(cos(a) * sign_x, sin(a), 0)
				var axis := Vector3(-d.y, d.x, 0)
				var reach := .60 if family in ["Pinewatch", "Ashwing", "Frostpine"] else .37
				_gem(p + d * width, d * width * reach, axis * width * .18, axial * .22, trim)
	for j in enhanced:
		var pin := p + UP * width * .78 + X * (j - (enhanced - 1) * .5) * width * .5
		_wand(pin - axial * .21, pin + axial * .24, width * .135, LINEN, .26)


func _coat(material: String) -> void:
	var z: float = CHEST.get(material, .18)
	# A short curved yoke cut for the existing collar and the two clasps.
	var span := .032 + .004 * rank
	for side: float in [-1., 1.]:
		var previous := PackedVector3Array()
		for j in 8:
			var f := j / 7.
			var y := 1.498 - f * (.146 + tier * .019)
			var x := .154 - f * .041
			var edge := span * (.58 + .42 * sin(f * 2.54))
			var face := z - .025 * (1.0 - f) + .01 * sin(f * PI)
			var p := Vector3(x * side, y, face)
			var row := PackedVector3Array(
				[
					p + Vector3(-edge * side, 0, .011),
					p + Z * .013,
					p + Vector3(edge * side, 0, -.012)
				]
			)
			if j:
				for k in 2:
					var tone := shell if metallic else dye
					_quad(previous[k], previous[k + 1], row[k + 1], row[k], tone, metallic)
				_wand(previous[2], row[2], .004, trim if rank else HIDE)
				if rank >= 2:
					_wand(previous[0], row[0], .003, trim)
			previous = row
		_wand(previous[0], previous[2], .005, trim if rank else DARK)
	_emblem(Vector3(-.132, 1.407, z + .009), .035)
	if woven:
		# Loose folded stole ends, carried from the outside of the collar.
		for side: float in [-1., 1.]:
			for j in 4 + tier:
				var a := Vector3(side * (.117 - j * .008), 1.36 - .035 * j, .217 - .004 * j)
				var b := a + Vector3(-side * .008, -.035, -.004)
				if j == 0:
					a.z -= .011
				var w := X * (.028 + .003 * rank)
				_quad(a - w, a + w, b + w, b - w, trim if j == 3 + tier else dye)
	elif plated or metallic:
		# Fit articulated lames to the lower torso without covering the center mail.
		for j in range(1 + tier + int(plated)):
			var bottom := 1.087 + .037 * j
			var depth := (.19 if plated else .152) + j * .013
			var width := .186 + .008 * j
			var low := _section(UP * bottom, X * width, Z * depth)
			var lip := _section(UP * (bottom + .008), X * (width + .004), Z * (depth + .004))
			var upper := _section(UP * (bottom + .041), X * (width + .006), Z * (depth + .008))
			_join(low, lip, trim, .22)
			_join(lip, upper, shell, metallic)
	else:
		# Double leather waist cinch with punched eyelets.
		for j in range(1 + int(rank > 0)):
			var p := UP * (1.105 + j * .046)
			_join(_section(p, X * .194, Z * .17), _section(p + UP * .038, X * .198, Z * .185), HIDE)
			for i in range(-2, 3):
				var a := i * .24
				var pin := p + Vector3(.196 * sin(a), .018, .178 * cos(a))
				_wand(pin - Z * .006, pin + Z * .006, .006, trim)


func _coronet(role: String) -> void:
	var helm := role == "Tank"
	var cap := role == "DPS" and metallic == 0. and not woven
	var hood := (role == "DPS" and not cap) or (role == "Healer" and not woven)
	var band := _section(Vector3.ZERO, X * .14, Z * .151)
	var rim := _section(UP * .054, X * .145, Z * .159)
	for i in band.size():
		var a := TAU * i / band.size()
		band[i].y += .023 * absf(sin(a))
		rim[i].y += (.071 if plated else .038) * pow(maxf(cos(a), 0.), 6.)
	_join(band, rim, shell, metallic)
	if helm or cap or hood:
		var crown := rim
		var face := shell if helm else dye.darkened(.1)
		for j in range(1, 7):
			var t := j / 6.
			var u := cos(t * 1.568)
			var height := .125 if helm else .111 if cap else .162
			var top := _section(
				Vector3(0, .055 + height * sin(t * 1.568), -.025 * t), X * .153 * u, Z * .165 * u
			)
			_join(crown, top, face, metallic)
			if helm:
				_wand(crown[0], top[0], .009, trim)
			crown = top
	if cap:
		for j in range(-4, 4):
			var p := posmod(j, 18)
			var q := posmod(j + 1, 18)
			var a := band[p] * 1.28 + UP * .009
			var b := band[q] * 1.28 + UP * .009
			_quad(band[p], a, b, band[q], shell)
			_wand(a, b, .004, trim)
	if hood:
		for i in range(3, 15):
			var a := band[i]
			var b := band[i + 1]
			var left := a * 1.37 - UP * .219
			var right := b * 1.37 - UP * .219
			_quad(a, left, right, b, dye.darkened(.11))
			_wand(left, right, .006, trim)

	for i in rim.size():
		_wand(band[i - 1], band[i], .006, trim)
		_wand(rim[i - 1], rim[i], .005, trim)
	for s: float in [-1., 1.]:
		var root := Vector3(.122 * s, .027, .08)
		if helm:
			var plate := _section(root, Z * .056, X * .02)
			_join(_section(root - UP * .098, Z * .023, X * .012), plate, shell, .24)
		# Comb, folded leaves or fan sewn into the temple seam.
		if not rank or (cap and s < 0.):
			continue
		if family in ["Weirguard", "Crag"]:
			for j in range(rank):
				var ear := Vector3(s * (.136 + .002 * j), .041 + j * .013, .062 - j * .042)
				var sweep := Vector3(s * .018, .071 + j * .015, -.054)
				_gem(ear + sweep * .43, Z * .038, sweep * .60, X * .012, trim if j == 0 else shell)
		else:
			for j in range(1 + rank):
				var up := Vector3(.031 * s, .059 + .019 * j, -.027 * j)
				if family == "Moondrop":
					up = Vector3(.055 * s, .104 + .028 * sin(j * .91), -.022 * j)
				elif family == "Frostpine":
					up.y *= 1.39
				elif family == "Tideglass":
					up.z -= .068
				var base := root - Z * j * .023
				var tint := trim if j % 2 else dye.lightened(.08)
				_gem(base + up * .46, Vector3(.019 * s, 0, .008), up * .56, Z * .018, tint, .2)
	if plated and rank >= 2:
		# Ridged metal comb tracking the sagittal arc of the helm.
		for j in range(1, 12):
			var a := (j - 1) * PI / 12.
			var b := j * PI / 12.
			var low := Vector3(0, .06 + .124 * sin(a), .153 * cos(a) - .023)
			var high := Vector3(0, .06 + .124 * sin(b), .153 * cos(b) - .023)
			var peak := .044 + tier * .023
			for side in [-1., 1.]:
				var edge := X * .033 * float(side)
				_quad(
					low + edge,
					high + edge,
					high + UP * peak * sin(b),
					low + UP * peak * sin(a),
					trim,
					.27
				)
	_emblem(Vector3(0, .047, .156), .026)


func _shoulder() -> void:
	# Fitted upper arms replace the baked pauldrons completely.
	var cuff := Vector3(.055, -.32, -.012)
	var band := Vector3(.049, -.204, -.011)
	var radius_cuff := (.112 + .008 * rank) if woven else .089
	var hem := _section(cuff, X * radius_cuff, Z * radius_cuff)
	var elbow := _section(band, X * .093, Z * .095)
	_join(hem, elbow, shell if woven else DARK)
	_join(elbow, _section(UP * .034, X * .112, Z * .115), shell if woven else DARK)
	_join(hem, _section(cuff + UP * .017, X * radius_cuff, Z * radius_cuff), trim, .21)
	var radius := .177 if plated else .151 if metallic else .126 if woven else .137
	radius += rank * (.011 if metallic else .008)
	var count := (2 if metallic else 1) + mini(tier, 2) + int(quality >= 2 and not woven)
	var edge_size := .008 if rank < 2 else .014
	for j in count:
		var root := Vector3(.047 + j * .009, -.009 - j * .046, 0)
		var w := radius - j * .011
		var cut := _section(root, X * w, Z * w)
		var lip := _section(root + UP * edge_size, X * (w + .002), Z * (w + .002))
		var crown := _section(root + UP * .068, X * w * .83, Z * w * .83)
		for k in cut.size():
			var a := k * TAU / cut.size()
			var hemline := 0.
			if family in ["Tideglass", "Weirguard", "Moondrop"]:
				hemline = .014 * cos(6 * a)
			elif family in ["Pinewatch", "Ashwing", "Frostpine"]:
				hemline = -.05 * pow(maxf(0, sin(a)), 4)
			elif family == "Crag":
				hemline = .016 * cos(4 * a)
			cut[k].y += hemline
			lip[k].y += hemline
		_join(cut, lip, trim if rank else DARK, .2)
		_join(lip, crown, shell if j % 2 == 0 else shell.darkened(.17), metallic)
		if j == 0:
			var apex := _section(root + UP * (.111 + .012 * rank), X * .028, Z * .028)
			_join(crown, apex, dye if woven else shell, metallic)
			for k in apex.size():
				_triangle(apex[k - 1], apex[k], root + UP * (.12 + .012 * rank), trim, .18)
			if rank >= 2:
				_relief(root, radius)
	_emblem(Vector3(.047, .024, radius * .936), .03)


func _relief(root: Vector3, radius: float) -> void:
	# Each crest starts against the top of the actual pauldron. No separate
	# rigid accessories or world-space offsets during combat animation.
	var height := .063 + .018 * rank
	var count := 3 + tier
	for i in count:
		var t := i / float(count - 1) - .5
		var foot := root + Vector3(radius * (.56 - absf(t) * .39), .066, radius * t * 1.24)
		var tip := Vector3(.092, height * (1. - .54 * absf(t)), -.05)
		var edge := Z * .044
		var ridge := X * .018
		match family:
			"Crag":
				tip = Vector3(.068, .079, -.013)
				edge = Z * .038
				ridge = X * .041
			"Weirguard":
				tip = Vector3(.052, .092 - .059 * absf(t), -.021)
				edge = Z * .05
			"Pinewatch":
				tip = Vector3(.068, height * .64, -.13)
			"Frostpine":
				tip.y *= 1.24
				edge = Z * .024
			"Tideglass":
				tip = Vector3(.09, height * .61, t * .093)
			"Moondrop":
				tip = Vector3(.069, height * (1. - absf(t)), t * .092)
			"Ashwing":
				tip = Vector3(.082, height * (.94 - t * .63), -.094)
		var face := dye if i % 2 else shell
		_gem(foot + tip * .37, edge, tip * .68, ridge, face, metallic)
		_wand(foot + ridge * .52, foot + tip + ridge * .19, .006, trim, .24, .002)


func _cloak_point(t: float, h: float) -> Vector3:
	var flutter := sin(t * PI * 5) * (.012 + .022 * h)
	var reach := .73 + .094 * rank
	var cut := .046 * cos(PI * t)
	match family:
		"Weirguard":
			cut += .044 * cos(PI * t * 4)
		"Crag":
			cut = -.098 * int(absf(t) > .68)
		"Pinewatch":
			cut = .18 * (1. - absf(t))
		"Tideglass":
			cut += .067 * cos(PI * t * 5)
		"Frostpine":
			cut = .10 * cos(PI * t * 3) - .06 * absf(t)
		"Moondrop":
			cut = .176 * sqrt(1. - t * t)
		"Ashwing":
			cut = .145 * sin(absf(t) * PI)
	return Vector3(
		t * (.248 + (.077 + .018 * rank) * h),
		-.047 - reach * h - cut * h * h,
		-.089 - .213 * h + .042 * t * t + flutter
	)


func _cloak() -> void:
	# Send continuous pattern coordinates with the cloth. The negative finish
	# identifies the woven motif, maintaining a single draw and moving all
	# details together as the cape folds and the wearer runs.
	var code := -float(LIVERIES.keys().find(family) + 2)
	var cuts := PackedVector2Array([Vector2.ZERO, Vector2.RIGHT, Vector2.ONE, Vector2.DOWN])
	for i in 32:
		for j in 14:
			var points := PackedVector3Array()
			var coords := PackedVector2Array()
			for corner in cuts:
				var t := (i + corner.x) / 16. - 1.
				var h := (j + corner.y) / 14.
				points.append(_cloak_point(t, h))
				coords.append(Vector2(t, h))
			var normal := (points[1] - points[0]).cross(points[3] - points[0]).normalized()
			tool.set_normal(normal)
			tool.set_color(dye.srgb_to_linear())
			tool.set_uv(Vector2(code, rank))
			for v in [0, 1, 2, 2, 3, 0]:
				tool.set_uv2(coords[v])
				tool.add_vertex(points[v])


func _necklace() -> void:
	for s: float in [-1., 1.]:
		var prev := Vector3(.143 * s, 1.517, .156)
		for j in range(1, 13):
			var u := j / 12.
			var p := Vector3(
				.143 * s * (1 - u),
				1.517 - .196 * (1 - pow(1. - u, 1.61)),
				.156 + .075 * sin(u * 1.55)
			)
			_wand(prev, p, .005, trim)
			if j % 2 == 0:
				_gem(p, X * .009, UP * .013, Z * .008, trim)
			prev = p
	for j in tier:
		for s: float in [-1., 1.]:
			var p := Vector3((.041 + .028 * j) * s, 1.339 + .016 * j, .222)
			var axis := Vector3(.016 * s, -.052 - .012 * j, .011)
			_gem(p + axis * .56, X * .014, axis * .59, Z * .011, stone)
	_emblem(Vector3(0, 1.294, .241), .047)


func _glove() -> void:
	var palm := Vector3(.032, -.316, .13)
	var narrow := _section(palm + UP * .063 - Z * .028, X * .083, Z * .083)
	var broad := _section(palm - UP * .016, X * .068, Z * .08)
	_join(narrow, broad, shell, metallic)
	_join(narrow, _section(palm + UP * .074 - Z * .033, X * .082, Z * .081), trim, .2)
	for j in tier:
		var center := palm + UP * (.024 + j * .021) - Z * (.008 + .01 * j)
		_join(
			_section(center, X * .079, Z * .084),
			_section(center + UP * .014, X * .083, Z * .087),
			shell,
			metallic
		)
	for i in 4:
		var finger := palm + Vector3(.02, -.014, .045 - i * .028)
		_wand(finger, finger + Vector3(-.015, -.04, .009), .019, shell, metallic, .016)
		_gem(finger + X * .019, X * .009, UP * .012, Z * .012, trim)
	_emblem(palm + Vector3(.013, .027, .073), .016)


func _ring() -> void:
	var p := Vector3(.049, -.342, .156)
	for j in tier:
		var edge := p - UP * (.004 + j * .012)
		_wand(edge, edge - UP * .003, .026, stone)
	_wand(p, p - UP * .018, .024, trim, .22, .024)
	_emblem(p + Vector3(.03, -.009, .024), .014)


func _sash() -> void:
	var low := _section(UP * .967, X * .222, Z * .185)
	var high := _section(UP * 1.082, X * .219, Z * .177)
	_join(low, high, shell, metallic)
	for i in 18:
		_wand(low[i - 1], low[i], .004 + .001 * enhanced, trim)
		_wand(high[i - 1], high[i], .007, trim)
		if i % (4 if rank < 2 else 2) == 0:
			_wand(low[i], high[i], .007, trim)
	_emblem(Vector3(0, 1.024, .196), .053)
	var a := Vector3(.164, .898, .134)
	_join(_section(a, X * .071, Z * .05), _section(a + UP * .127, X * .076, Z * .057), HIDE)
	_join(
		_section(a + UP * .085, X * .081, Z * .062),
		_section(a + UP * .146, X * .073, Z * .056),
		shell
	)
	_wand(a + Z * .06 + UP * .07, a + Z * .06 + UP * .094, .014, trim)


func _cuisse() -> void:
	var rim := _section(Vector3(.0, -.409, .017), X * .083, Z * .089)
	_join(rim, _section(Vector3(.0, -.15, 0), X * .103, Z * .107), shell, metallic)
	_join(
		_section(Vector3(.0, -.15, 0), X * .103, Z * .107),
		_section(Vector3.ZERO, X * .105, Z * .11),
		DARK
	)
	var n := (2 if plated else 1) + tier + int(rank >= 3)
	for i in n:
		var p := Vector3(.011, -.31 + .142 * i / n, .008)
		var ring_points := _section(p, X * .11, Z * .116)
		_join(ring_points, _section(p + UP * .087, X * .103, Z * .105), shell, metallic)
		_join(ring_points, _section(p + UP * .011, X * .114, Z * .12), trim, .23)
	_emblem(Vector3(.018, -.274, .133), .024)


func _panels() -> void:
	for s: float in [-1., 1.]:
		for j in 10:
			var a := j * .1
			var b := (j + 1) * .1
			_quad(
				_panel(s, a, 0.),
				_panel(s, a, 1.),
				_panel(s, b, 1.),
				_panel(s, b, 0.),
				trim if j in [0, 8] else shell,
				metallic
			)
		_emblem(_panel(s, .68, .5) + Z * .012, .031)


func _panel(side: float, t: float, u: float) -> Vector3:
	var a := side * (.27 + .48 * u + .22 * t)
	return Vector3(
		(.215 + .122 * t) * sin(a),
		.977 - .654 * t - .03 * sin(u * PI),
		(.168 + .067 * t) * cos(a) + .022
	)


func _greave() -> void:
	# Closed upper shaft replaces the stock shin rather than leaving
	# the character's race-specific knee plate inside an open cylinder.
	var last := PackedVector3Array()
	for row in [
		Vector4(-.395, .064, .065, -.007),
		Vector4(-.302, .071, .076, -.013),
		Vector4(-.226, .082, .084, -.012),
		Vector4(-.159, .091, .094, -.012),
		Vector4(-.084, .086, .09, .0),
		Vector4(.013, .079, .082, .0),
		Vector4(.05, .057, .068, .0),
		Vector4(.063, .001, .001, .0)
	]:
		var rim := _section(Vector3(0, row.x, row.w), X * row.y, Z * row.z)
		if last.size():
			_join(last, rim, shell, metallic)
		last = rim
	for i in range(2 + tier):
		var t := float(i) / (1 + tier)
		var p := Vector3(0, -.337 + .271 * t, -.008)
		var w := .074 + .023 * t
		_join(
			_section(p, X * w, Z * (w + .004)),
			_section(p + UP * .016, X * (w + .003), Z * (w + .007)),
			trim if i == 0 or rank > 1 else HIDE,
			.21
		)
	if not metallic:
		for s: float in [-1., 1.]:
			_wand(Vector3(.043 * s, -.32, .051), Vector3(.051 * s, -.081, .076), .007, HIDE, .0)
		for j in 3 + tier:
			var p := Vector3(0, -.301 + j * .043, .061 + j * .005)
			_wand(p - X * .041, p + X * .041 + UP * .021, .004, trim)
	else:
		var p := Vector3(0, -.021, .073)
		_gem(p, X * .087, UP * (.084 + .014 * tier), Z * .041, shell, metallic)
		_emblem(p + Z * .045, .022)
		if rank >= 2:
			_gem(
				Vector3(0, -.196, .087),
				X * .046,
				UP * .126,
				Z * .018,
				shell.lightened(.08),
				metallic
			)


func _shoe() -> void:
	# The sole bone sits 114 mm above the world plane. A heel, welt,
	# instep, toe and low gaiter form a continuous hollow-free silhouette.
	var last := PackedVector3Array()
	var j := 0
	for row in [
		Vector4(-.112, .074, .145, .064),
		Vector4(-.093, .084, .155, .064),
		Vector4(-.082, .083, .153, .064),
		Vector4(-.048, .079, .141, .061),
		Vector4(-.026, .073, .116, .034),
		Vector4(.009, .068, .084, .003),
		Vector4(.055, .069, .071, -.006),
		Vector4(.104, .067, .067, -.006),
		Vector4(.112, .001, .001, -.006)
	]:
		var center := Vector3(0, row.x, row.w)
		var ring := _section(center, X * row.y, Z * row.z)
		if j == 0:
			for i in ring.size():
				_triangle(center, ring[i], ring[i - 1], DARK, .0)
		elif j <= 2:
			_join(last, ring, DARK if j == 1 else trim, .0 if j == 1 else .18)
		else:
			_join(last, ring, shell, metallic)
		last = ring
		j += 1
	# Graduated, overlapping toe lames follow the independent ankle.
	for i in range(1 + tier):
		var mid := Vector3(0, -.051 + i * .019, .171 - i * .042)
		for k in range(-6, 6):
			var a := PI * k / 12.
			var b := PI * (k + 1) / 12.
			var va := Vector3(.073 * sin(a), .036 * cos(a), .024 * cos(a))
			var vb := Vector3(.073 * sin(b), .036 * cos(b), .024 * cos(b))
			var rise := Vector3(0, .019, -.049)
			_quad(
				mid + va, mid + vb, mid + vb + rise, mid + va + rise, shell.lightened(.06), metallic
			)
			_wand(mid + va, mid + vb, .003, trim)
	_emblem(Vector3(0, -.053, .197), .012)


func _fin(tip: bool) -> void:
	for j in 3:
		var r := .067 if tip else .191 - .021 * j
		var at := Vector3(0, 0, -.056 * j) if tip else Vector3(0, -.08 - .092 * j, -.022 - .014 * j)
		var v := Z if tip else UP
		var u := UP if tip else Z
		_join(
			_section(at, X * r, u * r * .9),
			_section(at - v * .033, X * r, u * r * .9),
			trim if j == 1 else shell,
			metallic
		)
		_emblem(at + u * r * .94, .019 if tip else .032)


func _shield() -> void:
	var shape := [
		Vector2(0, .36),
		Vector2(.233, .216),
		Vector2(.207, -.09),
		Vector2(.128, -.25),
		Vector2(0, -.366),
		Vector2(-.128, -.25),
		Vector2(-.207, -.09),
		Vector2(-.233, .216)
	]
	for i in shape.size():
		var spread := Vector3(.88 + tier * .12, .91 + tier * .085, 1.)
		var a: Vector3 = Vector3(shape[i - 1].x, shape[i - 1].y, 0) * spread
		var b: Vector3 = Vector3(shape[i].x, shape[i].y, 0) * spread
		_triangle(a, b, Z * .086, dye.lightened(.06 if i % 2 else 0.), .24)
		_wand(a, b, .018, trim)
		if rank:
			_wand(a * .895 + Z * .012, b * .895 + Z * .012, .006, LINEN)
		if tier == 2:
			_gem(a * .94 + Z * .016, X * .023, UP * .033, Z * .011, trim)
		_wand(a * .68 + Z * .038, Z * .09, .009, trim, .24, .021)
	_emblem(Z * .113, .074)
	_wand(-Z * .17, Z * .01, .029, HIDE, .0)


func _grimoire() -> void:
	for z: float in [-.043, .043]:
		var center := Z * z
		_quad(
			center - X * .123 - UP * .172,
			center + X * .123 - UP * .172,
			center + X * .123 + UP * .172,
			center - X * .123 + UP * .172,
			dye
		)
		for s: float in [-1., 1.]:
			_wand(center + X * .121 * s - UP * .17, center + X * .121 * s + UP * .17, .009, trim)
			_wand(center + UP * .17 * s - X * .12, center + UP * .17 * s + X * .12, .009, trim)
	_quad(
		Vector3(.113, -.16, -.043),
		Vector3(.113, .16, -.043),
		Vector3(.113, .16, .043),
		Vector3(.113, -.16, .043),
		LINEN
	)
	for s: float in [-1., 1.]:
		_quad(
			Vector3(-.112, s * .16, -.043),
			Vector3(.113, s * .16, -.043),
			Vector3(.113, s * .16, .043),
			Vector3(-.112, s * .16, .043),
			LINEN
		)
	_wand(-X * .108 - UP * .163, -X * .108 + UP * .163, .048, HIDE, .0)
	for i in 6:
		var d := X * sin(TAU * i / 6.) + UP * cos(TAU * i / 6.)
		_wand(Z * .053, Z * .053 + d * .094, .009, trim, .23, .003)
	for s: float in [-1., 1.]:
		for j in tier:
			var mark := Vector3(.075 * s, -.166, .033 - j * .031)
			_quad(
				mark - X * .012,
				mark + X * .012,
				mark + X * .011 - UP * (.091 + j * .044),
				mark - X * .01 - UP * .072,
				dye
			)
			_gem(mark, X * .033, UP * .022, Z * .016, trim)
	_emblem(Z * .059, .042)


func _focus() -> void:
	_wand(-UP * .13, UP * .058, .021, HIDE, .0, .024)
	for i in 6:
		var radial := X * sin(TAU * i / 6.) + Z * cos(TAU * i / 6.)
		var p := UP * .154 + radial * (.10 + .023 * tier)
		_wand(UP * .052, p, .009, trim)
		_wand(p, UP * .281, .009, trim, .004)
	_gem(UP * .157, X * .083, UP * .102, Z * .075, stone, 1.28)
	_emblem(UP * .026 + Z * .027, .019)


func _plumes() -> void:
	# A leather falconry lure with a pair of ring clasps and layered feathers.
	_wand(Vector3.ZERO, -UP * .12, .025, HIDE)
	for i in range(3 + tier):
		var offset := float(i) - (2 + tier) * .5
		var root := -UP * .085 + X * offset * .014 + Z * .023
		var shaft := Vector3(offset * .063, -.28 - absf(offset) * .023, .02)
		_wand(root, root + shaft, .005, LINEN, 0, .001)
		for j in 7:
			var knot := root + shaft * (.23 + j * .092)
			var width := .041 * sin((j + 1) * PI / 8)
			for side: float in [-1., 1.]:
				var vane := Vector3(width * side, -.045, .012)
				_quad(
					knot,
					knot + vane,
					knot + vane - UP * .021,
					knot - UP * .026,
					LINEN if j == 4 else dye
				)
	_emblem(-UP * .08 + Z * .03, .032)


func _disc(form: String) -> void:
	var frost := form == "Icebrand"
	var eclipse := form == "Nightfall"
	var radius := (.155 if frost else .267) + tier * (.018 if frost else .031)
	var n := 8 + tier * 2 if frost else 16 + tier * 4
	var fill := Color("587c8a") if frost else DARK if eclipse else HIDE
	for i in n:
		var angle := TAU * i / n
		var a := Vector3(sin(angle), cos(angle), 0)
		var b := Vector3(sin(angle + TAU / n), cos(angle + TAU / n), 0)
		var p := a * radius
		var q := b * radius
		_triangle(p, q, Z * .084, fill.lightened(.06 if i % 2 else .0), .27)
		_wand(p, q, .013, STEEL if frost else trim)
		if i % 2 == 0:
			_gem(p * .85 + Z * .02, X * .011, UP * .011, Z * .012, trim)
		if frost or (eclipse and i % 3 == 0):
			_triangle(p, q, (p + q) * .625 + Z * .031, stone if frost else trim, .31)
		if eclipse:
			_wand(a * .173 + Z * .053, b * .173 + Z * .053, .013, trim)
	_emblem(Z * .097, radius * .31)


func _lantern(growing: bool) -> void:
	var mid := -UP * .22
	var tone := Color("b8e18c") if growing else Color("70edf2")
	_gem(mid, X * .102, UP * .127, Z * .102, tone, 1.15)
	for i in 8:
		var v := Vector3(sin(i * PI * .25), 0, cos(i * PI * .25))
		if growing:
			var p := mid + v * .133
			var w := UP.cross(v) * .043
			_quad(mid - UP * .153, p - w, mid + v * .16 + UP * .106, p + w, Color("527128"))
		else:
			_wand(mid + v * .099 - UP * .101, mid + v * .099 + UP * .103, .009, trim)
	for side: float in [-1., 1.]:
		_wand(mid + UP * .104 * side, mid + UP * .142 * side, .113, trim, .25, .057)
		_wand(X * .06 * side - UP * .099, Vector3.ZERO, .009, HIDE)
	for j in tier:
		var radius := .11 + j * .011
		var k := mid + UP * (.062 - j * .118)
		_join(
			_section(k, X * radius, Z * radius),
			_section(k + UP * .011, X * radius, Z * radius),
			trim,
			.24
		)
	_emblem(mid + Z * .107, .022)


# Mount additions on the class-specific relic in its grip space. Keep the
# grip clear through all poses. Center and rim positions match art/relics.py.
func _relic(form: String) -> void:
	var seal := Vector3(0, .172, .035)
	match form:
		"Craghammer":
			seal = Vector3(0, .345, .037)
		"Tideflask":
			seal = Vector3(0, .185, .092)
		"Longbow":
			seal = Vector3(.015, .196, .039)
		"Linden", "Briarhook", "Starfall":
			seal = Vector3(0, .411, .039)
	_emblem(seal, .026)
	if rank == 0:
		return
	var height := .034 + .021 * rank
	for s: float in [-1., 1.]:
		match form:
			"Craghammer":
				var side := Vector3(.215 * s, .579, 0)
				var size := .127 + .008 * rank
				var edge := side + X * s * (.038 + height * .48)
				_join(
					_section(side, UP * .136, Z * .074),
					_section(edge, UP * size, Z * .103),
					trim,
					.24
				)
				_wand(edge - X * s * .012, edge + X * s * .022, .108, STEEL, .29, .091)
				for j in tier:
					var rib := Vector3(s * (.067 + j * .087), .707, .0)
					_gem(rib, X * .043, UP * .092, Z * .067, trim)
			"Longbow":
				var base := Vector3(.048, s * .337, 0)
				var tip := Vector3(.203, s * .651, 0)
				var ridge := base.lerp(tip, .51) - X * height
				_wand(base, ridge, .017, trim, .23, .011)
				_wand(ridge, tip, .011, trim, .23, .019)
				for j in 1 + tier:
					var root := base.lerp(ridge, float(j + 1) / (tier + 2))
					_gem(root, X * .022, Vector3(-height * .41, .079 * s, 0), Z * .015, stone)
			"Tideflask":
				var neck := Vector3(.042 * s, .451, 0)
				var grip := Vector3((.135 + height * .46) * s, .365, 0)
				var low := Vector3(s * .089, .222, 0)
				_wand(neck, grip, .016, trim)
				_wand(grip, low, .016, trim)
				_gem(grip, X * .02, UP * height * .66, Z * .042, stone)
				if tier >= 1:
					_wand(grip, Vector3(.085 * s, .32, .077), .008, trim)
			"Linden", "Briarhook", "Starfall":
				var bough := Vector3(0, .49, 0)
				var knot := Vector3((.11 + height * .43) * s, .611, 0)
				_wand(bough, knot, .021, trim, .23, .015)
				_wand(knot, UP * .712, .015, trim, .23, .009)
				for j in 1 + tier:
					var base := bough.lerp(knot, float(j + 1) / (tier + 1))
					_gem(
						base,
						Vector3(.018 * s, -.019, 0),
						Vector3((.064 + height * .41) * s, .111, 0),
						Z * .023,
						stone if j % 2 else trim
					)
			_:
				var heel := Vector3(s * .089, .192, 0)
				var rim := Vector3(s * (.142 + height * .64), .124, 0)
				_wand(heel, rim, .027, trim, .22, .016)
				_wand(rim, Vector3(.058 * s, .145, 0), .016, shell)
				for j in 1 + tier:
					var spine := Vector3(s * (.047 + j * .043), .23, 0)
					_wand(heel, spine, .013, trim)
					var vane := Vector3(s * (.019 + j * .017), .094 + height * .61, -.007 * j)
					_gem(
						spine + vane * .52,
						X * .026,
						vane * .83,
						Z * .017,
						STEEL if form == "Icebrand" else trim
					)
