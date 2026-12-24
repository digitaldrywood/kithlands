extends Node3D
## Cosmetic attachments follow the existing animated rig pivots. A change in
## class, role, slot or quality is the only thing that rebuilds geometry.
const SMITH := preload("res://field_ornaments.gd")
const FINISH := preload("res://field_finish.gd")
const HEMS := preload("res://field_hems.gd")
const TINT := {
	"common": "ede2cf",
	"uncommon": "7edf9b",
	"rare": "77beff",
	"epic": "cb9cff",
	"legendary": "ffad55",
	"artifact": "ffdc67"
}
const INLAY := {"Tank": "394651", "DPS": "594439", "Healer": "40514b"}
const ENCHANT := (
	"""
shader_type spatial;
render_mode cull_disabled;
varying vec3 surface;
uniform sampler2D thread_tile : repeat_enable, filter_linear_mipmap;
uniform sampler2D hide_tile : repeat_enable, filter_linear_mipmap;
uniform sampler2D steel_tile : repeat_enable, filter_linear_mipmap;
uniform sampler2D links_tile : repeat_enable, filter_linear_mipmap;
uniform bool apron;
uniform bool fitted_boot;
uniform vec4 elbow_flex = vec4(0.,0.,0.,1.);
uniform vec3 elbow_pivot;
uniform vec3 sleeve_scale = vec3(0.);
uniform mat3 knee_bend = mat3(1.0);
uniform mat3 ankle_bend = mat3(1.0);
uniform vec3 ankle_pivot;
uniform vec3 boot_scale_sq = vec3(1.);
"""
	+ preload("res://field_drape.gd").FOLDS
	+ HEMS.LIFT
	+ preload("res://field_gusset.gd").TURN
	+ """
void vertex(){
	surface=VERTEX;
	if(fitted_boot){
		float roll=1.-smoothstep(0.,.094,VERTEX.y-ankle_pivot.y);
		if(roll>0.){
			VERTEX=mix(VERTEX,ankle_pivot+ankle_bend*(VERTEX-ankle_pivot),roll);
			vec3 sole_normal=boot_scale_sq*(ankle_bend*(NORMAL/boot_scale_sq));
			NORMAL=normalize(mix(NORMAL,sole_normal,roll));
		} else if(COLOR.a<.5){
			float flex=.46*smoothstep(-.05,.045,VERTEX.y);
			VERTEX=mix(VERTEX,knee_bend*VERTEX,flex);
			NORMAL=normalize(mix(NORMAL,knee_bend*NORMAL,flex));
		}
	}
	if(sleeve_scale.y > 0. && COLOR.a < .5){
		float weight=.52*smoothstep(.204,.303,-VERTEX.y);
		vec4 bend=normalize(mix(vec4(0.,0.,0.,1.),elbow_flex,weight));
		VERTEX=(turn(VERTEX*sleeve_scale-elbow_pivot,bend)+elbow_pivot)/sleeve_scale;
		NORMAL=normalize(turn(NORMAL/sleeve_scale,bend)*sleeve_scale);
	}
	if(apron) drape(VERTEX, NORMAL, MODEL_MATRIX);
	if(UV.x<0.0){
		fold(VERTEX, NORMAL, UV2.y, MODEL_MATRIX);
	}
}
// A continuous woven device on each actual mantle. The shape code is the
// LIVERIES order in field_ornaments, with the anonymous garment at 1.
float weave(vec2 uv, float motif) {
	vec2 p = vec2(uv.x, (uv.y-0.44)*3.1);
	float r = length(p);
	float x = abs(p.x);
	float d = 1.0;
	if (motif == 2.0) {
		// Waterwheel with a forged hub and eight spokes.
		float spoke = min(min(x,abs(p.y)),abs(x-abs(p.y))*0.707);
		d = min(abs(r-0.444), min(abs(r-0.12), max(spoke,r-0.444)));
	} else if (motif == 3.0) {
		// Paired sweeping pinions.
		float feather = abs(p.y + x*0.87 - 0.20);
		d = max(min(feather,abs(feather-0.145)),max(x-0.58,abs(p.y)-0.43));
	} else if (motif == 4.0) {
		// Crescent with a single pearl.
		d = min(max(r-0.37,0.327-length(p-vec2(0.13,-0.085))),length(p-vec2(0.18,-0.15))-0.055);
	} else if (motif == 5.0) {
		float crown = p.y-x*0.83;
		float bough = min(min(abs(crown+0.40),abs(crown+0.18)),abs(crown-0.04));
		d = min(max(bough,x-0.32-p.y*0.34), max(x,abs(p.y)-0.45));
	} else if (motif == 6.0) {
		float wave = abs(p.y-0.15*sin(7.0*p.x)-0.12);
		d = min(max(min(wave,abs(wave-0.13)), x-0.56),length(p+vec2(0.18,0.22))-0.08);
	} else if (motif == 7.0) {
		float ridge = abs(p.y-x*1.35+0.39);
		d = max(min(min(ridge,abs(ridge-0.24)),abs(p.y-0.31)),max(x-0.51,p.y-0.31));
	} else if (motif == 8.0) {
		vec2 q = vec2(x,abs(p.y));
		float ray = min(q.x,abs(dot(q,vec2(0.50,-0.866))));
		d = max(min(ray,abs(r-0.27)), r-0.47);
	} else if (motif == 9.0) {
		// Dawnsteel sun rising over the embroidered horizon.
		float ray = min(min(x,abs(p.y)),abs(x-abs(p.y))*0.707);
		float sun = min(r-0.19,max(ray,max(0.29-r,r-0.51)));
		float horizon = max(abs(p.y-0.14),x-0.5);
		d = min(max(sun,p.y-0.055),horizon);
	}
	float aa = min(0.08, max(0.006, fwidth(r)*0.6));
	return 1.0 - smoothstep(0.024-aa,0.024+aa,d);
}
void fragment(){
	float metal=step(0.05,UV.x)*(1.0-step(0.5,UV.x));
	float fabric = UV.x < 0.0 ? 1.0 : round(UV2.x);
	float polish = clamp(UV2.y*.25,0.0,1.0);
	// The local projection stays attached to the skinned part while it rotates.
	// Select the broadest plane of each triangle for bracers and shoulder roofs.
	vec3 plane=abs(cross(dFdx(surface),dFdy(surface)));
	vec2 layer=plane.z>=max(plane.x,plane.y)?surface.xy:
		(plane.x>plane.y ? surface.zy : surface.xz);
	bool linked=fabric==3.0 && metal>.5;
	bool cloth=fabric==1.0 && metal<.5;
	bool hide=!cloth && metal<.5 && UV.x<.5;
	vec2 coord = layer*vec2(1.,-1.)*(linked?16.:3.65);
	// The fitted warp runs from the yoke to the hem even when a fold
	// turns edge-on. Keep the stitches on a single continuous textile.
	if(UV.x<0.) coord=UV2*vec2(1.08,3.42);
	vec2 dx=dFdx(coord);
	vec2 dy=dFdy(coord);
	vec4 tile;
	if(linked) tile=textureGrad(links_tile,coord,dx,dy);
	else if(cloth) tile=textureGrad(thread_tile,coord,dx,dy);
	else if(hide) tile=textureGrad(hide_tile,coord,dx,dy);
	else tile=textureGrad(steel_tile,coord,dx,dy);
	ALBEDO=COLOR.rgb*mix(1.,tile.b,linked?.77:.46);
	float grain=tile.a;
	if(linked) grain+=.064;
	if(!cloth) grain-=.072*polish;
	AO=tile.b;
	AO_LIGHT_AFFECT=.5;
	SPECULAR=cloth?.21:(hide?.36:.52);
	if(UV.x < 0.0){
		float code = round(-UV.x);
		vec2 border = vec2(1.-abs(UV2.x), (1.-UV2.y)*2.85);
		float edge = min(border.x,border.y);
		float aa = clamp(.55*fwidth(edge),.004,.085);
		float seam = 1.-smoothstep(.012-aa,.012+aa,abs(edge-.023));
		float band = 1.-smoothstep(.112-aa,.112+aa,edge);
		float pattern = weave(UV2,code)*step(.5,UV.y);
		// Interlocked strands meet along the diagonal at the corners.
		// Fade the crossing detail before it falls below one pixel.
		float run = max(border.x,border.y);
		float resolved = 1.-smoothstep(.026,.096,fwidth(run));
		float braid = abs(sin(34.*run));
		float strand = abs(abs(edge-.068) - .025*braid*resolved);
		float plait = 1.-smoothstep(.008-aa,.008+aa,strand);
		if(UV.y>1.5) seam=max(seam,plait*mix(.43,1.,resolved));
		// The triangular collar facing echoes the lower braid.
		float collar = UV2.y + .065*abs(UV2.x);
		float join = abs(collar-.108)*2.85;
		if(UV.y>.5) seam=max(seam,1.-smoothstep(.01-aa,.01+aa,join));
		float facing = max(band,1.-smoothstep(.088,.11,collar));
		ALBEDO *= 1.-.48*facing;
		vec3 thread=vec3(0.48,0.29,0.12);
		if(code==4.0 || code==8.0) thread=vec3(0.51,0.55,0.50);
		if(code==3.0) thread=vec3(0.55,0.19,0.06);
		float brightness=0.37 + 0.127*UV.y;
		float embroidery=max(seam,pattern);
		float stitch = 1.-.23*resolved*pow(abs(cos(96.*(UV2.x+UV2.y*2.85))),6.);
		ALBEDO=mix(ALBEDO,thread*brightness*tile.b*stitch,embroidery);
		grain=mix(grain,.42,embroidery);
		metal=.43*embroidery;
	}
	// SurfaceTool stores linear colors. Compatibility renders directly to sRGB.
	if (OUTPUT_IS_SRGB) {
		vec3 c = max(ALBEDO, vec3(0.0));
		ALBEDO = mix(c*12.92,1.055*pow(c,vec3(1.0/2.4))-0.055,step(vec3(0.0031308),c));
	}
	METALLIC=metal*(linked?.55:.68);
	ROUGHNESS=clamp(grain,.23,.94);
	// Rebuild the tangent frame from derivatives. These procedural ornaments
	// store their material tags in UV, so there is no imported tangent basis.
	if(dot(NORMAL,VIEW)<0.) NORMAL=-NORMAL;
	vec3 q1=cross(dFdy(VERTEX),NORMAL);
	vec3 q2=cross(NORMAL,dFdx(VERTEX));
	vec3 tangent=q1*dx.x+q2*dy.x;
	vec3 bitangent=q1*dx.y+q2*dy.y;
	float unit=inversesqrt(max(1.e-18,max(dot(tangent,tangent),dot(bitangent,bitangent))));
	vec2 slope=tile.xy*2.-1.;
	NORMAL=normalize(NORMAL+(tangent*slope.x-bitangent*slope.y)*unit);
	float beat=0.095+sin(TIME*2.5+UV.y)*0.02;
	EMISSION=COLOR.rgb*smoothstep(0.57,1.34,UV.x)*beat;
}
"""
)
var casting := false
var relics := preload("res://field_relics.gd").new()
var draft := Vector3.ZERO
# Keep one compiled program. Each wearer retains independent uniforms.
static var _enchant_shader: Shader
var _paint := ShaderMaterial.new()
var _anchors: Dictionary = {}
var _worn: Dictionary = {}
var _body: Node3D
var _slim := false
var _title := ""
var _crest: MeshInstance3D
var _costume := preload("res://field_costume.gd").new()
var _art: SurfaceTool
var _dye: Color
var _gold: Color
var _cloth: Color
var _grade := 0
var _role := ""
var _armor := ""
var _bolt: Array = []
var _hem := HEMS.new()
var _gussets := []


