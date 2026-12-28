extends Node3D

const Carving := preload("res://wild_carving.gd")
var bounds := {}
var ground: RefCounted


func _site(site: Dictionary) -> MeshInstance3D:
	var prop := MeshInstance3D.new()
	prop.name = site.id
	add_child(prop)
	prop.position = Vector3(site.x, 0, site.z)
	if ground:
		prop.position.y = ground.height(prop.position)
	return prop


func _part(parent: Node3D, shape: Carving, mat: Material) -> MeshInstance3D:
	var node := MeshInstance3D.new()
	node.mesh = shape.finish()
	node.material_override = mat
	node.visibility_range_end = 36.
	parent.add_child(node)
	return node


func _commit(prop: MeshInstance3D, shape: Carving, mat: Material) -> void:
	prop.mesh = shape.finish()
	prop.material_override = mat
	prop.visibility_range_end = 48.
	var box := prop.get_aabb()
	for node in prop.get_children():
		if node is MeshInstance3D:
			box = box.merge(node.transform * node.get_aabb())
	bounds[String(prop.name)] = prop.transform * box
