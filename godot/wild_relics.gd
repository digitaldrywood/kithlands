extends "res://wild_carving.gd"
## Remnants of one lost road company, from saltwater trawlers through
## charcoal galleries to the silent mountain hospice.
const LIMESTONE := ["816952", "947c62", "997e5d", "ba9f7b"]
const SHALE := ["48474a", "665d58", "595357", "787570"]
const RED := ["3c2e36", "544049", "352f3a", "64444a"]
const ICE := ["436583", "51819b", "609ba8", "c5d7db"]
const MOSS := ["373f30", "405038", "4b5b35", "859350"]
const TIMBER := "76492f"
const TAR := "432e26"
const BRASS := "df963c"
const LAMP := "ffcd66"
const AQUA := "8ff0df"


func compose(kind: String) -> ArrayMesh:
	match kind:
		"cave", "mine", "vault":
			_pass(kind)
		"pool", "flue", "blue":
			_cascade(kind)
		"wreck":
			_hulk()
		"chapel", "choir":
			_arcade(kind == "choir")
		"bole":
			_hollow()
		"lock":
			_weir()
		"tax":
			_customs()
		"hoist":
			_hoist()
		"thaw":
			_sluice()
	var mesh := finish()
	if kind == "mine":
		var fittings := preload("res://mine_fittings.gd").new("mine_fittings").compose()
		mesh.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, fittings.surface_get_arrays(0))
	return mesh


func _light(p: Vector3, color := LAMP) -> void:
	beam(p - Y * .22, p + Y * .21, .113, color, .168, 6)
	for i in [-1., 1.]:
		beam(p + Y * (i * .18), p + Y * (i * .24), .199, BRASS, .196, 6)
	for i in 4:
		var d := (X * .143).rotated(Y, PI * .5 * i)
		beam(p + d - Y * .2, p + d + Y * .21, .018, TAR)
	beam(p + Y * .24, p + Y * .4, .181, TAR, .035)


func _pass(kind: String) -> void:
	var mining := kind == "mine"
	var ice := kind == "vault"
	var rock := ICE if ice else RED if mining else SHALE
	for side in [-1., 1.]:
		var dir := X * float(side)
		for j in 7:
			var z := (j - 3) * 1.23
			var h := rng.randf_range(4.02, 6.01) + 1.53 * cos(.65 * j - 2)
			var p := dir * rng.randf_range(5.84, 6.31) + Z * z
			if (mining or ice) and j in [0, 6]:
				p += dir * 1.13
			crag(p - Y * 1.68, Vector3(1.91, h + 1.68, 1.61), rock)
			crag(p + dir * 2.23 - Y * 1.58, Vector3(2.6, h + 2.8, 2.14), rock)
			for i in 3:
				crag(
					p - dir * 1.24 + Z * (i * .48 - .5) - Y * .91,
					Vector3(.41, rng.randf_range(1.07, 2.46), .56),
					rock,
					5,
					.36
				)
		# The timber gallery is framed on land beyond the 7 m pass.
		for z in [-2.29, 1.72]:
			var base := dir * 3.99 + Z * float(z)
			if mining:
				beam(base - Y * 1.05, base + Y * 4.31, .231, TIMBER, .181, 8)
				beam(base + Y * 2.89, base - dir * 1.55 + Y * 4.24, .162, TAR)
				for i in [1.1, 3.07, 3.8]:
					beam(base + Y * float(i), base + Y * (float(i) + .14), .232, "84705c")
		var hook := dir * 4.48 + Z * 3.45
		beam(hook - Y * 1.4, hook + Y * 2.23, .098, TAR)
		beam(hook + Y * 2.21, hook + Y * 2.21 - dir * .66, .064, TIMBER)
		_light(hook + Y * 1.81 - dir * .62, AQUA if ice else LAMP)
		if not mining:
			for j in 8:
				var p := dir * rng.randf_range(4.04, 4.53) + Z * rng.randf_range(-4.47, 4.47)
				beam(
					p - Y * .71,
					p + Y * rng.randf_range(.33, 1.96) + dir * .29,
					.223,
					ICE[j % 4] if ice else "557459",
					.017,
					5
				)
	if kind == "cave":
		_root_gallery()
		return
	if ice:
		_glacier()
	for j in 3:
		var p := Z * (j * 1.96 - 2.17)
		if mining:
			slab(p + Y * 4.41, Vector3(9.36, .38, .39), TIMBER)
		else:
			arch(p + Y * 1.06, 4.18, .91, 2.05, rock, 15)
			for i in 11:
				var x := rng.randf_range(-3.8, 3.8)
				var start := p + X * x + Z * .92 + Y * (1.31 + sqrt(4.18 * 4.18 - x * x))
				beam(
					start,
					start - Y * minf(start.y - 2.86, rng.randf_range(.39, 1.24)),
					.17,
					ICE[i % 4] if ice else "66814d",
					.014,
					5
				)
	if mining:
		for j in 14:
			slab(
				Vector3(0, 4.72, j * .323 - 2.22),
				Vector3(8.64, .16, .303),
				TAR if j % 3 else TIMBER
			)
		for x in [-3.86, -1.92, 0., 1.92, 3.86]:
			var p := Vector3(x, 4.77, 1.96)
			beam(p, p + Y * .87, .067, TIMBER)
			if x < 3.8:
				rope(p + Y * .82, p + Y * .82 + X * 1.92, .153, .039, "c0935d")


