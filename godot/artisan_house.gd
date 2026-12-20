extends "res://council_house.gd"
## One local shop kit. Entrances, NPCs and facilities come from the same
## navigable world as the council. All animation and lighting here are local.
const KIT := preload("res://assets/artisan.glb")
const TEXTILES := {
	"alden": ["Copper", "c58237"],
	"rook": ["Ash", "b84423"],
	"mira": ["Jade", "e995b4"],
	"brin": ["Ash", "528cb3"],
	"kest": ["Copper", "67a973"],
	"fenn": ["Jade", "4cbfca"],
	"vara": ["Ash", "a0abdc"],
	"oren": ["Jade", "9da945"],
	"sol": ["Copper", "cb6653"]
}
const SILK := """
shader_type spatial;
render_mode cull_disabled;
#include "res://sightline.gdshaderinc"
uniform vec4 dye : source_color;
varying vec3 world;
void vertex() {
	world = (MODEL_MATRIX * vec4(VERTEX, 1.)).xyz;
}
void fragment() {
	if (cuts_view(world, CAMERA_POSITION_WORLD, FRAGCOORD.xy, PROJECTION_MATRIX)) discard;
	ALBEDO = COLOR.rgb * dye.rgb;
	ROUGHNESS = .89;
}
"""
var awning: MeshInstance3D
var flame: OmniLight3D


func open_shop(
	id: String, chapter: Dictionary, library: Dictionary, materials: Dictionary
) -> Vector2:
	var center := Vector2.ZERO
	var sill := Vector2.ZERO
	for room in chapter.rooms:
		if room.key == "shop":
			center = room.rect.get_center()
		elif room.key == "porch":
			sill = room.rect.get_center()
	position = Vector3(center.x, 0, center.y)
	rotation.y = atan2(sill.x - center.x, sill.y - center.y)
	var kit := KIT.instantiate()
	var colors: Array = TEXTILES[id]
	var station: String = chapter.bench.kind
	var layout: Dictionary = chapter.bench.layout
	var surface: Material = (
		materials.Rock if id in ["brin", "rook", "sol", "vara", "fenn"] else materials.Wood
	)
	ACTIVITY.mount(self, library[id + "Inlay"], surface)
	var counter := ACTIVITY.stall(self, layout.counter)
	ACTIVITY.mount(counter, library[id + "Counter"], surface)
	activity.display(counter, id, library, surface, true)
	ACTIVITY.mount(ACTIVITY.stall(self, layout.cot), library[id + "Cot"], surface)
	var work := ACTIVITY.stall(self, layout.bench)
	var sections := [
		"Door", "Left", "Right", "Rear", "Planks", "Silk", station, colors[0], id + "Trade"
	]
	for section in sections:
		var piece := kit.get_node(section) as MeshInstance3D
		piece.owner = null
		if section in [station, id + "Trade"]:
			# The source bench was built along the east wall, centred on (3.53,-.25).
			piece.reparent(work, false)
			piece.rotation.y = PI / 2
			piece.position = Vector3(.25, 0, 3.53)
		else:
			piece.reparent(self, false)
		piece.material_override = (
			materials.Rock if section in ["forge", "alchemy", "cook", "Ash"] else materials.Wood
		)
		if section in CUT:
			walls[section] = piece
		elif section == colors[0]:
			roof = piece
		elif section == "Silk":
			awning = piece
			var dyed := ShaderMaterial.new()
			dyed.shader = Shader.new()
			dyed.shader.code = SILK
			dyed.set_shader_parameter("dye", Color(colors[1]).darkened(.1))
			piece.material_override = dyed
	kit.free()
	flame = OmniLight3D.new()
	add_child(flame)
	flame.position = work.transform * Vector3(0, 2.28, 1.2)
	flame.light_color = Color("77fff9") if station == "alchemy" else Color("ffb25a")
	flame.omni_range = 5.4
	var lamp := OmniLight3D.new()
	add_child(lamp)
	lamp.position = counter.transform * Vector3(0, 2.34, 1.21)
	lamp.light_color = Color("ffdbb2").lerp(ACTIVITY.TINT[id], .4)
	lamp.light_energy = 4.8
	lamp.omni_range = 6.3
	return center


func follow(point: Vector3) -> void:
	super.follow(point)
	awning.visible = roof.visible if roof else not inside
	if inside:
		var t := Time.get_ticks_msec() * .001
		flame.light_energy = 4.1 + .23 * sin(t * 6.8) + .13 * cos(t * 10.1)
	else:
		flame.light_energy = 1.8
