extends Node3D

const Score := preload("res://field_score.gd")
const ACCENTS := {
	"alden": "warbler",
	"mira": "spring",
	"rook": "embers",
	"brin": "forge",
	"kest": "hawk",
	"fenn": "bubbles",
	"vara": "ice",
	"oren": "frog",
	"sol": "chime",
	"vault": "spring",
	"court": "chime"
}
const ROAD_SOUNDS := {
	"Gauge": "splash",
	"Wheel": "detent",
	"RoadKeel": "timber",
	"RoadMarks": "splash",
	"RoadFont": "tide",
	"RoadAntlers": "wings",
	"RoadPress": "clack",
	"RoadHive": "sprig",
	"RoadSeed": "briar",
	"RoadFlue": "hiss",
	"RoadValve": "detent",
	"RoadPin": "anvil",
	"RoadHearth": "crackle",
	"RoadChoir": "page",
	"RoadFork": "tuning_fork",
	"RoadLens": "spark",
	"RoadStair": "pass_choir",
}
const REGIONAL := {"fenn": "shoal", "rook": "vent"}
const CLOTHING := {"Cloth": "sleeve", "Leather": "strap", "Mail": "rings", "Plate": "lames"}
const DECK := {"alden": "timber", "oren": "timber", "rook": "stone", "vara": "glaze"}
const QUIET := ["boot", "sand", "stone", "snow", "timber", "fin", "scoria", "glaze", "page", "tap"]
const SURFACES := {
	"brin": "stone",
	"rook": "scoria",
	"vault": "stone",
	"court": "stone",
	"sol": "stone",
	"fenn": "fin",
	"vara": "snow",
	"kest": "sand"
}
const MOUNT_PITCH := {"nightfin": .94, "lynx": 1.17, "drake": .88, "moonclaw": .78, "groveback": .74}
const MOUNT_LIFT := {
	"nightfin": "fin",
	"lynx": "glaze",
	"drake": "wings",
	"moonclaw": "lames",
	"groveback": "sprig",
}
const JUMP_CUES := {
	"alden": ["strap", 1.12, .94],
	"rook": ["scoria", 1.16, .87],
	"mira": ["sleeve", 1.34, 1.11],
	"brin": ["lames", 1.08, .80],
	"kest": ["wings", 1.22, 1.21],
	"fenn": ["sleeve", .91, 1.04],
	"vara": ["glaze", 1.27, 1.08],
	"oren": ["sprig", 1.23, .82],
	"sol": ["stone", .94, .72],
}
const TRADES := {
	"fish": "splash",
	"mine": "quarry",
	"forge": "anvil",
	"cook": "stir",
	"alchemy": "vial",
	"plant": "loam",
	"herbs": "sprig",
}
const VOICES := {
	"Oathkeeper": "strike",
	"Skald": "bow",
	"Ironbound": "sunder",
	"Mill Warden": "strike",
	"Pine Hunter": "bow",
	"Frostblade": "rime",
	"Stonebreaker": "sunder",
	"Fen Druid": "briar",
	"Field Alchemist": "tide",
	"Dusk Knight": "tide",
	"Ember Mage": "spark",
	"Springkeeper": "briar"
}
const VOLLEY := preload("res://field_volley.gd")
# A single view-facing strip. UV.x travels from the tail to the bright head.
const SHOT := preload("res://basic_shot.gdshader")
const SHOT_RELEASE := {
	"arrow": ["bow", 1.0],
	"stone": ["strap", 1.23],
	"acid": ["splash", 1.65],
	"tide": ["breaker", 1.42],
}
# Tint, silhouette and arc height. The event supplies the visual identity.
const SHOTS := {
	"arrow": [Color("87ffdc"), 1, VOLLEY.LIFT],
	"ember": [Color("ff9436"), 7, .22],
	"leaf": [Color("c1f86a"), 4, .43],
	"spring": [Color("53f8cd"), 8, .48],
	"distillate": [Color("51daff"), 9, .31],
	"sun": [Color("ffcf68"), 5, .19],
	"acid": [Color("c4f144"), 3, .79],
	"stone": [Color("ffb678"), 2, 1.02],
	"tide": [Color("47cbff"), 6, .55],
}
const TRAIL := """
shader_type spatial;
render_mode unshaded, blend_add, cull_disabled, shadows_disabled, depth_draw_never;
uniform float age;
uniform vec3 travel;
uniform vec3 hue : source_color;
uniform float lift;
uniform bool contact;
uniform bool siphon;
uniform bool mending;
uniform bool quiet;
varying float fade;
void vertex() {
	float head = min(age * 1.36, 1.0);
	float t = (contact || quiet) ? UV.x : max(0.0, head - (1.0 - UV.x) * (siphon ? .68 : mending ? .75 : .37) * (1.0 - age));
	vec3 along = travel * t;
	along.y += lift * 4.0 * t * (1.0 - t);
	vec3 dir = mat3(VIEW_MATRIX) * (travel + vec3(0.0, 4.0 * lift * (1.0 - 2.0 * t), 0.0));
	vec2 side = length(dir.xy) > 0.001 ? normalize(vec2(-dir.y, dir.x)) : vec2(1.0,0.0);
	float width = quiet ? 0.095 : contact ? 0.16 : mending ? .38 : mix(0.10, 0.34, UV.x * UV.x);
	VERTEX = along + mat3(INV_VIEW_MATRIX) * vec3(side * (UV.y * 2.0 - 1.0) * width, 0.0);
	fade = smoothstep(0.0, 0.10, age) * (1.0 - smoothstep(0.74, 1.0, age));
}
void fragment() {
	float y = UV.y * 2.0 - 1.0;
	float x = UV.x;
	float ridge = quiet ? y : y + sin(15.0*x - 12.0*age) * (1.0-x) * 0.36;
	float core = exp(-ridge*ridge*92.0);
	float glow = exp(-y*y*5.0);
	float flare = quiet ? 0.0 : exp(-pow(abs((x-0.82)*10.0),2.0)-y*y*9.0);
	vec3 light = hue;
	if (siphon && !quiet) {
		light = mix(hue, vec3(.10, 1., .53), smoothstep(.23, .76, age + .2 * (x - 1.)));
	}
	ALBEDO = light * (core + 0.55 * glow + flare) + vec3(0.86) * (flare + 0.32*core);
	ALPHA = fade * (quiet ? .42 * sin(3.14159 * x) : x * smoothstep(0.0,0.19,1.0-x));
	if (mending && !quiet) {
		float taper = sin(3.14159 * x);
		float curl = .44 * sin(8.8 * x - age * 4.) * taper;
		float silk = exp(-pow(abs(y - curl) * 9., 2.));
		float gold = exp(-pow(abs(y + curl) * 14., 2.));
		float lens = length(vec2((x - .91) * 6., y));
		float bead = exp(-lens * lens * 12.);
		float wash = exp(-lens * lens * 3.);
		vec2 rays = vec2(abs(x - .91) * 8., abs(y));
		float gleam = exp(-4. * (length(rays) + 13. * rays.x * rays.y));
		float thread = .32 * glow + silk + gold;
		vec3 strand = mix(hue, hue * hue, .72);
		ALBEDO = strand * (.22 * glow + .74 * silk + .46 * wash) + vec3(.74, .42, .072) * gold + vec3(.77, 1., .86) * (.48 * bead + gleam);
		ALPHA = fade * smoothstep(.0, .39, x) * smoothstep(.0, .06, 1. - x) * min(1., thread + wash + gleam);
	}
}
"""
var score: Score
var muted: bool:
	get:
		return AudioServer.is_bus_mute(0)
	set(value):
		AudioServer.set_bus_mute(0, value)
