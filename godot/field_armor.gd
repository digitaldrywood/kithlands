extends RefCounted
## Construction primitives, armor shells, folded edges and inlaid fasteners.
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
	"Frostpine": ["354559", "9badb3", "7094b3"],
	"Dawnsteel": ["193760", "edbb62", "75beca"]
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
	var width := r * (.56 + .047 * quality + .075 * tier + .018 * enhanced)
	if socketed:
		width = r * (.89 + .018 * quality + .018 * tier)
	# The setting is shaped independently of its stone or finishing grade:
	# a plain rivet, square ferrule, hexagon, shield, pierced star or rosette.
	var axial := Z * r
	if quality > 0:
		var facets: int = [0, 4, 6, 5, 10, 12][quality]
		var prior := Vector3.ZERO
		for k in facets + 1:
			var angle := TAU * k / facets
			var point := Vector3(sin(angle), cos(angle), 0.)
			if quality >= 4 and k % 2 == 1:
				point *= .78
			if quality == 3 and point.y < 0.:
				point.y *= 1.37
			var reach := width * (1.20 + .036 * quality)
			var rim := p + point * reach
			if k:
				_triangle(p + axial * .11, prior, rim, trim, .21)
				_quad(prior, rim, rim - axial * .33, prior - axial * .33, DARK, .19)
			prior = rim
	_wand(p - axial * .68, p + axial * .04, width, trim, .21, width * .84)
	if rank == 0 and not socketed and not enhanced:
		_gem(p + axial * .02, X * width * .68, UP * width * .68, axial * .18, DARK, .2)
		return
	var enamel := stone if socketed else dye
	var shine := 1.17 if enchanted else .48 if socketed else .17
	_gem(p + axial * .06, X * width * .68, UP * width * .76, axial * .43, enamel, shine)
	var petals := 1 + tier
	if quality >= 4:
		for sign_x: float in [-1., 1.]:
			for i in petals:
				var a := 0. if petals == 1 else -.53 + i * 1.06 / (petals - 1.)
				var d := Vector3(cos(a) * sign_x, sin(a), 0)
				var axis := Vector3(-d.y, d.x, 0)
				var reach := .60 if family in ["Pinewatch", "Ashwing", "Frostpine"] else .37
				_gem(p + d * width, d * width * reach, axis * width * .18, axial * .22, trim)
	for j in enhanced:
		var pin := p + UP * width * .78 + X * (j - (enhanced - 1) * .5) * width * .5
		_wand(pin - axial * .21, pin + axial * .24, width * .135, LINEN, .26)


func _facing(a: Vector3, b: Vector3, lining: Color) -> void:
	_quad(a, b, Vector3(.95 * b.x, b.y, .054), Vector3(.95 * a.x, a.y, .054), lining, metallic)


func _coat(material: String) -> void:
	var z: float = CHEST.get(material, .18)
	# A short curved yoke cut for the existing collar and the two clasps.
	var span := .027 + .0042 * quality + .0025 * tier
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
			# Fold the ends and both edges back into the coat, especially
			# where the lapel stands away from the shoulder at the chain pin.
			var lining := (shell if metallic else dye).darkened(.31)
			if j == 0 or j == 7:
				for k in 2:
					_facing(row[k], row[k + 1], lining)
			if j:
				_facing(previous[0], row[0], lining)
				_facing(row[2], previous[2], lining)
				for k in 2:
					var tone := shell if metallic else dye
					_quad(previous[k], previous[k + 1], row[k + 1], row[k], tone, metallic)
				_wand(previous[2], row[2], .004, trim if rank else HIDE)
				if rank >= 2:
					_wand(previous[0], row[0], .003, trim)
			previous = row
		_wand(previous[0], previous[2], .005, trim if rank else DARK)
	var clasp := z + .017 + .002 * quality + (.008 if plated else 0.)
	_emblem(Vector3(-.132, 1.407, clasp), .035)
	_wand(Vector3(.132, 1.415, z), Vector3(.132, 1.415, clasp), .027, trim, .21)
	if quality:
		_breastwork(z)
	if woven and not quality:
		# Loose folded stole ends, carried from the outside of the collar.
		for side: float in [-1., 1.]:
			for j in 4 + tier:
				var a := Vector3(side * (.117 - j * .008), 1.36 - .035 * j, .217 - .004 * j)
				var b := a + Vector3(-side * .008, -.035, -.004)
				if j == 0:
					a.z -= .011
				var w := X * (.028 + .003 * rank)
				_quad(a - w, a + w, b + w, b - w, trim if j == 3 + tier else dye)
	elif woven:
		return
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


