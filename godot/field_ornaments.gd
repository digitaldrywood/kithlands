extends "res://field_armor.gd"
## Slot assembly and animated extremities.

const BOOK_TILT := Vector3(.26, -.24, .26)
const BOOK_OFFSET := Vector3(-.049, .012, .081)
const SHIELD_TILT := Vector3(.22, -.63, .04)
const SHIELD_OFFSET := Vector3(-.098, .043, .15)
const GUARD_OFFSET := Vector3(-.078, -.014, .093)

var guard_offset := GUARD_OFFSET

var _braced := false
var _links := PackedVector3Array()


static func palette(item: Dictionary, fallback: Color) -> Array[Color]:
	var swatch: Array = LIVERIES.get(item.get("set_name", ""), [])
	if swatch.is_empty():
		return [fallback, Color("a28a66"), Color("647a7d")]
	return [Color(swatch[0]), Color(swatch[1]), Color(swatch[2])]


# A first-rank item has a plain mount. Later ranks earn folded filigree.
static func level_tier(item: Dictionary) -> int:
	var level := int(item.get("level", 1))
	return 2 if level >= 8 else 1 if level >= 4 else 0


func build(
	section: String, item: Dictionary, rarity: int, tint: Color, accent: Color, profile := ""
) -> ArrayMesh:
	tool.begin(Mesh.PRIMITIVE_TRIANGLES)
	_braced = item.get("role", "") == "Tank"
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
	# Shared healer regalia takes its form from the wearer. A borrowed codex
	# becomes the Oathkeeper's sun shield without changing its saved set.
	if section == "off_hand" and item.role == "Healer" and item.get("form") == "Stonecut":
		family = "Dawnsteel"
	var swatch := palette({"set_name": family}, accent)
	rank = mini(
		4,
		(
			int(tier > 0)
			+ int(quality > 0)
			+ int(quality >= 3)
			+ int(quality >= 5)
			+ int(enhanced >= 2)
		)
	)
	dye = swatch[0]
	trim = Color("776451").lerp(swatch[1], minf(1., rarity * .27 + tier * .15))
	stone = swatch[2].lerp(tint, .13)
	if family == "Dawnsteel":
		shell = Color("c7d1d4")
		trim = trim.lerp(swatch[1], .53)
	else:
		shell = shell.lerp(dye, (.21 if metallic else .37) + rank * .043)
	socketed = not str(item.get("gem", "")).is_empty()
	enchanted = not str(item.get("enchant", "")).is_empty()
	match section:
		"head":
			_coronet(item.role, profile)
			if item.get("form") == "court_mask":
				for i in 14:
					var a := -.96+i*.137
					var start := Vector3(sin(a)*.174, .022, cos(a)*.182)
					var end := Vector3(sin(a+.137)*.174,.022,cos(a+.137)*.182)
					var edge := .11 if i in [0,1,6,7,12,13] else .044
					_quad(start,end,end-UP*edge,start-UP*edge,Color("efe1bc"),.24)
					_wand(start-UP*edge,end-UP*edge,.005,Color("ad7945"))
				_gem(Vector3(.0,.012,.185),X*.017,UP*.021,Z*.009,Color("82cef3"))
			if item.get("form") == "blue_feather":
				var base := Vector3(.134,.024,.059)
				var shaft := Vector3(.077,.215,-.145)
				_wand(base,base+shaft,.005,Color("b1ccca"),.02,.002)
				for i in 10:
					var start := base+shaft*(.08+i*.081)
					var width := sin((i+1)*PI/11.)
					for side in [-1.,1.]:
						_wand(start,start+shaft*.21+Vector3(0,.021,.033)*width*side,.012,Color("349ed7") if side>0 else Color("2858ad"),.02,.001)
			if item.get("form") == "bee_veil":
				_bee_veil()
		"shoulders":
			_shoulder()
			if item.get("form") == "whiteback_mantle":
				_whiteback()
		"cloak":
			_cloak(item.get("form") == "velvet_wing")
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
		"gaiter":
			# A narrow tucked shaft beneath the robe joins the sole to the shin.
			var ankle := _section(Vector3(0, -.416, -.005), X * .048, Z * .052)
			var calf := _section(Vector3(0, -.221, -.008), X * .062, Z * .067)
			_join(ankle, calf, shell)
			_join(calf, _section(Vector3(0, -.11, 0), X * .05, Z * .051), shell)
		"slipper":
			_shoe()
		"tail":
			_fin(false)
		"fluke":
			_fin(true)
		"iron_bulwark":
			_bulwark()
		"revel_horn":
			_revel_horn()
		"buckler":
			_buckler(item.role == "Healer", profile)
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
			_relic(item.get("form", ""), profile)
		"body":
			_coat(material)
		"charm":
			for j in tier:
				var p := Vector3(0, -.072 - j * .029, .014)
				_wand(p + UP * .026, p, .007, trim)
				_gem(p, X * .016, UP * .026, Z * .011, stone)
			_emblem(Vector3(0, -.04, .06), .023)
		"wrists":
			if item.get("form") == "pulse_glass":
				for i in 4:
					var at := Vector3(0.,-.077-.045*i,.104)
					_gem(at,X*(.045 if i in [0,3] else .016),UP*.015,Z*.016,Color("55fddc"),1.45)
			for j in tier:
				var at := -.106 - j * .107
				var p := Vector3(0., at, .107 - .014 * j)
				_gem(p, X * .017, UP * .025, Z * .011, trim)
			_emblem(Vector3(0., -.16, .108), .024)
	if item.get("form") == "newt_print" and section in ["gaiter", "feet"]:
		var copper := Color("f8873c")
		var center := Vector3(0, -.267, .055 if section == "gaiter" else .071)
		_gem(center, X*.027, UP*.022, Z*.011, copper)
		for i in 4:
			var angle := (i-1.5)*.46
			var ray := UP.rotated(Z,angle)
			_gem(center+ray*.045-Z*.003, X.rotated(Z,angle)*.007, ray*.017, Z*.008, copper)
	if section != "cloak":
		tool.index()
	return tool.commit()