var sounds: Dictionary = {}
var last_play: Dictionary = {}
var villages: Array[Dictionary] = []
var listener: AudioListener3D
var indoors := false
var road := ""
var garment := ""
var decks := {}
var calls := {}
var companions := {}
var windups := {}
var voices := 0
var scenery_at := 0
var variation := RandomNumberGenerator.new()
const WARNING_VOICES := ["rockfall", "bolt", "scatter", "hoist", "briar_fire", "echo", "rigging_echo"]
var _preparing := false
var _cue_index := 0
var _partial_cues := {}
var _danger_ready := false
var _portraits := {}
var _closing := false
var _songbird: AudioStreamPlayer
var _whistles := {}
const COMMON_EFFECTS := 1
const REEF_EFFECTS := 2
const BOSS_EFFECTS := 4
const SNOW_EFFECTS := 8
const SURGE_EFFECTS := 16
const VENT_EFFECTS := 32
const POUNCE_EFFECTS := 64
const ACID_EFFECTS := 128
const ROCK_EFFECTS := 256
const ENCOUNTER_EFFECTS := SURGE_EFFECTS | VENT_EFFECTS | POUNCE_EFFECTS | ACID_EFFECTS | ROCK_EFFECTS
const ENEMY_EFFECTS := {
	"reef_mantis": SURGE_EFFECTS, "kiln_newt": SURGE_EFFECTS | VENT_EFFECTS | ROCK_EFFECTS,
	"bat": POUNCE_EFFECTS, "wolf": POUNCE_EFFECTS, "slime": ACID_EFFECTS, "goblin": ROCK_EFFECTS
}
var _warmed_fog_modes := {}
var _homeland_effects := {}
var _trail_mesh: PlaneMesh
var _trail_program: Shader


# Only buttons that accept input get a dry tactile click. UI sounds never
# pan or attenuate with the world. Do not consume the original input event.
func _input(event: InputEvent) -> void:
	if event is InputEventMouseButton and event.pressed and event.button_index == MOUSE_BUTTON_LEFT:
		var control := get_viewport().gui_get_hovered_control()
		while control:
			if control is BaseButton:
				if not control.disabled:
					play_effect("tap")
				return
			control = control.get_parent_control()
	elif event.is_action_pressed("ui_accept"):
		var focus := get_viewport().gui_get_focus_owner()
		if focus is BaseButton and not focus.disabled:
			play_effect("tap")
	elif event is InputEventKey or event is InputEventJoypadButton or event is InputEventJoypadMotion:
		for action in ["ui_focus_next", "ui_focus_prev", "ui_up", "ui_down", "ui_left", "ui_right"]:
			if event.is_action_pressed(action, true):
				var prior := get_viewport().gui_get_focus_owner()
				_focus_sound.call_deferred(prior.get_instance_id() if prior else 0)
				break


# The GUI handles navigation after _input. Only acknowledge an actual focus
# change, never a movement key in the field or a programmatic menu refresh.
func _focus_sound(previous: int) -> void:
	var current := get_viewport().gui_get_focus_owner()
	if not current or current.get_instance_id() == previous:
		return
	if current is BaseButton and current.disabled:
		return
	play_effect("detent", Vector2.INF, -11.)


func observe(data: Dictionary, zone: String, weather: int) -> void:
	if _closing:
		return
	if not score:
		score = Score.new()
		add_child(score)
		listener = AudioListener3D.new()
		add_child(listener)
		listener.make_current()
		scenery_at = Time.get_ticks_msec() + 3000
	if data.has("world"):
		villages.clear()
		decks.clear()
		# Mirror homeland_trades.byway() spans. Each centred section is
		# three metres long and the overlapping town squares have no deck.
		for area in data.world.get("areas", []):
			var origin: String = area.get("story", "")
			if origin not in DECK or not area.id.begins_with(origin + "_path_"):
				continue
			var span := 3. * maxi(1, ceili((maxf(area.w, area.d) - 14.) / 3.))
			var size := Vector2(span, area.d) if area.w > area.d else Vector2(area.w, span)
			if not decks.has(origin):
				decks[origin] = []
			decks[origin].append(Rect2(Vector2(area.x, area.z) - size * .5, size))
		for site in data.world.sites:
			if site.kind in ["merchant", "rest", "forge", "craft", "npc"]:
				villages.append({"point": Vector2(site.x, site.z), "kind": site.kind})
	var hero: Dictionary = data.party[int(data.leader)]
	var here := Vector2(hero.x, hero.z)
	# The camera can be twelve metres up. Listen just above the leader
	# and inherit only azimuth so zooming never changes apparent loudness.
	listener.global_position = Vector3(here.x, 2.3, here.y)
	var camera := get_viewport().get_camera_3d()
	if camera:
		var back := camera.global_basis.z
		listener.rotation.y = atan2(back.x, back.z)
	calls.clear()
	companions.clear()
	for member in data.party:
		if member.id != hero.id:
			companions[member.id] = true
		calls[member.id] = member.get("class_name", "")
	var active := {}
	for foe in data.enemies:
		var species: String = foe.get("model", "")
		var native := species in ["reef_mantis", "kiln_newt"]
		calls[foe.id] = species if native else foe.kind
		var cue: String = "echo" if foe.get("follow_up", false) else foe.get("windup_cue", "")
		if foe.get("radius", 0.) <= 0. or foe.get("remaining", 0.) <= 0.:
			continue
		var cast: String = foe.get("cast", "")
		if not data.combat or not cast or foe.hp <= 0:
			continue
		active[foe.id] = cast
		var prior: String = windups.get(foe.id, "")
		if prior == cast:
			continue
		var at := Vector2(foe.x, foe.z) if cue == "surge" else Vector2(foe.aoe_x, foe.aoe_z)
		if here.distance_squared_to(at) < 576.:
			_warn(cue, at)
	windups = active
	score.follow(data, here, zone, weather, indoors)
	var now := Time.get_ticks_msec()
	if now >= scenery_at and not data.combat:
		scenery_at = now + variation.randi_range(7800, 15200)
		_landscape(here, zone, weather)


func _warn(cue: String, at: Vector2) -> void:
	var before := voices
	match cue:
		_ when cue in WARNING_VOICES:
			var key := "warning_" + cue
			if not sounds.has(key):
				sounds[key] = _warning_voice(cue)
			play_effect(key, at, -1., 1., true, true)
		"howl":
			play_effect("bark", at, -4., 1.32, true, true)
		"briar_frost", "choir", "toll":
			play_effect("rime", at, -3., 1.42, true, true)
		"surge", "vent", "vent_pulse":
			var sound: String = {"surge": "clack", "vent": "hiss", "vent_pulse": "crackle"}[cue]
			play_effect(sound, at, -2., 0., true, true)
		"flood", "undertow", "acid":
			play_effect("splash", at, -3., 1.48, true, true)
		_:
			play_effect("clack", at, -3., .71, true, true)
	var effects := AudioServer.get_bus_index(&"Effects")
	if voices > before and not AudioServer.is_bus_mute(effects) and AudioServer.get_bus_volume_linear(effects) > .001:
		score.warning_time = .42


