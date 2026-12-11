extends Node3D
## Cosmetic attachments follow the existing animated rig pivots. A change in
## equipped role/slot/quality is the only thing that rebuilds geometry.
const TINT := {
	"common": "ede2cf",
	"uncommon": "7edf9b",
	"rare": "77beff",
	"epic": "cb9cff",
	"legendary": "ffad55",
	"artifact": "ffdc67"
}
const INLAY := {"Tank": "354e70", "DPS": "643058", "Healer": "286258"}
const ENCHANT := """
shader_type spatial;
render_mode cull_disabled;
void fragment(){
	vec3 tint=COLOR.rgb;
	ALBEDO=tint;
	METALLIC=0.48;
	ROUGHNESS=0.36;
	if(!FRONT_FACING) NORMAL=-NORMAL;
	float beat=0.78+sin(TIME*3.5+UV.y)*0.16;
	EMISSION=tint*(0.26+UV.x*beat);
}
"""
var _paint := ShaderMaterial.new()
var _anchors: Dictionary = {}
var _worn: Dictionary = {}
var _body: Node3D
var _slim := false
var _strong := false
var _orb: MeshInstance3D
var _art: SurfaceTool
var _dye: Color
var _gold: Color
var _cloth: Color
var _grade := 0
var _role := ""


func setup(rig: Node3D) -> void:
	if _body:
		return
	_body = rig.find_child("Traveler", true, false)
	if _body == null:
		return
	var shader := Shader.new()
	shader.code = ENCHANT
	_paint.shader = shader
	_slim = _body.has_node("Tail")
	_strong = absf(_body.get_node("GloveL").position.x) > 0.286
	for side in ["L", "R"]:
		var arm: Node3D = _body.get_node("Glove" + side)
		_anchors["body" + side] = _mount(arm, "Epaulette")
		_anchors["main_hand" + side] = _mount(arm.get_node("Wrist" + side), "Cuff")
	_orb = _mount(_body, "Familiar")
	_anchors.charm = _orb
	set_process(false)


func _mount(pivot: Node3D, label: String) -> MeshInstance3D:
	var node := MeshInstance3D.new()
	node.name = label
	node.material_override = _paint
	node.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	node.visible = false
	pivot.add_child(node)
	return node


func refresh(inventory: Array, role: String) -> void:
	if not _body:
		return
	var equipped: Dictionary = {}
	for item in inventory:
		if item.get("equipped", false) and item.role == role:
			equipped[item.slot] = item.rarity
	if _worn == equipped and _role == role:
		return
	for slot in ["body", "main_hand", "charm"]:
		if _role == role and equipped.get(slot) == _worn.get(slot):
			continue
		var rarity: String = equipped.get(slot, "")
		_grade = maxi(0, TINT.keys().find(rarity))
		_dye = Color(TINT.get(rarity, TINT.common))
		_gold = Color("cea055") if _grade > 0 else Color("988471")
		_cloth = Color(INLAY.get(role, INLAY.Tank))
		if slot == "charm":
			_orb.visible = rarity != ""
			if _orb.visible:
				_begin()
				_charm(role)
				_orb.mesh = _art.commit()
				_process(0)
			continue
		for side in ["L", "R"]:
			var node: MeshInstance3D = _anchors[slot + side]
			node.visible = rarity != ""
			if not node.visible:
				continue
			var sign_side := 1.0 if side == "R" else -1.0
			_begin()
			if slot == "body":
				_shoulder(sign_side, role)
			else:
				_cuff(sign_side, role)
			node.mesh = _art.commit()
	_worn = equipped
	_role = role
	_art = null
	set_process(_orb.visible)


func _process(_delta: float) -> void:
	if not _orb:
		return
	var t := Time.get_ticks_msec() * 0.001
	_orb.position = Vector3(
		0.824 + 0.088 * cos(t * 2.1), 1.833 + 0.091 * sin(t * 2.7), -0.242 + 0.145 * sin(t * 2.1)
	)
	_orb.rotation = Vector3(0.11 * sin(t * 1.3), t * 1.38, 0.124 * cos(t * 2.1))


func _begin() -> void:
	_art = SurfaceTool.new()
	_art.begin(Mesh.PRIMITIVE_TRIANGLES)


func _face(a: Vector3, b: Vector3, c: Vector3, dye: Color, glow := 0.0) -> void:
	var normal := (b - a).cross(c - a).normalized()
	if normal.is_zero_approx():
		return
	_art.set_normal(normal)
	_art.set_color(dye.srgb_to_linear())
	_art.set_uv(Vector2(glow, a.y * 4))
	_art.add_vertex(a)
	_art.add_vertex(b)
	_art.add_vertex(c)


func _gem(p: Vector3, axis: Vector3, w: float, dye: Color, glow := 0.75) -> void:
	var d := axis.normalized()
	var edge := d.cross(Vector3.FORWARD)
	if edge.length_squared() < 0.001:
		edge = d.cross(Vector3.UP)
	edge = edge.normalized() * w
	var q := edge.cross(d)
	var ring := [p + edge, p + q, p - edge, p - q]
	for j in 4:
		_face(ring[j], ring[j - 1], p + axis, dye if j % 2 else dye.lightened(0.21), glow)
		_face(ring[j - 1], ring[j], p - axis, dye.darkened(0.23 if j % 2 else 0.04), glow)