func _coronet(role: String, profile: String) -> void:
	var helm := role == "Tank" or family == "Dawnsteel"
	var cap := role == "DPS" and metallic == 0. and not woven
	var hood := (role == "DPS" and not cap) or (role == "Healer" and not woven and not helm)
	var vent := profile in ["kest", "rook", "oren", "fenn", "sol"]
	var nape_span: float = (
		{"kest": .018, "rook": .026, "fenn": -.024, "sol": -.012}.get(profile, 0.)
	)
	var band := _section(Vector3.ZERO, X * .14, Z * .151)
	var rim := _section(UP * .054, X * .145, Z * .159)
	for i in band.size():
		var a := TAU * i / band.size()
		band[i].y += .023 * absf(sin(a))
		rim[i].y += (.071 if plated else .038) * pow(maxf(cos(a), 0.), 6.)
		if vent:
			# Roll the band down above the temples to clear the fin and
			# horn roots. A crest passes through the open centre.
			var side := pow(absf(sin(a)), 4.)
			rim[i].y -= side * .016
			band[i].y -= side * .014
			# Roll the nape around the crest base. A tight rear arc lets
			# the plumage and gills cut through the back of the cowl.
			var nape := pow(maxf(-cos(a), 0.), 2.)
			rim[i].z -= nape_span * nape
			band[i].z -= nape_span * nape * .83
			var opening := .118 if profile == "fenn" else .01 if profile == "oren" else .047
			rim[i].y -= opening * nape
			band[i].y -= opening * nape
			if profile in ["sol", "oren"]:
				rim[i].y -= side * .024
				band[i].y -= side * .016
	_join(band, rim, shell, metallic)
	# Rolled lining closes the underside of the band against the brow.
	var liner := PackedVector3Array()
	for v in band:
		liner.append(v * Vector3(.68, .9, .69) + UP * .004)
	_join(liner, band, HIDE.darkened(.28))
	if vent:
		var fold := PackedVector3Array()
		for v in rim:
			fold.append(v * Vector3(.92, .93, .92))
		_join(rim, fold, HIDE)
		_join(fold, liner, shell.darkened(.37))
	elif helm or cap or hood:
		var crown := rim
		var face := shell if helm else dye.darkened(.1)
		for j in range(1, 7):
			var t := j / 6.
			var u := cos(t * 1.568)
			var height := (.114 if helm else .104 if cap else .15) + .005 * quality
			var top := _section(
				Vector3(0, .055 + height * sin(t * 1.568), -.025 * t), X * .153 * u, Z * .165 * u
			)
			_join(crown, top, face, metallic)
			if helm:
				_wand(crown[0], top[0], .009, trim)
			for seam in [3, 6, 12, 15]:
				_wand(crown[seam], top[seam], .0024, trim if helm else HIDE)
			crown = top
	if cap:
		for j in range(-4, 4):
			var p := posmod(j, 18)
			var q := posmod(j + 1, 18)
			var a := band[p] * 1.28 + UP * .009
			var b := band[q] * 1.28 + UP * .009
			_quad(band[p], a, b, band[q], shell)
			_wand(a, b, .004, trim)
	# Long braids and tied hair cover the back panel on the elven cuts.
	# A separate hanging tail cuts through those strands when turning.
	if hood and profile not in ["mira", "vara"]:
		_cowl_lining(band, profile)

	for i in rim.size():
		_wand(band[i - 1], band[i], .006, trim)
		_wand(rim[i - 1], rim[i], .005, trim)
	for s: float in [-1., 1.]:
		var root := Vector3(.122 * s, .027, .08)
		if profile in ["sol", "oren", "rook"]:
			root += Vector3(-.02 * s, 0., .026)
		if family == "Dawnsteel":
			# Leave the face open. Fan the gilded rays up from the rolled brow.
			for j in 2 + rank:
				var a := .34 + j * .23
				var tip := Vector3(s * sin(a), cos(a), -.26) * (.07 + .005 * tier)
				var base := Vector3(s * .044, .056, .144)
				var edge := Vector3(cos(a), -s * sin(a), 0.) * .011
				_gem(base + tip * .43, edge, tip * .58, Z * .007, trim)
			continue
		if helm:
			_cheek(s, profile, root)
		# Comb, folded leaves or fan sewn into the temple seam.
		if not rank or (cap and s < 0.):
			continue
		if profile in ["sol", "oren", "rook"]:
			var mount := root + Vector3(.009 * s, .015, -.006)
			_gem(mount, X * .014, UP * .023, Z * .013, trim)
			_gem(mount + Z * .012, X * .008, UP * .014, Z * .006, stone)
		elif family in ["Weirguard", "Crag"]:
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
	if plated and rank >= 2 and not vent and family != "Dawnsteel":
		# Ridged metal comb tracking the sagittal arc of the helm.
		for j in range(1, 12):
			var a := (j - 1) * PI / 12.
			var b := j * PI / 12.
			var low := Vector3(0, .056 + .111 * sin(a), .149 * cos(a) - .021)
			var high := Vector3(0, .056 + .111 * sin(b), .149 * cos(b) - .021)
			var peak := .033 + tier * .014
			for side in [-1., 1.]:
				var edge := X * .018 * float(side)
				_quad(
					low + edge,
					high + edge,
					high + UP * peak * sin(b),
					low + UP * peak * sin(a),
					shell,
					.27
				)
			_wand(low + UP * peak * sin(a), high + UP * peak * sin(b), .006, trim)
	if quality >= 2:
		_brow(band, rim, helm, cap)
	_emblem(Vector3(0, .047, .16), .026)