func _cloak_point(t: float, h: float, velvet: bool) -> Vector3:
	# Shoulder gathers open into wider, less regular valleys. Bias the
	# cloth to one side so the large lower folds do not mirror each other.
	var side := absf(t)
	var shoulder := 1. - smoothstep(.0, .35, h)
	var ridge := 13. * t + 2.06 * h + .86 * sin(4.7*t - h)
	var ripple := sin(ridge) + .43 * sin(23. * t - 3.9 * h)
	var pleat := ripple * (.009 + .018 * h + .005 * shoulder)
	var width := .157 + .063 * smoothstep(.0, .33, h) + (.105 + .009 * tier + .009 * quality) * h
	var yoke := .049 * (1. - t*t) * shoulder
	var sweep := .031 * h * h * sin(3. * h - 1.)
	var reach := .636 + .073 * tier + .037 * quality + .028 * rank
	var cut := .046 * cos(PI * t)
	match family:
		"Weirguard":
			cut += .044 * cos(PI * t * 4)
		"Crag":
			cut = -.098 * smoothstep(.61, .77, side)
		"Dawnsteel":
			cut = .115 * (1. - side * side) + .036 * cos(PI * t * 3.)
		"Pinewatch":
			cut = .18 * (1. - absf(t))
		"Tideglass":
			cut += .067 * cos(PI * t * 5)
		"Frostpine":
			cut = .10 * cos(PI * t * 3) - .06 * absf(t)
		"Moondrop":
			cut = .176 * (sqrt(1.04 - t * t) - .2)
		"Ashwing":
			cut = .145 * sin(absf(t) * PI)
	if velvet:
		cut = .169 * sin(side * PI) - .043 * cos(side * 4. * PI)
		width += .054 * sin(h * PI)
	return Vector3(
		t * width + sweep,
		-.012 - reach * h - yoke + (.068 * t*t + pleat * .54) * h*h - cut * h*h*h*h,
		-.097 - .249 * h + (.053 + .036 * h) * t*t + pleat - .028 * sin(PI*h)
	)


func _cloak(velvet: bool) -> void:
	# A single, indexed cloth panel. Use both neighbouring pleats to
	# estimate the normal even at the edges of the embroidered border.
	const ACROSS := 48
	const DOWN := 18
	var code := -float(LIVERIES.keys().find(family) + 2)
	var grid := PackedVector3Array()
	for row in DOWN + 1:
		for col in ACROSS + 1:
			grid.append(_cloak_point(2. * col / ACROSS - 1., float(row) / DOWN, velvet))
	var stride := ACROSS + 1
	for row in DOWN + 1:
		for col in stride:
			var at := row * stride + col
			var dx := grid[at + int(col < ACROSS)] - grid[at - int(col > 0)]
			var dy := grid[at + stride * int(row < DOWN)] - grid[at - stride * int(row > 0)]
			var uv := Vector2(2. * col / ACROSS - 1., float(row) / DOWN)
			var cavity := .5 + .5 * sin(13. * uv.x + 2.06 * uv.y + .86 * sin(4.7 * uv.x - uv.y))
			var shade := .95 - .22 * cavity - .18 * (1. - smoothstep(.0, .22, uv.y))
			tool.set_normal(dx.cross(dy).normalized())
			var cloth := dye
			if velvet:
				var eye := Vector2(absf(uv.x)-.51, (uv.y-.63)*2.4).length()
				cloth = Color("78274a") if uv.y < .89 else Color("3e1939")
				if eye < .255:
					cloth = Color("1b273e") if eye < .149 else Color("dfa853")
				if eye < .069 or uv.y > .99 or absf(uv.x) > .96:
					cloth = Color("ffe3ac")
			tool.set_color(cloth.srgb_to_linear().darkened(1. - shade))
			tool.set_uv(Vector2(code, rank))
			tool.set_uv2(uv)
			tool.add_vertex(grid[at])
			if row < DOWN and col < ACROSS:
				for offset in [0, 1, stride + 1, stride + 1, stride, 0]:
					tool.add_index(at + offset)


# Build once per combination of garment and jewelry. Coat and fitted yoke
# share the same local coordinates, including on the shorter swimmer cut.
func fit_chain(coat: Mesh, yoke: Mesh) -> void:
	var shell_faces := PackedVector3Array()
	for layer in [coat, yoke]:
		if layer:
			shell_faces.append_array(layer.get_faces())
	if shell_faces.is_empty():
		return
	var surface := TriangleMesh.new()
	if not surface.create_from_faces(shell_faces):
		return
	for i in 13:
		var p := _link_rest(i)
		var depth := 0.
		# The chain straddles narrow seams. Sample between links, too.
		for offset: float in [-.5, 0., .5]:
			var sample := _link_rest(clampf(i + offset, 0., 12.))
			var hit := surface.intersect_segment(sample + Z, sample - Z)
			if hit:
				depth = maxf(depth, hit.position.z)
		if depth > 0.:
			p.z = depth + .01
		_links.append(p)
	# A taut segment bridges a high ridge instead of folding into the
	# seam at its base. Do not shift the pin buried under the collar.
	for i in range(2, 13):
		_links[i].z = maxf(_links[i].z, _links[i - 1].z - .023)
	for i in range(11, 0, -1):
		_links[i].z = maxf(_links[i].z, _links[i + 1].z - .022)


