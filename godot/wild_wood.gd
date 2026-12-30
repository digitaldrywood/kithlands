extends RefCounted

const Carving = preload("res://wild_carving.gd")
const Salt = preload("res://wild_salt.gd")
const BARK := "513425"
const OAK := "855337"
const PINE := "bd8752"
const BRASS := "d8a447"
const TAR := "3b4142"
const PLASTER := "d1af76"
const ROPE := "edcf93"
const FOLIAGE := ["294427", "485d2e", "788735", "9c8431"]
var _cottages := []
var _roots := {}
var _rides := {}
var _pulls := {}
var _coil: MeshInstance3D
var _trucks := []
var _wheel: MeshInstance3D


var _bridges := []
var _spouts := {}
var _sprout: MeshInstance3D
var _smoke: CPUParticles3D
var _canopy: MeshInstance3D
var _goods := {}
var _bell: MeshInstance3D
var _baffles := {}
var _stalls := {}
var _nurseries := {}
var _lanterns := {}
var _watch_positions := {}
var _rescue := []
var _family_at := ""


func _house(land, side: int, ridge := false) -> void:
	var c := Carving.new("cottage" + str(side))
	var tint := "5b7765" if side < 0 else "296a99" if ridge else "954636"
	var slate := "503a31" if side < 0 else "464952"
	c.slab(Vector3(0., .1, 0.), Vector3(6.2, .34, 5.1), BARK)
	c.slab(Vector3(0., 1.86, 0.), Vector3(5.47, 3.1, 4.56), PLASTER)
	for s in [-1., 1.]:
		for z in [-2.18, 0., 2.21]:
			c.beam(Vector3(s * 2.73, .2, z), Vector3(s * 2.73, 3.48, z), .157, BARK)
		c.slab(Vector3(1.81 * s, 1.89, 2.32), Vector3(1.08, 1.27, .14), BARK)
		for x in [-.212, .212]:
			for y in [1.61, 2.17]:
				c.slab(Vector3(1.81 * s + x, y, 2.4), Vector3(.36, .495, .036), "ffd98b")
		c.slab(Vector3(s * 1.8, 1.18, 2.45), Vector3(1.43, .18, .61), tint)
		for i in 4:
			c.crag(Vector3(1.81 * s + .312 * i - .47, 1.34, 2.55), Vector3(.18, .21, .17), FOLIAGE, 6)
		for z in [-2.4, .4, 2.39]:
			c.beam(Vector3(s * 2.2, -.2, z), Vector3(s * 2.2, .36, z), .26, OAK)
		for row in 9:
			var p := Vector3((3.13 - row * .38) * s, 3.18 + row * .32, 0.)
			c.slab(p, Vector3(.78, .19, 6.1), slate, 0., -s * .71)
			c.slab(p + Vector3(0., .124, 0.), Vector3(.69, .11, 5.96), "747736" if row < 4 else "59602d", 0., -s * .71)
		c.beam(Vector3(s * 3.54, 2.91, 3.06), Vector3(0., 6.01, 3.06), .145, OAK)
		c.beam(Vector3(s * 2.73, 3.23, 2.44), Vector3(s * 1.32, 2.43, 2.44), .103, BARK)
		c.beam(Vector3(.87 * s, .18, 2.45), Vector3(.87 * s, 2.55, 2.45), .114, BARK)
		c.beam(Vector3(s * 3., -.19, -2.15), Vector3(s * 3., -.19, 3.), .28, OAK)
	for row in 7:
		c.slab(Vector3(0., 3.55 + row * .33, 0.), Vector3(5.4 - row * .765, .333, 4.52), OAK)
	for y in [.42, 3.32]:
		c.slab(Vector3(0., y, 2.35), Vector3(5.68, .203, .2), BARK)
	for x in 7:
		c.slab(Vector3((x - 3) * .224, 1.45, 2.36), Vector3(.216, 2.22, .15), tint)
	c.slab(Vector3(0., 2.65, 2.42), Vector3(2.18, .23, .47), BARK)
	c.beam(Vector3(.53, 1.43, 2.45), Vector3(.53, 1.43, 2.61), .093, BRASS)
	c.beam(Vector3(0., 4.31, 2.27), Vector3(0., 4.31, 2.39), .623, BARK, .623, 14)
	c.beam(Vector3(0., 4.31, 2.39), Vector3(0., 4.31, 2.42), .48, "ffd18a", .48, 14)
	c.slab(Vector3(0., 4.31, 2.45), Vector3(.088, 1., .065), BARK)
	c.slab(Vector3(0., 4.31, 2.45), Vector3(1., .09, .065), BARK)
	for i in 9:
		c.slab(Vector3(1.62, 4.05 + i * .35, -1.33), Vector3(.87, .342, .86), "76544b" if i % 2 else "926551")
	c.slab(Vector3(1.62, 7.2, -1.33), Vector3(1.15, .27, 1.11), BARK)
	if ridge:
		var base := Vector3(side * 34., 0., 1713.4)
		base.y = land.footing.height(base)
		Salt.add(land, c, base)
		return
	_cottages.append(Salt.add(land, c, Vector3(side * 28., 0., 1762.2)))
	var roots := Carving.new("tangle" + str(side))
	for i in 7:
		var pos := Vector3(i * .98 - 3., -.21, -4.)
		for j in 7:
			var end := pos + Vector3(.44 * sin(i + j), .51 * cos(.74 * j), 1.47)
			roots.beam(pos, end, .59 - .076 * j, OAK if i % 2 else BARK, .51 - .076 * j)
			if j == 3:
				roots.beam(pos, pos + Vector3(.57, 1.43, .67), .213, OAK, .041)
				roots.crag(pos + Vector3(.57, 1.52, .67), Vector3(.72, .63, .71), FOLIAGE)
			pos = end
	_roots[side] = Salt.add(land, roots, Vector3(side * 28., 0., 1762.2))
	var crossing := Carving.new("cradle" + str(side))
	for dx in [-1.06, 1.06]:
		crossing.rope(Vector3(dx, 2.25, 0.), Vector3(dx, 2.25, 28.), .79, .072, ROPE)
		for z in [0., 28.]:
			crossing.beam(Vector3(dx, -.4, z), Vector3(dx, 2.59, z), .147, OAK)
			crossing.beam(Vector3(dx, 2.32, z), Vector3(dx, 2.53, z), .163, BRASS)
	for j in 9:
		crossing.slab(Vector3(0., .31, .32 * j), Vector3(2.32, .146, .3), PINE)
	_rides[side] = Salt.add(land, crossing, Vector3(side * 28., 0., 1776.))
	var pull := Carving.new("alarm" + str(side))
	for z in [0., 28.]:
		var base := Vector3(-1.06 * side, 0., z)
		pull.beam(base, base + Vector3.UP * 2.91, .125, OAK)
		pull.beam(base + Vector3.UP * 2.81, base + Vector3(-side * .96, 2.81, 0.), .085, BRASS)
		var crown := base + Vector3(-side * .68, 2.73, 0.)
		pull.beam(crown, crown + Vector3.DOWN * .34, .12, BRASS, .22, 12)
		pull.beam(crown + Vector3.DOWN * .34, crown + Vector3.DOWN * .42, .22, "e6b253", .31, 12)
		pull.beam(crown + Vector3.DOWN * .42, crown + Vector3.DOWN * 1.66, .03, ROPE)
		pull.beam(crown + Vector3.DOWN * 1.56, crown + Vector3.DOWN * 1.86, .07, "bd4424")
	_pulls[side] = Salt.add(land, pull, Vector3(side * 28., 0., 1776.))
	_pulls[side].hide()
	if not is_instance_valid(_coil):
		var cord := Carving.new("turn_mark")
		var prev := Vector3(.26, .16, 0.)
		for i in range(1, 61):
			var angle := TAU * i / 20.
			var end := Vector3(cos(angle), 0., sin(angle)) * (.26 + i * .006) + Vector3.UP * .16
			cord.beam(prev, end, .058, ROPE, .058, 5)
			prev = end
		cord.beam(Vector3.ZERO, Vector3.UP * 1.21, .078, OAK)
		cord.slab(Vector3(.24, .99, 0.), Vector3(.54, .28, .036), "c34826")
		cord.slab(Vector3(.24, .98, 0.), Vector3(.09, .26, .052), "ffce77")
		_coil = Salt.add(land, cord, Vector3.ZERO)
		_coil.hide()