# Cut away the sides of the hood for the ears and flared gills. Narrow
# folds below the temple open into a stitched mantle low on the nape.
func _cowl_lining(band: PackedVector3Array, profile: String) -> void:
	var start := 6 if profile in ["fenn", "oren", "sol"] else 4
	if profile == "kest":
		start = 7
	var drop := .278 if profile == "rook" else .209 if profile == "oren" else .234
	if profile == "fenn":
		drop = .156
	var prior := PackedVector3Array()
	for col in range(start, 19 - start):
		var edge := absf(col - 9.) / (9. - start)
		var column := PackedVector3Array([band[col]])
		for j in range(1, 6):
			var t := j * .2
			var gather := sin(PI * t)
			var point := band[col]
			if profile == "kest":
				point.z += t * .01 - .044 * gather
				point.x *= 1.28 + .3 * gather
			elif profile in ["fenn", "rook"]:
				point.z += t * .016 - .023 * gather
			else:
				point.z -= t * (.027 + .021 * edge) + .035 * gather
			point.x *= 1. + t * .14 - gather * .26
			point.y -= drop * t * (1. - .12 * edge) + .008 * t * sin(col * 1.6)
			point.z += (.009 + .008 * t) * cos(col * 3.) * gather
			column.append(point)
			if edge > .99:
				_wand(column[j - 1], point, .005, trim)
			if prior:
				_quad(
					prior[j - 1],
					column[j - 1],
					point,
					prior[j],
					dye.darkened(.18 if col % 2 else .11)
				)
		if prior:
			_wand(prior[-1], column[-1], .006, trim)
			_wand(prior[-1] + UP * .014, column[-1] + UP * .014, .002, shell)
		prior = column