static func _link_rest(i: float) -> Vector3:
	var u := (1. + 11. * i / 12.) / 12.
	return Vector3(
		.143 * (1. - u),
		1.517 - .196 * (1. - pow(1. - u, 1.61)),
		.156 + .075 * sin(u * 1.55) + .024 * sin(PI * u)
	)


func _necklace() -> void:
	if _links.is_empty():
		for i in 13:
			_links.append(_link_rest(i))
	for side: float in [-1., 1.]:
		var mirror := Vector3(side, 1., 1.)
		var stud := _links[0] * mirror
		# Pin through the backing. This keeps both ends attached even
		# where the raised lapels stand proud of the coat.
		_wand(Vector3(stud.x, stud.y, .045), stud, .005, trim)
		_gem(stud, X * .014, UP * .016, Z * .011, trim)
		for i in range(1, 13):
			var p := _links[i] * mirror
			_wand(_links[i - 1] * mirror, p, .005, trim)
			if i % 2 == 0:
				_gem(p, X * .009, UP * .013, Z * .008, trim)
		for j in tier:
			var hook := _links[9 - 2 * j] * mirror
			var p := hook + Vector3(.004 * side, -.008, .014)
			_wand(hook, p, .004, trim)
			var axis := Vector3(.016 * side, -.052 - .012 * j, .011)
			_gem(p + axis * .56, X * .014, axis * .59, Z * .011, stone)
	var foot := _links[12] + Vector3(0., -.027, .012)
	_wand(_links[12], foot, .008, trim)
	_emblem(foot, .047)


# The imported hand owns every finger. Keep the inside open for its blend
# shapes and the equipment grip. These rows follow the back of the hand
# from the end of the sleeve to the first joint, in finger rest space.
func _glove_point(t: float, u: float, lift: float) -> Vector3:
	var angle := u * PI * .5
	var edge := sin(angle)
	var origin := Vector3(.026 + .01 * t, -.244 - .084 * t, .11 + .024 * t)
	origin.y += .014 * t * pow(maxf(0., -edge), 2.)
	var width := .048 + .017 * smoothstep(0., .75, t)
	var radial := Vector3(.043 * cos(angle), 0., width * edge)
	return origin + radial + radial.normalized() * lift


func _glove() -> void:
	var prior := PackedVector3Array()
	var back := Vector3.ZERO
	for j in 10:
		var t := j / 9.
		var row := PackedVector3Array()
		for i in 13:
			var u := i / 6. - 1.
			var cut := t
			var lift := .004
			if woven:
				cut += sin(PI * t) * u * .14
				lift += .004 if j % 3 == 2 else .001
			elif plated:
				cut -= (.055 + .10 * absf(u)) * t
				lift += .006 + .008 * (1. - absf(u)) + (.005 if j % 3 == 2 else 0.)
			elif metallic:
				cut -= (.062 - .04 * cos(u * TAU * 3.)) * t
			else:
				cut -= .13 * t * absf(u)
				lift += .004 if i in [2, 10] else 0.
			row.append(_glove_point(cut, u, lift))
		if prior:
			var finish := shell
			if woven or plated:
				finish = shell.lightened(.10) if j % 3 == 2 else shell
				if j % 3 == 0:
					finish = shell.darkened(.26)
			for i in 12:
				var seam := i in [0, 11] or (rank > 0 and j == 9)
				_quad(prior[i], prior[i + 1], row[i + 1], row[i], trim if seam else finish, metallic)
		if j == 4:
			back = row[6]
		if (j == 7 and tier >= 1) or (j == 1 and tier == 2):
			for i in range(1, 13):
				_wand(row[i - 1], row[i], .003, trim)
		prior = row
	if woven:
		for i in 12:
			_wand(prior[i], prior[i + 1], .0025, dye.lightened(.24), 0.)
	elif plated:
		for i in [3, 5, 7, 9]:
			var at := prior[i] + UP * .005
			var along := Vector3(.0, .0, .015)
			_gem(at, UP * .013, along, X * .011, shell.lightened(.24), metallic)
			_gem(at + X * .009, UP * .004, Z * .004, X * .003, trim)
	elif metallic:
		_mail_links()
	else:
		for side in [-1., 1.]:
			for i in 7:
				var t := .12 + i * .111
				var u: float = side * (.60 - .38 * t)
				var a := _glove_point(t, u, .006)
				var b := _glove_point(t + .111, u - side * .042, .006)
				_wand(a, b, .005, HIDE.darkened(.38), 0.)
				_wand(a + X * .004, a.lerp(b, .62) + X * .004, .0016, LINEN.darkened(.19), 0.)
		for i in [3, 6, 9]:
			_gem(prior[i] + UP * .009, UP * .005, Z * .005, X * .004, trim)
	_hand_setting(back, .026)


func _mail_links() -> void:
	for j in 4:
		var t := .20 + j * .19
		var count := 5 + j % 2
		for i in count:
			var u := (i - (count - 1.) * .5) * .245
			var tilt := .002 if j % 2 else -.002
			var last := _glove_point(t, u + .109, .007 + tilt)
			var inside := _glove_point(t, u + .069, .007 + tilt)
			for k in range(1, 9):
				var angle := TAU * k / 8.
				var lift := .007 + tilt * cos(angle) + .001 * sin(angle)
				var outer := _glove_point(t - .15 * sin(angle), u + .109 * cos(angle), lift)
				var inner := _glove_point(t - .098 * sin(angle), u + .069 * cos(angle), lift + .001)
				_quad(last, outer, inner, inside, STEEL if k <= 4 else shell.lightened(.12), metallic)
				last = outer
				inside = inner


