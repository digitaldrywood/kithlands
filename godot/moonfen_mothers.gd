extends "res://wild_carving.gd"
## Old growth behind the watering cups. Leave the central fork open for
## the moving eyes, water and new shoots in origin_yards.py.
const BARK := ["4c3328", "71503c", "594033", "876347", "5f4735"]
const ALDER := ["183d36", "23563c", "427248", "72974f"]
const WILLOW := ["315042", "426a46", "628946", "adb858"]
const HAZEL := ["52332c", "813f29", "a35d32", "d89643"]


func mount(stand: MeshInstance3D, n: int, thicket: Material) -> void:
	var stool := Vector3(0., .35, -.37)
	for i in 7:
		var a := lerpf(-.22, PI + .22, i / 6.)
		var v := X.rotated(Y, a)
		var reach := rng.randf_range(1.34, 2.12)
		var knee := stool + v * .98 + Y * rng.randf_range(-.06, .27)
		_limb([stool + Y * .71, knee, v * reach - Y * .11], [.36, .22, .067])
		if i % 2 == 0:
			_limb(
				[
					knee,
					knee + v * .37 + v.cross(Y) * .38,
					knee + v * .62 + v.cross(Y) * .74 - Y * .69
				],
				[.124, .1, .025]
			)
	for s in [-1., 1.]:
		var side: Vector3 = X * s
		var joint := stool + side * .54 + Y * 1.08
		var elbow := joint + side * .5 + Y * .78 - Z * .29
		match n:
			1:
				# Gnarled fork with a heavy side bough and pale shelf fungi.
				var bend := elbow + side * .08 + Y * .91
				var tip := bend + side * .44 + Y * (1.08 if s > 0 else .38)
				_limb([stool - Y * .41, joint, elbow, bend, tip], [.62, .39, .36, .24, .13])
				_limb(
					[joint, elbow + side * .73 - Y * .27, elbow + side * 1.45 + Y * .26],
					[.31, .19, .082]
				)
				_spray(tip, 1.21, ALDER)
				_spray(elbow + side * 1.45 + Y * .26, .85, ALDER)
				for i in 3:
					var p := joint.lerp(elbow, i * .25) + side * .32 + Z * .17
					crag(
						p,
						Vector3(.27, .086, .24) * (1. - i * .11),
						["904623", "c28444", "edc48a"],
						6,
						.86
					)
			2:
				# Long, drooping shoots on low spreading arms.
				var bow := elbow + side * .61 + Y * 1.21
				var end := bow + side * .95 - Y * .38
				_limb([stool - Y * .4, joint, elbow, bow, end], [.51, .36, .31, .16, .097])
				_spray(bow, 1.18, WILLOW)
				_spray(end, .84, WILLOW)
				for i in 16:
					var p := (
						bow.lerp(end, rng.randf())
						+ side * rng.randf_range(-.29, .58)
						+ Z * rng.randf_range(-.34, .66)
					)
					_frond(p, rng.randf_range(1.12, 2.61), side)
			3:
				# Multiple stems from one coppice stool, with pendant catkins.
				for i in 3:
					var foot := stool + side * (.25 + i * .13) - Y * .41
					var hook := foot + side * (.33 + i * .28) + Y * (1.77 - i * .3) - Z * .47
					var end := (
						hook
						+ side * (.25 + i * .19)
						+ Y * (1.99 - i * .25)
						+ Z * rng.randf_range(-.32, .2)
					)
					_limb(
						[foot, hook, hook.lerp(end, .52) + side * .16, end], [.27, .16, .115, .063]
					)
					_spray(end, .96, HAZEL)
					for j in 4:
						var p := (
							end + Z * rng.randf_range(.16, .46) + side * rng.randf_range(-.3, .3)
						)
						beam(p, p - Y * rng.randf_range(.51, .92), .043, "ebb863", .021, 5)
	var tree := MeshInstance3D.new()
	tree.name = "Mother"
	tree.mesh = finish()
	tree.material_override = thicket
	tree.visibility_range_end = stand.visibility_range_end
	tree.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	stand.add_child(tree)


# Tapered sections share a ring at each elbow. Keep the bark grain running
# along the length, including the twist where the roots enter the earth.
func _limb(line: Array, widths: Array) -> void:
	var prev := PackedVector3Array()
	var axis: Vector3 = line[0].direction_to(line[1])
	var across := axis.cross(Z if absf(axis.z) < .88 else X).normalized()
	for j in line.size():
		var a: Vector3 = line[maxi(0, j - 1)]
		axis = a.direction_to(line[mini(j + 1, line.size() - 1)])
		across = axis.cross(across).cross(axis).normalized()
		var row := PackedVector3Array()
		for i in 9:
			var ray := across.rotated(axis, TAU * i / 9. + j * .23)
			row.append(line[j] + ray * widths[j] * (1.08 if i % 2 else .87))
		if j:
			for i in 9:
				quad(prev[i - 1], row[i - 1], row[i], prev[i], BARK[i % 5])
		prev = row


func _spray(p: Vector3, size: float, tones: Array) -> void:
	# Flattened fans overlap like shingles. Short pairs of folded leaves
	# break up the rim, with deeper tones under the crown.
	for i in 12:
		var ray := X.rotated(Y, i * 2.4)
		var mid := p + ray * (.061 * i * size) + Y * (.33 - .044 * i + rng.randf_range(-.14, .17))
		var w := size * rng.randf_range(.38, .63)
		var top := mid - ray * w * .37 + Y * w * .51
		var bottom := mid - Y * w * .47
		var last := mid + ray * w
		var tint := rng.randi_range(2, 3) if i < 7 else rng.randi_range(1, 2)
		for j in 6:
			var direction := ray.rotated(Y, TAU * (j + 1) / 6.)
			var next := (
				mid + direction * w * rng.randf_range(.76, 1.21) + Y * rng.randf_range(-.11, .11)
			)
			if j == 5:
				next = mid + ray * w
			quad(top, next, last, top, tones[tint])
			quad(bottom, last, next, bottom, tones[j % 2])
			if direction.dot(ray) > -.25:
				var stem := next.lerp(top, .36)
				var tip := (
					next
					+ direction * w * rng.randf_range(.35, .88)
					- Y * w * rng.randf_range(.18, .67)
				)
				var wing := direction.cross(Y) * w * .26
				quad(stem, next - wing, tip, stem, tones[tint])
				quad(stem, tip, next + wing, stem, tones[mini(3, tint + 1)])
			last = next


func _frond(p: Vector3, h: float, side: Vector3) -> void:
	var last := p
	for i in 7:
		var t: float = (i + 1.) / 7.
		var q := p + side * sin(t * 2.5) * .24 - Y * t * h + Z * t * .29
		var w := side * (.073 - .049 * t)
		quad(last - w, last + w, q + w, q - w, WILLOW[1 + i % 3])
		var flick := w * (2.6 if i % 2 else -2.6)
		quad(last, q, q + flick - Y * .14, last, WILLOW[2 + i % 2])
		last = q