# A rolled plate around the ear, hinged at the brow. The upper and lower
# curves differ so the rim follows the jaw without crossing the eye.
func _cheek(side: float, profile: String, hinge: Vector3) -> void:
	var short := profile in ["oren", "sol"]
	var length := .071 if short else .098 if profile == "brin" else .119
	var previous := PackedVector3Array()
	for i in 5:
		var t := i * .25
		var span := .049 - .029 * t * t
		var center := (
			hinge
			+ Vector3(side * (.007 - .025 * t + .006 * sin(PI * t)), -length * t, -.038 + .022 * t)
		)
		var ring := _section(center, Z * span, X * .011)
		if previous:
			_join(previous, ring, shell, metallic)
			for k in [0, 9]:
				_wand(previous[k], ring[k], .0036, trim)
		previous = ring
		if i in [0, 3]:
			var stud := center + X * .011 * side
			_gem(stud, Z * .011, UP * .011, X * side * .006, trim)
	_wand(previous[0], previous[9], .0055, trim)


# Cloth hangs in pleats from a gathered neckline. Leather is cut as a
# short saddle over the upper arm, with overlapped, stitched tabs below.
func _rounded_band(a: PackedVector3Array, b: PackedVector3Array, tint: Color, finish := 0.) -> void:
	var rings := [a, b]
	var normals := PackedVector3Array()
	var count := a.size()
	for ring: PackedVector3Array in rings:
		for j in count:
			var around := ring[(j + 1) % count] - ring[j - 1]
			normals.append(around.cross(b[j] - a[j]).normalized())
	tool.set_color(tint.srgb_to_linear())
	tool.set_uv2(Vector2(0 if tint == trim else surface_type, rank))
	for j in count:
		for corner: int in [0, 1, 3, 3, 2, 0]:
			var row := corner >> 1
			var col := (j + (corner & 1)) % count
			var point: Vector3 = rings[row][col]
			tool.set_normal(normals[row * count + col])
			tool.set_uv(Vector2(finish, point.y * 6.))
			tool.add_vertex(point)


func _mantlet() -> void:
	var slices := 18 if rank == 0 else 24
	var layers := 1 if woven else 1 + int(rank >= 2)
	for layer in layers:
		var fold := float(layer) / layers
		var r := (.133 if woven else .146) + rank * .009 + .008 * fold
		var crown := Vector3(.008, .102 + .012 * fold, -.018)
		var neck := PackedVector3Array()
		var roll := PackedVector3Array()
		var fall := PackedVector3Array()
		var edge := PackedVector3Array()
		var facing := PackedVector3Array()
		for k in slices:
			var a := TAU * k / slices
			var out := maxf(sin(a), 0.)
			var rear := maxf(-cos(a), 0.)
			var ray := Vector3(sin(a), 0., cos(a))
			var wave := sin(6. * a + layer * .53)
			var depth := sin(a) * .036 + out * .097 + rear * .056
			var reach := r + out * .024
			if woven:
				# Longer back, shorter inner hem clear of the armpit.
				depth += .038 + rank * .032 + rear * .054
				depth += wave * .027
				reach += wave * .023 + out * rank * .013
			else:
				depth = .057 + out * .094 + rear * .07 + rank * .012 - fold * .16
				depth += .018 * cos(8. * a)
				reach += out * (.025 + .006 * rank)
			var end := Vector3(.049, -.016 - depth, -.005) + ray * reach
			var ridge := Vector3(.032, .057, -.01) + ray * (r * .77)
			ridge.y += .009 * wave if woven else -.017 * out
			neck.append(crown + ray * .026)
			roll.append(ridge)
			fall.append(ridge.lerp(end, .46) + ray * (.01 * wave if woven else .02))
			edge.append(end)
			facing.append(end.lerp(ridge, .11) + ray * .002)
		var fabric := shell.lerp(dye, .38 if woven else .15)
		if not woven:
			fabric = fabric.lerp(HIDE, .23)
		_rounded_band(neck, roll, fabric)
		_rounded_band(roll, fall, fabric.darkened(.09 * (layers - layer - 1)))
		_rounded_band(fall, facing, fabric.lightened(.05 * fold))
		_rounded_band(facing, edge, trim if rank else fabric.darkened(.39), .13 if rank else 0.)
		for k in slices:
			_triangle(neck[k - 1], neck[k], crown + UP * .008, fabric, .0)
		if layer == layers - 1:
			for k in range(0, 1 + (slices >> 1), 2):
				var p := roll[k]
				if woven:
					# The braid sewn into each second pleat ends at a leaf.
					if rank > 0:
						_wand(p, fall[k], .003, trim)
						_wand(fall[k], facing[k], .003, trim)
						_gem(facing[k], (edge[k + 1] - edge[k - 1]) * .1, UP * .022, X * .009, stone)
				else:
					var axis := Vector3(sin(k * TAU / slices), 0., cos(k * TAU / slices))
					var foot := fall[k] + axis * .004
					_wand(foot, foot + axis * .009, .006, trim, .21)
					_wand(foot, facing[k], .0035, HIDE)
			_emblem(fall[0] + Z * .009, .027)