# Fit the bezel to the outward X face, mirrored by the wrist harness.
# Both rings and gloves keep the finger side clear as the grip curls.
func _hand_setting(center: Vector3, radius: float) -> void:
	var span := radius * (.41 + quality * .093)
	var face := center + X * radius * .23
	_gem(center, UP * span, Z * span * 1.23, X * radius * .55, trim)
	if quality >= 2 or socketed:
		var inlay := stone if socketed else dye
		_gem(face, UP * span * .69, Z * span * .76, X * radius * .49, inlay)
	if quality >= 3:
		for side in [-1., 1.]:
			var wing: Vector3 = center + Z * side * span * 1.27
			_gem(wing, UP * span * .28, Z * span * .58, X * radius * .32, trim)
	for i in enhanced:
		var angle := TAU * i / enhanced
		var offset := UP * cos(angle) + Z * sin(angle)
		var pin := face + offset * span * .76
		_wand(pin - X * radius * .32, pin + X * radius * .34, radius * .127, LINEN)


func _ring() -> void:
	var p := Vector3(.051, -.334, .147)
	_wand(p, p - UP * .014, .017, trim, .22, .017)
	for j in tier:
		var edge := p - UP * (.002 + j * .01)
		_wand(edge, edge - UP * .002, .0185, dye)
	_hand_setting(p + Vector3(.017, -.007, .0), .012)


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
	var lining := _section(Vector3(0, -.441, .016), X * .032, Z * .037)
	var fold := _section(Vector3(0, -.421, .016), X * .063, Z * .071)
	var rim := _section(Vector3(0, -.385, .014), X * .082, Z * .086)
	var welt := _section(Vector3(0, -.375, .014), X * .087, Z * .092)
	_join(_section(Vector3(0, -.45, .016), X * .001, Z * .001), lining, DARK)
	_join(lining, fold, HIDE)
	_join(fold, rim, HIDE)
	_join(rim, welt, trim, .18)
	_join(welt, _section(Vector3(.0, -.15, 0), X * .103, Z * .107), shell, metallic)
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
	# Work down from the sash. A curved section fits over the skirt even
	# when each side of the apron follows a different leg on a long stride.
	for side: float in [-1., 1.]:
		var prev := PackedVector3Array()
		for j in 17:
			var row := PackedVector3Array()
			for u: float in [0., .065, .44, .56, .935, 1.]:
				row.append(_panel(side, j / 16., u))
			if j:
				for k in 5:
					var thread := k == 0 or k == 4 or j == 16 or (k == 2 and quality >= 3)
					var color := trim if thread else dye.lightened(.12 if k == 1 else .04)
					_quad(prev[k], row[k], row[k + 1], prev[k + 1], color, .16 if thread else 0.)
			prev = row
		_emblem(_panel(side, .82, .5) + Z * .012, .028)


func _panel(side: float, t: float, u: float) -> Vector3:
	var point := 1. - absf(u * 2. - 1.)
	var angle := side * (.251 + .48 * u + .16 * t)
	var radius := .205 + .138 * t + .011 * sin(PI * t)
	var depth := .165 + .067 * t
	var pleat := .011 * cos(16. * angle - .5 * t)
	return Vector3(
		(radius + pleat) * sin(angle),
		.986 - .638 * t - .077 * point * t * t,
		(depth + pleat) * cos(angle) + .023
	)


func _greave() -> void:
	# Closed upper shaft replaces the stock shin rather than leaving
	# the character's race-specific knee plate inside an open cylinder.
	var last := PackedVector3Array()
	for row in [
		Vector4(-.414, .036, .037, -.006),
		Vector4(-.395, .064, .065, -.007),
		Vector4(-.302, .071, .076, -.013),
		Vector4(-.226, .082, .084, -.012),
		Vector4(-.159, .091, .094, -.012),
		Vector4(-.084, .086, .09, .0),
		Vector4(-.05, .084, .086, .0),
		Vector4(-.024, .082, .083, .0),
		Vector4(-.015, .085, .087, .0),
		Vector4(-.006, .081, .082, .0),
		Vector4(.013, .079, .082, .0),
		Vector4(.05, .057, .068, .0),
		Vector4(.063, .001, .001, .0)
	]:
		var rim := _section(Vector3(0, row.x, row.w), X * row.y, Z * row.z)
		if last.size():
			if row.x > -.05:
				var lining := HIDE if metallic else shell.darkened(.12)
				_join(last, rim, Color(lining, 0.))
			else:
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
		# Fold back the gaiter along a shaped tongue above the lacing.
		var tab := Vector3(0, -.074, .095)
		var span := X * (.043 + .005 * quality)
		var end := tab - UP * (.028 + .009 * quality)
		_triangle(tab - span, tab + span, end, dye if woven else HIDE, .0)
		_wand(tab - span, tab + span, .008, HIDE)
		if quality >= 2:
			for side in [-1., 1.]:
				_wand(tab + span * float(side), end, .0037, trim)
		_emblem(tab, .021)
		for j in 3 + tier:
			var p := Vector3(0, -.301 + j * .043, .061 + j * .005)
			_wand(p - X * .041, p + X * .041 + UP * .021, .004, trim)
	else:
		var p := Vector3(0, -.012, .02)
		var height := .08 + .006 * tier
		var back := _section(p - Z * .012, UP * (height - .006), X * .093)
		var edge := _section(p, UP * height, X * .098)
		var ridge := _section(p + Z * .055, UP * height * .83, X * .083)
		var boss := _section(p + Z * .086, UP * .036, X * .042)
		_join(back, edge, trim, .2)
		_join(edge, ridge, shell.darkened(.1), metallic)
		_join(ridge, boss, shell, metallic)
		_join(boss, _section(p + Z * .096, UP * .001, X * .001), shell, metallic)
		_emblem(p + Z * .097, .022)
		if rank >= 2:
			_gem(
				Vector3(0, -.196, .087),
				X * .046,
				UP * .126,
				Z * .018,
				shell.lightened(.08),
				metallic
			)