func _warning_voice(cue: String, count := 9600) -> AudioStreamWAV:
	var partial: Dictionary = _partial_cues.get(cue, {})
	var data: PackedByteArray = partial.get("data", PackedByteArray())
	var rng: RandomNumberGenerator = partial.get("rng")
	if not rng:
		rng = RandomNumberGenerator.new()
		rng.seed = 9173
		data.resize(19200)
	var rumble: float = partial.get("rumble", 0.)
	var start: int = partial.get("start", 0)
	var end := mini(9600, start + count)
	for i in range(start, end):
		var t := float(i) / 16000.
		var noise := rng.randf_range(-1., 1.)
		rumble = lerpf(rumble, noise, .13)
		var tone := 0.
		match cue:
			"bolt", "scatter":
				var shot := mini(2, int(t / .098)) if cue == "scatter" else 0
				var pluck := t - .098 * shot
				var phase := TAU * pluck * (489. + 94. * shot - 180. * pluck)
				var string := sin(phase) + .42 * sin(phase * 2.017) + .21 * sin(phase * 3.04)
				tone = (.86 * string * exp(-13. * pluck) + .54 * noise * exp(-58. * pluck)) * smoothstep(0., .003, pluck)
			"hoist":
				var link := fmod(t, .135)
				var phase := TAU * link * (540. + 72. * floorf(t / .135))
				tone = (sin(phase) + .52 * sin(phase * 2.73) + .33 * noise) * exp(-24. * link)
			"rockfall":
				var bounce := fmod(t + .53 * t * t, .204)
				tone = (rumble * 3. + sin(TAU * bounce * (161. - 370. * bounce))) * exp(-12. * bounce)
			"briar_fire":
				tone = (1.8 * rumble + .4 * noise + .46 * sin(TAU * t * (310. + 630. * t))) * (.45 + t)
			"rigging_echo":
				var pulse := fmod(t, .2)
				var phase := TAU * pulse * (1760. - 2930. * pulse)
				var chirp := sin(phase) + .3 * sin(phase * 2.01)
				var tail := sin(TAU * pulse * 587.) * .4
				tone = (chirp * exp(-22. * pulse) + tail * exp(-9. * pulse)) * smoothstep(0., .004, pulse) * (1. - smoothstep(.17, .2, pulse)) * exp(-2.6 * t)
			"echo":
				var beat := fmod(t, .30)
				var phase := TAU * beat * (294. - 380. * beat)
				tone = (sin(phase) + .47 * sin(phase * 2.)) * exp(-8. * beat)
		var envelope := smoothstep(0., .005, t) * (1. - smoothstep(.45, .6, t))
		data.encode_s16(i * 2, roundi(tanh(tone) * envelope * 24800.))
	if end < 9600:
		_partial_cues[cue] = {"data": data, "start": end, "rng": rng, "rumble": rumble}
		return null
	_partial_cues.erase(cue)
	var wave := AudioStreamWAV.new()
	wave.mix_rate = 16000
	wave.format = AudioStreamWAV.FORMAT_16_BITS
	wave.data = data
	return wave


func _landscape(here: Vector2, zone: String, weather: int) -> void:
	if indoors:
		play_effect("embers" if variation.randf() < .72 else "chime",here,-4.)
		return
	var nearest := 64.
	var town := {}
	for site in villages:
		var gap := here.distance_squared_to(site.point)
		if gap < nearest:
			nearest = gap
			town = site
	# Keep trade sounds near live workshops. Drowned lanes use shell chimes
	# instead of a cart, with more gaps for passing shoals and pressure vents.
	if town and variation.randf() > (.72 if zone in REGIONAL else .27):
		var life := "chime"
		if town.kind in ["forge", "craft"] and weather != 2:
			life = "forge"
		elif weather != 2 and town.kind != "rest" and zone != "fenn":
			life = "cart"
		play_effect(life, town.point)
		return
	var edge := (
		here + Vector2.from_angle(variation.randf_range(0., TAU)) * variation.randf_range(3., 7.)
	)
	var call: String = ACCENTS.get(zone, "warbler")
	if zone in REGIONAL and variation.randf() < .56:
		call = REGIONAL[zone]
	if weather == 2 and zone in ["alden", "mira", "kest", "oren", ""]:
		call = "owl" if variation.randf() < .71 else "frog"
	play_effect(call, edge)


# Use the same owner and equipped chest rules as field_attire.refresh().
# Class proficiency is a ceiling and can be heavier than the actual coat.
func _clothing(hero: Dictionary, inventory: Variant) -> String:
	var armor: String = hero.get("starter_armor", "")
	for item in inventory if inventory else []:
		if item.get("slot") != "body" or not item.get("equipped", false):
			continue
		if item.get("role") != hero.get("role"):
			continue
		var owner: String = item.get("owner_id", "")
		if owner and owner != hero.get("hero_id", ""):
			continue
		armor = item.get("armor_type", "")
	return CLOTHING.get(armor, "")


func _surface(here: Vector2, zone: String) -> String:
	if indoors or (zone in ["alden", ""] and absf(here.x) < 3. and absf(here.y) < .82):
		return "timber"
	for deck: Rect2 in decks.get(zone, []):
		if deck.has_point(here):
			return DECK[zone]
	return SURFACES.get(zone, "boot")


func _effect_db(id: String) -> float:
	return -16. if id in QUIET else -8.


func _travel_audible() -> bool:
	if voices >= 8 or muted or _closing:
		return false
	var effects := AudioServer.get_bus_index(&"Effects")
	return not AudioServer.is_bus_mute(effects) and not is_zero_approx(AudioServer.get_bus_volume_linear(effects))


func hoofbeat(pair: bool, here: Vector2, zone: String, model := "", trim := 0.) -> void:
	if not _travel_audible():
		return
	var hard := _surface(here, zone) in ["timber", "stone", "glaze"]
	var cue := "hooves" if pair else "hoof"
	var pitch := (1.08 if hard else .91) * variation.randf_range(.95, 1.05)
	if model in ["nightfin", "lynx", "groveback"]:
		cue = "pads" if pair else "pad"
	pitch *= MOUNT_PITCH.get(model, 1.)
	play_effect(cue, here, trim + (-9. if pair else -12.), pitch)


func mounted_touchdown(fore: bool, here: Vector2, zone: String, model: String, reduced: bool) -> void:
	if fore:
		mounted_jump(true, here, zone, model, reduced)
	else:
		hoofbeat(false, here, zone, model, -9. if reduced else -2.)


func mounted_jump(landing: bool, here: Vector2, zone: String, model: String, reduced: bool) -> void:
	var trim := -7. if reduced else 0.
	hoofbeat(landing, here, zone, model, trim)
	if not MOUNT_LIFT.has(model) or not _travel_audible():
		return
	var accent: String = _surface(here, zone) if landing else MOUNT_LIFT[model]
	var pitch: float = MOUNT_PITCH[model] * (.94 if landing else 1.)
	play_effect(accent, here, trim - 21. - _effect_db(accent), pitch)


func jump(here: Vector2, zone: String, origin: String, landing: bool, reduced: bool) -> void:
	if not JUMP_CUES.has(origin) or not _travel_audible():
		return
	var cue: Array = JUMP_CUES[origin]
	var surface := _surface(here, zone)
	var sound: String = surface if landing or surface == "fin" else cue[0]
	var pitch: float = cue[2] if landing else cue[1]
	var level := (-14. if landing else -21.) - (7. if reduced else 0.)
	play_effect(sound, here, level - _effect_db(sound), pitch)


func footfall(
	here: Vector2, zone: String, hero := {}, inventory: Variant = [], swimming := false
) -> void:
	road = "fin" if swimming else _surface(here, zone)
	play_effect(road, here)
	garment = _clothing(hero, inventory)
	# Reserve voices for battle cues. Underwater, suppress bright transients.
	if garment and voices < 8:
		var gain := -20. if road == "fin" else -14.
		play_effect(garment, here, gain + variation.randf_range(-3., .0))


