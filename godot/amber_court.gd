extends Node3D
## Living amber lamps follow the server puzzle mask. Dormant trees still have
## an unlit prism, so a player without colour vision can read the change.
const TREES := ["elm_key", "ash_key", "yew_key"]
const TORCH_MASK := 1 << 17
var torch := ShaderMaterial.new()
var lamps := {}
var shrines := {}
var den: Vector3
var roots: MeshInstance3D
var fleet := preload("res://ninth_lock.gd").new()


func _ready() -> void:
	torch.shader = preload("res://amber_lamp.gdshader")
	add_child(fleet)
	fleet.set_process(false)


func site(region: Node, s: Dictionary) -> void:
	if s.id.begins_with("amber_lock_"):
		fleet.sites.append(s)
		return
	var x: float = s.x
	var z: float = s.z
	if s.kind == "dial":
		var bit := TREES.find(s.id)
		region.place("Seal", x, z, .72, 0, .015)
		region.place("Prism", x, z - .36, .68, 0)
		var beacon: MeshInstance3D = region.prop("Ember", x, z - .36)
		beacon.material_override = torch
		beacon.layers = TORCH_MASK
		beacon.position.y = 1.18
		beacon.scale = Vector3.ONE * .52
		var glow := OmniLight3D.new()
		glow.light_color = Color("ffac42")
		glow.light_energy = 3.2
		glow.omni_range = 4.6
		glow.light_cull_mask &= ~TORCH_MASK
		glow.position.y = 1.92
		glow.distance_fade_enabled = true
		glow.distance_fade_begin = 18
		glow.distance_fade_length = 6
		beacon.add_child(glow)
		lamps[bit] = beacon
	else:
		for side in [-1, 1]:
			region.place("Column", x + side * 1.4, z - .6, .9, 0)
			region.place("Ember", x + side * 1.4, z - .6, .9, 0, 2.37)
		region.place("Sun", x, z, .72 if s.id in ["amber_arch", "amber_exit"] else 1.2, 0, .01)
		region.lamp(x, z, Color("f8bb61"), 4)


func refresh(state: Dictionary) -> void:
	fleet.refresh(state)
	if not roots and den != Vector3.ZERO and state.get("court", ""):
		var leader: Dictionary = state.party[int(state.leader)]
		if Vector2(leader.x - den.x, leader.z - den.z).length_squared() < 144.:
			roots = preload("res://heartwood.gd").new().make()
			roots.position = den
			add_child(roots)
	var mask := int(state.get("lights", 0))
	for bit in lamps:
		var lamp: MeshInstance3D = lamps[bit]
		var lit: bool = (mask & (1 << bit)) != 0
		var changed: bool = lamp.visible != lit
		lamp.visible = lit
		if not shrines.has(bit) and state.get("court", ""):
			var leader: Dictionary = state.party[int(state.leader)]
			var pos := Vector3(lamp.position.x, 0., lamp.position.z + .36)
			if Vector2(leader.x - pos.x, leader.z - pos.z).length_squared() < 441.:
				var shrine := preload("res://heartwood.gd").new().shrine(TREES[bit])
				shrine.position = pos
				add_child(shrine)
				shrines[bit] = shrine
				changed = true
		if changed and shrines.has(bit):
			var bark: ShaderMaterial = shrines[bit].mesh.surface_get_material(0)
			bark.set_shader_parameter("glow", 3.4 if lit else 0.)