func _root_gallery() -> void:
	var shale := ["353a38", "45483e", "585749", "786e5d"]
	for side in [-1., 1.]:
		for j in 6:
			var bank := Vector3(side * 4.74, -.46, j * 1.55 - 3.9)
			for k in 5:
				var width := .78 if k < 4 else 1.26
				crag(bank, Vector3(width, 1.09, 1.32), MOSS if k == 4 else shale, 7, .89)
				bank.y += .85
	for j in 6:
		for i in 5:
			var x := (i - 2) * 1.91
			var y := 4.75 - .116 * x * x + rng.randf_range(-.28, .25)
			var ledge := Vector3(x, y, j * 1.35 - 3.42)
			crag(ledge, Vector3(1.84, 1.56, 1.49), shale, 8, .94)
			crag(ledge + Y * 1.26, Vector3(1.88, .46, 1.47), MOSS, 7, .78)
	for end in [-1., 1.]:
		for j in 14:
			var x := rng.randf_range(-4.2, 4.2)
			var root := Vector3(x, 6.12 - .098 * x * x, end * 4.19)
			var clearance := 3.96 if absf(x) < 2. else 2.89
			var reach := minf(root.y - clearance, rng.randf_range(1.36, 3.02))
			var radius := rng.randf_range(.045, .128)
			for k in 7:
				var next := root + Vector3(.13 * sin(k + x), -reach / 7., end * (.14 - k * .033))
				beam(root, next, radius, TAR, radius * .79, 5)
				radius *= .79
				root = next
				if k > 1:
					var blade := X * (.12 if k % 2 else -.12)
					var tip := root + blade * 1.46 - Y * .21
					var mid: Vector3 = root.lerp(tip, .5) + Z * end * .08
					quad(root, mid - blade, tip, mid + blade, MOSS[2 + k % 2])
		for sign_x: float in [-1., 1.]:
			var foot := Vector3(sign_x * 4.43, -.28, end * 4.61)
			var fork := foot + Vector3(sign_x * .25, 2.66, -end * .23)
			beam(foot, fork, .45, TAR, .32, 9)
			beam(fork, fork + Vector3(-sign_x * .44, 1.51, -end * .95), .32, TAR, .17)
			for k in 5:
				var stalk := foot.lerp(fork, rng.randf_range(.21, .78))
				var p := stalk + Vector3(-sign_x * rng.randf_range(.12, .32), .04, end * .374)
				var radius := rng.randf_range(.13, .29)
				beam(stalk, p, .08, "ad7642", .062, 6)
				beam(p, p + Y * .04, radius, "f4d1a5", radius, 8)
				beam(p + Y * .04, p + Y * .125, radius, "984825", radius * .36, 8)


func _glacier() -> void:
	var facets := ["24517b", "4285ac", "559db6", "92d2e8", "5bbdd2", "34678c"]
	for side in [-1., 1.]:
		for end in [-1., 1.]:
			for j in 8:
				var foot := Vector3(side * (4.12 + j * .24), -.38, end * rng.randf_range(4.02, 4.72))
				var height := rng.randf_range(1.42, 3.15) + .31 * j
				var lean := Vector3(side * rng.randf_range(.03, .76), height, end * .31)
				var radius := rng.randf_range(.23, .45)
				for i in 6:
					var a := X.rotated(Y, i * TAU / 6.) * radius
					var b := a.rotated(Y, TAU / 6.)
					var u := foot + lean + a * .76
					var v := foot + lean + b * .76
					quad(foot + a, u, v, foot + b, facets[i])
					quad(u, foot + lean * 1.19, v, u, facets[2 + i % 3])