# Stop playback before tree teardown. A WAV still on the mixer can outlive
# its player, even after the synchronized score has been stopped.
func silence() -> void:
	_closing = true
	if score:
		score.stop_samples()
	for player in get_children():
		if player is AudioStreamPlayer or player is AudioStreamPlayer3D:
			player.stop()
			if player != score:
				player.queue_free()
	voices = 0


func drain(ambience: Array) -> void:
	var pending: Array[WeakRef] = []
	for player in get_children() + ambience:
		if player is AudioStreamPlayer or player is AudioStreamPlayer3D:
			if player.has_stream_playback():
				pending.append(weakref(player.get_stream_playback()))
	silence()
	for layer in ambience:
		layer.stop()
	var deadline := Time.get_ticks_msec() + 1200
	while pending.any(func(voice: WeakRef): return voice.get_ref() != null):
		if Time.get_ticks_msec() >= deadline:
			push_warning("Audio playback still held after shutdown timeout")
			return
		await get_tree().process_frame


func mill_paddle(at: Vector2) -> void:
	if not sounds.has("paddle"):
		sounds.paddle = load("res://audio/sfx/splash.wav")
	play_effect("paddle", at, -9., variation.randf_range(.63, .74))


func thrush(previous: Dictionary, data: Dictionary) -> void:
	var call: String = data.get("thrush_call", "")
	if _closing or (call == previous.get("thrush_call", "") and data.get("thrush_serial") == previous.get("thrush_serial")):
		return
	if _songbird:
		_songbird.stop()
	if muted or call.is_empty() or call.length() > 5:
		return
	if not _songbird:
		_songbird = AudioStreamPlayer.new()
		_songbird.bus = &"Effects"
		_songbird.volume_db = -16.
		_songbird.playback_type = AudioServer.PLAYBACK_TYPE_STREAM
		add_child(_songbird)
	var wave := AudioStreamWAV.new()
	wave.format = AudioStreamWAV.FORMAT_16_BITS
	wave.mix_rate = 16000
	var notes := PackedByteArray()
	var rest := PackedByteArray()
	rest.resize(9600)
	for i in call.length():
		var key := "thrush_" + call[i]
		if call[i] not in ["H", "L"]:
			notes.append_array(rest)
			continue
		if not _whistles.has(key):
			_whistles[key] = _whistle(1776. if call[i] == "H" else 1184.)
		notes.append_array(_whistles[key])
	wave.data = notes
	_songbird.stream = wave
	_songbird.play()


func _whistle(hz: float) -> PackedByteArray:
	var pcm := PackedByteArray()
	pcm.resize(9600)
	var phase := 0.
	for i in 3200:
		var t := i / 3200.
		var sweep := .93 + .18 * sin(PI * t) + .019 * sin(TAU * 4. * t)
		phase += TAU * hz * sweep / 16000.
		var breath := sin(PI * t) * (1. - .35 * t)
		pcm.encode_s16(i * 2, int(24500. * breath * (sin(phase) + .13 * sin(phase * 2.))))
	return pcm


func chapel_bell(at: Vector2, tone := .375) -> void:
	if not sounds.has("shell_bell"):
		sounds["shell_bell"] = _station_voice(true)
	play_effect("shell_bell", at, 1., tone)
	play_effect("shell_bell", at, -6., tone * 2.005)


func _station_voice(bell: bool) -> AudioStreamWAV:
	var wave := AudioStreamWAV.new()
	wave.mix_rate = 12000
	wave.format = AudioStreamWAV.FORMAT_16_BITS
	var data := PackedByteArray()
	var frames := 13200 if bell else 10800
	data.resize(frames * 2)
	for i in frames:
		var t := float(i) / wave.mix_rate
		var phase := TAU * (440. if bell else 146.83) * t
		var tone: float
		if bell:
			var shimmer := .085 * sin(26. * t)
			tone = sin(phase + shimmer) + .42 * sin(phase * 2.006 - shimmer)
			tone += exp(-7. * t) * (.32 * sin(phase * 2.742) + .26 * sin(phase * 4.17))
			tone *= smoothstep(0., .004, t) * exp(-3.5 * t)
		else:
			phase += .7 * sin(t * 12.) * exp(-6. * t)
			tone = sin(phase) + .57 * sin(phase * 2.) + .2 * sin(phase * 3.)
			tone *= smoothstep(0., .095, t) * exp(-2.4 * t)
		var tail := 1. - smoothstep(float(frames - 1800), float(frames), float(i))
		data.encode_s16(i * 2, roundi(tone * tail * 12600.))
	wave.data = data
	return wave


func _apparatus_voice(glass: bool) -> AudioStreamWAV:
	var wave := AudioStreamWAV.new()
	wave.mix_rate = 16000
	wave.format = AudioStreamWAV.FORMAT_16_BITS
	var data := PackedByteArray()
	var frames := 16000 if glass else 9600
	data.resize(frames * 2)
	for i in frames:
		var t := float(i) / wave.mix_rate
		var tone: float
		if glass:
			var phase := TAU * 523.25 * t
			tone = sin(phase) + .53 * sin(phase * 1.005)
			tone += (.4 * sin(phase * 2.69) + .18 * sin(phase * 4.83)) * exp(-6. * t)
			tone *= smoothstep(0., .028, t) * exp(-3.3 * t)
		else:
			var phase := TAU * 118. * t
			tone = (sin(phase) + .65 * sin(phase * 2.17)) * exp(-9. * t)
			for strike: float in [0., .043, .104, .186, .297]:
				var age := t - strike
				if age >= 0. and age < .1:
					var tooth := TAU * (694. - 300. * strike) * age
					var click := sin(tooth) + .46 * sin(2.41 * tooth) + .32 * sin(4.13 * tooth)
					tone += click * exp(-62. * age) * (1. - 1.7 * strike)
		var tail := 1. - smoothstep(float(frames - 1200), float(frames), float(i))
		data.encode_s16(i * 2, roundi(tone * tail * (11200. if glass else 9100.)))
	wave.data = data
	return wave


func pipe_knocks(count: int) -> void:
	if count < 1 or count > 3 or muted or _closing or voices >= 12:
		return
	var bus := AudioServer.get_bus_index(&"Effects")
	if bus < 0 or AudioServer.is_bus_mute(bus) or is_zero_approx(AudioServer.get_bus_volume_linear(bus)):
		return
	var key := "pipe_knocks_%d" % count
	if not sounds.has(key):
		if not sounds.has("shell_bell"):
			sounds.shell_bell = _station_voice(true)
		var bell: AudioStreamWAV = sounds.shell_bell
		var strike := bell.data
		var interval := int(bell.mix_rate * .24)
		var samples := PackedByteArray()
		samples.resize(strike.size() + (count - 1) * interval * 2)
		for hit in count:
			for offset in range(0, strike.size(), 2):
				var dest := offset + hit * interval * 2
				var mixed := samples.decode_s16(dest) + roundi(.68 * strike.decode_s16(offset))
				samples.encode_s16(dest, clampi(mixed, -32767, 32767))
		var wave := AudioStreamWAV.new()
		wave.format = bell.format
		wave.mix_rate = bell.mix_rate
		wave.data = samples
		sounds[key] = wave
	play_effect(key, Vector2.INF, -1., .8)


