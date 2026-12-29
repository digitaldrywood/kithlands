extends Node3D

signal hoofbeat(pair: bool)

const Jump := preload("res://field_jump.gd")

const FINISH_MEANS := {
	"pelt": Vector2(.768, .80),
	"hide": Vector2(.93, .57),
	"fleece": Vector2(.801, .894),
	"plumage": Vector2(.853, .565),
}

const COATS := {
	"Burnished bay": ["pelt", Vector2(2.5, 2.), .40, .54, "8a5234", .13],
	"Cragborn fleece": ["fleece", Vector2(1.5, 1.5), .12, 1.14, "827569", 0.],
	"Cinder bristles": ["pelt", Vector2(1.5, 1.1), .26, .92, "8f3516", 0.],
	"Fallow stag": ["pelt", Vector2(2.1, 1.8), .29, .54, "835835", .45],
	"Winter pelt": ["pelt", Vector2(1.65, 1.3), .24, .66, "638598", -.44],
	"Ash hide": ["pelt", Vector2(2.45, 1.9), .35, .67, "695091", -.24],
	"Kingfisher plumage": ["plumage", Vector2(1.15, .95), .39, .75, "278486", 0.],
	"Abyssal velvet": ["hide", Vector2(1.12, .82), .62, .59, "196788", 0.],
	"Moss agate": ["hide", Vector2(.54, .54), .31, 1.26, "467653", 0.],
}
static var _coats := {}


static func _coat(surface: String) -> ShaderMaterial:
	if not _coats.has(surface):
		var recipe: Array = COATS[surface]
		var finish := ShaderMaterial.new()
		finish.shader = preload("res://mount_coat.gdshader")
		finish.set_shader_parameter("grain", load("res://surfaces/%s.png" % recipe[0]))
		finish.set_shader_parameter("fibres", recipe[0] == "pelt")
		finish.set_shader_parameter("finish_mean", FINISH_MEANS[recipe[0]])
		finish.set_shader_parameter("density", recipe[1])
		finish.set_shader_parameter("gloss", recipe[2])
		finish.set_shader_parameter("relief", recipe[3])
		finish.set_shader_parameter("sheen", Color(recipe[4]))
		finish.set_shader_parameter("dapple", recipe[5])
		_coats[surface] = finish
	return _coats[surface]


const TALL := ["stag", "moonclaw", "groveback", "drake", "lynx"]
const GAITS := {
	"drake": {"spacing": .192, "stride": 1.02, "limb": .98, "rise": .078, "phase": .81, "drop": .046},
	"lynx": {"spacing": .164, "stride": 1.025, "limb": .98, "rise": .074, "phase": .93, "drop": .052},
	"groveback": {"spacing": .205, "stride": .78, "limb": .69, "rise": .039, "phase": .78, "drop": .031},
	"nightfin": {"spacing": .17, "stride": 1.07, "limb": 1.01, "rise": .067, "phase": .83, "drop": .046},
	"moonclaw": {"spacing": .187, "stride": .94, "limb": .86, "rise": .052, "phase": .74, "drop": .044},
	"bay": {"spacing": .21, "stride": 1., "limb": 1., "rise": .067, "phase": .88, "drop": .047},
	"ram": {"spacing": .177, "stride": .84, "limb": .8, "rise": .082, "phase": .62, "drop": .043},
	"boar": {"spacing": .192, "stride": .89, "limb": .82, "rise": .048, "phase": .77, "drop": .046},
	"stag": {"spacing": .19, "stride": 1.04, "limb": 1.04, "rise": .09, "phase": .74, "drop": .05, "hock_reserve": .044},
}
const REINS := {
	"bay": Vector3(.246, .542, -.112),
	"stag": Vector3(.21, -.138, -.498),
	"ram": Vector3(.246, .486, .04),
	"boar": Vector3(.28, .597, -.132),
	"lynx": Vector3(.214, .58, -.144),
	"nightfin": Vector3(.191, .796, -.217),
	"groveback": Vector3(.273, .359, .479),
	"drake": Vector3(.176, .448, .386),
	"moonclaw": Vector3(.236, .577, .571),
}
const TREADS := {
	"bay": Vector3(.434, -.577, .235),
	"stag": Vector3(.404, -.624, .247),
	"ram": Vector3(.517, -.472, .269),
	"boar": Vector3(.432, -.581, .241),
	"lynx": Vector3(.43, -.58, .239),
	"groveback": Vector3(.655, -.462, .22),
	"drake": Vector3(.414, -.526, .197),
	"moonclaw": Vector3(.643, -.658, .239),
}
const HOOVES := [&"hoof0", &"hoof1", &"hoof2", &"hoof3"]
const RELEASE := """
shader_type spatial;
#include "res://mount_bend.gdshaderinc"
uniform float departure = 0.;
uniform vec2 rise = vec2(0.);
varying float altitude;
void vertex() {
	bend_leg(VERTEX, NORMAL, UV.x);
	altitude = ((MODEL_MATRIX * vec4(VERTEX, 1.)).y - rise.x) * rise.y;
}
void fragment() {
	float threshold = fract(52.982 * fract(dot(FRAGCOORD.xy, vec2(.06711, .00583))));
	float cutoff = departure;
	if (rise.y > 0.) {
		float height = smoothstep(.1, 1.25, altitude);
		cutoff = smoothstep(.53 * (1. - height), 1. - .36 * height, departure);
	}
	if (threshold < cutoff) discard;
	ALBEDO = COLOR.rgb;
	ROUGHNESS = .78;
}
"""
static var _release_shader: Shader
static var _patch_shader: Shader

const PATCH := """
shader_type spatial;
render_mode blend_mix, unshaded, depth_draw_never, cull_disabled, world_vertex_coords;
uniform float presence = 1.0;
uniform float lift;
uniform vec4 shelf;
uniform float deck;
void vertex(){
	if (shelf.w > 0.0) {
		VERTEX.y = clamp(dot(VERTEX.xz, shelf.xy) + shelf.z, 0.0, shelf.w) + deck + .041;
	}
}
uniform vec3 hoof0;
uniform vec3 hoof1;
uniform vec3 hoof2;
uniform vec3 hoof3;
float print_at(vec2 point, vec3 foot) {
	vec2 offset = (point - foot.xz) * vec2(6.5, 4.75);
	return (1.0 - smoothstep(.0, 1.0, dot(offset,offset))) * (1.0 - smoothstep(.0, .20, foot.y));
}
void fragment(){
	vec2 p = UV - vec2(.5);
	float r = dot(p,p);
	ALBEDO = OUTPUT_IS_SRGB ? 0.74 * vec3(.1232,.0861,.0702) : vec3(.014,.008,.006);
	vec2 at = p * vec2(1.78, 3.25);
	float prints = print_at(at, hoof0) + print_at(at, hoof1)
		+ print_at(at, hoof2) + print_at(at, hoof3);
	ALPHA = presence * (.38 * (1.0 - smoothstep(.0, .225, r)) * (1.0 - .38 * lift) + .49 * min(1.,prints));
}
"""