func _cascade(kind: String) -> void:
	var hot := kind == "flue"
	var ice := kind == "blue"
	var stone := RED if hot else ICE if ice else SHALE
	for j in range(-5, 6):
		var d := absf(float(j))
		var p := Vector3(j * 1.04, -1.4, -1.53 + .061 * d * d)
		var h := 4.65 if d <= 1 else rng.randf_range(5.65, 7.47) - d * .26
		crag(p - Z * 1.73, Vector3(1.62, h + .82, 1.81), stone, 7, .77)
		crag(p, Vector3(1.24, h, 1.07), stone, 6, .89)
		if d > 1:
			crag(p + Z * 1.54, Vector3(1.16, h * .71, 1.08), stone, 6, .72)
			if not hot:
				crag(
					p + Z * 1.54 + Y * (h * .71 - .17),
					Vector3(.96, .31, .88),
					ICE if ice else MOSS,
					7,
					.59
				)
		if d > 2:
			for i in 4:
				var q := p + Z * rng.randf_range(1.94, 2.45) + X * rng.randf_range(-.54, .54)
				crag(q, Vector3(.61, rng.randf_range(1.27, 2.29), .42), stone, 5, .41)
	if hot:
		for x in [-1.86, 1.86]:
			slab(Vector3(x, 2.14, -.56), Vector3(.82, 4.61, 1.61), "783d2f")
		arch(Vector3(0, 3.63, -.68), 1.54, .56, 1.14, ["9a5541", "7f422d", "9b6246"], 13)
		for i in 9:
			var x := i * .33 - 1.32
			beam(Vector3(x, 3.3, -.54), Vector3(x, 3.69 + sqrt(2.4 - x * x), -.54), .056, "34292b")
	elif ice:
		for i in 24:
			var x := rng.randf_range(-1.86, 1.86)
			var p := Vector3(x, 3.36, rng.randf_range(-.59, -.12))
			beam(p, p - Y * rng.randf_range(.49, 3.86) + Z * .36, .217, ICE[i % 4], .014, 6)
	else:
		for s in [-1., 1.]:
			for i in 11:
				var p := Vector3(
					float(s) * (1.62 + rng.randf() * .78), 3.34, rng.randf_range(-.29, .42)
				)
				rope(p, p - Y * rng.randf_range(.61, 2.56) + Z * .26, .06, .046, MOSS[i % 4])


func _hulk() -> void:
	for i in 16:
		var u := i / 15.
		var keel := X * (u * 9.25 - 4.62) + Y * (1.44 * pow(2. * u - 1., 2.) - .69)
		for s in [-1., 1.]:
			var q := keel + Z * float(s) * sin(PI * u) * 1.34 + Y * .77
			var top := q + Z * .47 * float(s) + Y * rng.randf_range(.51, 1.53)
			beam(keel, q, .112, TAR)
			beam(q, top, .088, TIMBER)
			for k in 5:
				if i > 9 and s > 0 and k > 1:
					continue
				var a := q + Z * (.1 * k * float(s)) + Y * (.226 * k)
				slab(
					a,
					Vector3(.71, .188, .138),
					"936340" if k % 2 else "603e2a",
					-.42 * cos(u * PI) * float(s),
					.53 * (2. * u - 1.)
				)
	var mast := Vector3(1.86, 4.94, -.35)
	beam(Vector3(-.42, -1.26, 0), mast, .172, TIMBER, .106)
	beam(mast - X * 1.97 - Y * .37, mast + X * 1.86 - Y * 1.21, .088, TAR)
	rope(mast, Vector3(-4.22, 1.46, 0), .87, .036, "ad8764")
	rope(mast, Vector3(4.62, 1.56, 0), .57, .036, "ad8764")
	for i in 9:
		var p := mast + X * (i * .27 - 1.83) - Y * (.44 + i * .062)
		var d := Vector3(.18, -rng.randf_range(.43, 2.29), .3)
		quad(p, p + d, p + d + X * .249, p + X * .259, "cfb896" if i % 3 else "89392e")


static func pier(index: int) -> Vector3:
	return Vector3(index * 3.06 - 4.59, 1.14 if index == 3 else 2.74, 0.)