func setup(rig: Node3D) -> void:
	if _body:
		return
	_body = rig.find_child("Traveler", true, false)
	if _body == null:
		return
	if not _enchant_shader:
		_enchant_shader = Shader.new()
		_enchant_shader.code = ENCHANT
	_paint.shader = _enchant_shader
	FINISH.layer(_paint)
	_slim = _body.has_node("Tail")
	for side in ["L", "R"]:
		var arm: Node3D = _body.get_node("Glove" + side)
		_anchors[side] = _mount(arm.get_node("Wrist" + side), "Cuff")
	_crest = _mount(_body, "GuildSign")
	_crest.scale = Vector3.ONE * .14
	_crest.rotation = Vector3(-.11, .40, -.06)
	_costume.bind(_body)
	for child in rig.get_children():
		if child is Skeleton3D:
			for side in ["Left", "Right"]:
				var patch := preload("res://field_gusset.gd").new()
				patch.fit(_costume.pieces[side], child, side == "Right")
				_gussets.append(patch)
			break
	add_child(relics)
	relics.setup(_body)
	relics.harness.attach(_body, _paint, relics.hand, relics.charm)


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
	var equipment: Dictionary = {}
	var equipped: Dictionary = {}
	# Starter clothing is cosmetic. Real inventory slots override it independently.
	if starter.get("starter_prop", "") != "":
		equipped = {"body": "common", "armor": starter.starter_armor, "prop": starter.starter_prop}
	var wearer: String = starter.get("hero_id", "")
	for item in inventory:
		var owner: String = item.get("owner_id", "")
		# The fitting room also previews unassigned items without changing ownership.
		if wearer and owner and wearer != owner:
			continue
		if item.get("equipped", false) and item.role == role:
			if item.slot in ["main_hand", "off_hand"] and not item.get("form", ""):
				item = item.duplicate()
				item.form = starter.get("starter_prop", "")
			equipment[item.slot] = item
			equipped[item.slot] = item.rarity
			if item.slot == "wrists":
				equipped.wrist_material = item.armor_type
			if item.slot == "body":
				equipped.armor = item.get("armor_type", "")
	equipped.details = equipment
	equipped.career = title
	if _worn == equipped and _role == role:
		return
	relics.fit(equipped, role)
	var armor: String = equipped.get("armor", "")
	_costume.specialize(title, armor, equipment.has("shoulders"))
	var cut := _costume.coverage(equipment)
	var hem := _costume.hemline(title, armor, cut)
	if armor != _armor or _bolt.is_empty() or cut != _costume.cut or hem != _costume.skirt:
		_costume.dress(armor, _slim, cut, hem)
	var depth: float = SMITH.CHEST.get(armor, .18)
	var coat: Node3D = _costume.pieces.Coat
	# The inset shield sits on the same side as the raised lapel seam.
	if equipment.has("body"):
		var grade := maxi(0, TINT.keys().find(equipment.body.get("rarity", "")))
		depth += .009 + .002 * grade + (.008 if armor == "Plate" else 0.)
	_crest.position = Vector3(.132, 1.415, depth + .017) * coat.scale + coat.position
	_finish_materials(armor, equipment.get("body", {}))
	relics.volley.mount(_body)
	relics.harness.fit(
		equipment, armor, role, TINT, Color(INLAY.get(role, INLAY.Tank)), equipped.get("prop", ""),
		relics.volley.quiver if relics.volley.active else null, title
	)
	for patch in _gussets:
		patch.dress(armor, equipment.has("shoulders"))
	var rarity: String = equipped.get("wrists", "")
	_grade = maxi(0, TINT.keys().find(rarity))
	var cuff: Dictionary = equipment.get("wrists", {})
	var swatch := SMITH.palette(cuff, Color(INLAY.get(role, INLAY.Tank)))
	_gold = Color("806749").lerp(swatch[1], minf(1, _grade * .29))
	_dye = swatch[2] if cuff.get("gem") else _gold.darkened(.27)
	_cloth = swatch[0]
	for side in ["L", "R"]:
		var node: MeshInstance3D = _anchors[side]
		node.visible = rarity != ""
		if node.visible:
			_begin()
			_cuff(1.0 if side == "R" else -1.0, equipped.get("wrist_material", ""))
			_art.index()
			node.mesh = _art.commit()
	_armor = equipped.get("armor", "")
	_worn = equipped
	_role = role
	_art = null