func _shoe_ring(row: Vector4, rise := 0.) -> PackedVector3Array:
	var ring := PackedVector3Array()
	for i in 24:
		var angle := TAU * i / 24.
		var front := cos(angle)
		var side := sin(angle)
		var arc := smoothstep(.05, .85, front)
		var width := row.y * (1. + .13 * front)
		var point := Vector3(side * width, row.x, row.w + front * row.z)
		point += Vector3(side, .65 * front, front) * rise * arc
		ring.append(point)
	return ring


func _shoe() -> void:
	var bed := Vector4(-.112, .074, .145, .064)
	var last := _shoe_ring(bed)
	for i in last.size():
		_triangle(Vector3(0, bed.x, bed.w), last[i], last[i - 1], DARK, .0)
	var profile := [
		Vector4(-.094, .084, .155, .064),
		Vector4(-.087, .084, .155, .064),
		Vector4(-.077, .082, .152, .064),
		Vector4(-.062, .081, .148, .063),
		Vector4(-.047, .079, .138, .060),
		Vector4(-.034, .076, .122, .047),
		Vector4(-.021, .072, .106, .028),
		Vector4(-.006, .070, .093, .013),
		Vector4(.009, .068, .084, .003),
		Vector4(.024, .067, .074, -.006),
		Vector4(.044, .054, .058, -.007),
		Vector4(.059, .031, .036, -.006),
		Vector4(.066, .001, .001, -.006)
	]
	for j in profile.size():
		var row: Vector4 = profile[j]
		var cap := j >= 3 and j <= 4 + tier
		var ring := _shoe_ring(row, .003 if cap else 0.)
		if j == 0:
			_rounded_band(last, ring, DARK)
		elif j == 1:
			_rounded_band(last, ring, trim, .18)
		else:
			_rounded_band(last, ring, shell.lightened(.06) if cap else shell, metallic)
		last = ring
		if cap and j >= 4:
			var edge := _shoe_ring(row + Vector4(.002, 0., -.001, 0.), .006)
			_rounded_band(last, edge, trim, .18)
			last = edge
	_emblem(Vector3(0, -.06, .213), .012)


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


func _rim(profile: String) -> PackedVector3Array:
	var contour := PackedVector3Array()
	for i in 24:
		var angle := TAU * i / 24.
		var p := Vector3(sin(angle), cos(angle), 0.)
		match profile:
			"brin":
				p *= .98 / maxf(maxf(absf(p.x), absf(p.y)), (absf(p.x) + absf(p.y)) / 1.41)
			"mira":
				p.x *= .88 - .24 * absf(p.y)
				p.y *= 1.12 + .16 * absf(p.y)
			"oren":
				p.x *= .94 + .15 * p.y
				p.y *= 1.11
				p *= 1. + .095 * cos(6. * angle)
			"rook":
				p *= 1.06 if i % 3 == 0 else .91
				p.y *= 1.16
			"sol":
				p.x *= .97
				p.y *= 1.18 if p.y > 0. else 1. / maxf(.77, absf(p.y))
		contour.append(p)
	return contour


