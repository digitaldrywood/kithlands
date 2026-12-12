extends "res://wild_carving.gd"
## Ribbon kelp beds on the sheltered lip of each reef. One instanced tuft
## with bowed, twisted blades and beaded luminous tips. Rooted in grade space.


func _tuft() -> ArrayMesh:
	for j in 11:
		var angle := 2.4 * j
		var reach := rng.randf_range(.27, .77)
		var rise := 2.04 - reach * 1.52 + rng.randf_range(-.3, .28)
		var twist := rng.randf_range(-1.42, 1.42)
		var breadth := rng.randf_range(.054, .118)
		var a: Vector3
		var b: Vector3
		for i in 11:
			var t := i * .1
			var radial := X.rotated(Y, angle + twist * t * .46)
			var p := radial * reach * (.07 + t * t) + Y * rise * (t + .13 * sin(PI * t))
			var width := breadth * (.07 + pow(sin(PI * t * .998), .63))
			var edge := Z.rotated(Y, angle + t * twist + .34 * sin(j + 10. * t)) * width
			if i > 0:
				quad(a, b, p + edge, p - edge, "ffffff")
				# Encode the margin and growth coordinate for veins and moving light.
				for k in 4:
					var uv := Vector2(float(k in [1, 2]), t if k >= 2 else t - .1)
					_paint[_paint.size() - 4 + k] = Color(uv.x, uv.y, j / 11., 1.)
			a = p - edge
			b = p + edge
	return finish()


func plant(region: Node3D, chapter: Dictionary) -> void:
	var tuft := _tuft()
	var material := ShaderMaterial.new()
	material.shader = preload("res://ribbon_kelp.gdshader")
	for room in chapter.rooms:
		if room.key not in ["refuge", "summit"] and not room.key.begins_with("room_"):
			continue
		var rect: Rect2 = room.rect
		var beds: Array[Transform3D] = []
		for i in 12:
			var direction := Vector2.RIGHT.rotated((i % 4) * PI * .5)
			var tangent := direction.orthogonal()
			var p := rect.get_center() + direction * (rect.size * .5 + Vector2.ONE * .34)
			p += tangent * rect.size * ((floorf(i / 4.) - 1.) * .32 + rng.randf_range(-.08, .08))
			if region.distance_to_floor(p, chapter.rooms) < .1:
				continue
			var size := rng.randf_range(.59, 1.13)
			for j in 3:
				var q := p + tangent * (j - 1.) * .63 + direction * rng.randf_range(-.19, .31)
				var base := Vector3(q.x, 0, q.y)
				base.y = region.footing.height(base) - .105
				var scale := size if j == 1 else size * rng.randf_range(.38, .78)
				var axes := Basis(Y, rng.randf() * TAU).scaled(Vector3.ONE * scale)
				beds.append(Transform3D(axes, base))
		if beds.is_empty():
			continue
		var instances := MultiMesh.new()
		instances.transform_format = MultiMesh.TRANSFORM_3D
		instances.mesh = tuft
		instances.instance_count = beds.size()
		for i in beds.size():
			instances.set_instance_transform(i, beds[i])
		var cluster := MultiMeshInstance3D.new()
		cluster.multimesh = instances
		cluster.material_override = material
		cluster.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		cluster.extra_cull_margin = .54
		cluster.visibility_range_end = 29.
		region._scenery(cluster)