func signal_station(
	region_id: String, n: int, mask: int, at := Vector2.INF, reduced := false
) -> void:
	if n < 1 or n > 3 or region_id not in ["fenn", "rook", "vara", "brin"] or _closing or muted or voices >= 12:
		return
	var effects := AudioServer.get_bus_index(&"Effects")
	if AudioServer.is_bus_mute(effects) or is_zero_approx(AudioServer.get_bus_volume_linear(effects)):
		return
	var trim := -7. if reduced else 0.
	if region_id == "vara":
		if not sounds.has("mirror"):
			sounds.mirror = _apparatus_voice(true)
		play_effect("detent", at, trim - 5., .85)
		for i in 3:
			if mask & (1 << i):
				play_effect("mirror", at, trim - 4., [1., 1.25992, 1.49831][i])
		return
	if region_id == "brin":
		if not sounds.has("ratchet"):
			sounds.ratchet = _apparatus_voice(false)
		play_effect("ratchet", at, trim, [.83, 1.3, .69][n - 1] if mask else .57)
		if mask == 7:
			play_effect("rings", at, trim - 2., .72)
		return
	var bell := region_id == "fenn"
	var key := "shell_bell" if bell else "kiln_pipe"
	if not sounds.has(key):
		sounds[key] = _station_voice(bell)
	if bell:
		play_effect(key, Vector2.INF, -1., [1.33484, 1., .66742][n - 1])
		if mask == 0:
			play_effect("tide", Vector2.INF, -4., .92)
	else:
		var opened := bool(mask & (1 << (n - 1)))
		play_effect("hiss" if opened else "detent", Vector2.INF, -3., .81 if opened else .72)
		for i in 3:
			if mask & (1 << i):
				play_effect(key, Vector2.INF, -4., [1., 1.18921, 1.49831][i])


func play_effect(
	id: String, at := Vector2.INF, trim := 0., fixed_pitch := 0.,
	independent := false, warning := false
) -> void:
	if _closing or muted or voices >= (14 if warning else 12):
		return
	# Sol's distant chimes and a puzzle confirmation use the same sample.
	# Keep foreground confirmations audible when ambience has been turned off.
	var ambient := (
		id in ["owl", "cart", "paddle"]
		or (id in ACCENTS.values() and (id != "chime" or at.is_finite()))
		or id in REGIONAL.values()
	)
	var cooldown := "puzzle" if id == "chime" and not ambient else id
	# A Frostblade can strike at the exact instant the Choir resolves.
	# Keep the retuned voice independent of the source sample's cooldown.
	if fixed_pitch > 0.:
		cooldown = "retuned:" + id
	if fixed_pitch > 0. and id in ["shell_bell", "kiln_pipe", "mirror", "fracture", "rime", "clack"]:
		cooldown += str(fixed_pitch)
	var now := Time.get_ticks_msec()
	var interval := 55 if id in ["hoof", "hooves", "pad", "pads"] else 110
	if not independent and now - int(last_play.get(cooldown, -500)) < interval:
		return
	last_play[cooldown] = now
	if not sounds.has(id):
		sounds[id] = load("res://audio/sfx/" + id + ".wav")
	var player
	if at.is_finite() and listener:
		player = AudioStreamPlayer3D.new()
		add_child(player)
		player.global_position = Vector3(at.x, 1., at.y)
		player.max_distance = 24.
		player.unit_size = 4.25
		player.panning_strength = .85
	else:
		player = AudioStreamPlayer.new()
		add_child(player)
	player.playback_type = AudioServer.PLAYBACK_TYPE_STREAM
	player.stream = sounds[id]
	player.bus = &"Ambience" if ambient else &"Effects"
	player.volume_db = (-15. if ambient else _effect_db(id)) + trim
	if player is AudioStreamPlayer3D:
		player.max_db = player.volume_db
	if fixed_pitch > 0.:
		player.pitch_scale = fixed_pitch
	elif id not in ["mend", "level", "notice", "chime", "rime", "briar"]:
		player.pitch_scale = variation.randf_range(.91, 1.08)
	voices += 1
	var release := _release_effect.bind(player)
	player.finished.connect(release)
	player.play()
	# Some one-shot cues never signalled completion during web travel.
	# Give the sample its full pitched duration plus mixer and frame slack.
	# Freeing the player on normal completion also cancels its tween.
	if OS.has_feature("web"):
		var lifetime: float = player.stream.get_length() / player.pitch_scale + 1.0
		player.create_tween().tween_callback(release).set_delay(lifetime)


func _release_effect(player: Node) -> void:
	if _closing or player.is_queued_for_deletion():
		return
	voices -= 1
	player.stop()
	player.queue_free()


func rupture(hit: Dictionary) -> void:
	var at := Vector2(hit.x, hit.z)
	# Keep one spatial voice per release so party hits have room in the mix.
	match hit.label:
		"flood":
			play_effect("breaker", at, -4., 1.16)
		"drain":
			play_effect("mend", at, -4., .86)
		"undertow":
			play_effect("tide", at, -4., .66)
		"undertow_echo":
			play_effect("splash", at, -5., .81)
		"toll", "toll_shards", "toll_final":
			if not sounds.has("shell_bell"):
				sounds["shell_bell"] = _station_voice(true)
			var pitch: float = {"toll": .5, "toll_shards": .75, "toll_final": .334}[hit.label]
			play_effect("shell_bell", at, -4., pitch)
		"briar":
			play_effect("briar", at, -4., .72)
		"briar_swarm":
			play_effect("wings", at, -4., 1.58)
		"briar_fire":
			play_effect("fracture", at, -4., 1.14)
		"briar_frost":
			play_effect("rime", at, -5., .85)
		"choir":
			# Stretch the five-note figure down an octave.
			play_effect("rime", at, -6., .5)
		"levy_seal":
			play_effect("anvil", at, -4., .72)
		"levy_interest":
			play_effect("rime", at, -5., .83)
		"levy_debt":
			play_effect("coins", at, -4., .64)
		"forge":
			play_effect("anvil", at, -3., .8)
		"keel":
			play_effect("breaker", at, -4., .68)
		"dive":
			play_effect("wings", at, -3., .81)
		"rigging_echo":
			play_effect("briar", at, -4., 1.)
		"howl":
			play_effect("bark", at, -3., .76)
		"vent_pulse":
			play_effect("fracture", at, -4., .68)
		"lantern":
			play_effect("rime", at, -4., 1.22)
		"bolt", "scatter":
			play_effect("clack", at, -3., 1.08 if hit.label == "bolt" else .82)
		"rockfall":
			play_effect("fracture", at, -4., .79)
		"acid":
			play_effect("splash", at, -4., .69)
		"surge":
			play_effect("breaker", at, -3.)
		_:
			play_effect("fracture", at, -3.)


# Signature events belong to the caster. A party-wide heal or root produces
# one musical gesture even when several targets react on the same frame.
func play_signature(id: String, world_position: Vector3) -> void:
	if id in ["oath", "song", "anchor"] and world_position.is_finite():
		play_effect(id, Vector2(world_position.x, world_position.z), 0., 1.)


func impact(hit: Dictionary, at := Vector2.INF, source := Vector2.INF, launched := false) -> void:
	if hit.kind == "hit" and hit.amount == 0 and hit.get("absorbed", 0) > 0:
		play_effect("guard", at, -3.)
		return
	if launched and hit.get("projectile", "") == "arrow":
		play_effect("hit", at, -3., 1.28, true)
		return
	var origin: String = calls.get(hit.get("actor", ""), "")
	var cue_id := "spark"
	if hit.amount < 0:
		cue_id = "mend"
	elif hit.kind == "hit":
		cue_id = "hit"
		var voice: String = (
			{
				"wolf": "bark",
				"warden_hound": "bark",
				"slime": "splash",
				"bat": "wings",
				"boss": "wings",
				"archivist": "tide"
			}
			. get(origin, "")
		)
		if voice and Time.get_ticks_msec() - int(last_play.get(voice, -3000)) > 2100:
			play_effect(voice, source, -5.)
	elif hit.kind in ["guard", "ward", "barrier"]:
		cue_id = "guard"
	elif hit.kind in ["rush", "interrupt", "bash"]:
		cue_id = "sunder"
	elif hit.kind in ["chain", "frost", "leech", "bloom"]:
		cue_id = {"chain": "spark", "frost": "rime", "leech": "tide", "bloom": "briar"}[hit.kind]
	elif hit.kind in ["attack", "cleave", "slash", "spark"]:
		cue_id = VOICES.get(origin, "spark" if hit.kind == "spark" else "strike")
	var trim := -3. if cue_id in ["mend", "rime", "briar"] else 0.
	if companions.has(hit.get("actor", "")):
		trim -= 5.
	play_effect(cue_id, at, trim)