# Keep the imported cloth, hide and steel textures. Local overrides prevent
# one hero's equipment from recoloring the wardrobe shared by all actors.
func _finish_materials(armor: String, chest: Dictionary) -> void:
	var key := [armor, _costume.cut, _costume.skirt, chest.get("set_name", ""), chest.get("rarity", "")]
	if _bolt == key:
		return
	_bolt = key
	var cloth: Color = SMITH.palette(chest, Color("90816d"))[0]
	for part in _costume.pieces.values():
		if not part.mesh:
			continue
		for surface in part.mesh.get_surface_count():
			var source := part.mesh.surface_get_material(surface) as StandardMaterial3D
			if not source:
				continue
			var finish := source.duplicate() as StandardMaterial3D
			match source.resource_name:
				"cloth":
					finish.albedo_color = Color("d8d3ca").lerp(cloth, .41 if chest else .18)
				"leather":
					finish.albedo_color = Color("ded8c9").lerp(cloth, .22 if chest else .11)
				"steel":
					finish.albedo_color = Color("d4cfbf").lerp(cloth, .18 if chest else .05)
				"ringmail":
					finish.albedo_color = Color("e3e6e7").lerp(cloth, .17 if chest else .03)
			FINISH.detail(finish, source.resource_name)
			part.set_surface_override_material(surface, finish)
	_hem.bind(_body, _costume.pieces.Coat, armor)