func _sleeve() -> void:
	var cuff := Vector3(.055, -.32, -.012)
	var band := Vector3(.049, -.204, -.011)
	var opening := (.112 + .008 * rank) if woven else .089
	var rows: Array[PackedVector3Array] = []
	var distances := [0., .003, .012, .017, .021, .034, .051, .068, .084, .1, .116]
	for height: float in distances:
		var t := height / .116
		var center := cuff.lerp(band, t)
		var profile := smoothstep(0., 1., t)
		var radius := lerpf(opening, .093, profile)
		var roll := .004 * sin(PI * clampf(height / .017, 0., 1.))
		var ring := PackedVector3Array()
		for j in 18:
			var a := TAU * j / 18.
			var relief := roll
			if woven:
				relief += (.006 * cos(6. * a + t) + .004 * sin(t * TAU * 2. + sin(a))) * sin(PI * t)
			elif not metallic:
				relief += .0025 * sin(PI * t) * cos(3. * a + t * PI)
			var r := radius + relief
			ring.append(center + Vector3(r * sin(a), 0., (r + profile * .002) * cos(a)))
		rows.append(ring)
	var cloth := shell if woven else (shell.darkened(.26) if metallic else shell.darkened(.33))
	for i in range(1, rows.size()):
		var piping := i <= 3
		var color := trim if piping else cloth
		var gloss := .21 if piping else (.22 if surface_type == 3 else 0.)
		tool.set_color(Color(color.srgb_to_linear(), 0.))
		tool.set_uv2(Vector2(0 if piping else surface_type, rank))
		for j in 18:
			for corner: int in [0, 1, 3, 3, 2, 0]:
				var row := i - 1 + (corner >> 1)
				var col := (j + (corner & 1)) % 18
				var point := rows[row][col]
				var around := rows[row][(col + 1) % 18] - rows[row][col - 1]
				var along := rows[mini(row + 1, rows.size() - 1)][col] - rows[maxi(0, row - 1)][col]
				tool.set_normal(around.cross(along).normalized())
				tool.set_uv(Vector2(gloss, point.y * 6.))
				tool.add_vertex(point)
	_rounded_band(rows.back(), _section(UP * .034, X * .112, Z * .115), shell if woven else DARK)


