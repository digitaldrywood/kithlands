extends Node3D
## Cosmetic attachments follow the existing animated rig pivots. A change in
## class, role, slot or quality is the only thing that rebuilds geometry.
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
varying vec3 surface;
uniform sampler2D relief : repeat_enable, filter_linear_mipmap;
void vertex(){
	surface=VERTEX;
	if(UV.x<0.0){
		VERTEX.z+=smoothstep(0.01,0.52,1.0-VERTEX.y)*0.024*sin(3.4*TIME+VERTEX.y*8.0);
	}
}
void fragment(){
	vec4 patina=texture(relief, surface.xy*1.45+surface.z*0.42);
	float metal=step(0.05,UV.x)*(1.0-step(0.5,UV.x));
	ALBEDO=COLOR.rgb*(0.65+0.68*patina.a)*patina.b;
	METALLIC=mix(0.06,0.49,metal);
	ROUGHNESS=mix(0.73,0.52,metal)+0.25*(0.5-patina.a);
	if(dot(NORMAL,VIEW)<0.) NORMAL=-NORMAL;
	float beat=0.18+sin(TIME*2.5+UV.y)*0.04;
	EMISSION=COLOR.rgb*smoothstep(0.57,1.34,UV.x)*beat;
}
"""
var casting := false
var relics := preload("res://field_relics.gd").new()
var _paint := ShaderMaterial.new()
var _anchors: Dictionary = {}
var _worn: Dictionary = {}
var _body: Node3D
var _slim := false
var _strong := false
var _title := ""
var _crest: MeshInstance3D
var _skirt: MeshInstance3D
var _art: SurfaceTool
var _dye: Color
var _gold: Color
var _cloth: Color
var _grade := 0
var _role := ""
var _armor := ""


func setup(rig: Node3D) -> void:
	if _body:
		return
	_body = rig.find_child("Traveler", true, false)
	if _body == null:
		return
	var shader := Shader.new()
	shader.code = ENCHANT
	_paint.shader = shader
	_paint.set_shader_parameter("relief", preload("res://surfaces/oak.png"))
	_slim = _body.has_node("Tail")
	_strong = absf(_body.get_node("GloveL").position.x) > 0.286
	for side in ["L", "R"]:
		var arm: Node3D = _body.get_node("Glove" + side)
		_anchors["body" + side] = _mount(arm, "Epaulette")
		_anchors["main_hand" + side] = _mount(arm.get_node("Wrist" + side), "Cuff")
	_crest = _mount(_body, "GuildSign")
	_crest.position = Vector3(-0.716 if _strong else -0.607, 1.956, -0.34 if _strong else -0.287)
	if absf(_body.get_node("GloveL").position.x) > 0.31:
		# Keep the sigil above the treant's canopy.
		_crest.position = Vector3(-0.823, 2.235, -0.29)
	_crest.scale = Vector3.ONE * 0.68
	_crest.rotation = Vector3(-0.156, 0.0, 0.527)
	_skirt = _mount(_body, "Livery")
	add_child(relics)
	relics.setup(_body)


func _mount(pivot: Node3D, label: String) -> MeshInstance3D:
	var node := MeshInstance3D.new()
	node.name = label
	node.material_override = _paint
	node.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	node.visible = false
	pivot.add_child(node)
	return node


func refresh(inventory: Array, role: String, title: String = "", starter: Dictionary = {}) -> void:
	if not _body:
		return
	if title != _title:
		_title = title
		casting = role == "Healer" or title == "Ember Mage"
		_crest.visible = _insignia(title)
	var equipped: Dictionary = {}
	# Starter clothing is cosmetic. Real inventory slots override it independently.
	if starter.get("starter_prop", "") != "":
		equipped = {"body": "common", "armor": starter.armor_type, "prop": starter.starter_prop}
	for item in inventory:
		if item.get("equipped", false) and item.role == role:
			equipped[item.slot] = item.rarity
			if item.slot == "body":
				equipped.armor = item.get("armor_type", "")
	if _worn == equipped and _role == role:
		return
	relics.fit(equipped, role)
	for slot in ["body", "main_hand"]:
		if (
			_role == role
			and _armor == equipped.get("armor", "")
			and equipped.get(slot) == _worn.get(slot)
		):
			continue
		var rarity: String = equipped.get(slot, "")
		_grade = maxi(0, TINT.keys().find(rarity))
		_dye = Color(TINT.get(rarity, TINT.common))
		_gold = Color("cea055") if _grade > 0 else Color("988471")
		_cloth = Color(INLAY.get(role, INLAY.Tank))
		if slot == "body":
			_skirt.visible = rarity != ""
			if _skirt.visible:
				_begin()
				_livery(equipped.get("armor", ""))
				_skirt.mesh = _art.commit()
		for side in ["L", "R"]:
			var node: MeshInstance3D = _anchors[slot + side]
			node.visible = rarity != ""
			if not node.visible:
				continue
			var sign_side := 1.0 if side == "R" else -1.0
			_begin()
			if slot == "body":
				_shoulder(sign_side, equipped.get("armor", ""))
			else:
				_cuff(sign_side)
			node.mesh = _art.commit()
	_armor = equipped.get("armor", "")
	_worn = equipped
	_role = role
	_art = null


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


# Rolled borders overlap the previous lame. Enamel and studs carry rarity.
func _shoulder(side: float, armor: String) -> void:
	var plate := armor in ["Plate", "Mail"]
	var p := Vector3(side * 0.034, -0.015, 0)
	var d := Vector3(side * 0.34, 0.94, 0).normalized()
	var tangent := Vector3(d.y, -d.x, 0)
	var w := 0.176 * (0.78 if _slim else 1.11 if _strong else 1.0)
	var finish := Color("70513c") if armor == "Leather" else _cloth
	if plate:
		finish = Color("82919b") if armor == "Plate" else Color("586778")
	var metal := 0.2 if plate else 0.0
	var layers := 3 if armor == "Plate" else 1 if armor == "Cloth" else 2
	for i in layers:
		var lip := p - d * w * (0.24 + i * 0.31)
		var radius := w * (1.05 - i * 0.074)
		_band(lip, lip + d * w * 0.39, radius, radius * 0.89, finish, metal)
		_band(lip - d * w * 0.045, lip, radius * 0.94, radius * 1.02, _gold, 0.2)
		_band(lip, lip + d * w * 0.051, radius * 1.02, radius, _gold, 0.2)
		for j in 10:
			var t := j * TAU / 10
			var normal := tangent * cos(t) + Vector3.BACK * sin(t)
			var stud := lip + d * w * 0.14 + normal * radius * 0.969
			_band(stud, stud + normal * 0.006, 0.009, 0.007, _gold, 0.16)
			_band(stud + normal * 0.006, stud + normal * 0.01, 0.007, 0.0, _gold, 0.16)
	for j in 8:
		var a := j * PI / 16
		var b := (j + 1) * PI / 16
		var base := p + d * w * 0.13
		_band(
			base + d * w * sin(a) * 0.82,
			base + d * w * sin(b) * 0.82,
			w * cos(a),
			w * cos(b),
			finish,
			metal
		)
	var rim := p + d * w * 0.11
	_band(rim, rim + d * w * 0.059, w * 1.03, w * 1.02, _gold, 0.2)
	for sign_z in [-1.0, 1.0]:
		var center: Vector3 = p + Vector3.BACK * sign_z * w
		_gem(center, d * w * 0.41, w * 0.26, _gold, 0.21)
		_gem(center + Vector3.BACK * sign_z * w * 0.11, d * w * 0.28, w * 0.19, _dye, 0.83)


func _cuff(side: float) -> void:
	var d := Vector3(side * 0.068, -0.932, 0.36).normalized()
	var p := d * 0.165
	var w := 0.081 if _slim else 0.117 if _strong else 0.102
	_band(p - d * 0.109, p + d * 0.102, w * 1.1, w * 0.85, Color("613c29"))
	for j in 4:
		var edge := p + d * (j * 0.05 - 0.10)
		var r := w * (1.16 - j * 0.073)
		_band(edge, edge + d * 0.048, r, r * 0.94, _cloth, 0.13)
		_band(edge - d * 0.005, edge + d * 0.006, r, r * 1.01, _gold, 0.24)
		_gem(edge + Vector3.BACK * r + d * 0.024, d * 0.012, 0.009, _gold, 0.17)
	_band(p + d * 0.096, p + d * 0.108, w * 0.92, w * 0.83, _gold, 0.17)
	var outer := p + Vector3.RIGHT * w * side
	_gem(outer, d * 0.074, 0.034, _gold, 0.24)
	_gem(outer + Vector3.RIGHT * side * 0.018, d * 0.049, 0.025, _dye, 0.83)


# Rows wrap the waist with independent scallops and a scalloped hem.
func _panel(t: float, depth: float, width: float, distance: float) -> Vector3:
	var radius := 0.212 + depth * 0.041 + (0.024 if _strong else 0.0)
	var x := sin(t) * radius
	var y := 1.02 - depth * width
	var z := cos(t) * (0.187 + depth * 0.097)
	return Vector3(x, y, z) + Vector3(sin(t), 0, cos(t)) * distance


func _livery(armor: String) -> void:
	var fabric := armor == "Cloth"
	var hide := armor == "Leather"
	var plate := armor == "Plate"
	var rows := 1 if fabric else 2 if hide else 4 if plate else 5
	var columns := 36
	var base := (
		_cloth
		if fabric
		else Color("75402a") if hide else Color("88939a") if plate else Color("455362")
	)
	var finish := -0.1 if fabric else 0.0 if hide else 0.15
	var width := 0.54 if fabric else 0.32 if hide else 0.28
	if _slim:
		width *= 0.67
	for i in columns:
		var a := (float(i) / columns - 0.5) * 3.8
		var b := (float(i + 1) / columns - 0.5) * 3.8
		var ridge := i % 6
		var left := width * (0.95 + sin(PI * ridge / 6.0) * 0.05)
		var right := width * (0.95 + sin(PI * (ridge + 1) / 6.0) * 0.05)
		if fabric:
			left *= .79 + .21 * cos(a * 3.0)
			right *= .79 + .21 * cos(b * 3.0)
		for j in rows:
			var top := float(j) / rows
			var bottom := float(j + 1) / rows
			var tint := base.lightened(.055) if (i + j) % 2 and armor == "Mail" else base
			var d := 0.007 if ridge % 2 and fabric else 0.0
			var p := _panel(a, top, left, d)
			var q := _panel(b, top, right, d)
			var r := _panel(b, bottom, right, .013)
			var s := _panel(a, bottom, left, .013)
			_face(p, q, r, tint, finish)
			_face(p, r, s, tint, finish)
			var hem := _gold if j == rows - 1 or plate else Color("29303d")
			_band(s, r, .005, .005, hem, finish)
			if not ridge:
				_band(p, s, .005, .005, _gold, finish)
			if ridge == 3 and j == 0:
				_gem(p.lerp(s, .21), Vector3.UP * .018, .012, _dye, .7)


# The class crest remains readable above the shoulder even without gear.
func _insignia(title: String) -> bool:
	var brass := Color("dcab54")
	var wood := Color("663d27")
	var light := Color("fff4b6")
	var up := Vector3.UP
	var right := Vector3.RIGHT
	var face := Vector3.BACK
	var p := Vector3.ZERO
	_begin()
	match title:
		"Mill Warden":
			# Brass waterwheel with blue enamel vanes.
			_arc(0.20, 0.025, brass)
			for i in 6:
				var d := up.rotated(face, TAU * i / 6)
				_gem(d * 0.138, d * 0.109, 0.049, Color("68b7ff"))
			_gem(p, face * 0.083, 0.081, light)
		"Ember Mage":
			_arc(0.164, 0.032, brass, PI, TAU)
			for i in [-1.0, 1.0]:
				_gem(
					Vector3(0.105 * i, 0.056, 0),
					Vector3(i * 0.069, 0.178, 0),
					0.071,
					Color("ff5b2b")
				)
			_gem(up * 0.078, up * 0.248, 0.095, Color("ffae27"), 1.12)
			_gem(p, face * 0.11, 0.068, light)
		"Springkeeper":
			for i in 5:
				var d := up.rotated(face, TAU * i / 5)
				_gem(d * 0.136, d * 0.121, 0.092, Color("ff96bf"))
			_gem(p, face * 0.095, 0.099, Color("ffed71"))
		"Stonebreaker":
			_gem(p, face * 0.119, 0.261, brass, 0.29)
			_gem(p, face * 0.181, 0.184, Color("6ee2d9"))
			for i in [-1.0, 1.0]:
				_gem(right * i * 0.166, up * 0.153, 0.092, Color("73839a"), 0.26)
		"Pine Hunter":
			for i in [-1.0, 0.0, 1.0]:
				var d := up.rotated(face, i * 0.38)
				var feather := Color("b1d643") if i else Color("fff0ab")
				_gem(d * 0.197 - up * 0.16, d * 0.217, 0.068, feather)
				_band(-up * 0.16, d * 0.463 - up * 0.16, 0.019, 0.004, brass)
		"Field Alchemist":
			_gem(-up * 0.034, up * 0.192, 0.174, Color("00e7ce"), 0.99)
			_band(up * 0.088, up * 0.216, 0.055, 0.064, brass, 0.28)
			_gem(up * 0.226, up * 0.061, 0.083, Color("ff997a"))
			_arc(0.189, 0.018, light, PI * 0.87, PI * 2.13)
		"Frostblade":
			for i in 6:
				var d := up.rotated(face, TAU * i / 6)
				_gem(d * 0.105, d * 0.145, 0.049, Color("8fdbff"))
				var edge := d.cross(face) * 0.067
				_gem(d * 0.14, edge, 0.027, light)
			_gem(p, face * 0.11, 0.085, Color("4173e6"))
		"Fen Druid":
			for i in [-1.0, 1.0]:
				var stem := Vector3(i * 0.159, 0.031, 0.0)
				_band(-up * 0.186, stem, 0.047, 0.014, wood)
				_gem(stem, Vector3(0.092 * i, 0.127, 0), 0.076, Color("7dea85"))
			_gem(up * 0.148, up * 0.177, 0.094, Color("ffce4b"))
			_gem(p, face * 0.069, 0.058, brass)
		"Dusk Knight":
			_arc(0.173, 0.052, Color("b692fa"), PI * 0.72, PI * 2.28)
			_gem(up * 0.062, up * 0.139, 0.054, light)
			_gem(up * 0.062, right * 0.106, 0.042, light)
		_:
			_art = null
			return false
	_band(-up * 1.05 - face * 0.043, -up * 0.147, 0.029, 0.033, wood)
	_band(-up * 0.278, -up * 0.168, 0.051, 0.045, brass, 0.24)
	_crest.mesh = _art.commit()
	_art = null
	return true


func _arc(radius: float, width: float, tint: Color, start := 0.0, end := TAU) -> void:
	var points := PackedVector3Array()
	for i in 17:
		var d := Vector3.RIGHT.rotated(Vector3.BACK, lerpf(start, end, i / 16.0))
		for j in 4:
			var t := TAU * j / 4
			points.append(d * (radius + width * cos(t)) + Vector3.BACK * width * sin(t))
	for i in 16:
		for j in 4:
			var a := i * 4 + j
			var b := i * 4 + (j + 1) % 4
			_face(points[a], points[b], points[a + 4], tint, 0.42)
			_face(points[b], points[b + 4], points[a + 4], tint, 0.42)