func _process(_dt: float) -> void:
	_hem.update(draft)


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
	var sides := 24 if r > .07 else 12
	var slope := (r - tip) / start.distance_to(end)
	_art.set_color(color.srgb_to_linear())
	var a := tangent
	for j in sides:
		var t := (j + 1) * TAU / sides
		var b := tangent if j + 1 == sides else tangent * cos(t) + bitangent * sin(t)
		var na := (a + normal * slope).normalized()
		var nb := (b + normal * slope).normalized()
		_band_vertex(start + a * r, na, glow)
		_band_vertex(start + b * r, nb, glow)
		_band_vertex(end + b * tip, nb, glow)
		_band_vertex(start + a * r, na, glow)
		_band_vertex(end + b * tip, nb, glow)
		_band_vertex(end + a * tip, na, glow)
		a = b


func _band_vertex(point: Vector3, normal: Vector3, glow: float) -> void:
	_art.set_normal(normal)
	_art.set_uv(Vector2(glow, point.y * 4))
	_art.add_vertex(point)


func _cuff(side: float, fabric: String) -> void:
	var d := relics.harness.FOREARM.normalized() * Vector3(side, 1., 1.)
	var p := d * 0.165
	var w := .095 * relics.harness.hand_size()
	if fabric == "Cloth":
		# Bias-cut cloth wraps, each folded edge catches a narrow highlight.
		var turns := 4 + _grade
		var span := .207 / turns
		for j in turns:
			var u := float(j) / turns
			var edge := p + d * (.207 * u - .096)
			var r := w * (1.13 - .29 * u)
			var next := r - w * .29 / turns
			_band(edge, edge + d * (span + .004), r, next, _cloth.lightened(.036 * (j % 2)))
			var hem := j == 0 or j == turns - 1
			var binding := _gold if hem else _cloth.darkened(.21)
			_band(
				edge,
				edge + d * (.009 if hem else .004),
				r + .001,
				r + .003,
				binding,
				.14 if hem else .0
			)
		if _grade >= 2:
			for sign_y: float in [-1., 1.]:
				var foot := p + Vector3.RIGHT * side * w + d * sign_y * .037
				_gem(foot, d * .045, .015, _gold, .22)
		return
	if fabric == "Leather":
		_band(p - d * .11, p + d * .105, w * 1.14, w * .87, Color("54382a"))
		var loops := 2 + int(_grade >= 2) + int(_grade >= 5)
		for i in loops:
			var u := float(i) / (loops - 1)
			var edge := p + d * (.14 * u - .086)
			var radius := w * (1.16 - u * .18)
			_band(edge, edge + d * .023, radius, radius, _cloth.darkened(.16))
			_band(edge + d * .023, edge + d * .027, radius, radius - .005, _cloth.darkened(.32))
			_band(edge, edge + d * .005, radius + .001, radius + .001, _gold, .2)
			_gem(edge + Vector3.RIGHT * radius * side + d * .013, d * .012, .009, _gold, .21)
		return
	_band(p - d * 0.109, p + d * 0.102, w * 1.1, w * 0.85, Color("613c29"))
	var lames := (2 if fabric == "Plate" else 3) + int(_grade >= 2) + int(_grade >= 4)
	for j in lames:
		var edge := p + d * (j * .20 / lames - 0.10)
		var r := w * (1.16 - j * .29 / lames)
		_band(edge, edge + d * (.20 / lames - .002), r, r * (1. - .22 / lames), _cloth, 0.13)
		_band(edge - d * .005, edge - d * .002, r * .96, r * 1.015, _gold.darkened(.28), .12)
		_band(edge - d * .002, edge + d * .003, r * 1.015, r * 1.015, _gold, .24)
		_band(edge + d * .003, edge + d * .006, r * 1.015, r * .99, _gold.lightened(.12), .21)
		_gem(edge + Vector3.BACK * r + d * 0.024, d * 0.012, 0.009, _gold, 0.17)
	_band(p + d * 0.096, p + d * 0.108, w * 0.92, w * 0.83, _gold, 0.17)
	var outer := p + Vector3.RIGHT * w * side
	_gem(outer, d * 0.074, 0.034, _gold, 0.24)
	_gem(outer + Vector3.RIGHT * side * 0.018, d * 0.049, 0.025, _dye, 0.83)