func _tidal_footing(p: Vector3) -> void:
	slab(p - Y * .78, Vector3(1.33, .73, 1.33), "413f39")
	for row in 3:
		var width := 1.24 - row * .11
		var y := -.305 + row * .211
		var offset := rng.randf_range(-.1, .1)
		var turn := PI * .5 if row == 1 else 0.
		for side in [-1., 1.]:
			var span: float = width * .5 - side * offset
			var center: Vector3 = p + Y * y + X.rotated(Y, turn) * (offset + side * span * .5)
			var stone: String = ["47564a", "75684d", "9c8669"][row]
			slab(center, Vector3(span - .014, .203, width), stone, turn + rng.randf_range(-.012, .012))
	for edge in 4:
		var yaw := edge * PI * .5
		var face := Z.rotated(Y, yaw)
		var along := X.rotated(Y, yaw)
		for j in 6:
			var rise := rng.randf_range(.034, .136)
			var center := p + face * .567 + along * (j - 2.5) * .18 + Y * (-.21 + rise * .38)
			slab(center, Vector3(.184, rise, .038), MOSS[rng.randi_range(0, 2)], yaw, rng.randf_range(-.18, .18))


func _arcade(ice: bool) -> void:
	var palette := ICE if ice else LIMESTONE
	for i in 4:
		var top := pier(i)
		var h := top.y
		var p := X * top.x
		beam(p - Y * 1.27, p + Y * h, .476, palette[1], .33, 12)
		for y in [.34, h - .24, h]:
			slab(p + Y * float(y), Vector3(1.07, .23, 1.07), palette[3])
		if i == 3:
			continue
		var mid := p + X * 1.53 + Y * h
		arch(mid, 1.22, .63, .81, palette, 11 if i < 2 else 5, PI if i < 2 else 1.2)
		if i < 2:
			beam(mid + Y * 1.39, mid + Y * .26, .036, BRASS)
			_light(mid, AQUA if ice else LAMP)
			if ice:
				for j in range(-3, 4):
					var drop := 1.91 - .237 * absf(j)
					var q := mid + X * j * .23 - Y * .57
					beam(q, q - Y * drop, .077, BRASS, .081, 8)
					beam(q - Y * drop, q - Y * (drop + .11), .126, "d6b577")
	for j in 15:
		var p := Vector3(rng.randf_range(-5.1, 4.9), -.69, rng.randf_range(.46, 2.14))
		slab(
			p,
			Vector3(1.21, rng.randf_range(.87, 1.92), .67),
			palette[j % 4],
			rng.randf(),
			rng.randf_range(-.5, .46)
		)
	if not ice:
		for i in 4:
			_tidal_footing(X * pier(i).x)


func _hollow() -> void:
	arch(Y * .68, 1.74, 1.33, 2.1, ["482e28", "674230", "382923"], 21)
	for s in [-1., 1.]:
		for i in 9:
			var p := Vector3(
				float(s) * rng.randf_range(2.11, 3.16), -.84, rng.randf_range(-1.4, 1.12)
			)
			var crown := Vector3(
				float(s) * rng.randf_range(.11, 1.47), rng.randf_range(3.13, 4.71), -.74
			)
			beam(p, crown, .54, "503a2a" if i % 2 else TAR, .319)
			beam(p + Y * 2.14, p + Vector3(s * 2.21, .21, 1.13), .331, TIMBER, .13)
			var tip := crown + X * float(s) * rng.randf_range(1.61, 3.13) + Y * 1.93
			beam(crown, tip, .259, TAR, .069)
			crag(tip - Y * .7, Vector3(2.31, 1.33, 1.69), MOSS)
		for j in 7:
			var p := Vector3(float(s) * (j * .31 + .65), .35 + sin(j) * .16, 1.54)
			beam(p - Y * .55, p, .057, TIMBER)
			beam(p, p + Y * .12, .276, "c56d45", .09)
	for x in [-1., 0., 1.]:
		var p := X * float(x)
		var q := p + Y * (1.68 - absf(x) * .77)
		beam(q, p + Y * 2.87, .025, BRASS)
		_light(q, AQUA)


func _wheel(p: Vector3, r: float) -> void:
	beam(p - Z * 1.41, p + Z * .47, .14, TAR)
	for j in 16:
		var a := j * TAU / 16
		var d := Vector3(cos(a), sin(a), 0)
		slab(p + d * r, Vector3(.17, r * .399, .79), TIMBER, 0, a)
		if j % 2 == 0:
			beam(p, p + d * r, .071, TAR)
	beam(p + Z * .36, p + Z * .48, .197, BRASS)