func refresh(state: Dictionary) -> void:
	var shelter: String = state.get("shelter", "")
	for id in _lanterns:
		if is_instance_valid(_lanterns[id]):
			_lanterns[id].visible = id == shelter
	_family_at = "toll_pier_wood_litter" if state.get("family", false) else shelter
	if _family_at.is_empty():
		for visitor in _rescue:
			visitor.rig.hide()
	if state.is_empty() or _cottages.is_empty():
		return
	var moved: bool = state.stage == 3 and state.route == 2
	var access: int = -int(state.side) if moved else int(state.side)
	if is_instance_valid(_bell):
		_bell.rotation.z = .39 if state.get("alarm", false) else -.13 if state.get("hush", false) else 0.
	for i in _nurseries:
		if is_instance_valid(_nurseries[i]):
			_nurseries[i].visible = state.get("nursery", 0) == i
	for i in _stalls:
		_stalls[i].visible = state.get("lodging", 0) == i
	for i in _baffles:
		_baffles[i].visible = state.get("baffle", 0) == i
	if is_instance_valid(_smoke):
		_smoke.emitting = state.get("smoke", 0) > 0
	if is_instance_valid(_canopy):
		_canopy.visible = state.get("stall", false)
	for i in _goods:
		_goods[i].visible = state.get("batch", 0) == i
	for index in _spouts:
		_spouts[index].visible = state.get("water", 0) == index
	for deck in _bridges:
		deck.visible = state.get("footbridge", false)
	if is_instance_valid(_sprout):
		_sprout.visible = state.get("awake", false)
	for truck in _trucks:
		truck.visible = state.get("tram", false)
	if is_instance_valid(_wheel):
		_wheel.rotation.z = -float(state.get("tension", 0)) * PI * .125
	for house in _cottages:
		house.position.x = signf(house.position.x) * (35. if moved else 28.)
		house.position.z = 1803.2 if moved else 1762.2
	if is_instance_valid(_coil):
		_coil.visible = state.has("tug")
		if _coil.visible:
			_coil.position = Vector3(state.tug.x, 0., state.tug.z)
	for side in _roots:
		_roots[side].visible = moved or (state.stage in [1, 2] and side == state.side)
		_roots[side].position.z = 1762.2 if moved else 1766.1
		var pull := int(state.get("pull", 0))
		_pulls[side].visible = pull > 0 and side == -access
		_rides[side].visible = state.open and (side == access or pull == 2)


static func position_for(site: Dictionary) -> Vector3:
	var key: String = site.id.trim_prefix("toll_pier_wood_")
	if key in ["cart", "home"]:
		return Vector3(site.x + 2.55, 0., site.z - 2.75)
	if key.ends_with("_north") or key.ends_with("_south"):
		return Vector3(site.x - 2.17, 0., site.z)
	return Vector3(site.x, 0., site.z - 1.51)