func _buckler(sun: bool, profile: String) -> void:
	var bronze := Color("b58a54")
	var iron := Color("52606b")
	var contour := _rim(profile)
	var edge := PackedVector3Array()
	var rear := PackedVector3Array()
	var lip := PackedVector3Array()
	var board := PackedVector3Array()
	var hub := PackedVector3Array()
	var boss := PackedVector3Array()
	var cap := PackedVector3Array()
	for p in contour:
		var spoke := p.normalized()
		edge.append(p * .217 + Z * .013)
		rear.append(p * .212 - Z * .012)
		lip.append(p * .201 + Z * .027)
		board.append(p * .185 + Z * .022)
		hub.append(spoke * .094 + Z * .052)
		boss.append(spoke * .082 + Z * .063)
		cap.append(spoke * .044 + Z * .105)
	_join(edge, rear, iron, .32)
	_join(lip, edge, bronze, .34)
	_join(board, lip, iron, .29)
	var paint := Color("482126") if sun else Color("18324a")
	match profile:
		"mira": paint = Color("186154")
		"oren": paint = Color("533522")
		"brin": paint = Color("432737") if sun else Color("293445")
		"rook": paint = Color("85291b")
		"sol": paint = Color("372146")
	var boss_metal := bronze if sun else iron
	for i in board.size():
		var panel := paint.lightened(.07) if not sun and i in [0, 1, 9, 10] else paint
		_quad(hub[i - 1], hub[i], board[i], board[i - 1], panel, .04)
	_join(boss, hub, bronze, .36)
	_join(cap, boss, boss_metal, .31)
	for i in cap.size():
		_triangle(cap[i], cap[i - 1], Z * .117, boss_metal, .31)
		_triangle(rear[i - 1], rear[i], Z * .027, HIDE, .04)
		if i % 3 == 0:
			var stud := lip[i] * .96
			_gem(stud, X * .009, UP * .009, Z * .009, bronze, .35)
		var direction := contour[i].normalized()
		var across := Vector3(direction.y, -direction.x, 0.)
		var base := hub[i] + Z * .002
		var tip := board[i] + Z * .003
		if sun and i % 2 == 0:
			var ridge := base.lerp(tip, .34) + Z * .014
			var gilding := bronze.lightened(.25)
			_triangle(base - across * .021, ridge, tip, gilding, .33)
			_triangle(base + across * .021, tip, ridge, bronze, .32)
			_triangle(base - across * .021, base + across * .021, ridge, bronze, .32)
		elif not sun and profile in ["mira", "oren"] and i % 4 == 0:
			var vein := (tip - base) * .5
			var mid := base + vein
			_gem(mid, across * .019, vein, Z * .012, Color("c3ba7c"), .21)
		elif not sun and profile == "brin" and i % 3 == 0:
			var mid := base.lerp(tip, .52)
			_gem(mid, across * .029, (tip - base) * .47, Z * .014, bronze, .34)
		elif not sun and profile == "hero" and i % 3 == 0:
			_wand(base, board[(i + 1) % board.size()] + Z * .003, .007, bronze, .27)
	if _braced:
		_guard_handle(contour[6].x * .212, .027, -.012)
	else:
		_shield_back(false, .013)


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
	if _braced:
		for i in shape.size():
			shape[i] = Vector2(shape[i].y, -shape[i].x)
	var spread := Vector3(.88 + tier * .12, .91 + tier * .085, 1.)
	for i in shape.size():
		var a: Vector3 = Vector3(shape[i - 1].x, shape[i - 1].y, 0) * spread
		var b: Vector3 = Vector3(shape[i].x, shape[i].y, 0) * spread
		_triangle(a, b, Z * .086, dye.lightened(.06 if i % 2 else 0.), .24)
		var rear := Z * .017
		_triangle(b - rear, a - rear, Z * .069, HIDE.darkened(.16 if i % 2 else .08), .04)
		_quad(b, a, a - rear, b - rear, STEEL, .22)
		_wand(a - rear, b - rear, .008, HIDE, .04)
		_wand(a, b, .018, trim)
		if rank:
			_wand(a * .895 + Z * .012, b * .895 + Z * .012, .006, LINEN)
		if tier == 2:
			_gem(a * .94 + Z * .016, X * .023, UP * .033, Z * .011, trim)
		if family == "Dawnsteel":
			var ray := (a + b) * .34
			var edge := Vector3(-ray.y, ray.x, 0.).normalized() * .023
			_gem(ray * .53 + Z * .067, edge, ray * .53 - Z * .031, Z * .008, trim)
		else:
			_wand(a * .68 + Z * .038, Z * .09, .009, trim, .24, .021)
	_emblem(Z * .113, .074)
	if _braced:
		_guard_handle(shape[0].x * spread.x, .069, -.017)
	else:
		_shield_back()


func _grimoire() -> void:
	# A sewn hand loop connects the back cover to the closed palm.
	var hold := -(Basis.from_euler(BOOK_TILT).inverse() * BOOK_OFFSET)
	_wand(hold - UP * .073, hold + UP * .073, .016, HIDE, .0)
	for side: float in [-1., 1.]:
		var seam := X * hold.x + UP * .106 * side - Z * .043
		_wand(hold + UP * .073 * side, seam, .016, HIDE, .0)
		_gem(seam, X * .022, UP * .023, Z * .009, trim)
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


func _revel_horn() -> void:
	var brass := Color("d59b46").lerp(trim, .21)
	var rim := Color("ffda8a")
	var previous := PackedVector3Array()
	for i in 19:
		var t := float(i) / 18.
		var angle := 2.45 * (t - .5)
		var radial := Vector3(-sin(angle), cos(angle), 0.)
		var p := Vector3(.19, .061, .045 * t) - radial * .2
		var radius := .014 + .027 * t + .066 * pow(t, 6.)
		var band := i in [1, 6, 13, 17]
		if band:
			radius += .006
		var ring := _section(p, radial * radius, Z * radius)
		if i:
			_join(previous, ring, rim if band else brass, .32)
		previous = ring
		if i in [3, 15]:
			_wand(p, X * p.x - Z * .073, .016, HIDE)
			_emblem(p + Z * radius, .026)
		if i == 18:
			var edge := _section(p, radial * (radius - .012), Z * (radius - .012))
			_join(ring, edge, rim, .31)
			var throat := p - Vector3(cos(angle), sin(angle), 0.) * .09
			_join(edge, _section(throat, radial * .026, Z * .026), Color("592e19"), .13)
			_wand(throat - X * .01, throat, .029, DARK)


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