func _shoulder() -> void:
	_sleeve()
	if not metallic:
		_mantlet()
		return
	var radius := .177 if plated else .151
	radius += quality * .0085 + tier * .003
	var count := 2 + mini(tier, 2) + int(quality >= 2)
	var edge_size := .005 + quality * .00145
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
			elif family == "Dawnsteel":
				hemline = .012 * cos(3 * a)
			elif family == "Crag":
				hemline = .016 * cos(4 * a)
			# A short split sleeve becomes a full, curved outer guard.
			if quality >= 1:
				hemline -= maxf(0., sin(a)) * (.014 + .008 * quality)
			if quality >= 3:
				var peak := pow(maxf(0., sin(a)), 2.)
				crown[k].y += peak * (quality - 2) * .019
				crown[k].x += peak * (quality - 2) * .013
			if plated:
				# Draw the overlapping plates into a swept outer ridge.
				var keel := pow(maxf(0., sin(a)), 6.)
				var extension := keel * (.024 + rank * .009) * (1. - j * .13)
				crown[k].x += extension
				crown[k].y += keel * (.012 + rank * .015)
				lip[k].x += extension * .82
				cut[k].x += extension * .82
				hemline -= keel * .025
			else:
				# A mail sleeve slopes from a low rounded yoke. The
				# alternating scallops rest over the darker lining.
				hemline -= .047 * maxf(0., sin(a))
				crown[k].y -= .02
			cut[k].y += hemline
			lip[k].y += hemline
		_rounded_band(cut, lip, trim if rank else DARK, .2)
		_rounded_band(lip, crown, shell if j % 2 == 0 else shell.darkened(.17), metallic)
		if quality >= 2 and j == count - 1:
			_tongues(cut)
		if j == 0:
			var apex := _section(root + UP * (.111 + .012 * rank), X * .028, Z * .028)
			_rounded_band(crown, apex, shell, metallic)
			for k in apex.size():
				_triangle(apex[k - 1], apex[k], root + UP * (.12 + .012 * rank), trim, .18)
			if quality >= 3:
				_relief(root, radius)
			if quality >= 1:
				_arch(crown, lip)
	_emblem(Vector3(.047, .024, radius * .936), .03)


func _relief(root: Vector3, radius: float) -> void:
	# Each crest starts against the top of the actual pauldron. No separate
	# rigid accessories or world-space offsets during combat animation.
	var height := .075 + .035 * (quality - 3)
	var count := quality + int(tier == 2)
	for i in count:
		var t := i / float(count - 1) - .5
		var foot := root + Vector3(radius * (.56 - absf(t) * .39), .066, radius * t * 1.24)
		var tip := Vector3(.092, height * (1. - .54 * absf(t)), -.05)
		var edge := Z * .044
		var ridge := X * .018
		match family:
			"Crag":
				tip = Vector3(.048 + .014 * (quality - 3), height * .84, -.013)
				edge = Z * .038
				ridge = X * .041
			"Dawnsteel":
				tip = Vector3(.056, height * (1.13 - .65 * absf(t)), t * .091)
				edge = Z * .031
			"Weirguard":
				tip = Vector3(.049, height - .059 * absf(t), -.021)
				edge = Z * .05
			"Frostpine":
				tip.y *= 1.24
				edge = Z * .024
		var face := dye if i % 2 else shell
		_gem(foot + tip * .37, edge, tip * .68, ridge, face, metallic)
		_wand(foot + ridge * .52, foot + tip + ridge * .19, .006, trim, .24, .002)


# Folds tuck under the two lapels; the open center leaves room for a pendant.
func _breastwork(depth: float) -> void:
	var depth_at_waist := .203 if plated else .183 if metallic else .167
	for side: float in [-1., 1.]:
		var prior := PackedVector3Array()
		var length := .205 + .024 * quality
		for i in 11:
			var f := i / 10.
			var y := 1.436 - length * f
			var x := .144 - .074 * f
			var width := (.023 + .006 * quality) * (.81 + .19 * sin(PI * f))
			if woven:
				x += .032 * sin(PI * f)
			if quality == 5:
				width *= 1. + .11 * sin(f * TAU * 2)
			var z := lerpf(depth, depth_at_waist, f) + .017 * sin(PI * f)
			if plated:
				z += .013
			var center := Vector3(x * side, y, z)
			var edge := Vector3(width * side, 0., -width * .42)
			var row := PackedVector3Array(
				[center - edge, center + Z * (.005 + .004 * quality), center + edge]
			)
			if i:
				for k in 2:
					var tone := dye if (woven or not metallic) else shell
					if k == 1:
						tone = tone.darkened(.14)
					_quad(prior[k], row[k], row[k + 1], prior[k + 1], tone, metallic)
				if quality >= 2:
					_wand(prior[0], row[0], .0036, trim, .21)
				if quality >= 3:
					_wand(prior[2], row[2], .004, trim, .21)
				if quality >= 4 and i % 2 == 0:
					var center_pin := row[1] + Z * .004
					_gem(center_pin, edge * .63, UP * .021, Z * .008, trim, .21)
				if quality == 5:
					_wand(prior[1], row[1], .0036, trim, .21)
			prior = row
		var base := prior[1] - UP * (.016 + .006 * quality)
		for k in 2:
			_triangle(prior[k], prior[k + 1], base, shell if metallic else dye, metallic)
			_wand(prior[k * 2], base, .004, trim, .21)