var ground: RefCounted
var seat := Transform3D.IDENTITY
var rider_balance := Vector3.ZERO
var rider_lift := 0.
var hoof_position := Vector3.ZERO
var _pace := 0.
var _rider_lean := 0.
var _stop_pitch := 0.
var _stop_rate := 0.
var _rider_roll := 0.
var _lateral_speed := 0.
var _direction := Vector3.BACK
var _spacing_scale := 1.
var _clearance_parts: Array[MeshInstance3D] = []
var _barrel: Node3D
var _saddle: Node3D
var _bridle: Node3D
var _rein_grip: Vector3
var _crest: Node3D
var _poll: Node3D
var glance := 0.
var _glance := 0.
var _dock: Node3D
var _switch: Node3D
var _ears: Array[Node3D] = []
var _back: Vector3
var _legs: Array[Leg] = []
var _shade := ShaderMaterial.new()
var _departure_speed := Vector3.ZERO
var _time := 0.
var _cycle := 0.
var _weight := 0.
var _gait: Dictionary
var _strikes := PackedFloat64Array()
var _mirror_lead := false
var _mirror_landing := false
var _previous_lead := false
const LEAD_DECISION := .43
var _wings: Array[Node3D] = []
var _fronds: Array[Node3D] = []
var _sapling: Node3D
var _plumes: Array[Node3D] = []
var _tail: Array[Node3D] = []
var _tendrils: Array[Node3D] = []
var _air_offset := Vector3.ZERO
var _previous_pose := Transform3D.IDENTITY
var _grip := false
var _landing_speed := 0.
var _braking := -1.
var _braced_jump := false
var _walk := 0.
var _rein_back := 0.
var _gait_change := 0.
var _moving := false
var _recovering := 0.
var _step_time := 0.
var _curvature := 0.
var _bearing := 0.
var _turn_recovery := 0.
var _redirecting := 0.
var _bend := 0.
var _tail_bend := Vector3.ZERO
var _bank := 0.
var _pivot_look := 0.
var _pivot_neck := 0.
var _pivot_rider := 0.
var _pivot := -1.
var _pivot_strength := 0.
var _pair := false
var _lead := 0.
var _finish := 0