func place(land, site: Dictionary) -> void:
	var key: String = site.id.trim_prefix("toll_pier_wood_")
	var c := Carving.new(site.id)
	var at := position_for(site)
	at.y = land.footing.height(at)
	if key in ["pins", "rack", "heel", "sledge", "wedges", "splitlog", "oilpot", "litter", "millrest", "bellrest"]:
		_night_watch(c, key, land, site.id, at)
		Salt.add(land, c, at)
		return
	if key in ["classbed", "pearbed", "glint", "shade"]:
		_nursery(land, c, at, key)
		return
	if key in ["floodmark", "seedbed", "docket", "spool", "den", "lease", "clinic", "pantry"]:
		_lodging(c, key, land, at)
		Salt.add(land, c, at)
		return
	if key in ["winchlift", "basketlift", "tally", "plug", "spill", "basketry", "label", "head", "inlet", "rill", "knife", "twig", "stool", "striker"]:
		_well(c, key)
		Salt.add(land, c, at)
		return
	if key == "home":
		for side in [-1, 1]:
			_house(land, side)
	if key in ["desk", "linen"]:
		var side := -1 if key == "desk" else 1
		_house(land, side, true)
		for x in [-.88, .88]:
			c.beam(Vector3(x, 0., 0.), Vector3(x, 2.2, 0.), .109, OAK)
		c.slab(Vector3.UP * 2.16, Vector3(2.36, .17, .19), BARK)
		if side < 0:
			c.slab(Vector3.UP * 1.42, Vector3(1.65, 1.23, .13), TAR)
			for i in 5:
				c.slab(Vector3(0., .98 + i * .21, .08), Vector3(.87 + .19 * sin(i), .038, .05), ROPE)
		else:
			for i in 3:
				c.slab(Vector3(.53 * (i - 1), 1.42, 0.), Vector3(.48, 1.46, .07), "76aeb9" if i else ROPE)
		var stream := Carving.new("water" + key)
		var end := Vector3(1.43 * side, .46, .26)
		stream.beam(end, end + Vector3.UP * 1.17, .064, "76c6e2")
		stream.beam(end, end + Vector3.DOWN * .38, .337, "65b4cd")
		_spouts[1 if side == -1 else 2] = Salt.add(land, stream, at)
		c.beam(Vector3(1.43 * side, .01, .26), end, .32, OAK, .397)
		c.beam(end + Vector3.UP * 1.17, Vector3(.88 * side, 1.63, .26), .105, BRASS)
	elif key in ["west_span", "east_span"]:
		var sign_x := 1. if key == "west_span" else -1.
		var deck := Carving.new(key + "_deck")
		for i in 28:
			var x := sign_x * (.285 + .57 * i)
			deck.slab(Vector3(x, .13, 0.), Vector3(.55, .21, 2.15), OAK if i % 2 else PINE)
			if i % 4 == 0:
				deck.beam(Vector3(x, -.12, -.93), Vector3(x, 1.13, -.93), .12, BARK)
				deck.rope(Vector3(x, 1.03, -.93), Vector3(x + sign_x * 2.28, 1.03, -.93), .22, .047, ROPE)
		_bridges.append(Salt.add(land, deck, Vector3(site.x, at.y, site.z)))
		c.beam(Vector3.ZERO, Vector3.UP * 1.37, .19, BARK)
		c.slab(Vector3.UP * 1.13, Vector3(1.53, .43, .18), PINE)
	elif key in ["gong", "echo"]:
		var scale := 1. if key == "gong" else .64
		for s in [-1., 1.]:
			var foot := Vector3(1.21 * s * scale, -.26, 0.)
			c.beam(foot, foot + Vector3.UP * 3.99 * scale, .156, BARK)
			c.beam(foot + Vector3.UP * scale * 2., Vector3(.21 * s, 3.39, 0.) * scale, .096, OAK)
		c.slab(Vector3.UP * 3.39 * scale, Vector3(3.36, .29, .33) * scale, BARK)
		var bell := Carving.new("strike" + key)
		var lip := Vector3.DOWN * 1.72
		for j in 8:
			var at_y := Vector3.DOWN * (.39 + j * .17)
			var radius := .52 + pow(j / 7., 3.) * .38
			bell.beam(at_y * scale, (at_y + Vector3.DOWN * .183) * scale, radius * scale, BRASS if j in [1, 6, 7] else "957239", (radius + .043) * scale, 16)
		bell.beam(Vector3.ZERO, lip * scale * 1.13, .091, TAR)
		bell.beam(lip * scale * 1.09, lip * scale * 1.23, .185, TAR)
		var anchor := at + Vector3.UP * 3.35 * scale
		var chime := Salt.add(land, bell, anchor)
		if key == "gong":
			_bell = chime
			for i in [1, 2]:
				var token := Carving.new("baffle" + str(i))
				token.slab(Vector3(.015, 1.91, .0), Vector3(.38, .82, .35), ROPE if i == 1 else BRASS)
				_baffles[i] = Salt.add(land, token, at + Vector3.RIGHT * 1.21)
	elif key in ["dial", "sun"]:
		c.beam(Vector3.DOWN * .24, Vector3.UP * .94, .77, TAR, .49, 9)
		c.beam(Vector3.UP * .94, Vector3.UP * 1.16, 1.02, BRASS, 1.02, 16)
		for j in 12:
			var a := TAU * j / 12.
			c.slab(Vector3(.77 * sin(a), 1.17, .77 * cos(a)), Vector3(.073, .06, .29), BARK, a)
		c.beam(Vector3.UP * 1.14, Vector3(.12, 1.84, -.28), .116, TAR, .023)
	elif key in ["loft", "cage", "felt"]:
		for s in [-1., 1.]:
			c.beam(Vector3(.84 * s, 0., 0.), Vector3(.84 * s, 2.96, -.65), .09, BARK)
		if key == "loft":
			for i in 9:
				c.slab(Vector3(0., i * .35, -.077 * i), Vector3(1.72, .103, .175), OAK)
			c.slab(Vector3(0., 2.98, -1.72), Vector3(3.16, .17, 2.58), PINE)
			for s in [-1., 1.]:
				c.beam(Vector3(1.16 * s, -.11, -2.51), Vector3(1.16 * s, 3., -2.51), .124, BARK)
		elif key == "cage":
			for i in 11:
				var x := .16 * i - .8
				c.beam(Vector3(x, .09, .47), Vector3(x * .08, 2.48, -.07), .046, PINE)
			for i in 8:
				c.slab(Vector3(0., .16 + .287 * i, .461 - .059 * i), Vector3(1.73 - .18 * i, .064, .054), OAK)
		else:
			for j in 4:
				c.beam(Vector3(-.89, .37 + .51 * j, -.19), Vector3(.89, .37 + .51 * j, -.19), .237, ROPE if j % 2 else TAR)
	elif key in ["smoker", "split_hive", "kettle"]:
		for i in 7:
			var radius := .58 + .17 * sin(i * .47)
			var foot := Vector3.UP * (i * .19)
			c.beam(foot, foot + Vector3.UP * .17, radius, "cb923a" if key == "split_hive" else TAR if key == "kettle" else "a05134", radius, 11)
		if key == "split_hive":
			c.slab(Vector3(0., .52, .71), Vector3(.46, .14, .14), BARK)
			c.slab(Vector3(0., 1.41, 0.), Vector3(1.82, .12, 1.61), BARK, .08, .12)
			_smoke = CPUParticles3D.new()
			var cloud := SphereMesh.new()
			cloud.radius = .22
			cloud.height = .38
			cloud.radial_segments = 7
			cloud.rings = 4
			var haze := StandardMaterial3D.new()
			haze.transparency = BaseMaterial3D.TRANSPARENCY_ALPHA
			haze.albedo_color = Color(.8, .78, .67, .27)
			cloud.material = haze
			_smoke.mesh = cloud
			_smoke.amount = 9
			_smoke.lifetime = 1.9
			_smoke.gravity = Vector3(.32, .61, -.18)
			_smoke.direction = Vector3.UP
			_smoke.initial_velocity_min = .58
			_smoke.initial_velocity_max = .86
			_smoke.emitting = false
			_smoke.position = at + Vector3(0., .53, .97)
			land._scenery(_smoke)
		elif key == "smoker":
			c.beam(Vector3.UP * 1.28, Vector3.UP * 1.83, .59, BRASS, .19)
		else:
			c.beam(Vector3.UP * 1.29, Vector3.UP * 1.32, .54, "d8942b", .54, 12)
			c.beam(Vector3.UP * 1.21, Vector3(.58, 2.19, .27), .066, PINE)
	elif key in ["mesh", "shuttle", "windfall"]:
		for s in [-1., 1.]:
			c.beam(Vector3(s, -.21, 0.), Vector3(s, 2.18, 0.), .108, OAK)
		for i in 8:
			var y := 2.05 - .17 * i
			c.rope(Vector3(-1., y, 0.), Vector3(1., y, 0.), .45, .035, ROPE)
			if key == "windfall":
				var x := .22 * i - .77
				c.crag(Vector3(x, 1.31 + .39 * x * x, .09), Vector3(.19, .17, .185), ["bb3e26","eb9732"])
			else:
				c.beam(Vector3(.236 * i - .83, .34, .02), Vector3(.236 * i - .83, 2., .02), .021 if key == "mesh" else .078, PINE)
	elif key in ["wrap", "table", "parcel"]:
		for s in [-1., 1.]:
			c.slab(Vector3(1.22 * s, .59, 0.), Vector3(.14, 1.18, 1.16), BARK)
		c.slab(Vector3.UP * 1.16, Vector3(2.87, .17, 1.33), OAK)
		if key == "table":
			var shade := Carving.new("stall canopy")
			for s in [-1., 1.]:
				shade.beam(Vector3(1.37 * s, .01, -.51), Vector3(1.37 * s, 3.25, -.51), .107, BARK)
			for i in 11:
				shade.slab(Vector3(.356 * i - 1.78, 3., .21), Vector3(2.74, .156, .368), "c26028" if i % 2 else ROPE, PI * .5, .17)
			_canopy = Salt.add(land, shade, at)
			for n in [1, 2]:
				var stock := Carving.new("batch" + str(n))
				for i in 7:
					var base := Vector3(.346 * i - 1.04, 1.25, 0.)
					stock.beam(base, base + Vector3.BACK * .43, .159, "ec9834" if n == 1 else ROPE, .154, 12)
					stock.beam(base + Vector3.BACK * .43, base + Vector3.BACK * .45, .068, BARK)
				_goods[n] = Salt.add(land, stock, at)
		else:
			c.slab(Vector3.UP * 1.49, Vector3(1.17, .47, .74), ROPE)
			c.slab(Vector3.UP * 1.49, Vector3(.12, .51, .79), "8b4334")
	elif key in ["pool", "pail", "cup", "retting"]:
		var r := 1.08 if key in ["pool", "retting"] else .46
		for i in 12:
			var a := TAU * i / 12.
			c.slab(Vector3(r * sin(a), .46, r * cos(a)), Vector3(r * .493, .92, .126), TAR if r > 1. else BRASS, a)
		c.beam(Vector3.UP * .65, Vector3.UP * .72, r * .96, "5997b1", -1., 12)
	elif key in ["first", "last", "bud", "fork"]:
		c.beam(Vector3.ZERO, Vector3.UP * 2.03, .18, BARK, .102)
		for s in [-1., 1.]:
			c.beam(Vector3.UP * 1.13, Vector3(.75 * s, 2.14, 0.), .141, BRASS if key in ["first", "last"] else OAK, .087)
		if key == "bud":
			var sprout := Carving.new("sprout")
			for i in 6:
				sprout.crag(Vector3(.6 * sin(i), 2.35, .6 * cos(i)), Vector3(.55, .37, .49), FOLIAGE)
			_sprout = Salt.add(land, sprout, at)
	elif key in ["stile", "ash", "ink", "slatebox"]:
		for x in [-.79, .79]:
			c.slab(Vector3(x, .6, 0.), Vector3(.16, 1.28, .65), BARK)
		for y in [.4, 1.18]:
			c.slab(Vector3.UP * y, Vector3(2.19, .16, .67), OAK)
		if key in ["ink", "slatebox"]:
			c.slab(Vector3.UP * 1.51, Vector3(.82, .55, .6), TAR)
	elif key in ["swarm", "hazel", "split"]:
		c.beam(Vector3.DOWN * .17, Vector3.UP * 1.87, .27, BARK, .17)
		for i in 7:
			var tip := Vector3(sin(i * 2.4) * 1.28, 2.36 + .64 * sin(i), cos(i * 2.4) * 1.15)
			c.beam(Vector3.UP * 1.42, tip, .104, OAK, .06)
			c.crag(tip, Vector3(.91, .84, .95), FOLIAGE)
			if key == "swarm":
				c.beam(tip - Vector3.UP * .45, tip - Vector3.UP * .69, .155, "a92f21", .08)
	elif key.ends_with("_tram") or key in ["drum", "wheel", "tray", "shaft"]:
		for side in [-1., 1.]:
			c.slab(Vector3(side * 1.16, 1.45, 0.), Vector3(.26, 3.5, .39), BARK)
			c.beam(Vector3(side * 1.16, 1.82, .13), Vector3(0., 2.94, .13), .122, PINE)
		c.slab(Vector3(0., 2.97, 0.), Vector3(3.21, .32, .51), OAK)
		if key in ["drum", "wheel"]:
			var axle := Carving.new(key)
			for i in 16:
				var a := i * TAU / 16.
				var radial := Vector3(cos(a), sin(a), 0.)
				axle.slab(radial * .89, Vector3(.165, .366, .23), PINE, 0., a)
				if i % 2 == 0:
					axle.beam(Vector3.ZERO, radial * 1.04, .061, BRASS if i == 0 else OAK)
			axle.beam(Vector3.FORWARD * .44, Vector3.BACK * .28, .183, BRASS)
			var wheel := Salt.add(land, axle, at + Vector3(0., 1.48, .39))
			if key == "drum":
				_wheel = wheel
				c.beam(Vector3(-1.21, 1.48, 0.), Vector3(1.21, 1.48, 0.), .289, ROPE)
		elif key.ends_with("_tram"):
			var box := Carving.new(key)
			for i in 7:
				box.slab(Vector3(i * .29 - .87, .47, 0.), Vector3(.277, .86, 1.22), PINE if i % 2 else OAK)
			for x in [-.89, .89]:
				box.beam(Vector3(x, .85, 0.), Vector3(0., 2.73, 0.), .055, ROPE)
			_trucks.append(Salt.add(land, box, at))
			c.beam(Vector3(0., 2.68, 0.), Vector3(0., 3.45, 0.), .129, BRASS)
			c.rope(Vector3(0., 3.36, 0.), Vector3(-at.x, 4.16, 0.), .75, .06, TAR)
		else:
			for i in 16:
				var a := i * TAU / 16.
				c.slab(Vector3(.86 * cos(a), .54, .86 * sin(a)), Vector3(.22, 1.12, .358), OAK if i % 2 else PINE, -a)
			c.beam(Vector3.UP * .86, Vector3.UP * .88, .79, "4990a0" if key == "shaft" else "b76c23", .79, 16)
			c.beam(Vector3.UP * 1.22, Vector3.UP * 3.26, .124, TAR)
			c.beam(Vector3.UP * 1.15, Vector3.UP * 1.34, .754, OAK, .754, 16)
	elif key in ["barrel", "mat", "boot", "joint", "hull"]:
		for i in 8:
			c.slab(Vector3(i * .29 - 1., .91, 0.), Vector3(.283, .164, 1.24), PINE)
		for s in [-.91, .91]:
			c.slab(Vector3(s, .39, 0.), Vector3(.18, .97, 1.02), OAK)
		c.arch(Vector3(0., 1.43, 0.), .55, .086, .09, [TAR], 16, TAU)
		c.beam(Vector3(-.71, 1.021, .49), Vector3(.49, 1.15, .45), .082, OAK)
		c.slab(Vector3(.49, 1.15, .45), Vector3(.27, .39, .23), TAR)
	elif key in ["cart", "home", "wolf"]:
		for i in 9:
			c.slab(Vector3(i * .231 - .91, .64, 0.), Vector3(.22, .23, 3.29), PINE)
		for side in [-1., 1.]:
			c.slab(Vector3(side, .99, 0.), Vector3(.12, .69, 3.39), OAK)
			c.beam(Vector3(side * .57, .7, 1.), Vector3(side * .57, .09, 3.), .077, OAK)
			for z in [-1., 1.]:
				var center := Vector3(side * 1.17, .65, z)
				c.beam(center - Vector3.RIGHT * .28, center + Vector3.RIGHT * .28, .167, BRASS)
				for i in 12:
					var a := i * TAU / 12.
					var b := (i + 1) * TAU / 12.
					var tip := center + Vector3(0., cos(a), sin(a)) * .59
					c.beam(center, tip, .043, PINE)
					c.beam(tip, center + Vector3(0., cos(b), sin(b)) * .59, .087, BARK)
		for i in 9:
			c.arch(Vector3(0., 1.27, i * .34 - 1.49), .97, .078, .186, [ROPE if i % 4 else "994731"], 12)
	elif key.ends_with("_north") or key.ends_with("_south") or key.ends_with("_rope"):
		for side in [-1., 1.]:
			c.beam(Vector3(side * .78, -.31, 0.), Vector3(side * .78, 1.56, 0.), .148, OAK)
		for i in 15:
			var a := Vector3(i * .1 - .75, 1., 0.)
			c.beam(a, a + Vector3.RIGHT * .098, .394, ROPE if i % 7 else TAR, .394, 12)
		c.beam(Vector3(-1.03, 1., 0.), Vector3(1.03, 1., 0.), .098, BRASS)
		c.beam(Vector3(1., 1., 0.), Vector3(1., 1.45, .27), .07, TAR)
	elif key in ["fire", "coals"]:
		c.arch(Vector3(0., .12, -.11), .93, .31, .85, ["795449", "604033", "8b5a3d"], 12)
		for i in 8:
			c.crag(Vector3(i * .189 - .69, .15, .18), Vector3(.3, .22, .31), ["d74119", "ff9e3b"])
		land.lamp(at.x, at.z, Color("ff822e"), 2.7, .71)
	elif key in ["bell", "yoke"] or key.ends_with("_dam"):
		for side in [-1., 1.]:
			c.beam(Vector3(side, -.2, 0.), Vector3(side, 2.68, 0.), .13, OAK)
		c.slab(Vector3(0., 2.56, 0.), Vector3(2.67, .22, .34), PINE)
		if key == "bell":
			c.beam(Vector3.UP * 1.37, Vector3.UP * 2.52, .55, BRASS, .15, 12)
			c.beam(Vector3.UP * 1.29, Vector3.UP * 1.46, .63, BRASS, .57, 12)
			c.beam(Vector3.UP * .37, Vector3.UP * 1.43, .048, ROPE)
		else:
			c.rope(Vector3(-.93, 2.58, 0.), Vector3(.93, 2.58, 0.), 1.33, .078, ROPE)
			c.slab(Vector3(0., 1.22, .077), Vector3(2.34, .39, .37), OAK)
	elif key == "slate":
		c.slab(Vector3(0., 1.22, 0.), Vector3(1.86, 1.12, .25), TAR)
		for s in [-.75, .75]:
			c.beam(Vector3(s, -.08, 0.), Vector3(s, 2., 0.), .079, OAK)
			c.beam(Vector3(0., 1., .16), Vector3(s, 1.54, .16), .034, ROPE)
	else:
		c.beam(Vector3.DOWN * .2, Vector3.UP * 2.4, .142, OAK)
		for i in 11:
			c.slab(Vector3(.17, .61 + i * .141, .129), Vector3(.34 if i % 3 else .52, .059, .067), ROPE)
		c.beam(Vector3.UP * 2.14, Vector3.UP * 2.38, .213, BRASS)
	Salt.add(land, c, at)