func _band(start: Vector3, end: Vector3, r: float, tip: float, color: Color, glow := 0.0) -> void:
	var normal := (end - start).normalized()
	var tangent := normal.cross(Vector3.FORWARD)
	if tangent.length_squared() < 0.001:
		tangent = normal.cross(Vector3.UP)
	tangent = tangent.normalized()
	var bitangent := normal.cross(tangent)
	for j in 12:
		var t := j * TAU / 12
		var a := tangent * cos(t) + bitangent * sin(t)
		var b := tangent * cos(t + TAU / 12) + bitangent * sin(t + TAU / 12)
		_face(start + a * r, start + b * r, end + b * tip, color, glow)
		_face(start + a * r, end + b * tip, end + a * tip, color, glow)


func _shoulder(side: float, role: String) -> void:
	var scale_factor := 0.74 if _slim else 1.11 if _strong else 1.0
	var p := Vector3(side * 0.056, 0.025, 0)
	var d := Vector3(side * 0.47, 0.884, 0)
	var w := (0.184 + _grade * 0.005) * scale_factor
	var crest := p + d * w * 0.71
	_band(p - d * w * 0.52, p - d * w * 0.38, w * 0.61, w * 1.05, _gold, 0.11)
	_band(p - d * w * 0.38, crest, w, w * 0.74, _cloth)
	_band(p - d * w * 0.38, p - d * w * 0.18, w * 1.05, w * 1.06, _gold, 0.26)
	_band(p - d * w * 0.16, p, w * 1.014, w * 0.99, _dye, 0.57)
	_band(crest, crest + d * w * 0.27, w * 0.78, w * 0.01, _gold, 0.12)
	_gem(p + Vector3.BACK * w * 0.924, d * 0.094, 0.064, _dye, 0.86)
	_gem(p + Vector3.FORWARD * w * 0.924, d * 0.094, 0.064, _dye, 0.86)
	if _grade < 1:
		return
	var count := 1 + mini(2, _grade >> 1)
	for i in count:
		var offset := i - (count - 1) * 0.5
		var tip := crest + Vector3(0, 0, offset * w * 0.82)
		match role:
			"Tank":
				var lip := Vector3(side * 0.089, 0.116, 0)
				_gem(tip + lip * 0.47, lip, 0.081, _dye, 0.53)
			"Healer":
				var leaf := Vector3(side * 0.147, 0.084, offset * 0.096) * scale_factor
				_gem(tip + leaf * 0.47, leaf, 0.063, _dye)
			_:
				var facet := Vector3(side * 0.092, 0.141, offset * 0.113) * scale_factor
				_gem(tip + facet * 0.39, facet, 0.059, _dye, 0.9)


func _cuff(side: float, role: String) -> void:
	var d := Vector3(side * 0.064, -0.909, 0.41).normalized()
	var p := d * 0.188
	var w := 0.092 if _slim else 0.166 if _strong else 0.128
	_band(p - d * 0.092, p + d * 0.088, w, w * 1.05, _cloth)
	for i in [-1, 1]:
		var edge := p + d * float(i) * 0.082
		_band(edge - d * 0.017, edge + d * 0.017, w * 1.08, w * 1.113, _gold, 0.32)
	_band(p - d * 0.108, p - d * 0.099, w * 0.63, w * 1.08, _gold, 0.11)
	_band(p + d * 0.099, p + d * 0.113, w * 1.113, w * 0.62, _gold, 0.11)
	_band(p - d * 0.035, p + d * 0.035, w * 1.091, w * 1.091, _dye, 0.87)
	var outer := p + Vector3.RIGHT * w * side
	_gem(outer, d * 0.098, 0.062, _dye, 0.81)
	if _grade < 2:
		return
	for i in 2 if _grade >= 4 else 1:
		var charm := p + Vector3(side * (w + 0.081), 0.015, 0.072 - 0.144 * i)
		var axis := d * 0.067 if role == "Tank" else Vector3(side * 0.047, 0.081, -0.014)
		_gem(charm, axis, 0.043, _dye, 1.1)


func _charm(role: String) -> void:
	var axis := Vector3.UP
	var core := 0.117 + 0.011 * _grade
	var n := 4 if role == "Tank" else 6 if role == "Healer" else 3
	_gem(Vector3.ZERO, axis * core, core * 0.67, _dye, 1.34)
	for j in n:
		var a := TAU * j / n
		var d := Vector3(cos(a), 0, sin(a))
		var p := d * core * 0.97
		var offset := axis * core * (0.24 if j % 2 else -0.24)
		_gem(p + offset, (axis + d * 0.5) * core * 0.54, 0.036, _gold, 0.54)
	if _grade > 1:
		_band(Vector3.DOWN * 0.014, Vector3.UP * 0.014, core * 1.154, core * 1.154, _dye, 0.85)
	if _grade >= 4:
		_gem(axis * core * 1.47, axis * 0.051, 0.042, _dye, 1)
		_gem(-axis * core * 1.47, axis * 0.051, 0.042, _dye, 1)