func _bulwark() -> void:
	var width := .203 + .022 * tier
	var height := .323 + .031 * tier
	var ridge := .084
	var iron := STEEL.lerp(dye, .32).darkened(.32)
	var shape := [Vector2(0., 1.), Vector2(.72, 1.), Vector2(1., .8), Vector2(1., -.62), Vector2(.69, -.92), Vector2(0., -1.)]
	for side: float in [-1., 1.]:
		var across := UP * side * width - Z * ridge
		var middle := Z * ridge
		for i in range(1, shape.size()):
			var a: Vector3 = middle + across * shape[i - 1].x + X * height * shape[i - 1].y
			var b: Vector3 = middle + across * shape[i].x + X * height * shape[i].y
			_triangle(a, b, middle, iron, .31)
			_triangle(b - Z * .014, a - Z * .014, middle - Z * .014, DARK, .22)
			_quad(b, a, a - Z * .014, b - Z * .014, STEEL, .25)
			_wand(a, b, .014, trim)
			if rank:
				_wand(a.lerp(middle, .11) + Z * .004, b.lerp(middle, .11) + Z * .004, .004, STEEL)
		for row: float in [-.51, .58]:
			var base := middle + X * height * row + Z * .004
			var tip := base + across - X * .048
			var band := X * (.015 + .003 * tier)
			_quad(base + band, tip + band, tip - band, base - band, DARK, .22)
			_wand(base + band, tip + band, .005, STEEL)
			for at: float in [.18, .78]:
				_gem(base.lerp(tip, at) + Z * .004, UP * .01, X * .01, Z * .012, trim)
		if tier:
			var point := middle + across * .42 + Z * .007
			_gem(point, across * .105, X * height * .29, Z * .015, dye, .28)
	_wand(Z * ridge - X * height, Z * ridge + X * height, .016, STEEL)
	_emblem(Z * .107, width * .36)
	_guard_handle(width, ridge - .014, ridge - .014, ridge / width)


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
	if _braced:
		_guard_handle(radius, .084)
	else:
		_shield_back(frost)


func _guard_handle(radius: float, peak: float, rim := 0., fold := 0.) -> void:
	var wrist := Basis.from_euler(SHIELD_TILT).inverse()
	var center := wrist * -guard_offset
	var axis := wrist * Z
	var slope := (peak - rim) / radius
	_wand(center - axis * .119, center + axis * .096, .009, HIDE, .04)
	for side: float in [-1., 1.]:
		var along := axis * side
		var end := center + along * (.119 if side < 0. else .096)
		var normal := Vector3(side * slope, 0., 1.).normalized()
		var seat := Vector3(side * .112, 0., peak - .112 * slope)
		var foot := seat - normal * .018
		var elbow := end - wrist * X * .086 if side < 0. else foot
		var across := UP.cross(elbow - end).normalized()
		var ear := _section(end, UP * .017, across * .012)
		if side < 0.:
			var joint := _section(elbow, UP * .017, X * .012)
			_join(ear, joint, STEEL.darkened(.33), .29)
			ear = joint
		var base := _section(foot, UP * .025, UP.cross(normal) * .014)
		_join(ear, base, STEEL.darkened(.33), .29)
		_wand(end - along * .019, end + along * .007, .016, trim, .26)
		if fold:
			var rim_points := _section(seat, UP * .032, X * .032)
			for i in rim_points.size():
				rim_points[i].z -= absf(rim_points[i].y) * fold
			var plate := _section(foot, UP * .032, X * .032)
			_join(rim_points, plate, trim, .26)
			for i in plate.size():
				_triangle(foot, plate[i], plate[i - 1], trim, .26)
		else:
			_wand(seat + normal * .001, foot, .032, trim, .26)
		_gem(end + along * .007, wrist * X * .01, wrist * UP * .01, along * .005, STEEL, .32)


func _shield_back(small := false, depth := .061) -> void:
	# The boss stands proud of the wrist. Bring its leather grip back to
	# the shared palm centre, even as the elbow and forearm turn in a brace.
	var hold := (
		Vector3.ZERO if small else -(Basis.from_euler(SHIELD_TILT).inverse() * SHIELD_OFFSET)
	)
	var wing := .084 if small else .098
	_wand(hold - UP * wing, hold + UP * wing, .021, HIDE, .04)
	for side: float in [-1., 1.]:
		var end := hold + UP * wing * side
		var foot := UP * wing * side + Z * (.056 if small else depth)
		_wand(end, foot, .016, trim, .24)
		_wand(end, end - UP * .028 * side, .024, trim)
		_wand(foot - Z * .021, foot + Z * .015, .034, STEEL)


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
func _relic(form: String, career: String) -> void:
	if form == "Longbow" and career == "Skald":
		_harp_rims()
		return
	if form == "Stonecut" and career == "Oathkeeper":
		_sun_guard()
		return
	if form == "Craghammer" and career == "Ironbound":
		_maul()
		return
	var seal := Vector3(0, .172, .035)
	match form:
		"Craghammer":
			seal = Vector3(0, .345, .037)
		"Tideflask":
			seal = Vector3(0, .185, .092)
		"Longbow":
			seal = Vector3(.015, .196, .039)
		"Starfall":
			seal = Vector3(0, .411, .039)
		"Linden":
			seal = Vector3(0, .411, .039)
			_wand(Vector3(-.04, .39, 0.), Vector3(.04, .432, 0.), .012, trim)
		"Briarhook":
			seal = Vector3(0, .39, .047)
			_wand(UP * .37, UP * .409, .046, trim, .22, .049)
	_emblem(seal, .026)
	if rank == 0:
		return
	var height := .031 + .014 * rank + .007 * quality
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
			"Starfall":
				var root := Vector3(0., .566, 0.)
				var elbow := Vector3((.162 + height * .32) * s, .725, 0.)
				_wand(root, elbow, .019, trim, .23, .012)
				_wand(elbow, Vector3(.122 * s, .81, 0.), .012, trim, .23, .007)
				for j in 1 + tier:
					var ray := root.lerp(elbow, .5 + .24 * j)
					var axis := Vector3(.052 * s, .046 + height * .43, 0.)
					_gem(ray + axis * .56, Vector3(-.018 * s, .013, 0.), axis * .68, Z * .021, stone if j == tier else trim)
			"Linden":
				var foot := Vector3(0., .468, .012 * s)
				var fork := Vector3(-.083, .662, .055 * s)
				_wand(foot, fork, .016, trim, .21, .011)
				_wand(fork, Vector3(0., .738, .019 * s), .011, trim, .21, .006)
				for j in 1 + tier:
					var bud := foot.lerp(fork, .39 + .29 * j)
					var leaf := Vector3(-.077 - height * .45, .03 + j * .023, .023 * s)
					_gem(bud + leaf * .48, Vector3(.012, .026, 0.), leaf * .55, Z * .012, stone)
					_wand(bud, bud + leaf * .92 + Z * .007 * s, .006, trim, .22, .002)
			"Briarhook":
				var prior := Vector3(0., .38, s * .031)
				for j in range(1, 13):
					var a := j * PI / 6.
					var here := Vector3(s * sin(a) * .05, .38 + j * .031, s * cos(a) * .058)
					here.x += maxf(0., here.y - .55) * .17
					_wand(prior, here, .009, trim, .24)
					if j % 4 == 1 and j <= 1 + 4 * tier:
						var thorn := Vector3((.076 + .013 * rank) * s, -.052 - height * .35, .072 * s)
						var barb := here + thorn * .65
						_wand(here, barb, .018, trim, .24, .023)
						_gem(barb + thorn * .19, Z * .021, thorn * .46, UP * .026, stone)
					prior = here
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