class Leg:
	const SETTLE_STEP := .19
	const REDIRECT_STEP := .115
	const SWING_SPEED := 9.
	const BACKSTEP_SPEED := 11.5
	const SIDE_REACH := .41
	const PIVOT_CLEARANCE := .18
	const SOLE_FORWARD := .063
	const FORE_INTERVAL := .046
	var pivot_room: float
	var pivot_lead_scale: float
	var hip: Node3D
	var thigh: MeshInstance3D
	var shin: Node3D
	var foot: Node3D
	var rest: Vector3
	var socket: Vector3
	var contact: Vector3
	var planted := false
	var first_stance := false
	var anchor := Vector3.ZERO
	var correction := Vector3.ZERO
	var redirect_time := 0.
	var heading := 0.
	var twist := 0.
	var yaw := 0.
	var start: float
	var stop_from := Vector3.ZERO
	var stop_yaw := 0.
	var stop_delay := 0.
	var stop_toe := 0.
	var toe := 0.
	var fore: bool
	var limb_scale := 1.
	var hock_reserve := 0.
	var leading := false
	var a: float
	var b: float
	var upper: float
	var lower: float

	func _init(body: Node3D, side: String, front: bool, phase: float) -> void:
		fore = front
		leading = side == "L"
		start = phase
		hip = body.get_node(("Shoulder" if fore else "Haunch") + side)
		thigh = hip if fore else hip.get_node("Stifle" + side)
		shin = thigh.get_node(("Knee" if fore else "Hock") + side)
		foot = shin.get_node(("Front" if fore else "Hind") + side)
		socket = hip.position
		rest = body.position + hip.position + shin.position + foot.position
		if not fore:
			rest += thigh.position
		var home := Vector2(absf(rest.x), absf(rest.z + SOLE_FORWARD))
		pivot_room = 2. * (atan2(home.x, home.y) - asin(PIVOT_CLEARANCE / (2. * home.length())))
		pivot_lead_scale = 1. - .55 * smoothstep(.7, .93, home.length())
		thigh.extra_cull_margin = foot.position.length() * 2.
		a = shin.position.length()
		b = foot.position.length()
		upper = atan2(-shin.position.z, -shin.position.y)
		lower = atan2(-foot.position.z, -foot.position.y)

	func prepare_stop(first: bool) -> void:
		stop_from = contact
		stop_yaw = yaw
		stop_toe = toe
		stop_delay = 0. if first else .15 * (1. - smoothstep(.005, .09, contact.y))
		planted = false
		twist = 0.
		correction = Vector3.ZERO

	func _settle(elapsed: float, home: Vector3) -> Vector3:
		if stop_delay == SETTLE_STEP:
			if elapsed < .07:
				var lower := 1. - smoothstep(0., .07, elapsed)
				toe = stop_toe * lower
				return Vector3(stop_from.x, stop_from.y * lower, stop_from.z)
			stop_from.y = 0.
			stop_toe = 0.
		var u := clampf((elapsed - stop_delay) / SETTLE_STEP, 0., 1.)
		var blend := smoothstep(0., 1., u)
		var rise := sin(PI * u) * smoothstep(.0, .18, stop_from.distance_to(home)) * (1. - smoothstep(.02, .14, stop_from.y))
		yaw = stop_yaw * (1. - blend)
		toe = stop_toe * (1. - blend) + .26 * rise
		return stop_from.lerp(home, blend) + Vector3.UP * .105 * limb_scale * rise

	func _pivot_step(mount: Node3D, home: Vector3) -> Vector3:
		var phase: float = mount._pivot if (rest.x * rest.z > 0.) == mount._pair else 0.
		var lift: float = sin(PI * phase) * mount._pivot_strength
		var support: Leg = mount._legs[(2 if leading else 0) + int(fore)]
		var side := signf(home.x * home.z)
		var planted := angle_difference(mount._bearing, support.heading)
		var lead: float = mount._lead * pivot_lead_scale
		var target := side * maxf(side * lead, side * planted - pivot_room)
		yaw = lerpf(angle_difference(mount._bearing, heading), target, smoothstep(0., 1., phase))
		toe = .2 * lift
		if phase >= 1.:
			heading = mount._bearing + yaw
		return home.rotated(Vector3.UP, yaw) + Vector3.UP * .13 * limb_scale * lift

	func _plant(mount: Node3D, point: Vector3, recovery: float, reach: float, landing: bool) -> Vector3:
		if not mount._grip or (mount._walk > .5 and mount._weight < .5 and not planted):
			planted = false
			correction = Vector3.ZERO
			redirect_time = 0.
			yaw = 0.
			twist = 0.
			return point
		var limit: float = .21 + .17 * mount._walk
		var lead := clampf(mount._curvature * reach, -limit, limit)
		var target := point + (rest.rotated(Vector3.UP, lead) - rest)
		if point.y > .0001:
			planted = false
			var grip := 1. - smoothstep(0., 1., recovery)
			if correction.z < -.25 and mount._walk > 0.:
				grip -= .12 * mount._walk * smoothstep(.25, .45, -correction.z) * sin(TAU * recovery) * sin(PI * recovery)
			yaw = lead + twist * grip
			target += correction * grip
		if (mount._walk > .5 or mount._redirecting > 0. or absf(mount._direction.x) > .5) and not planted:
			var support: Leg = mount._legs[(2 if leading else 0) + int(fore)]
			if support.planted or not leading:
				var base := mount.to_local(support.anchor) if support.planted else support.contact
				var side := signf(rest.x)
				var clearance := PIVOT_CLEARANCE * (1. - smoothstep(.14, .32, absf(target.z - base.z)))
				target.x += side * maxf(0., clearance - side * (target.x - base.x))
		var sidestepping: bool = mount._redirecting > 0. and not landing and absf(mount._direction.z) < .5
		if not planted and sidestepping:
			target.x = clampf(target.x, rest.x - SIDE_REACH, rest.x + SIDE_REACH)
		if point.y > .0001 or redirect_time > 0.:
			return target
		if not planted:
			if mount._redirecting > 0. and contact.distance_to(target) > SWING_SPEED * mount._step_time:
				return target
			anchor = mount.to_global(target)
			heading = mount._bearing + lead
			planted = true
		var local := mount.to_local(anchor)
		var up := mount.global_basis.transposed().y
		local -= up * (local.y / up.y)
		var walk := smoothstep(0., .35, mount._walk)
		var swivel := .4 + .52 * walk
		yaw = clampf(angle_difference(mount._bearing, heading), -swivel, swivel)
		twist = yaw - lead
		local.y = target.y
		var max_reach := .55 if landing or first_stance else .32 + .23 * walk
		var span := Vector2(local.x - rest.x, local.z - rest.z)
		var crossing := signf(rest.x) * local.x < 0. and absf(mount._direction.x) > .2
		var wide := sidestepping and absf(span.x) > SIDE_REACH
		if mount._redirecting > 0. and (wide or crossing or local.distance_to(target) > max_reach or absf(yaw) >= swivel or span.length_squared() > .60 * .60):
			redirect_time = REDIRECT_STEP
			planted = false
			correction = Vector3.ZERO
			twist = 0.
			return target
		correction = local - target
		if not first_stance or mount._recovering <= 0.:
			correction = correction.limit_length(max_reach)
		return target + correction

	func pose(body: Transform3D, cycle: float, weight: float, leap: Jump, stride: float, direction: Vector3, mount: Node3D, incline: RefCounted) -> void:
		var walk: float = mount._walk
		var offset := (.0 if leading else .5) + (.25 if fore else .0)
		var strike := lerpf(mount._canter_strike(self, cycle), offset, walk)
		var backing_weight: float = mount._rein_back
		var diagonal := 0. if leading != fore else .5
		strike = lerpf(strike, diagonal, backing_weight)
		var step := fposmod(cycle - strike, 1.)
		var corner := walk * smoothstep(.45, 1.45, absf(mount._curvature))
		var lateral := absf(direction.x)
		var sidestep := smoothstep(.6, 1., lateral) * (1. - walk)
		var lateral_release := lerpf(.065, .10, smoothstep(.82, 1., limb_scale))
		var stance := lerpf(.29, .61, walk) - .09 * corner - lateral_release * sidestep
		stance = lerpf(stance, .515 + .055 * walk, backing_weight)
		var recovery := clampf((step - stance) / (1. - stance), 0., 1.)
		var flex := sin(PI * recovery)
		var return_phase := smoothstep(0., 1., recovery)
		var ramp := recovery * (1. - recovery)
		var flatten := maxf(backing_weight, corner * (1. - walk) * 3.)
		return_phase += 2. * flatten * ramp * ramp * (1. - 2. * recovery)
		var reach := stride * (stance * .5 - step + return_phase)
		var curl := flex * flex * (.33 if fore else .25) * limb_scale * (1. - .59 * walk)
		curl = lerpf(curl, flex * flex * (.095 + .058 * (1. - walk)) * limb_scale, backing_weight)
		var step_offset := direction * reach
		var spread := lateral * maxf(0., .18 - absf(rest.x)) * walk
		spread += lateral * clampf(.34 - absf(rest.x), 0., .13) * sin(PI * walk)
		var widen := .055 * corner
		step_offset.x += signf(rest.x) * (lateral * (.12 - .04 * walk) + widen + spread - .06 * sidestep)
		step_offset.y = curl * (1. - .32 * lateral) + widen * flex * flex
		var goal := rest + step_offset * weight
		var tuck := 0.
		if leap:
			var target := leap.fore if fore else leap.hind
			var stagger := 0.
			var first: bool = leading != mount._mirror_landing
			if not fore and not first:
				stagger = .042 * maxf(1. - weight, smoothstep(.65, 1., direction.z) * smoothstep(.3, .95, mount._pace))
				if stagger > 0.:
					target = leap.hind_pose(Jump.HIND_TOUCHDOWN + stagger)
			var touchdown := Jump.HIND_TOUCHDOWN + stagger
			target.z *= limb_scale
			var elapsed := (leap.flight - 1.) * leap.airtime
			if fore and not first:
				var split := smoothstep(.46, .84, leap.flight)
				var swing := smoothstep(-.065, FORE_INTERVAL, elapsed)
				var follow := minf(.20, mount._landing_speed * .03) * smoothstep(.55, .95, direction.z) * weight
				target.z += lerpf(-.16, follow, swing) * split
				target.y += .09 * split * (1. - smoothstep(-.016, FORE_INTERVAL, elapsed))
			var liftoff := smoothstep(-.08, .15, leap.flight) if fore else smoothstep(.0, .23, leap.flight)
			if fore:
				var unfold := smoothstep(.32, .73, leap.flight)
				var plant := 1. - smoothstep(.71, 1., leap.flight)
				var reach_z := lerpf(-.20, .54, unfold) * limb_scale
				if not first:
					reach_z -= .16 * unfold
				target.z = lerpf(reach_z * liftoff * plant, target.z, weight)
			else:
				var recover := smoothstep(.65 + stagger / leap.airtime, 1. + (.084 + stagger) / leap.airtime, leap.flight)
				target.z *= lerpf(liftoff * (1. - recover), 1., weight)
			var landing := smoothstep(.56, .95, leap.flight) * weight
			target.x += (direction.x * (.31 if fore else .21) + signf(rest.x) * (lateral * .09 + spread)) * landing
			target.z *= 1. - .5 * lateral * landing
			var reverse := maxf(0., -direction.z)
			var redirect := maxf(reverse, .5 * (1. - direction.z - lateral))
			target.z = lerpf(target.z, -.16 if fore else -.12, redirect * landing)
			if fore and elapsed > 0.:
				target -= direction * minf(.82 * limb_scale, elapsed * mount._landing_speed) * weight
			elif not fore and elapsed > touchdown:
				target -= direction * minf(.55 * limb_scale, (elapsed - touchdown) * mount._landing_speed) * weight
			var blend := leap.blend
			if fore and elapsed >= 0.:
				var backing := smoothstep(.0, .7, reverse)
				var reach_time := (.59 * limb_scale - clampf(correction.z, 0., .25)) / maxf(.1, mount._landing_speed)
				var release := lerpf(.10 - .035 * lateral, clampf(reach_time, .085, .155), backing)
				var transfer := smoothstep(release, release + .15, elapsed)
				if backing > 0. and not planted:
					correction = correction.move_toward(Vector3.ZERO, backing * 4. * mount._step_time)
				blend = lerpf(blend, 1., backing) * (1. - transfer)
				goal.y += .32 * reverse * weight * transfer * (1. - transfer)
			elif elapsed >= 0.:
				var transfer := smoothstep(.14 + .04 * reverse, .26 + .04 * reverse, elapsed - stagger)
				blend = 1. - transfer
				goal.y += .32 * weight * transfer * (1. - transfer)
			tuck = (1. - smoothstep(.40, .83, leap.flight)) if fore else smoothstep(.05, .54, leap.flight) * (1. - smoothstep(.68, 1. + touchdown / leap.airtime, leap.flight))
			tuck *= blend
			goal = goal.lerp(rest + target, blend)
			flex *= 1. - blend
		var sole := Vector3(0., -rest.y, SOLE_FORWARD)
		var last_contact := contact
		var last_toe := toe
		var last_yaw := yaw
		if mount._pivot >= 0.:
			contact = _pivot_step(mount, rest + sole)
		elif mount._braking >= 0.:
			contact = _settle(mount._braking, rest + sole)
		else:
			contact = _plant(mount, goal + sole, recovery, reach, leap != null and leap.flight >= 1.)
			if backing_weight > 0. and contact.distance_to(last_contact) > BACKSTEP_SPEED * mount._step_time:
				contact = last_contact.move_toward(contact, BACKSTEP_SPEED * mount._step_time)
				contact.y = maxf(contact.y, .004)
				planted = false
			if mount._redirecting > 0. and not planted:
				var destination := contact
				contact = last_contact.move_toward(destination, SWING_SPEED * mount._step_time)
				contact.y = maxf(contact.y, clampf(contact.distance_to(destination), .004, .1))
			if redirect_time > 0.:
				redirect_time = maxf(0., redirect_time - mount._step_time)
				var height := .105 * sin(PI * redirect_time / REDIRECT_STEP)
				contact.y = maxf(height, contact.y)
				yaw = move_toward(last_yaw, yaw, 8. * mount._step_time)
				planted = false
			toe = (1.02 if fore else .68) * maxf(tuck, flex * flex * weight * (1. - .68 * backing_weight)) * smoothstep(0., .05, contact.y)
		if not planted or leap:
			first_stance = false
		if mount._braced_jump:
			var release := smoothstep(-.07 if fore else 0., .3, leap.flight)
			var height := leap.fore.y if fore else leap.hind.y
			var lift := lerpf(stop_from.y, height, leap.blend)
			contact = stop_from.lerp(contact, release)
			contact.y = lift
			toe = lerpf(stop_toe, toe, leap.blend)
			yaw = lerpf(stop_yaw, yaw, release)
		if mount._redirecting <= 0. and (mount._recovering > 0. or mount._gait_change > 0.):
			var dt: float = mount._step_time
			var limit := 7.5 if mount._gait_change > 0. or walk > .5 else 9.
			contact = last_contact.move_toward(contact, limit * dt)
			toe = move_toward(last_toe, toe, (8. if mount._gait_change > 0. else 15.) * dt)
			yaw = move_toward(last_yaw, yaw, 10. * dt)
		goal = contact - sole
		var tilt := Basis.IDENTITY
		if mount.ground:
			var weight_on_ground := 1. - smoothstep(.01, .19, contact.y)
			goal += mount._air_offset * (1. - weight_on_ground)
			if weight_on_ground > 0.:
				var base_point := mount.to_global(Vector3(contact.x, 0., contact.z))
				var surface: float = mount.ground.height(base_point) + mount.ground.sample(base_point)
				var local := mount.global_basis.transposed()
				goal += local.y * (surface - base_point.y) * weight_on_ground
				if incline:
					var center := Vector2(base_point.x, base_point.z)
					var axis: Vector2 = incline.gradient.normalized()
					var slope: float = (incline.height(center + axis * .075) - incline.height(center - axis * .075)) / .15
					var normal := Vector3(-axis.x * slope, 1., -axis.y * slope).normalized()
					var up := Vector3.UP.lerp(local * normal, weight_on_ground).normalized()
					tilt = Basis(Quaternion(Vector3.UP, up))
		if yaw != 0.:
			tilt *= Basis(Vector3.UP, yaw)
		var orientation := tilt * Basis(Vector3.RIGHT, toe)
		var pivot := tilt * sole
		if mount._gait_change > 0.:
			var support := 1. - smoothstep(.0, .06, contact.y)
			pivot.y = lerpf(pivot.y, (orientation * sole).y, support)
		goal += sole - pivot
		var swivel := 0.
		hip.position = socket
		if not fore:
			swivel = clampf((rest.z - goal.z) * .95 - .26 * flex * weight, -.61, .78)
			if hock_reserve > 0.:
				var target := body.affine_inverse() * goal - socket
				var aligned := atan2(-target.z, -target.y) - atan2(-thigh.position.z, -thigh.position.y)
				swivel = lerpf(swivel, aligned, .4 * smoothstep(.2, .6, goal.z - rest.z))
			hip.rotation.x = swivel
		if fore:
			hip.position.z += (goal.z - rest.z) * .25 * (1. - tuck)
		var base := body * hip.transform
		var root := base.origin if fore else base * thigh.position
		var delta := goal - root
		if hock_reserve > 0.:
			var margin := a + b - 1.4 * hock_reserve
			var excess := maxf(0., delta.length() - margin)
			var give := delta.normalized() * (excess * excess / (excess + .4 * hock_reserve))
			hip.position += body.basis.transposed() * give
			delta -= give
		var reach_axis := Vector3(delta.x, 0., delta.z)
		var shift := reach_axis - reach_axis.limit_length(.88 * (a + b))
		hip.position += body.basis.transposed() * shift
		delta -= shift
		var extension := sqrt(maxf(0., (a + b - .001) * (a + b - .001) - delta.z * delta.z - delta.x * delta.x))
		var drop := maxf(0., -delta.y - extension)
		hip.position += body.basis.inverse() * Vector3.DOWN * drop
		delta.y += drop
		var length := clampf(delta.length(), absf(a - b) + .0001, a + b - .0001)
		var roll := atan2(delta.x, -delta.y)
		delta.y = -Vector2(delta.x, delta.y).length()
		var aim := atan2(-delta.z, -delta.y)
		var bend := acos(clampf((a * a + length * length - b * b) / (2. * length * a), -1., 1.))
		var angle := aim + (-bend if fore else bend)
		var calf := atan2(-delta.z - a * sin(angle), -delta.y - a * cos(angle))
		var plane := Basis(Vector3.BACK, roll)
		thigh.basis = Basis(Vector3.RIGHT, -swivel) * body.basis.transposed() * plane * Basis(Vector3.RIGHT, angle - upper)
		shin.rotation.x = calf - lower - (angle - upper)
		thigh.set_instance_shader_parameter(&"leg_bend", Vector3(shin.position.y, shin.position.z, shin.rotation.x))
		foot.basis = Basis(Vector3.RIGHT, lower - calf) * plane.transposed() * orientation