func pickup(previous: Dictionary, data: Dictionary, reach := 0.) -> void:
	if not data.get("loot_receipt") or muted or _closing:
		return
	var coins: bool = data.gold > previous.get("gold", data.gold)
	for event in data.get("events", []):
		if event.kind != "unseal":
			continue
		var at := Vector2(event.x, event.z)
		var sequence := create_tween()
		sequence.tween_interval(reach)
		sequence.tween_callback(play_effect.bind("detent", at, -1., .83))
		sequence.tween_callback(play_effect.bind("timber", at, -2., .73)).set_delay(.064)
		sequence.tween_callback(_reward_sound.bind(coins)).set_delay(.24)
		return
	_reward_sound(coins)


func _reward_sound(coins: bool) -> void:
	if coins:
		play_effect("coins", Vector2.INF, -3., 1.14)
	else:
		play_effect("strap", Vector2.INF, -2., .88)


func gather(site := {}) -> void:
	var point := Vector2(site.x, site.z) if site else Vector2.INF
	play_effect(TRADES.get(site.get("kind", ""), "gather"), point)


func craft(station: String) -> void:
	play_effect(TRADES.get(station, "craft"))


func fanfare() -> void:
	play_effect("level")


# Original mill scene uses pitch codes.
func cue(hz: int, sweep: int = 0) -> void:
	if hz == 520:
		play_effect("mend" if sweep > 0 else "spark")
	elif hz < 200:
		play_effect("hit")
	else:
		play_effect("notice")


func _prepare_trail() -> void:
	if not _trail_mesh:
		_trail_mesh = PlaneMesh.new()
		_trail_mesh.subdivide_width = 23
		_trail_program = Shader.new()
		_trail_program.code = TRAIL


# Compatibility compiles spatial programs at their first visible draw.
# Render into a private target once, before the first fight. Retain the
# same Shader resources used during play without creating actors or hits.
func warm_combat(sky: Environment, actors: Dictionary, reef: bool, bosses: bool, snow: bool, nearby: Dictionary, snapshot: Dictionary) -> void:
	if not OS.has_feature("web"):
		if (
			OS.has_feature("macos") and not _preparing and not _closing
			and not snapshot.combat and nearby and not get_viewport().disable_3d
		):
			_scout_combat(nearby, snapshot.get("contract_id", ""))
		if OS.has_feature("android"):
			_warm_resume_sigil(sky, nearby, snapshot.get("combat", false))
		return
	var local := 0 if bosses else _arrival_effects(snapshot.sky.place, snapshot.enemies)
	var needed := _missing_effects(sky.fog_mode, reef, bosses, snow, nearby, local)
	if not needed:
		return
	_prepare_trail()
	_stage_combat(sky, actors, reef, needed)


func _scout_combat(nearby: Dictionary, contract: String) -> void:
	const Portrait := preload("res://quarry_portrait.gd")
	var sheet := ""
	if _danger_ready and _portraits.size() < 2:
		for foe in nearby.values():
			if foe.hp <= 0 or Portrait.homeland_slot(foe, contract) >= 0:
				continue
			var family := "patrol" if Portrait.patrol_slot(foe) >= 0 else "quarry"
			if not _portraits.has(family):
				sheet = family
				break
	if _danger_ready and not sheet and (_cue_index == WARNING_VOICES.size() or muted):
		return
	_preparing = true
	var tree := get_tree()
	await tree.process_frame
	await tree.process_frame
	_preparing = false
	if _closing or not is_inside_tree() or get_viewport().disable_3d:
		return
	if not _danger_ready:
		_danger_ready = true
		preload("res://danger.gdshader").get_rid()
	elif sheet:
		_portraits[sheet] = Portrait.patrol_sheet if sheet == "patrol" else Portrait.quarry_sheet
	elif not muted:
		var cue: String = WARNING_VOICES[_cue_index]
		var id := "warning_" + cue
		if not sounds.has(id):
			var voice := _warning_voice(cue, 960)
			if not voice:
				return
			sounds[id] = voice
		_cue_index += 1


func _warm_resume_sigil(sky: Environment, nearby: Dictionary, combat: bool) -> void:
	const Wave := preload("res://rupture.gd")
	if not combat or not get_viewport().disable_3d:
		return
	for foe in nearby.values():
		if foe.get("hp", 0) <= 0 or foe.get("remaining", 0.) <= 0. or foe.get("radius", 0.) <= 0.:
			continue
		var cue: String = foe.get("windup_cue", "")
		if Wave.SIGILS.has(cue):
			_stage_combat(sky, {}, false, 0, Wave.SIGILS[cue])
			return


func _stage_combat(sky: Environment, actors: Dictionary, reef: bool, needed: int, sigil := -1) -> void:
	const Wave := preload("res://rupture.gd")
	var stage := SubViewport.new()
	stage.size = Vector2i(16, 16)
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ONCE
	add_child(stage)
	var camera := Camera3D.new()
	stage.add_child(camera)
	camera.environment = sky
	if needed & SNOW_EFFECTS:
		var frost := ShaderMaterial.new()
		frost.shader = preload("res://snow_tracks.gdshader")
		_warm_instances(stage, frost, 2)
	if needed & COMMON_EFFECTS:
		var surface := StandardMaterial3D.new()
		surface.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
		_warm_instances(stage, surface, 1)
		_warm_footsteps(stage, 1, "rook")
	# The battlefield variant includes local lights from lanterns and casts.
	var light := OmniLight3D.new()
	stage.add_child(light)
	light.position = Vector3.UP
	light.light_cull_mask = 1
	var sun := DirectionalLight3D.new()
	sun.directional_shadow_mode = DirectionalLight3D.SHADOW_ORTHOGONAL
	sun.shadow_enabled = true
	stage.add_child(sun)
	camera.position = Vector3(0, 2, 3)
	camera.look_at(Vector3.ZERO)
	var release := preload("res://field_release.gdshader")
	var programs: Array[Shader] = []
	if sigil >= 0:
		programs.append(Wave.RECKONING)
	if needed & COMMON_EFFECTS:
		programs.append_array([
			release,
			preload("res://field_weave.gd").shared_shader(),
			_trail_program,
			SHOT,
			preload("res://signature_aura.gdshader"),
			preload("res://danger.gdshader"),
			preload("res://loot_lights.gd").shared_shader(),
			preload("res://rupture.gdshader"),
			preload("res://support_bloom.gdshader"),
			preload("res://field_mount.gd").release_shader(),
			preload("res://cast_impact.gdshader"),
			preload("res://selection.gdshader"),
			preload("res://sole.gdshader"),
			preload("res://predator_contact.gdshader"),
		])
	if needed & SURGE_EFFECTS:
		programs.append(preload("res://surge.gdshader"))
	if needed & VENT_EFFECTS:
		programs.append(preload("res://vent_preview.gdshader"))
	if needed & ACID_EFFECTS:
		programs.append(preload("res://acid_surge.gdshader"))
	if needed & POUNCE_EFFECTS:
		programs.append(preload("res://pounce.gdshader"))
	if needed & ROCK_EFFECTS:
		programs.append(preload("res://rockfall.gdshader"))
	if needed & BOSS_EFFECTS:
		var fire := ShaderMaterial.new()
		fire.shader = preload("res://outpost_fire.gdshader")
		_warm_instances(stage, fire, 2)
		var motes := ShaderMaterial.new()
		motes.shader = preload("res://field_motes.gdshader")
		_warm_instances(stage, motes, 1)
		programs.append_array([
			preload("res://levy.gdshader"),
			preload("res://undertow.gdshader"),
			preload("res://briar.gdshader"),
			preload("res://toll.gdshader"),
			preload("res://reckoning.gdshader"),
		])
	for shader in programs:
		var sample := MeshInstance3D.new()
		var paint := ShaderMaterial.new()
		paint.shader = shader
		if sigil >= 0:
			paint.set_shader_parameter("sigil", sigil)
			paint.render_priority = -1
		sample.mesh = Wave.breaker() if shader in [Wave.SURFACE, Wave.CURRENT, Wave.ACID, Wave.LEVY] else _trail_mesh
		if shader in [Wave.RECKONING, Wave.ROCKFALL]:
			sample.mesh = Wave.rubble()
		elif shader == Wave.TOLL.PROGRAM:
			sample.mesh = Wave.TOLL.bell()
		sample.material_override = paint
		if shader != release:
			sample.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		stage.add_child(sample)
	if needed & (COMMON_EFFECTS | REEF_EFFECTS):
		_warm_light_variants(stage, reef)
		_warm_party(stage, actors)
	RenderingServer.frame_post_draw.connect(stage.queue_free, CONNECT_ONE_SHOT)