func _brow(band: PackedVector3Array, rim: PackedVector3Array, helm: bool, cap: bool) -> void:
	for side: float in [-1., 1.]:
		var previous := Vector3.ZERO
		var bottom := Vector3.ZERO
		for i in 5:
			var n := posmod(int(side) * i, band.size())
			var edge := band[n].lerp(rim[n], .28) + Vector3(.005 * side, 0., .012)
			if cap:
				edge.z += .036 * (1. - i * .24)
			var top := edge + UP * (.015 + .005 * quality + .014 * sin(i * 1.4))
			if i:
				_quad(previous, top, edge, bottom, dye.darkened(.16), metallic)
				_wand(bottom, edge, .003, trim)
				if quality > 2:
					_wand(previous, top, .003, trim)
			if quality >= 4 and ((helm and i in [1, 2]) or (not helm and i == 2)):
				var stem := Vector3(
					.014 * side, (.041 if helm else .023) + .015 * (quality - 4), -.016
				)
				if i == 1:
					stem.y *= 1.32
				_gem(top + stem * .33, Vector3(.021 * side, 0., -.009), stem * .67, Z * .009, trim)
			previous = top
			bottom = edge
		if quality == 5 and not cap:
			var root := rim[0] + Z * .008
			var crest := Vector3(side * .059, .072 if helm else .059, -.007)
			_gem(root + crest * .43, X * .024, crest * .58, Z * .013, trim)


# Each scallop is seated in the actual lower cuff and wraps back toward
# the sleeve. Different textiles and weights produce different hem cuts.
func _tongues(cut: PackedVector3Array) -> void:
	for i in range(1, 8):
		var a := cut[i]
		var b := cut[i + 1]
		var depth: float = [.0, .0, .045, .061, .076, .088][quality]
		depth *= .76 + .24 * sin(PI * i / 8.)
		var drop := Vector3(.009, -depth, 0.)
		var inset := .06 if plated else .17
		var c := a.lerp(b, inset) + drop
		var d := a.lerp(b, 1. - inset) + drop
		var foot := c.lerp(d, .5) - UP * (.003 if plated else .021)
		var color := shell if metallic else dye
		_quad(a, b, d, c, color, metallic)
		_triangle(c, d, foot, trim, .22)
		if quality > 2:
			_wand(c, foot, .0036, trim)
			_wand(d, foot, .0036, trim)
		if quality == 5:
			var bead := foot + UP * .024 + X * .003
			_gem(bead, (d - c) * .29, UP * .017, X * .008, trim)


func _arch(crown: PackedVector3Array, lip: PackedVector3Array) -> void:
	# Follow the cap's outer semicircle. The ridged return seats both sides
	# of the raised guard into the same shoulder instead of an open plane.
	var previous := PackedVector3Array()
	for k in 10:
		var p := crown[k]
		if k > 0:
			_wand(crown[k - 1], p, .004, trim)
		if k % 2 == 1 and quality >= 2:
			_wand(lip[k], p, .004, trim)
		if quality < 4:
			continue
		var reach := sin(PI * k / 9.) * (1. if quality == 5 else .68)
		var ridge := p + Vector3(.038, .008, 0.) * reach
		var fold := lip[k].lerp(p, .48)
		ridge += UP * (.078 if plated else .046) * reach
		fold += X * .022 * reach
		var row := PackedVector3Array([p, ridge, fold, lip[k]])
		if k:
			for j in 3:
				_quad(
					previous[j],
					row[j],
					row[j + 1],
					previous[j + 1],
					shell.darkened(.08 * j),
					metallic
				)
			_wand(previous[1], ridge, .005, trim)
			if quality == 5:
				_wand(previous[2], fold, .004, trim)
			if k % 2 == 1:
				_wand(ridge, fold, .003, trim)
		previous = row