func setup(model: String) -> bool:
	if not GAITS.has(model) or _barrel:
		return false
	var asset := load("res://assets/mount_%s.glb" % model) as PackedScene
	if not asset:
		return false
	var rig := asset.instantiate()
	add_child(rig)
	for item in rig.find_children("*", "MeshInstance3D", true, false):
		if item.layers:
			item.set_layer_mask_value(preload("res://bridge_lights.gd").ACTOR_LAYER, true)
		var mesh: Mesh = item.mesh
		for i in mesh.get_surface_count():
			var material := mesh.surface_get_material(i) as StandardMaterial3D
			if material and mesh.surface_get_format(i) & Mesh.ARRAY_FORMAT_COLOR:
				material.vertex_color_use_as_albedo = true
				if COATS.has(material.resource_name) and not material.emission_enabled:
					item.set_surface_override_material(i, _coat(material.resource_name))
	_barrel = rig.get_node("Barrel")
	_back = _barrel.position
	_saddle = _barrel.get_node("Saddle")
	_crest = _barrel.get_node("Crest")
	_poll = _crest.get_node("Poll")
	_rein_grip = REINS[model]
	match model:
		"stag":
			_bridle = _poll
		"groveback", "drake", "moonclaw":
			_bridle = _saddle
		_:
			_bridle = _crest
	_dock = _barrel.get_node("Dock")
	_switch = _dock.get_node("Switch")
	if model == "drake":
		_wings.assign([_barrel.get_node("WingL"), _barrel.get_node("WingR")])
	elif model == "groveback":
		for i in 6:
			_fronds.append(_barrel.get_node("Frond%d" % i))
		_sapling = _barrel.get_node("Sapling")
	elif model == "lynx":
		for suffix in ["", "L", "R"]:
			var dock := _barrel.get_node("Dock" + suffix)
			var sweep := dock.get_node("Switch" + suffix)
			_plumes.append_array([dock, sweep, sweep.get_node("Veil" + suffix)])
	elif model == "moonclaw":
		var arch := _switch.get_node("Arch")
		_tail.assign([_dock, _switch, arch, arch.get_node("Sickle")])
	elif model == "nightfin":
		for i in 6:
			var root := _barrel.get_node("Tendril%d" % i)
			var wave := root.get_node("Wave%d" % i)
			_tendrils.append_array([root, wave, wave.get_node("Tip%d" % i)])
	_clearance_parts.assign([_barrel, _crest, _poll, _dock, _switch])
	for parts in [_wings, _plumes, _tail, _tendrils, _fronds]:
		for part in parts:
			if part not in _clearance_parts:
				_clearance_parts.append(part)
	if _sapling:
		_clearance_parts.append(_sapling)
	_gait = GAITS[model]
	var spacing: float = _gait.spacing
	_strikes = PackedFloat64Array([0., spacing, 2. * spacing])
	for side in ["L", "R"]:
		_ears.append(_poll.get_node("Ear" + side))
		_legs.append(Leg.new(_barrel, side, false, _strikes[0 if side == "L" else 1]))
		_legs.append(Leg.new(_barrel, side, true, _strikes[1 if side == "L" else 2]))
	for leg in _legs:
		leg.limb_scale = _gait.limb
		if not leg.fore:
			leg.hock_reserve = _gait.get("hock_reserve", 0.)
	var patch := MeshInstance3D.new()
	var plane := PlaneMesh.new()
	plane.size = Vector2(1.78, 3.25)
	plane.subdivide_width = 7
	plane.subdivide_depth = 15
	patch.mesh = plane
	patch.position.y = .041
	patch.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	if _patch_shader == null:
		_patch_shader = Shader.new()
		_patch_shader.code = PATCH
	_shade.shader = _patch_shader
	patch.material_override = _shade
	add_child(patch)
	advance(0., Vector3.ZERO)
	return true