func _nursery(land, c: Carving, at: Vector3, key: String) -> void:
	if key in ["glint", "shade"]:
		for i in 7:
			var angle := i * 2.4
			var root := Vector3(cos(angle), 0., sin(angle)) * .13 * i
			c.crag(root, Vector3(.22, .11, .25), Salt.STONE, 5)
			_dewheart(c, root, .63 + .09 * (i % 3), key == "glint")
		Salt.add(land, c, at)
		return
	var school := key == "classbed"
	for x in [-1., 1.]:
		for z in [-.36, .36]:
			c.slab(Vector3(x, .48, z), Vector3(.13, 1.08, .13), OAK)
	for i in 4:
		c.slab(Vector3(0., .92, (i - 1.5) * .26), Vector3(2.53, .12, .246), PINE)
	var grown := Carving.new(key)
	for i in 5:
		var base := Vector3((i - 2) * .46, .98, .06 * (i % 2))
		var soil := base + Vector3.UP * .34
		c.beam(base, soil, .145, "aa5535", .209, 9)
		c.beam(soil - Vector3.UP * .063, soil, .228, "db8050", .228, 9)
		c.beam(soil, soil + Vector3.UP * .008, .189, BARK, .189, 9)
		if school:
			c.slab(soil + Vector3(0., .22, -.18), Vector3(.048, .48, .041), OAK)
			c.slab(soil + Vector3(0., .43, -.16), Vector3(.26, .19, .039), ROPE)
			c.slab(soil + Vector3(0., .43, -.137), Vector3(.11, .05, .012), TAR)
		if i == 2:
			_dewheart(grown, soil, .97, true)
		else:
			_dewheart(c, soil, .24 + .09 * (i % 2), false)
	Salt.add(land, c, at)
	var sprig := Salt.add(land, grown, at)
	sprig.visible = false
	_nurseries[1 if school else 2] = sprig