func _enemy_effects(foe: Dictionary) -> int:
	return int(ENEMY_EFFECTS.get(foe.kind, 0)) | int(ENEMY_EFFECTS.get(foe.get("model", ""), 0))


func _arrival_effects(place: String, enemies: Array) -> int:
	if not _homeland_effects.has(place):
		var prefix := "origin_" + place + "_"
		var effects := 0
		for foe in enemies:
			if str(foe.id).begins_with(prefix):
				effects |= _enemy_effects(foe)
		_homeland_effects[place] = effects
	return _homeland_effects[place]


func _missing_effects(mode: int, reef: bool, bosses: bool, snow := false, nearby := {}, local := 0) -> int:
	var ready: int = _warmed_fog_modes.get(mode, 0)
	var required := COMMON_EFFECTS | local
	if reef:
		required |= REEF_EFFECTS
	if bosses:
		required |= BOSS_EFFECTS | ENCOUNTER_EFFECTS
	elif (ready & ENCOUNTER_EFFECTS) != ENCOUNTER_EFFECTS:
		for id in nearby:
			required |= _enemy_effects(nearby[id])
	if snow:
		required |= SNOW_EFFECTS
	_warmed_fog_modes[mode] = ready | required
	return required & ~ready


func _warm_instances(stage: SubViewport, material: Material, layer: int) -> void:
	var sample := MultiMeshInstance3D.new()
	sample.layers = layer
	sample.multimesh = MultiMesh.new()
	sample.multimesh.transform_format = MultiMesh.TRANSFORM_3D
	sample.multimesh.mesh = BoxMesh.new()
	sample.multimesh.mesh.material = material
	sample.multimesh.instance_count = 1
	sample.multimesh.set_instance_transform(0, Transform3D.IDENTITY)
	stage.add_child(sample)


func _warm_footsteps(stage: SubViewport, layer: int, place: String) -> void:
	var footsteps := preload("res://field_trail.gd").new()
	footsteps.layers = layer
	stage.add_child(footsteps)
	footsteps.mark(Vector3.FORWARD * 2., place, 1.)
	footsteps.advance(.12, place, false)


func _warm_light_variants(stage: SubViewport, reef: bool) -> void:
	var programs: Array[Shader] = [
		preload("res://selection.gdshader"),
		preload("res://cast_impact.gdshader"),
		preload("res://predator_contact.gdshader"),
		preload("res://sole.gdshader"),
		preload("res://field_hide.gdshader"),
		preload("res://field_wing.gdshader"),
		preload("res://support_bloom.gdshader"),
		preload("res://field_mount.gd").release_shader(),
		preload("res://field_weave.gd").shared_shader(),
		SHOT,
		_trail_program,
	]
	var lamp := ShaderMaterial.new()
	lamp.shader = preload("res://amber_lamp.gdshader")
	_warm_instances(stage, lamp, 2)
	if reef:
		programs.append(preload("res://harvest_contact.gdshader"))
		programs.append(preload("res://region.gdshader"))
		var fish := ShaderMaterial.new()
		fish.shader = preload("res://reef_current.gdshader")
		_warm_instances(stage, fish, 2)
		var motes := ShaderMaterial.new()
		motes.shader = preload("res://field_motes.gdshader")
		_warm_instances(stage, motes, 1)
		_warm_footsteps(stage, 2, "fenn")
	for shader in programs:
		var sample := MeshInstance3D.new()
		var paint := ShaderMaterial.new()
		paint.shader = shader
		sample.layers = 2
		sample.mesh = _trail_mesh
		sample.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		sample.material_override = paint
		stage.add_child(sample)


func _warm_party(stage: SubViewport, actors: Dictionary) -> void:
	var mesh := BoxMesh.new()
	var seen := {}
	for actor in actors.values():
		if actor.hostile or not actor.rig:
			continue
		for part: MeshInstance3D in actor.rig.find_children("*", "MeshInstance3D", true, false):
			if not part.mesh:
				continue
			for i in part.mesh.get_surface_count():
				var material := part.get_active_material(i)
				var key: Variant
				if material is StandardMaterial3D:
					key = [material.normal_enabled, material.ao_enabled, material.emission_enabled, material.vertex_color_use_as_albedo]
				elif material is ShaderMaterial:
					key = material.shader
				if key == null or seen.has(key):
					continue
				seen[key] = true
				_warm_piece(stage, mesh, material, 2)
				_warm_piece(stage, mesh, material, 1)


func _warm_piece(stage: SubViewport, mesh: Mesh, material: Material, layer: int) -> void:
	var sample := MeshInstance3D.new()
	sample.mesh = mesh
	sample.layers = layer
	sample.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	sample.material_override = material
	stage.add_child(sample)


static func school_shot(projectile: String, career: String) -> String:
	if projectile == "leaf":
		match career:
			"Springkeeper": return "spring"
			"Field Alchemist": return "distillate"
			"Oathkeeper": return "sun"
	return projectile


static func flights(events: Array, actors: Dictionary) -> Array:
	if events.size() < 2:
		return events
	var ordered := []
	var tails := {}
	var strikes := {}
	for hit in events:
		if hit.get("kind") == "slash" and hit.amount > 0:
			strikes[hit.actor] = ordered.size()
		elif hit.get("drained_from") and hit.get("passive") and hit.actor == hit.target and strikes.has(hit.actor):
			var index: int = strikes[hit.actor]
			if ordered[index].target == hit.drained_from and is_instance_valid(actors.get(hit.drained_from)):
				ordered[index] = ordered[index].merged({"siphon": hit})
				strikes.erase(hit.actor)
				continue
		var shot: String = hit.get("projectile", "")
		if shot != "arrow" and not (shot == "ember" and (hit.get("kind") == "spark" or hit.has("bounce_from"))):
			ordered.append(hit)
			continue
		var parent: Dictionary = tails.get(hit.actor, {})
		var flight: Dictionary = hit.duplicate()
		if hit.get("bounce_from") and parent.get("target") == hit.bounce_from and parent.get("projectile") == shot:
			var body = actors.get(hit.target)
			if not is_instance_valid(body):
				continue
			flight.recipient = body.get_instance_id()
			parent.get_or_add("branches", []).append(flight)
			if shot == "ember":
				continue
		else:
			ordered.append(flight)
		tails[hit.actor] = flight
	return ordered