func append_footprint(visitors: Array[Rect2]) -> void:
	for part in _clearance_parts:
		var bounds := part.global_transform * part.get_aabb()
		visitors.append(Rect2(bounds.position.x, bounds.position.z, bounds.size.x, bounds.size.z))


var _arrival: ShaderMaterial
var _finishes := {}


var presence := 1.


func reveal(amount: float, rising := false) -> void:
	presence = amount
	_shade.set_shader_parameter(&"presence", amount)
	if amount >= 1.:
		for part in _finishes:
			part.material_override = _finishes[part]
		_finishes.clear()
		_arrival = null
		visible = true
		return
	visible = amount > 0.
	if not visible:
		return
	if not _arrival:
		_arrival = _veil()
		for part in find_children("*", "MeshInstance3D", true, false):
			if part.material_override != _shade:
				_finishes[part] = part.material_override
				part.material_override = _arrival
	if rising:
		_arrival.set_shader_parameter(&"rise", Vector2(global_position.y, 1. / maxf(.1, seat.origin.y)))
	_arrival.set_shader_parameter(&"departure", 1. - amount)


static func release_shader() -> Shader:
	if not _release_shader:
		_release_shader = Shader.new()
		_release_shader.code = RELEASE
	return _release_shader


static func _veil() -> ShaderMaterial:
	var veil := ShaderMaterial.new()
	veil.shader = release_shader()
	return veil


static func fade_duration(reduced: bool) -> float:
	return .12 if reduced else .24


func release(reduced: bool) -> void:
	var pose := global_transform
	top_level = true
	global_transform = pose
	var veil := _arrival if _arrival else _veil()
	for part in find_children("*", "MeshInstance3D", true, false):
		if part.material_override != _shade:
			part.material_override = veil
			part.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var duration := fade_duration(reduced)
	var fade := create_tween().set_parallel().set_trans(Tween.TRANS_QUAD).set_ease(Tween.EASE_OUT)
	fade.tween_method(func(value: float):
		veil.set_shader_parameter(&"departure", value)
		_shade.set_shader_parameter(&"presence", 1. - value)
	, 1. - presence, 1., duration)
	if not reduced:
		fade.tween_property(self, "global_position", pose.origin + .5 * duration * _departure_speed, duration)
	fade.chain().tween_callback(queue_free)


func hold_reins(bones: Skeleton3D) -> void:
	if not _bridle:
		return
	var frame := bones.global_transform.affine_inverse() * _bridle.global_transform
	for side in ["L", "R"]:
		var mirror := Vector3(-1. if side == "L" else 1., 1., 1.)
		var goal := frame * (_rein_grip * mirror)
		var pole := Vector3(.48, -.61, -.81) * mirror
		preload("res://field_volley.gd").reach(bones, side, goal, pole)


