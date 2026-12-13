extends RefCounted
## Joint-local support points. Bind once per rig and sample only after the
## final pose. Plane sizes include the forward reach of an attack.
const SPAN := {
	"wolf": Vector2(2., 3.6), "goblin": Vector2(2., 2.7),
	"tollkeeper": Vector2(3.55, 3.8), "lockjaw": Vector2(3., 5.2),
	"bat": Vector2(3.6, 3.), "boss": Vector2(5.8, 4.2),
	"archivist": Vector2(3.7, 4.6), "slime": Vector2(2.8, 3.25),
}
var _joints: Array[Node3D] = []
var _sites := PackedVector3Array()
var _feet := PackedVector4Array()
var _wings := PackedVector4Array()
var _tip: Node3D
var _radius := .135
var _airborne := false
var _center := Vector3.ZERO
var _extent := Vector2(.675, .84)


func _init(body: Node3D, kind: String) -> void:
	_feet.resize(6)
	_airborne = kind in ["bat", "boss", "archivist"]
	match kind:
		"wolf":
			_extent = Vector2(.49, .93)
			for leg in ["ForeL", "ForeR", "HindL", "HindR"]:
				_add(body, leg + "Pad", Vector3(0., -.094, .075))
		"goblin":
			_extent = Vector2(.53, .56)
			_radius = .098
			for boot in ["BootL", "BootR"]:
				for z in [-.056, .056, .16]:
					_add(body, boot, Vector3(0., -.115, z))
		"tollkeeper":
			_extent = Vector2(1.12, 1.04)
			for side in ["L", "R"]:
				var sign_x := -1. if side == "L" else 1.
				for i in 3:
					var p := Vector3(sign_x * (.692 - .036 * i), -.518, .391 - .446 * i)
					_add(body, "Stilt" + str(i) + side, p)
		"lockjaw":
			_tip = body.find_child("Scull2", true, false)
			_extent = Vector2(.84, 1.26)
			_radius = .18
			for side in ["L", "R"]:
				var x := -.323 if side == "L" else .323
				_add(body, "Fore" + side, Vector3(x, -.415, .13))
				_add(body, "Hind" + side, Vector3(x, -.415, -.058))
		"bat", "boss":
			var bat := kind == "bat"
			_center = Vector3(0., 1.022, .063) if bat else Vector3(0., .181, .115)
			_extent = Vector2(.44, .52) if bat else Vector2(.85, .83)
			var point := Vector3(.5, .066, -.094) if bat else Vector3(.91, .37, -.042)
			_add(body, "WingL", point * Vector3(-1., 1., 1.))
			_add(body, "WingR", point)
			_wings.resize(2)
		"archivist":
			_center = Vector3(0., .365, .169)
			_extent = Vector2(1.16, 1.29)


func _add(body: Node3D, key: String, point: Vector3) -> void:
	_joints.append(body.find_child(key, true, false))
	_sites.append(point)


func project(actor: Node3D) -> void:
	var inverse: Transform3D = actor.shadow.global_transform.affine_inverse()
	var mat := actor.shadow.material_override as ShaderMaterial
	var scale: float = actor._rest_scale.y
	var chest: Vector3 = inverse * actor.body.to_global(_center)
	var extent := _extent
	var strength := 1.
	if actor.kind == "slime":
		chest = inverse * actor.rig.global_position
		var jump := maxf(0., chest.y + actor.PATCH_HEIGHT)
		extent = Vector2(.78, .72) * (actor.rig.scale.x / scale + jump * .45)
		strength -= .56 * smoothstep(0., .32, jump)
	elif _airborne:
		var lift := maxf(0., chest.y + actor.PATCH_HEIGHT) / scale
		extent += Vector2.ONE * lift * .16
		strength = clampf(.96 - lift * .29, .24, .95)
	for i in _joints.size():
		var p := inverse * _joints[i].to_global(_sites[i])
		if _wings.is_empty():
			_feet[i] = Vector4(p.x, p.z, p.y + actor.PATCH_HEIGHT, scale * _radius)
		else:
			var blur := maxf(0., p.y) / scale * .12
			var width := .53 if actor.kind == "bat" else .93
			_wings[i] = Vector4(p.x, p.z, width + blur, .29 + blur)
	if not _wings.is_empty():
		mat.set_shader_parameter(&"wings", _wings)
	elif not _joints.is_empty():
		mat.set_shader_parameter(&"feet", _feet)
	var tip: Vector3 = inverse * _tip.global_position if _tip else chest
	mat.set_shader_parameter(&"chest", Vector2(chest.x, chest.z))
	mat.set_shader_parameter(&"tail", Vector2(tip.x, tip.z))
	mat.set_shader_parameter(&"extent", extent)
	mat.set_shader_parameter(&"strength", strength)
	mat.set_shader_parameter(&"support", 1.)