static func _dewheart(c: Carving, base: Vector3, size: float, flowering: bool) -> void:
	var top := base + Vector3(.07, .91, 0.) * size
	c.beam(base, top, .046 * size, "47714a", .026 * size, 5)
	for i in 7:
		var arm := Vector3.RIGHT.rotated(Vector3.UP, 2.4 * i)
		var leaf := base.lerp(top, .07 + .095 * i)
		var mid := leaf + (arm * .24 + Vector3.UP * .14) * size
		var end := leaf + (arm * .47 + Vector3.UP * .17) * size
		var color: String = ["258675", "45a48b", "72c3a3"][i % 3] if flowering else FOLIAGE[i % 3]
		c.beam(leaf, mid, .026 * size, color, .099 * size, 4)
		c.beam(mid, end, .099 * size, color, .004 * size, 4)
	if flowering:
		for i in 5:
			var stem := Vector3(.12, .12, 0.).rotated(Vector3.UP, TAU * i / 5.) * size
			c.beam(top, top + stem, .036 * size, "9fe4c1", .073 * size, 5)
		c.beam(top, top + Vector3.UP * .19 * size, .064 * size, BRASS, .04 * size, 6)


func _well(c: Carving, key: String) -> void:
	const STONE := ["505055", "686059", "4b4e47", "796f5d"]
	const COPPER := "bd744a"
	const PATINA := "418f82"
	match key:
		"winchlift", "basketlift":
			for i in 18:
				var a := TAU * i / 18.
				var edge := Vector3(cos(a), .23, sin(a)) * 1.33
				c.slab(edge, Vector3(.47, .62, .43), STONE[i % 4], -a)
				c.beam(Vector3.ZERO, edge, .18, "302926", .29)
			for x in [-1.1, 1.1]:
				c.beam(Vector3(x, .25, 0.), Vector3(x, 3.65, 0.), .16, OAK)
				c.beam(Vector3(x, 2.64, 0.), Vector3(x * .38, 3.35, 0.), .089, PINE)
				c.beam(Vector3(x, 1.05, 0.), Vector3(x, 1.24, 0.), .18, BRASS)
			c.slab(Vector3.UP * 3.45, Vector3(3.1, .24, .29), BARK)
			for i in 12:
				var a := TAU * i / 12.
				var base := Vector3(cos(a), .92, sin(a)) * .84
				c.beam(base, base + Vector3.UP * .67, .08, PINE if i % 2 else OAK)
				if i % 3 == 0:
					c.beam(base + Vector3.UP * .67, Vector3.UP * 3.5, .043, ROPE)
			for y in [.79, 1.29]:
				c.beam(Vector3.UP * y, Vector3.UP * (y + .1), .94, TAR, .94, 12)
		"tally", "label", "head":
			c.slab(Vector3.UP * .93, Vector3(1.53, 1.91, .33), BARK)
			c.slab(Vector3(0., 1.15, .19), Vector3(1.29, 1.1, .09), TAR)
			for i in 7:
				c.slab(Vector3(-.27, .76 + .13 * i, .25), Vector3(.52 if i % 2 else .32, .04, .036), ROPE)
			c.beam(Vector3(.32, 1.88, .28), Vector3(.32, .94, .28), .024, ROPE)
			c.beam(Vector3(.32, 1., .28), Vector3(.32, .65, .28), .15, COPPER, .012)
		"twig", "striker":
			for i in 10:
				var a := TAU * i / 10.
				var root := Vector3(cos(a), 0., sin(a))
				c.beam(root * 2.2, root * .48 + Vector3.UP * .73, .04, BARK, .31)
				var limb := root * 1.62 + Vector3.UP * (2.65 + .27 * (i % 4))
				c.beam(root * .48 + Vector3.UP * .73, limb, .3, OAK, .065)
				if key == "twig":
					c.crag(limb, Vector3(.74, .72, .69), FOLIAGE)
					c.beam(limb, limb - Vector3.UP * .22, .11, "c95235")
			if key == "striker":
				c.beam(Vector3.UP * 1.34, Vector3.UP * 1.56, 1.3, TAR)
				c.beam(Vector3.UP * 1.55, Vector3.UP * 1.62, 1.32, COPPER)
				c.beam(Vector3(0., 1.61, 0.), Vector3(.55, 2.31, .42), .074, PINE)
				c.slab(Vector3(.55, 2.31, .42), Vector3(.84, .34, .34), TAR)
		"plug", "spill", "inlet", "rill":
			c.arch(Vector3.UP * .36, .89, .41, .81, STONE)
			for i in 7:
				c.slab(Vector3((i - 3) * .19, .56, 0.), Vector3(.13, 1.2, .17), OAK)
			c.slab(Vector3(0., .11, .48), Vector3(1.5, .1, 1.38), PATINA)
			for i in 8:
				var a := TAU * i / 8.
				var b := a + TAU / 8.
				var hub := Vector3(0., 1.04, .58)
				var rim := hub + Vector3(cos(a), sin(a), 0.) * .47
				c.beam(hub, rim, .029, BRASS)
				c.beam(rim, hub + Vector3(cos(b), sin(b), 0.) * .47, .064, COPPER)
		_:
			c.beam(Vector3.ZERO, Vector3.UP * .92, .43, OAK, .64, 12)
			for i in 6:
				c.beam(Vector3.UP * (.11 + i * .15), Vector3.UP * (.16 + i * .15), .49 + .034 * i, ROPE, -1., 12)
			if key == "knife":
				c.slab(Vector3.UP, Vector3(1.44, .12, .86), PINE)
				c.slab(Vector3(.18, 1.11, 0.), Vector3(.63, .04, .19), "c0d4cd")
				c.slab(Vector3(-.36, 1.11, 0.), Vector3(.45, .09, .13), BARK)
			else:
				for i in 5:
					var top := Vector3(.16 * (i - 2), 1.47 + .13 * (i % 3), .08 * i)
					c.beam(Vector3.UP * .85, top, .043, OAK)
					c.crag(top, Vector3(.19, .13, .14), FOLIAGE)