func linked_shot(origin: Vector3, hit: Dictionary, body: Node3D, actors: Dictionary, land: Callable, quiet: bool) -> void:
	var height: Vector3 = Vector3.UP * body.anchor_height * .55
	var at := body.position + height
	var arrival := func():
		if not is_instance_valid(body) or actors.get(hit.target) != body:
			return
		var split: Vector3 = body.position + height
		land.call(hit, body)
		for branch: Dictionary in hit.get("branches", []):
			var target = instance_from_id(branch.recipient)
			if is_instance_valid(target) and actors.get(branch.target) == target:
				linked_shot(split, branch, target, actors, land, quiet)
	if origin.distance_squared_to(at) < .04:
		if not hit.has("bounce_from"):
			_release_sound(hit.projectile, origin)
		arrival.call()
	else:
		spell(origin, at, Color.WHITE, false, false, arrival, body, hit.projectile, false, quiet, hit.has("bounce_from"))


func _release_sound(projectile: String, origin: Vector3) -> void:
	if listener and SHOT_RELEASE.has(projectile) and _travel_audible():
		var release: Array = SHOT_RELEASE[projectile]
		play_effect(release[0], Vector2(origin.x, origin.z), -2. if projectile == "arrow" else -5., release[1])


func siphon(victim: Node3D, caster: Node3D, arrival: Callable, quiet: bool) -> void:
	var origin: Vector3 = victim.position + Vector3.UP * victim.anchor_height * .58
	var end: Vector3 = caster.position + Vector3.UP * caster.anchor_height * .56
	if not victim.visible or not caster.visible or origin.distance_squared_to(end) < .04:
		arrival.call()
		return
	spell(origin, end, Color("ff4772"), true, false, arrival, caster, "", false, quiet, false, null, true)


func spell(
	origin: Vector3, target: Vector3, tint: Color, healing := false, melee := false,
	arrival := Callable(), follow: Node3D = null,
	projectile := "", hostile := false, quiet := false, bounced := false,
	stone: MeshInstance3D = null, siphoning := false
) -> Tween:
	_prepare_trail()
	var paint := ShaderMaterial.new()
	paint.shader = SHOT if projectile else _trail_program
	var tracer := bounced and projectile == "arrow" and not quiet
	var cinder := bounced and projectile == "ember" and not quiet
	var lift := 0.82 if healing else .04 if melee else 0.22
	if projectile:
		if not bounced and arrival.is_valid():
			_release_sound(projectile, origin)
		var shot: Array = SHOTS.get(projectile, [tint, 0, .28])
		tint = shot[0]
		lift = VOLLEY.QUIET_LIFT if quiet else shot[2]
		if tracer:
			lift = clampf(origin.distance_to(target) * .18, .26, .75)
			paint.set_shader_parameter("ricochet", true)
		elif cinder:
			lift = clampf(origin.distance_to(target) * .36, .45, 1.18)
			paint.set_shader_parameter("cinder", true)
		paint.set_shader_parameter("shape", 0 if bounced and projectile == "ember" else shot[1])
		paint.set_shader_parameter("hostile", hostile)
	elif siphoning:
		paint.set_shader_parameter("siphon", true)
		lift = .08 if quiet else .55
	else:
		paint.set_shader_parameter("mending", healing and not hostile)
		if quiet:
			lift = .08
	paint.set_shader_parameter("quiet", quiet)
	if melee:
		# Show the entire short glint on the pose frame, even before
		# the tween advances. Spell trails still travel from their source.
		paint.set_shader_parameter("contact", true)
		paint.set_shader_parameter("age", .47)
	paint.set_shader_parameter("travel", target - origin)
	paint.set_shader_parameter("hue", tint)
	paint.set_shader_parameter("lift", lift)
	var stream := MeshInstance3D.new()
	stream.mesh = _trail_mesh
	stream.material_override = paint
	stream.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	stream.custom_aabb = AABB(Vector3.ZERO, target - origin).abs().grow(3. if follow else 1.35)
	add_child(stream)
	stream.position = origin
	var model: MeshInstance3D
	var rock := projectile == "stone" and is_instance_valid(stone) and stone.mesh != null
	var orientation := Basis.IDENTITY
	if projectile == "arrow" or rock:
		model = MeshInstance3D.new()
		model.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		if rock:
			model.name = "ThrownStone"
			model.mesh = stone.mesh
			model.material_override = stone.material_override
			for surface in stone.get_surface_override_material_count():
				var finish := stone.get_surface_override_material(surface)
				if finish and finish.has_meta("plain_hide"):
					finish = finish.get_meta("plain_hide")
				model.set_surface_override_material(surface, finish)
			orientation = stream.global_basis.inverse() * stone.global_basis
			model.basis = orientation
			paint.set_shader_parameter("solid_stone", true)
		else:
			model.mesh = VOLLEY.shaft()
			model.transform = VOLLEY.flight(target - origin, lift, 0.)
		model.visible = not bounced
		stream.add_child(model)
	var motion := stream.create_tween()
	var duration := .14 if melee else .32
	if projectile:
		stream.name = "Shot_" + projectile
		duration = .19 if quiet else clampf(origin.distance_to(target) * .056, .25, .46)
	elif siphoning:
		stream.name = "LifeReturn"
		duration = .16 if quiet else .4
	elif arrival.is_valid():
		duration = clampf(origin.distance_to(target) * .032, .14, .29)
	# The server has already resolved this cast. Follow the rendered
	# enemy for the fraction of a second it takes the trail to arrive.
	var tracking := follow.get_instance_id() if follow else 0
	var start := follow.position if tracking else Vector3.ZERO
	var age := func(t: float): paint.set_shader_parameter("age", t)
	var advance := func(t: float):
		age.call(t)
		if not stream.visible:
			return
		var travel := target - origin
		if tracking:
			var body := instance_from_id(tracking) as Node3D
			if not body or body.position.distance_squared_to(start) >= 9.:
				stream.hide()
				return
			travel += body.position - start
			paint.set_shader_parameter("travel", travel)
		if model:
			var progress := minf(t * 1.36, 1.)
			if rock:
				model.position = travel * progress + Vector3.UP * (4. * lift * progress * (1. - progress))
				if not quiet:
					var axis := Vector3.UP.cross(travel).normalized()
					if axis.is_zero_approx():
						axis = Vector3.RIGHT
					model.basis = Basis(axis, progress * duration * 15.) * orientation
			else:
				model.transform = VOLLEY.flight(travel, lift, progress)
			model.visible = progress < 1. and (not bounced or travel.length() * progress > .33)
	if arrival.is_valid():
		# Stop steering exactly when the shader's head reaches the target.
		# Only opacity and tail length change after this point.
		const CONTACT := 1. / 1.36
		motion.tween_method(advance, 0., CONTACT, duration * CONTACT)
		motion.tween_callback(func():
			if model:
				model.hide()
			if stream.visible and arrival.is_valid():
				arrival.call()
		)
		var fade := .32 if tracer else .23 if cinder else duration * (1. - CONTACT)
		motion.tween_method(age, CONTACT, 1., fade)
	else:
		motion.tween_method(advance, .47 if melee else 0., 1., duration)
	motion.tween_callback(stream.queue_free)
	return motion