func settling() -> bool:
	return _moving or _braking >= 0.


func _turn_steps(turn: float, dt: float, grounded: bool) -> void:
	if not grounded or absf(turn * dt) > .35:
		if _pivot >= 0.:
			_recovering = .21
			_pivot = -1.
		return
	var moving := absf(turn) > .035
	if _pivot < 0.:
		if not moving:
			return
		_pair = turn > 0.
		_pivot = 0.
		for leg in _legs:
			leg.heading = _bearing
	if moving:
		_finish = 2
	if _pivot >= 1.:
		_pivot = 0.
		_pair = not _pair
		if _finish == 0:
			_pivot = -1.
			return
	if _pivot == 0.:
		_pivot_strength = 0.
		_lead = clampf(turn / 15., -.18, .18) if moving else 0.
		if not moving:
			_finish -= 1
	var facing := _bearing + turn * dt
	for leg in _legs:
		if (leg.rest.x * leg.rest.z > 0.) == _pair:
			var sweep := absf(angle_difference(leg.heading, facing + _lead * leg.pivot_lead_scale))
			_pivot_strength = maxf(_pivot_strength, minf(1., sweep / .4))
	_pivot = minf(1., _pivot + dt * 7.5)
	if _pivot > .999:
		_pivot = 1.


func _floor_at(point: Vector3) -> float:
	return ground.height(point) + ground.saddle_deck(point)


func _flight_offset(leap: Jump, dt: float) -> Vector3:
	if not ground or not leap or leap.flight <= 0. or leap.flight >= 1. or dt <= 0.:
		return Vector3.ZERO
	var at := global_position
	var velocity := (at - _previous_pose.origin) / dt
	velocity.y = 0.
	var floor_y := leap.flight_floor(at, velocity, dt, ground)
	var up := global_basis.transposed() * Vector3.UP
	var blend := leap.clearance_weight()
	return up * (floor_y - _floor_at(at)) + (up - Vector3.UP) * (leap.lift + _back.y) * blend


func turn_rate(rate: float) -> float:
	return lerpf(rate, 5., smoothstep(0., .13, _turn_recovery))


func _canter_strike(leg: Leg, cycle: float) -> float:
	var normal := leg.start * _spacing_scale
	var mirrored := normal + _strikes[1] * _spacing_scale * (1. if leg.leading else -1.)
	var target := mirrored if _mirror_lead else normal
	if _previous_lead == _mirror_lead:
		return target
	var prior := normal if _mirror_lead else mirrored
	var phase := cycle if cycle >= LEAD_DECISION else cycle + 1.
	var lift := maxf(LEAD_DECISION, prior + .29)
	var swing := clampf(inverse_lerp(lift, 1. + target, phase), 0., 1.)
	var arc := swing * (1. - swing)
	var transfer := smoothstep(0., 1., swing) + 6. * arc * arc * (1. - 2. * swing)
	return lerpf(prior, target, transfer)