func _lodging(c: Carving, key: String, land, at: Vector3) -> void:
	match key:
		"clinic", "pantry":
			var clinic := key == "clinic"
			var dye := "2b7475" if clinic else "963e27"
			for x in [-1.46, 1.46]:
				c.slab(Vector3(x, 1.18, 0.), Vector3(.16, 2.68, .19), BARK)
				c.beam(Vector3(x, 1.48, 0.), Vector3(.68 * x, 2.26, 0.), .071, OAK)
			for i in 10:
				var x := .34 * i - 1.53
				c.slab(Vector3(x, 2.42, .15), Vector3(.338, .096, 2.18), dye if i % 2 else ROPE, 0., .23)
				c.slab(Vector3(x, 2., 1.19), Vector3(.331, .32, .057), dye if i % 2 else ROPE)
				c.slab(Vector3(x, .42, .39), Vector3(.335, .94, .13), OAK)
			c.slab(Vector3.UP * .92, Vector3(3.54, .14, 1.24), PINE)
			var stock := Carving.new(key + "_supplies")
			for i in 5:
				var x := .54 * i - 1.08
				if clinic:
					var tip := Vector3(x, 1.197, .37)
					stock.beam(tip - Vector3.BACK * .68, tip, .201, "ebdab6", .201, 14)
					stock.beam(tip, tip + Vector3.BACK * .017, .078, BARK)
					stock.beam(tip - Vector3.BACK * .35, tip - Vector3.BACK * .23, .21, dye)
				else:
					stock.crag(Vector3(x, .99, .1), Vector3(.26, .37, .46), ["a95b23", "cd883a", "e5ab62"], 9)
			for i in 3:
				var neck := Vector3(-.99 + .36 * i, 1.38, -.49)
				stock.beam(neck, neck + Vector3.UP * .17, .08, BRASS)
				stock.beam(neck - Vector3.UP * .39, neck, .166, "446551", .067)
			_stalls[1 if clinic else 2] = Salt.add(land, stock, at)
		"floodmark", "seedbed":
			var beans := key == "seedbed"
			var post := Vector3(-.97, .14, .41)
			c.slab(post + Vector3.UP * .38, Vector3(.38, 1.14, .19), PINE)
			for i in 9:
				c.slab(post + Vector3(.01, .055 * i, .1), Vector3(.26, .022, .02), BARK)
			if beans:
				for i in 5:
					var stake := Vector3(.66 * i - 1.32, -.15, -.68)
					c.beam(stake, stake + Vector3.UP * 2.35, .055, OAK, .031)
					for j in 6:
						c.crag(stake + Vector3(.13 * sin(j), .32 * j, .09), Vector3(.23, .35, .21), FOLIAGE)
				for y in [.52, 1.16, 1.87]:
					c.rope(Vector3(-1.51, y, -.69), Vector3(1.51, y, -.69), .097, .028, ROPE)
				for i in 9:
					c.beam(post + Vector3(.094 * sin(i * .77), .51 + .042 * i, .103), post + Vector3(.094 * sin((i + 1) * .77), .552 + .042 * i, .103), .019, BARK)
			else:
				for z in [-1.16, -.17]:
					c.beam(Vector3(-1.73, 2.26, z), Vector3(1.58, -.14, z), .103, BARK)
					c.beam(Vector3(-1.63, -.22, z), Vector3(-1.63, 2.21, z), .106, BARK)
				for i in 10:
					c.slab(Vector3(-1.68 + .34 * i, 2.33 - .24 * i, -.66), Vector3(.37, .104, 1.34), OAK if i < 7 else "372f27")
				for z in [.08, .47]:
					c.slab(Vector3(-.31, .39, z), Vector3(1.93, .12, .12), PINE)
				for i in 6:
					c.slab(Vector3(-.85 + i * .25, .39, .27), Vector3(.09, .074, .45), OAK)
				c.beam(post + Vector3(0., .5, .11), post + Vector3(0., .68, .11), .023, BARK)
				for side in [-1., 1.]:
					c.beam(post + Vector3(0., .68, .11), post + Vector3(.126 * side, .82, .11), .024, BARK)
		"den", "spool":
			if key == "den":
				for side in [-1., 1.]:
					c.crag(Vector3(side * 1.35, -.17, 0.), Vector3(.49, .93, .58), ["514941", "706663"])
				c.arch(Vector3.UP * .51, 1.12, .58, .49, ["4e4943", "5e564b", "79756a"], 9)
				c.crag(Vector3(0., 0., -.59), Vector3(1.18, 1.47, .84), ["312624", "302423"])
			var thread := "388ade" if key == "spool" else "bc4134"
			for i in 3:
				var foot := Vector3(i * .54 - .54, 0., .57 + sin(i) * .21)
				var height := .47 if key == "den" else 1.24 - .27 * i
				c.beam(foot, foot + Vector3.UP * height, .18, PINE)
				for j in 7:
					var a := foot + Vector3.UP * (.07 + j * (height - .15) / 7.)
					c.beam(a, a + Vector3.UP * (height - .12) / 7., .236, thread if i == 1 else ROPE, .228, 12)
				c.rope(foot + Vector3.UP * .22, foot + Vector3(.5, .02, .45), .051, .024, thread)
		_:
			for x in [-.84, .84]:
				c.slab(Vector3(x, .82, 0.), Vector3(.16, 2.2, .15), BARK)
			c.slab(Vector3.UP * 1.43, Vector3(2.24, 1.38, .18), OAK)
			for x in [-.62, 0., .62]:
				c.slab(Vector3(x, 1.43, .11), Vector3(.54, .84, .046), ROPE)
				for i in 4:
					c.slab(Vector3(x, 1.63 - .12 * i, .14), Vector3(.31 + .088 * sin(i + x), .023, .021), BARK)
				c.beam(Vector3(x, 1.17, .14), Vector3(x, 1.17, .19), .068, "a43524" if key == "lease" else BRASS)