func _weir() -> void:
	_wheel(Vector3(-1.64, 1.35, .98), 1.79)
	for j in range(-5, 6):
		var p := X * j * .83
		if j % 2:
			beam(p - Y * 1.24, p + Y * 2.83, .181, TAR)
			beam(p + Y * 2.71, p + Y * 2.88, .193, BRASS)
			beam(p + Y * 2.08, p + Z * 1.73 - Y * .78, .118, TIMBER)
		for k in 7:
			slab(
				p + Y * (k * .36 - .35) - Z * .35,
				Vector3(.826, .349, .21),
				"85593e" if k % 2 else "765445"
			)
	for y in [1.93, 2.08]:
		slab(Vector3(0, y, 0), Vector3(9.53, .14, 1.16), TAR)
	for x in [1.86, 4.14]:
		_light(X * float(x) + Y * 2.48)
	slab(Vector3(2.94, 2.4, 0), Vector3(1.68, .72, .94), TIMBER)


func _customs() -> void:
	for j in range(-5, 6):
		for i in int(2. + 2.38 * sin((j + 6) * .64)):
			slab(
				Vector3(j + i % 2 * .37, i * .46 + .08, 0),
				Vector3(.97, .438, 1.18),
				LIMESTONE[(i + abs(j)) % 4]
			)
	for s in [-1., 1.]:
		var p := X * float(s) * 2.27
		slab(p + Y * 1.35, Vector3(.86, 4.72, .87), LIMESTONE[0])
		for y in [.46, 2.81, 3.64]:
			slab(p + Y * float(y), Vector3(1.22, .17, 1.12), LIMESTONE[2])
		_light(p + Y * 1.89 + Z * .65)
	arch(Y * 2.85, 1.89, .72, 1.22, LIMESTONE, 15)
	_wheel(Vector3(-1.47, .69, 1.31), .72)
	for j in 8:
		slab(Vector3(1.44, .21 + j * .071, 1.58), Vector3(1.14, .078, .92), "ac764d", j * .361)


func _hoist() -> void:
	for d in [-1., 1.]:
		for z in [-1., 1.]:
			var p := X * 2.74 * float(d) + Z * float(z)
			beam(p - Y * 1.27, p + Y * 4.62, .197, TAR)
			beam(p + Y * 1.52, p + Y * 4.33 - X * float(d) * 1.72, .138, TIMBER)
			beam(p - Y, p + Y * .68, .39, "504953", .29)
		slab(X * float(d) * 2.74 + Y * 4.5, Vector3(.47, .43, 3.71), TIMBER)
	slab(Y * 4.71, Vector3(8.88, .31, .61), TAR)
	_wheel(Vector3(-2.76, 3.45, 1.4), .98)
	rope(Vector3(-2.74, 4.42, 1.39), Vector3(.81, 4.63, .19), .21, .056, "c68b52")
	for s in [-1., 1.]:
		beam(Vector3(.82, 4.63, 0), Vector3(.82 + .74 * s, 1.68, 0), .041, "ab784c")
	slab(Vector3(.82, 1.23, 0), Vector3(1.6, .89, 1.18), TIMBER)
	for i in 12:
		crag(
			Vector3(.82 + rng.randf_range(-.53, .53), 1.47, rng.randf_range(-.47, .47)),
			Vector3(.23, .48, .21),
			RED,
			6,
			.43
		)
	for x in [-2.71, 2.71]:
		_light(Vector3(x, 1.78, 1.27))


func _sluice() -> void:
	for j in 5:
		var p := Vector3(j * 2.23 - 4.46, -.9, 0)
		var h := 2.71 + j * .62
		crag(p, Vector3(.91, h, .77), SHALE)
		if j < 4:
			arch(p + Y * (h - .41) + X * 1.115, .78, .46, .84, LIMESTONE, 9)
		slab(p + Y * (h + .48), Vector3(2.41, .24, 1.36), LIMESTONE[2], 0, .27)
		for s in [-1., 1.]:
			slab(p + Y * (h + .71) + Z * float(s) * .61, Vector3(2.41, .42, .23), RED[1], 0, .27)
	for i in 15:
		var q := Vector3(rng.randf_range(-5., 4.7), -.61, rng.randf_range(.68, 1.83))
		crag(q, Vector3(.59, rng.randf_range(.89, 1.71), .61), RED)