func advance(dt: float, travel: Vector3, leap: Jump = null) -> void:
	if not _barrel:
		return
	var incline: RefCounted = ground.grade(global_position) if ground else null
	_shade.set_shader_parameter(&"shelf", incline.parameters() if incline else Vector4.ZERO)
	if incline:
		_shade.set_shader_parameter(&"deck", ground.sample(global_position))
	_time += dt
	if dt > 0.:
		_departure_speed = (global_basis * travel / dt).limit_length(9.)
	var distance := Vector2(travel.x, travel.z).length()
	var speed := distance / maxf(dt, .001)
	if leap:
		_turn_recovery = .49 * smoothstep(-.12, 0., (leap.flight - 1.) * leap.airtime)
	else:
		_turn_recovery = maxf(0., _turn_recovery - dt)
	_step_time = dt
	_gait_change = maxf(0., _gait_change - dt) if not leap and speed > .06 else 0.
	_recovering = maxf(0., _recovering - dt)
	if leap or distance > .95 or speed <= .06:
		_recovering = 0.
	elif _braking >= 0. or (_moving and _direction.dot(travel) < .5 * distance):
		_recovering = .21
	if not leap or leap.flight >= .3:
		_braced_jump = false
	elif speed <= .06 and (_moving or _braking >= 0. or _pivot >= 0.):
		_braced_jump = true
		for leg in _legs:
			leg.prepare_stop(true)
	var resuming := not leap and (_braking >= 0. or _pivot >= 0.) and _walk > .5 and speed > .06
	var landing := leap != null and leap.flight >= 1.
	if (leap and not landing) or speed > .06:
		_braking = -1.
	elif (_moving or (landing and _landing_speed > .06)) and _weight > .05:
		_braking = 0.
		if not landing and _stop_pitch < .02 and _stop_rate <= 0.:
			_stop_rate = 5.1 * _pace * maxf(_direction.z, 0.)
		for i in 2:
			var left := _legs[i]
			var right := _legs[i + 2]
			var left_first := left.contact.y > right.contact.y or (left.contact.y == right.contact.y and left.fore)
			left.prepare_stop(left_first)
			right.prepare_stop(not left_first)
			if landing or _walk > .5:
				var support := right if left_first else left
				support.stop_delay = Leg.SETTLE_STEP
				if landing and support.fore and not _moving:
					support.stop_from.y = 0.
					support.stop_toe = 0.
	if _braking >= 0.:
		_braking += dt
		if _braking > 2. * Leg.SETTLE_STEP:
			_weight = 0.
			_braking = -1.
	_moving = (not leap or landing) and speed > .06
	var level := Quaternion(global_basis.y.normalized(), Vector3.UP) * global_basis.z
	var facing := atan2(level.x, level.z)
	var turn := angle_difference(_bearing, facing) / maxf(dt, .001) if dt > 0. else 0.
	var reversing := not leap and _moving and _direction.dot(travel) < -.35 * distance
	var turning := _moving and _turn_recovery > 0. and absf(turn) > 2.5
	_redirecting = (.28 + .35 * _walk) if reversing else maxf(0., _redirecting - dt)
	if turning or (_moving and not leap and absf(turn) > 5.):
		_redirecting = maxf(.2, _redirecting)
	_bend = lerpf(_bend, clampf(-turn * .055, -.24, .24), 1. - exp(-dt * 5.))
	_air_offset = _flight_offset(leap, dt)
	var movement := global_position.distance_to(_previous_pose.origin)
	_grip = (not leap or leap.flight >= 1.) and speed > .06 and movement > .0001 and movement < .95 and absf(turn * dt) < clampf(12.01 * dt, .35, .61)
	var curve_limit := .5 + 3. * _walk
	_curvature = lerpf(_curvature, clampf(turn / maxf(speed, .5), -curve_limit, curve_limit) if _grip else 0., 1. - exp(-dt * 14.))
	_turn_steps(turn, dt, not leap and not _moving and _braking < 0. and movement < .01)
	if speed > .06:
		var target_walk := 1. - smoothstep(1.85, 2.95, speed)
		var reverse := smoothstep(.48, .95, -travel.z / distance)
		var backing := reverse if _weight < .01 else move_toward(_rein_back, reverse, dt * 3.5)
		if not leap and backing != _rein_back and _weight >= .01:
			_gait_change = .21
		_rein_back = backing
		if not leap and _weight >= .01 and absf(target_walk - _walk) > .01:
			_gait_change = .21
		_walk = target_walk if _weight < .01 else move_toward(_walk, target_walk, dt * 3.)
	if _grip and not leap and (_weight < .01 or resuming):
		if absf(travel.x) > .5 * distance:
			_redirecting = .28
		var lateral_start := smoothstep(0., .6, absf(travel.x) / distance)
		_cycle = lerpf(.09 * (1. - lateral_start), .18, _walk)
		_cycle = lerpf(_cycle, .31, _rein_back)
		if resuming and _walk == 1. and _rein_back == 0.:
			var left_hind := _legs[0].contact.y <= _legs[2].contact.y
			var left_fore := _legs[1].contact.y <= _legs[3].contact.y
			_cycle = (.375 if left_fore else .125) if left_hind else (.625 if left_fore else .875)
		for leg in _legs:
			leg.planted = true
			leg.first_stance = true
			leg.anchor = _previous_pose * leg.contact
			leg.heading = _bearing + leg.yaw
	_bearing = facing
	_previous_pose = global_transform
	var stride := lerpf(lerpf(2.28, 3.48, smoothstep(2., 6.2, speed)), 1.44, _walk)
	if distance > .00001:
		var heading := Vector3(travel.x, 0., travel.z) / distance
		_direction = _direction.lerp(heading, 1. - _weight * exp(-dt * 14.))
	var lateral := absf(_direction.x)
	var last_spacing := _spacing_scale
	_spacing_scale = 1. - .28 * lateral
	stride = lerpf(stride, lerpf(1.34, 1.94, smoothstep(1.5, 6.2, speed)), _rein_back)
	stride *= _gait.stride * (1. - (.35 + .17 * _walk) * lateral)
	var outside_arc := absf(_curvature * _legs[1].rest.x) * (1. - _walk) * maxf(0., _direction.z)
	stride /= 1. + minf(.14, outside_arc)
	if turning and _walk < .5:
		stride *= 1. - .14 * smoothstep(2.5, 5., absf(turn))
	if _walk > 0.:
		var stance := lerpf(.29, .61, _walk)
		var curve := absf(_curvature)
		stride = minf(stride, (.54 + .26 * _walk) / maxf(.1, curve * stance))
		if speed > .06 and _walk == 1.:
			var cycle_time := lerpf(.9, .49, smoothstep(.0, 1.25, curve))
			var creep := 1. - smoothstep(.75, 1.40, speed)
			stride = lerpf(stride, minf(stride, speed * cycle_time), creep)
	_landing_speed = speed
	_weight = lerpf(_weight, smoothstep(.06, .31, speed), 1. - exp(-dt * 18.))
	var progress := minf(distance, .95) / stride
	var previous := _cycle
	_cycle = fposmod(_cycle + progress, 1.)
	if leap and leap.flight >= 1. and (leap.flight - 1.) * leap.airtime < dt:
		_cycle = _strikes[2] * _spacing_scale
	if not leap or leap.flight < 0.:
		_mirror_landing = false
	elif leap.flight < .45 and _direction.z > .85 and _walk == 0. and absf(_bend) > .035:
		_mirror_landing = _legs[1].rest.x * _bend < 0.
	if leap and leap.blend >= .99:
		_mirror_lead = _mirror_landing
		_previous_lead = _mirror_lead
	elif _weight < .01 or _walk >= 1.:
		_mirror_lead = false
		_previous_lead = false
	elif previous < LEAD_DECISION and _cycle >= LEAD_DECISION:
		_previous_lead = _mirror_lead
		if (
			_grip and not leap and _walk == 0. and _direction.z > .85
			and _turn_recovery <= 0. and _redirecting <= 0. and absf(_curvature) > .09
		):
			_mirror_lead = _legs[1].rest.x * _curvature > 0.
	var beat := TAU * _cycle
	var air := leap.blend if leap else 0.
	var lift := leap.lift if leap else 0.
	var gait := _weight * (1. - air)
	var breath := .005 * sin(2.1 * _time) * (1. - gait)
	var bounce := gait * (1. - .42 * lateral) * (1. - .74 * _walk)
	bounce *= 1. - .72 * _rein_back
	var crest := lerpf(cos(beat + _gait.phase), -cos(2. * beat), _rein_back)
	var rise: float = bounce * (_gait.rise * crest - _gait.drop)
	var support: float = minf(5.25 * _gait.rise, .30) * bounce * (1. - crest)
	var response := lerpf(rider_lift, support, 1. - exp(-36. * dt))
	rider_lift = move_toward(rider_lift, response, 6. * dt)
	var brace := sin(PI * clampf(_braking / .31, 0., 1.)) * _pace
	var shift := sin(_pivot * PI) * _pivot_strength if _pivot >= 0. else 0.
	_barrel.position = _back + _air_offset + Vector3.UP * (breath + rise + lift - .053 * brace + .014 * shift)
	_barrel.rotation.x = .066 * sin(beat - 1.) * bounce + .055 * brace * _direction.z + (leap.pitch if leap else 0.)
	var lateral_accel := clampf(turn, -3., 3.) * travel.z / maxf(dt, .001)
	var target_bank := -.115 * atan(lateral_accel / 9.81) if distance < .95 and not leap else 0.
	_bank = lerpf(_bank, target_bank, 1. - exp(-dt * (14. if leap else 9.)))
	_barrel.rotation.z = _bank
	seat = _barrel.transform * _saddle.transform
	_pace = lerpf(_pace, smoothstep(1.5, 6.2, speed), 1. - exp(-dt * 6.))
	var flex: float = .36 * _gait.rise * sin(beat + _gait.phase - .48) * bounce
	var turn_lean := _bend * gait
	var lead := clampf(turn * .085, -.23, .23) if _pivot >= 0. else 0.
	_pivot_look = lerpf(_pivot_look, lead, 1. - exp(-dt * 18.))
	_pivot_neck = lerpf(_pivot_neck, _pivot_look, 1. - exp(-dt * 13.))
	_pivot_rider = lerpf(_pivot_rider, _pivot_neck, 1. - exp(-dt * 10.))
	_rider_lean = move_toward(_rider_lean, .124 * _pace * _direction.z, (.7 if leap else 1.4) * dt)
	if _stop_pitch > 0. or _stop_rate > 0.:
		var damping := 13.
		var decay := exp(-damping * dt)
		var step := (_stop_rate + damping * _stop_pitch) * dt
		_stop_pitch = (_stop_pitch + step) * decay
		_stop_rate = (_stop_rate - damping * step) * decay
		if _stop_pitch < .0001 and _stop_rate <= 0.:
			_stop_pitch = 0.
			_stop_rate = 0.
	var sideways := clampf(travel.x / maxf(dt, .001), -7., 7.)
	var shift_roll := 0.
	if leap or distance >= .95:
		_lateral_speed = sideways
	else:
		shift_roll = -.12 * atan(.34 * (sideways - _lateral_speed))
		_lateral_speed = lerpf(_lateral_speed, sideways, 1. - exp(-dt * 10.))
	_rider_roll = lerpf(_rider_roll, shift_roll, 1. - exp(-dt * 11.))
	rider_balance = Vector3(_rider_lean + _stop_pitch * (1. - air) - .74 * _barrel.rotation.x + flex, .32 * (_pivot_rider - turn_lean), _rider_roll - .22 * _bank)
	var audible := not leap and speed > .2 and distance <= .95
	var individual := _walk > 0. or _gait_change > 0. or _rein_back > 0.
	var paired := _rein_back >= 1. and _gait_change <= 0.
	for i in _legs.size():
		var leg := _legs[i]
		var raised := leg.contact.y > .0001
		leg.pose(_barrel.transform, _cycle, _weight, leap, stride, _direction, self, incline)
		if leap and leap.flight >= .85 and leg.contact.y <= .0001:
			if not (leap.fore_landed if leg.fore else leap.hind_landed):
				if leg.fore:
					leap.fore_landed = true
				else:
					leap.hind_landed = true
				var sole := Vector3(0., -leg.rest.y, leg.SOLE_FORWARD)
				leap.hoof_landed.emit(leg.fore, leg.foot.to_global(sole))
		if audible and individual and raised and leg.contact.y <= .0001 and (not paired or leg.fore):
			hoof_position = leg.contact
			hoofbeat.emit(paired)
		_shade.set_shader_parameter(HOOVES[i], leg.contact)
	_crest.rotation.y = .67 * _pivot_neck - .78 * turn_lean
	_crest.rotation.x = .015 * sin(_time * 1.9) + .09 * sin(beat - .86) * gait + (leap.neck_pitch if leap else 0.)
	_poll.rotation.x = -.026 * sin(_time * 1.9) - .045 * sin(beat - 1.66) * gait + (leap.head_pitch if leap else 0.)
	_glance = lerpf(_glance, glance, 1. - exp(-dt * 5.))
	_poll.rotation.y = _glance + .48 * _pivot_look - .48 * turn_lean + .061 * sin(_time * 1.04) * (1. - _weight)
	_ears[0].rotation.z = .26 * pow(maxf(.0, sin(_time * 2.82)), 12.)
	_ears[1].rotation.z = -.35 * pow(maxf(.0, sin(_time * 1.71)), 16.)
	if _wings or _plumes or _tail or _tendrils:
		var tail_response := 1. - exp(-dt * 16.)
		var middle := lerpf(_tail_bend.y, .5 * (_tail_bend.x + _bend), tail_response)
		var tip := lerpf(_tail_bend.z, .5 * (_tail_bend.y + middle), tail_response)
		_tail_bend = Vector3(_bend, middle, tip)
	if _wings:
		var flight := leap.flight if leap else -1.
		var spread := smoothstep(-.17, .42, flight) * (1. - smoothstep(.63, 1.31, flight))
		var stroke := .31 * sin((flight + .17) * TAU) * spread
		for i in 2:
			var side := -1. if i == 0 else 1.
			var feather := .018 * sin(2.1 * _time) + .037 * sin(beat - .65) * gait
			var bank := _bend * side * (.32 - spread * .14)
			_wings[i].rotation = Vector3(.18 * spread + stroke + feather + bank, -side * (1.05 * spread + .08 * gait), 0.)
		_dock.rotation = Vector3(.09 * _weight, _bend * .65 + .085 * sin(_time * 1.6), 0.)
		_switch.rotation = Vector3(.065 * sin(beat - .8) * gait, _tail_bend.y * .53 + .14 * sin(_time * 1.6 - .9), 0.)
	elif _plumes:
		for i in _plumes.size():
			var joint := i % 3
			var phase := _time * 2.04 - joint * .85 - floori(i / 3.) * 1.5
			var lift_tail := .055 * sin(phase) + .035 * air + .042 * sin(beat - joint * .76) * gait
			if i < 3:
				var fall := smoothstep(.12, .68, leap.flight - joint * .06) * air if leap else 0.
				lift_tail -= .25 * (1. + fall) * pow(.45, joint)
			_plumes[i].rotation = Vector3(lift_tail, .092 * cos(phase) + _tail_bend[joint] * .4, 0.)
	elif _tail:
		_tail[0].rotation = Vector3(-.09 * _weight - .05 * air, _bend * .6, .072 * sin(_time * 2.1))
		_tail[1].rotation = Vector3(-.054 * air + .034 * sin(beat) * gait, _tail_bend.y * .3, .04 * sin(_time * 2.1 - .8))
		_tail[2].rotation.x = -.067 * air
		_tail[3].rotation.x = .09 * sin(_time * 2.3)
	else:
		_dock.rotation.x = .32 * _weight + .1 * sin(beat) * gait
		_switch.rotation.y = lerpf(_switch.rotation.y, .82 * _dock.rotation.y, 1. - exp(-dt * 7.))
		_dock.rotation.y = .63 * turn_lean
		_dock.rotation.z = .18 * sin(_time * 2.1)
		_switch.rotation.x = .24 * _weight + .13 * sin(beat - .89) * gait
		_switch.rotation.z = .23 * sin(_time * 2.1 - 1.)
	if _sapling:
		_sapling.rotation = Vector3(.018 * sin(_time * 1.55) - .025 * air, 0., _bend * .14)
		for i in _fronds.size():
			var sway := _time * 2.18 - i * 1.24
			var nod := .04 * sin(sway) + .045 * sin(beat - .62 * i) * gait + .062 * air
			_fronds[i].rotation = Vector3(nod, 0., .048 * cos(sway) + _bend * .26)
	for i in _tendrils.size():
		var joint := i % 3
		var wave := _time * 2.4 - joint * .95 - floori(i / 3.) * 1.24
		var trail := sin(beat - joint * .84) * gait
		var curl := .066 * sin(wave) + .04 * trail + .075 * air
		_tendrils[i].rotation = Vector3(curl, .077 * cos(wave) + _tail_bend[joint] * .42, 0.)
	_shade.set_shader_parameter(&"lift", lift + (global_basis * _air_offset).y)
	if audible and not individual:
		for i in _strikes.size():
			var before := previous - _strikes[i] * last_spacing
			var change := progress + _strikes[i] * (last_spacing - _spacing_scale)
			if fposmod(before, 1.) + change >= 1.:
				var foot := 0 if i == 0 else 3 if i == 2 else 2
				var mirrored := _previous_lead if _cycle >= LEAD_DECISION else _mirror_lead
				hoof_position = _legs[foot ^ 2 if mirrored else foot].contact
				hoofbeat.emit(i == 1)