func _night_watch(c: Carving, key: String, land, id: String, at: Vector3) -> void:
	match key:
		"pins", "rack":
			for x in [-.73, .73]:
				c.beam(Vector3(x, -.16, 0), Vector3(x, 1.62, 0), .086, BARK)
			for i in 4:
				c.slab(Vector3(0, .77 + .22 * i, 0), Vector3(1.52, .2, .08), OAK)
			for i in 7:
				var x := -.57 + .19 * i
				c.beam(Vector3(x, 1.29, 0), Vector3(x, 1.31, .21), .036, BRASS)
				if (i < 5) == (key == "pins"):
					c.slab(Vector3(x, 1.16, .12), Vector3(.14, .36, .05), ROPE)
					c.beam(Vector3(x, 1.08, .13), Vector3(x, 1.08, .15), .034, TAR)
		"litter", "sledge", "heel":
			for side in [-1., 1.]:
				c.beam(Vector3(-1.44, .19, side * .44), Vector3(1.44, .19, side * .44), .077, BARK)
			if key == "heel":
				for i in 5:
					c.slab(Vector3(-.85 + .42 * i, .035, .13 if i % 2 else -.13), Vector3(.31, .07, .16), TAR)
			elif key == "litter":
				_watch_positions[id] = at
				c.slab(Vector3(0, .19, 0), Vector3(2.04, .058, .91), ROPE)
				c.beam(Vector3(-.83, .335, -.44), Vector3(-.83, .335, .44), .145, "80503a")
			else:
				for j in 8:
					c.slab(Vector3(.28 * j - 1., .27, 0), Vector3(.26, .14, 1.25), PINE)
				c.beam(Vector3(-1.72, .68, -.21), Vector3(.61, .43, .25), .3, BARK)
				c.beam(Vector3(-1.72, .68, -.21), Vector3(-1.73, .68, -.21), .24, PINE)
		"wedges", "splitlog":
			c.beam(Vector3(-1.45, .53, .09), Vector3(0, .28, 0), .25, BARK)
			c.beam(Vector3(0, .28, 0), Vector3(1.55, .57, 0), .25, OAK)
			for x in [-.15, .15]:
				c.beam(Vector3(x, .25, .12), Vector3(x, .74, .15), .055, BRASS, .114)
			if key == "wedges":
				c.beam(Vector3(.16, .36, 0), Vector3(.84, 1.28, -.23), .084, TAR)
		"oilpot":
			c.beam(Vector3.ZERO, Vector3.UP * .51, .46, TAR, .32, 12)
			c.beam(Vector3.UP * .5, Vector3.UP * .59, .41, BRASS)
			c.beam(Vector3.UP * .58, Vector3.UP * .78, .39, TAR, .21)
			c.rope(Vector3(-.37, .59, 0), Vector3(.37, .59, 0), -.58, .037, TAR)
		"bellrest", "millrest":
			_watch_positions[id] = at
			for x in [-1.38, 1.38]:
				c.beam(Vector3(x, -.2, -.57), Vector3(x, 2.48, -.57), .123, BARK)
				c.slab(Vector3(x, .22, 0), Vector3(.2, .45, .6), BARK)
			for j in 7:
				c.slab(Vector3(.5 * j - 1.5, 2.48, -.34), Vector3(.51, .106, 1.84), "476f68" if j % 2 else "dee1c2", 0., .17)
			c.slab(Vector3(0, .48, 0), Vector3(3.1, .12, .67), OAK)
			c.beam(Vector3(1.38, 2.24, -.57), Vector3(1.38, 4.56, -.57), .1, OAK)
			c.beam(Vector3(1.63, 4.42, -.57), Vector3(.03, 4.42, -.57), .082, PINE)
			c.beam(Vector3(1.38, 3.81, -.57), Vector3(.79, 4.42, -.57), .063, PINE)
			var lantern := Carving.new(id + "_light")
			lantern.beam(Vector3(.35, 4.42, -.57), Vector3(.35, 4.08, -.57), .045, TAR)
			lantern.beam(Vector3(.35, 4.14, -.57), Vector3(.35, 3.91, -.57), .12, BRASS, .41, 8)
			lantern.beam(Vector3(.35, 3.19, -.57), Vector3(.35, 3.32, -.57), .24, BRASS, .36, 8)
			for j in 6:
				var offset := Vector3(cos(j * PI / 3.), 0, sin(j * PI / 3.)) * .29
				lantern.beam(Vector3(.35, 3.29, -.57) + offset, Vector3(.35, 3.95, -.57) + offset, .026, TAR)
			var holder := Salt.add(land, lantern, at)
			_lanterns[id] = holder
			var glow := MeshInstance3D.new()
			var wick := CylinderMesh.new()
			wick.top_radius = .279
			wick.bottom_radius = .279
			wick.height = .64
			wick.radial_segments = 12
			glow.mesh = wick
			var glass := StandardMaterial3D.new()
			glass.emission_enabled = true
			glass.emission = Color("ffb33a")
			glass.emission_energy_multiplier = 2.2
			glass.albedo_color = Color("ffda8e")
			glow.material_override = glass
			glow.position = Vector3(.35, 3.61, -.57)
			holder.add_child(glow)
			var light := OmniLight3D.new()
			light.light_color = Color("ffaf45")
			light.light_energy = 2.4
			light.omni_range = 5.8
			light.position = glow.position + Vector3.FORWARD * -.22
			holder.add_child(light)
			holder.hide()


func follow_watch(land, point: Vector3) -> void:
	if not _watch_positions.has(_family_at):
		return
	var at: Vector3 = _watch_positions[_family_at]
	if at.distance_squared_to(point) > 38. * 38.:
		for visitor in _rescue:
			visitor.rig.hide()
		return
	if _rescue.is_empty():
		_rescue.append(land.residents.resident("alden", at, 1, "Weaver", false))
		_rescue.append(land.residents.resident("alden", at + Vector3.RIGHT, 2, "Courier", false))
		_rescue[1].rig.scale *= .79
		for visitor in _rescue:
			visitor.prop.hide()
	var clock := 0. if land.still_apparatus else Time.get_ticks_msec() * .001
	for i in 2:
		var rig: Node3D = _rescue[i].rig
		var side := 1. if i else -1.
		var pos := at + Vector3(side * 1.37, 0., .86)
		pos.y = land.footing.resident_height(pos)
		rig.position = pos
		rig.rotation.y = -side * .94
		rig.show()
		preload("res://pose.gd").pose(rig, clock + float(i), false, 0., false)