func garden(region: Node, room: Dictionary) -> void:
	var rng := RandomNumberGenerator.new()
	rng.seed = hash(room.id)
	var ashen: bool = room.kind == "ash"
	if room.id == "hound":
		den = Vector3(room.x, 0., room.z)
	var x: float = room.x
	var z: float = room.z
	region.lamp(x, z, Color("e27943") if ashen else Color("ffc065"), 2.7, 3.7)
	var yew: bool = room.id == "yew"
	var seal := "Tide" if yew else ("Crown" if ashen else "Sun")
	region.place(seal, x, z, 1.65 if room.id == "hound" else .7, 0, .015)
	for side in [-1, 1]:
		for depth in [-1, 1]:
			if room.id == "hound" and side < 0 and depth > 0:
				continue
			var px: float = x + side * 5.2
			var pz: float = z + depth * 5.3
			region.place("Honeycomb" if ashen else "Stone", px, pz, .96, side)
			if depth < 0:
				region.place("Fir" if yew else ("Pollard" if ashen else "Maple"), px, pz, .96, side)
			region.place("Spirit" if yew else "Ember", px, pz, .72, 0, 1.04)
			region.lamp(px, pz, Color("ed7333") if ashen else Color("a6eca2"), 3)
			for i in 14:
				var vx: float = px + rng.randf_range(-1.4, 1.4)
				var vz: float = pz + rng.randf_range(-1.4, 1.4)
				region.place(
					"Slate" if ashen and i % 3 == 0 else "Fern",
					vx,
					vz,
					rng.randf_range(.42, 1.0),
					rng.randf() * TAU
				)
	for i in 34:
		region.place(
			"Litter",
			x + rng.randf_range(-6, 6),
			z + rng.randf_range(-6, 6),
			1,
			rng.randf() * TAU,
			.012
		)


static func tracker(info: Dictionary, quest: Dictionary, fallback: String) -> String:
	var lights := int(info.get("lights", 0))
	if not info.get("court") or lights == 7 or quest.get("action", "").trim_prefix("use:") not in TREES:
		return fallback
	var count := 0
	for bit in TREES.size():
		if lights & (1 << bit):
			count += 1
	return "Trees lit    %d/%d" % [count, TREES.size()]


static func guide_box(w: float, height: float, notice: bool) -> Rect2:
	if w < 940:
		var width := minf(386., w - 326.)
		return Rect2(w - width - 14., 220., width, height)
	var width := minf(484., w - 630.)
	return Rect2((w - width) * .5, 96. if notice else 66., width, height)


static func guide(hud: Node, w: float) -> void:
	if not hud.info.get("court") or not hud.foe.is_empty():
		return
	var text := str(hud.info.court).split("   •   ", true, 1)
	var notice: bool = hud.toast_left > 0. and hud.toast and hud.hovered < 0
	var box := guide_box(w, 34., notice)
	if w < 940 and hud.target.visible:
		box.position.y = maxf(box.position.y, hud.target.get_rect().end.y + 8.)
	if text.size() == 1:
		hud._box(box, hud.BRASS)
		hud._text(box, text[0], 16, hud.GOLD)
		return
	var lines: PackedStringArray = hud._lines(text[1], box.size.x - 20., 14)
	box.size.y += 42. if lines[1] else 24.
	hud._box(box, hud.BRASS)
	var lights := int(hud.info.get("lights", 0))
	var step := (box.size.x - 12.) / TREES.size()
	for bit in TREES.size():
		var lit := (lights & (1 << bit)) != 0
		var at := box.position + Vector2(6. + step * (bit + .5), 18.)
		var icon := at - Vector2(38., 0.)
		var tint: Color = hud.GOLD if lit else hud.LIGHT
		hud.canvas.draw_circle(icon, 6., tint, lit, -1. if lit else 1.5, true)
		if lit:
			hud.canvas.draw_circle(icon, 2.5, Color("fff8d4"))
		var label: String = hud.sites.get(TREES[bit], {}).get("name", str(bit + 1)) + (" lit" if lit else " off")
		hud._text(Rect2(at - Vector2(25., 11.), Vector2(69., 22.)), label, 15, tint, HORIZONTAL_ALIGNMENT_LEFT)
	var line := Rect2(box.position + Vector2(10., 30.), Vector2(box.size.x - 20., 19.))
	for part in lines:
		if part:
			hud._text(line, part, 14, hud.LIGHT)
			line.position.y += 18.
