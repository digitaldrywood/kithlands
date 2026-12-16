extends RefCounted

var swarm: MultiMesh


func mount(holder: Node3D, wings: Color) -> void:
	var hive := MultiMeshInstance3D.new()
	hive.visibility_range_end = 19.
	hive.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var shape := SphereMesh.new()
	shape.rings = 3
	shape.radial_segments = 7
	var wax := StandardMaterial3D.new()
	wax.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	wax.vertex_color_use_as_albedo = true
	shape.material = wax
	swarm = MultiMesh.new()
	swarm.transform_format = MultiMesh.TRANSFORM_3D
	swarm.use_colors = true
	swarm.mesh = shape
	swarm.instance_count = 21
	for i in swarm.instance_count:
		swarm.set_instance_color(i, Color("ffc454") if i % 3 == 0 else wings)
	hive.multimesh = swarm
	holder.add_child(hive)
	pollinate(0.)


func pollinate(t: float) -> void:
	for i in 7:
		var a := t * (1.34 + i * .076) + i * 2.399
		var radius := .86 + .43 * cos(a)
		var bee := Vector3(
			radius * sin(a * 2.), .91 + .54 * sin(a * 3.0), .75 + .57 * sin(a) * sin(a)
		)
		var yaw := Basis(Vector3.UP, a * 2.)
		swarm.set_instance_transform(
			i * 3, Transform3D(yaw.scaled_local(Vector3(.072, .08, .138)), bee)
		)
		for side in 2:
			var sign_x := side * 2 - 1
			var wings := yaw * Basis(Vector3.FORWARD, sign_x * (.43 + .68 * sin(a * 29.)))
			var wing := bee + wings * Vector3(.059 * sign_x, .039, 0)
			swarm.set_instance_transform(
				i * 3 + 1 + side, Transform3D(wings.scaled_local(Vector3(.104, .019, .055)), wing)
			)