# Seat the class insignia on the right collar clasp, opposite the set fastener.
func _insignia(title: String) -> bool:
	var brass := Color("ac8653")
	var wood := Color("663d27")
	var light := Color("cfbd95")
	var up := Vector3.UP
	var right := Vector3.RIGHT
	var face := Vector3.BACK
	var p := Vector3.ZERO
	_begin()
	match title:
		"Oathkeeper":
			_arc(.135, .018, brass)
			for i in 8:
				var d := up.rotated(face, TAU * i / 8)
				_gem(d * .15, d * .095, .032, brass)
			_gem(p, face * .12, .1, light)
		"Skald":
			_arc(.177, .025, brass, PI, TAU)
			for i in [-1., 0., 1.]:
				var base: Vector3 = right * i * .105
				_band(base - up * .145, base + up * .148, .012, .012, light)
				_gem(base + up * .148, up * .06, .04, Color("e6a45a"))
		"Ironbound":
			for i in [-1., 1.]:
				var post: Vector3 = right * i * .141
				_band(post - up * .16, post + up * .18, .044, .059, brass)
			_band(-right * .19, right * .19, .042, .042, light)
			_gem(p, face * .11, .105, Color("61b4c2"))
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
	_band(-face * .29, -face * .032, .216, .235, brass, .18)
	_arc(.229, .018, brass)
	for i in 16:
		var a := up.rotated(face, TAU * i / 16)
		var b := up.rotated(face, TAU * (i + 1) / 16)
		_face(a * .23 - face * .032, b * .23 - face * .032, -face * .025, wood)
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