func _harp_rims() -> void:
	_emblem(Vector3(-.045, .245, .042), .028)
	for s: float in [-1., 1.]:
		var start := Vector3(-.046, .25 * s, 0.)
		var bridge := Vector3(-.104 - rank * .014, .399 * s, 0.)
		var end := Vector3(.048, .565 * s, 0.)
		_wand(start, bridge, .013, trim, .24, .009)
		_wand(bridge, end, .009, trim, .24, .016)
		for j in tier + 1:
			var peg := bridge.lerp(end, .22 * j)
			_wand(peg, Vector3(-.047 + j * .009, peg.y, 0.), .005, trim)
			_gem(peg, X * .017, UP * .026, Z * .023, stone)


func _sun_guard() -> void:
	_emblem(Vector3(0., .218, .078), .041)
	for s: float in [-1., 1.]:
		var end := Vector3((.175 + .017 * rank) * s, .156, 0.)
		var hinge := Vector3(s * .131, .201, 0.)
		_wand(hinge, end, .024, trim, .24, .013)
		_gem(end, X * .023, UP * .028, Z * .019, stone)
		for j in tier + 1:
			var origin := hinge.lerp(end, .42 * j)
			var ray := Vector3(s * (.034 + j * .007), -.047 - rank * .007, 0.)
			_gem(origin + ray * .42, Vector3(.016 * s, .009, 0.), ray * .62, Z * .015, trim)


func _maul() -> void:
	_emblem(Vector3(0., .343, .034), .033)
	for s: float in [-1., 1.]:
		var end := .269 + rank * .012
		var rim := Vector3(end * s, .575, 0.)
		var cheek := _section(Vector3(.189 * s, .575, 0.), UP * .157, Z * .136)
		var lip := _section(rim, UP * .169, Z * .142)
		_join(cheek, lip, DARK, .22)
		_join(lip, _section(rim + X * s * .021, UP * .134, Z * .116), STEEL, .28)
		_wand(rim, rim + X * s * .027, .131, STEEL, .28, .12)
		for j in tier + 1:
			var collar := Vector3((.192 + j * .034) * s, .575, 0.)
			var band := _section(collar, UP * .17, Z * .148)
			var edge := _section(collar + X * s * .017, UP * .17, Z * .148)
			_join(_section(collar - X * s * .005, UP * .15, Z * .13), band, trim, .25)
			_join(band, edge, trim, .25)
			_join(edge, _section(collar + X * s * .022, UP * .15, Z * .13), trim, .25)
		_wand(Vector3(0., .327, 0.), Vector3(.184 * s, .47, 0.), .013, trim, .23, .024)


func _bee_veil() -> void:
	var cord := Color("d4a668")
	var net := Color("6e5945")
	for row in 4:
		var prev := Vector3.ZERO
		for i in 13:
			var angle := (i-6)*.19635
			var radius := .198+.003*row
			var at := Vector3(radius*sin(angle),.021-.058*row,radius*cos(angle))
			if i:
				_wand(prev, at, .006 if row==0 else .002, cord if row in [0,3] else net, .02)
			if row == 0:
				_wand(at, at + Vector3(.009*sin(angle),-.174,.009*cos(angle)), .0017, net, .02)
				if i % 3 == 0:
					_wand(at, Vector3(at.x*.68,.026,at.z*.68), .005, cord)
			prev = at


func _whiteback() -> void:
	var ivory := Color("f5dec0")
	for layer in 3:
		var r := .171 + .019*layer
		for j in 7:
			var angle := (j-3)*.51
			var radial := X.rotated(UP,angle)
			var along := Z.rotated(UP,angle)
			var tip := (radial*.82 + UP*.57).normalized()
			var root := X*.039+radial*r+UP*(.086-layer*.061)
			_gem(root,along*.061,UP*.073,radial*.044,ivory.darkened(.083*layer),.11)
			_wand(root+radial*.038,root+radial*.048+tip*.036,.015,Color("a75b37"),.19,.004)
			if layer==0 and j%2==1:
				_wand(root,root+tip*.106,.037,ivory,.11,.007)
