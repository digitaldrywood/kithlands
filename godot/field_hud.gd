extends CanvasLayer
const FIT_LIMIT := 192
const Frames := preload("res://field_panels.gd")

signal ordered(id: String)
signal select_member(index: int)
signal trade_lead(hero_id: String)
signal formation
signal cycle_light
signal cycle_zoom
signal photo_requested
signal bag
signal craft(trade: String, focus)
signal storage_requested(category: int)
signal view_find(id: String)
signal recruit
signal roster
signal review_recruit(id: String)
signal review_contract(id: String)
signal party_help
signal journal
signal inspect_recipe(id: String)
signal show_map
signal locate_choice(id: String)
signal manual
signal powers
signal talents
signal cycle_target
signal target_attacker(id: String)
signal select_caster(id: String)

const GUIDE := preload("res://power_guide.gd")
const RARITY := {
	"common": "ede2cf",
	"uncommon": "7edf9b",
	"rare": "77beff",
	"epic": "cb9cff",
	"legendary": "ffad55",
	"artifact": "ffdc67"
}
const COMPASS_ICON := preload("res://icons/compass.svg")
const RELICS := preload("res://field_relics.gd")
const ART := {
	"belfry": preload("res://items/belfry.svg"),
	"beacon": preload("res://items/beacon.svg"),
	"coffer": preload("res://items/coffer.svg"),
	"blade": preload("res://items/blade.svg"),
	"staff": preload("res://items/staff.svg"),
	"timber": preload("res://items/timber.svg"),
	"armor": preload("res://items/armor.svg"),
	"robe": preload("res://items/robe.svg"),
	"potion": preload("res://items/potion.svg"),
	"water": preload("res://items/water.svg"),
	"moonrush": preload("res://items/moonrush.svg"),
	"charm": preload("res://items/charm.svg"),
	"keepsake_alden": RELICS.KEEPSAKES.keepsake_alden,
	"keepsake_rook": RELICS.KEEPSAKES.keepsake_rook,
	"keepsake_mira": RELICS.KEEPSAKES.keepsake_mira,
	"keepsake_brin": RELICS.KEEPSAKES.keepsake_brin,
	"keepsake_kest": RELICS.KEEPSAKES.keepsake_kest,
	"keepsake_fenn": RELICS.KEEPSAKES.keepsake_fenn,
	"keepsake_vara": RELICS.KEEPSAKES.keepsake_vara,
	"keepsake_oren": RELICS.KEEPSAKES.keepsake_oren,
	"keepsake_sol": RELICS.KEEPSAKES.keepsake_sol,
	"ore": preload("res://items/ore.svg"),
	"gem": preload("res://items/gem.svg"),
	"breakwater": preload("res://items/breakwater.svg"),
	"sunken_star": preload("res://items/sunken_star.svg"),
	"pearl_return": preload("res://items/pearl_return.svg"),
	"food": preload("res://items/food.svg"),
	"fish": preload("res://items/fish.svg"),
	"herb": preload("res://items/herb.svg"),
	"crop": preload("res://items/crop.svg"),
	"bag": preload("res://icons/bag.svg"),
}
const ICONS := {
	"oath": preload("res://icons/oath.svg"),
	"song": preload("res://icons/song.svg"),
	"anchor": preload("res://icons/anchor.svg"),
	"rally": preload("res://icons/rally.svg"),
	"caldera": preload("res://icons/caldera.svg"),
	"moonwell": preload("res://icons/moonwell.svg"),
	"bedrock": preload("res://icons/bedrock.svg"),
	"gale": preload("res://icons/gale.svg"),
	"tide": preload("res://icons/tide.svg"),
	"rime": preload("res://icons/rime.svg"),
	"roots": preload("res://icons/roots.svg"),
	"quake": preload("res://icons/quake.svg"),
	"ward": preload("res://icons/ward.svg"),
	"chain": preload("res://icons/chain.svg"),
	"barrier": preload("res://icons/barrier.svg"),
	"frost": preload("res://icons/frost.svg"),
	"bloom": preload("res://icons/bloom.svg"),
	"leech": preload("res://icons/leech.svg"),
	"slash": preload("res://icons/slash.svg"),
	"guard": preload("res://icons/guard.svg"),
	"spark": preload("res://icons/spark.svg"),
	"mend": preload("res://icons/mend.svg"),
	"interrupt": preload("res://icons/interrupt.svg"),
	"rush": preload("res://icons/rush.svg"),
	"potion": preload("res://icons/potion.svg"),
	"retreat": preload("res://icons/retreat.svg"),
	"bag": ART.bag
}
const GOLD := Color("ffd486")
const LIGHT := Color("fff2cc")
const BRASS := Color("a77843")
const INK := Color("0c1018f2")
const DARK := Color("07090e")
const ACCENTS := [Color("78caff"), Color("ffaf73"), Color("89ebba")]
const CRESTS := [
	preload("res://icons/vanguard.svg"),
	preload("res://icons/ember.svg"),
	preload("res://icons/sage.svg")
]
const PARTY_FRAME := preload("res://party_frame.gd")
const BAR := preload("res://field_action_bar.gd")
const FOCUS := preload("res://battle_focus.gd")
const CAMEO := preload("res://cameo.gd")
const PORTRAITS := {
	"alden": preload("res://portraits/alden.png"),
	"rook": preload("res://portraits/rook.png"),
	"mira": preload("res://portraits/mira.png"),
	"brin": preload("res://portraits/brin.png"),
	"kest": preload("res://portraits/kest.png"),
	"fenn": preload("res://portraits/fenn.png"),
	"vara": preload("res://portraits/vara.png"),
	"oren": preload("res://portraits/oren.png"),
	"sol": preload("res://portraits/sol.png"),
}
const SCROLL := preload("res://icons/scroll.svg")
var compass: Control
var sheet := Control.new()
# Draw the action rail and timed notices above the retained party and quest
# panels. Node2D inherits the sheet transform without capturing touch input.
var rail := Node2D.new()
var _rail_layout := []
var _purse_display := []
var _slot_display := []
var slots: Array[Node2D] = []
var purse := Node2D.new()
var overlay := Node2D.new()
var canvas: CanvasItem = sheet
var panels := preload("res://field_panels.gd").new()
var hotkeys: Array[Button] = []
var bar_start := 0.0
var bar_offset := 0.0
var touch_width := 0.
var prompt_scale := 1.
var prompt_height := 0.
var members: Array[PARTY_FRAME] = []
var nearby: Array[Button] = []
var more_actions := Button.new()
var expanded_actions := ""
var loot_button: Button
var target := Button.new()
var caster_button := Button.new()
var pressed_caster := ""
var pursue := preload("res://field_hint_button.gd").new()
var zoom_started := 0
var zoom := preload("res://field_hint_button.gd").new()
var light := preload("res://field_hint_button.gd").new()
var talent_button := preload("res://field_hint_button.gd").new()
var training_points := 0
var training_hint := ""
var power_button := preload("res://field_hint_button.gd").new()
var inspecting := false
var hold_serial := 0
var held_skill := -1
var lineage_press := ""
var maneuver_press := ""
var gains: Array[int] = []
var glow := 0.0
var march := preload("res://field_hint_button.gd").new()
var pack := preload("res://field_hint_button.gd").new()
var journal_button := Button.new()
var recipe_button := preload("res://field_hint_button.gd").new()
# Bottom edge in sheet units of the last guide actually drawn. Reticles
# and floating numbers reserve the same room as the retained HUD.
var guide_bottom := 0.
var guide_faces: Array[Rect2] = []
var guide_offset := 0.
var guide_view := Vector3.INF
var guide_tucked := false
var heritage_focus := false
var separate_tutorial := false
var fold := preload("res://field_hint_button.gd").new()
var party_tip := Button.new()
var tip_leader := -1
var party_tip_left := 14.0
var collapsed := false
var tracked: Dictionary = {}
var route := preload("res://quest_route.gd").new()
var steps := preload("res://first_steps.gd").new()
var touch := DisplayServer.is_touchscreen_available() or OS.has_feature("mobile")
var joystick := Control.new()
var stick := Vector2.ZERO
var finger := -1
var _pending_drag := Vector2.ZERO
var _stick_sent := false
var info: Dictionary = {}
var foe: Dictionary = {}
var cleared_circle := false
var scout: Dictionary = {}
var reticle := preload("res://field_reticle.gd").new()
var skills: Array = []:
	set(value):
		skills = value
		_check_lineage()
var danger := 0
var high_contrast := false
var action_keys := "1234567890"
var incoming_hero := "":
	set(value):
		incoming_hero = value
		if value:
			_check_lineage()
var gather_focus := preload("res://site_prompt.gd").GatherFocus.new()
var options: Array = []
var preferred_tip_x := INF
var hovered := -1:
	set(value):
		if value != hovered:
			preferred_tip_x = INF
		hovered = value
var age := 0.0
var frame_age: Callable
const Finds := preload("res://field_finds.gd")
var finds := Finds.new()
var find_button := Button.new()
var find_id := ""
var pressed_find := ""
var handoff_notice := false
var rescue_left := 0.
var fallen_name := ""
var rescue_name := ""
var rescue_art: Texture2D
var reward_art: Texture2D
var reward_title := ""
var reward_detail := ""
var reward_color := GOLD
var reward_duration := 2.8
var reward_left := 0.0
const RECEIPT_SECONDS := 4.5
const RECEIPT_ROWS := 4
var receipt_lines := PackedStringArray()
var receipt_covered := false
var supply_label := ""
var gold_gain := 0
var gold_left := 0.0
var sites: Dictionary = {}
var touch_tip_left := 0.0
var attackers := {}
var distant_attackers := {}
var inspected_slot := -1
var inspection_left := 0.
var _portrait_hover := -1
var shift_click := false
var preview_mend := false
var _portrait_delay := 0.
var overlay_areas: Array[Rect2] = []
var skill_obstacles: Array[Rect2] = []
var warning_obstacles: Array[Rect2] = []
var warning_source := ""
var warning_view := Vector2.ZERO
var toast := ""
var approach_id := ""
var arrival_id := ""
var objective_pointer := Rect2()
var toast_left := 0.0
var bag_open := false
var _labels := {}
var font: Font:
	set(value):
		if font == value:
			return
		if font:
			font.changed.disconnect(_clear_labels)
		font = value
		_clear_labels()
		if font:
			font.changed.connect(_clear_labels)
var cameos := CAMEO.new()


static func class_icon(id: String) -> Texture2D:
	var key: String = {"cleave": "slash", "spring": "mend", "flame": "spark"}.get(id, id)
	return ICONS.get(key, COMPASS_ICON)


static func portrait(id: String, fallback: Texture2D = null) -> Texture2D:
	return CAMEO.gallery.get(CAMEO.current.get(id, ""), PORTRAITS.get(id, fallback))


func _init() -> void:
	for i in 10:
		slots.append(Node2D.new())
		_slot_display.append([])


func _input(event: InputEvent) -> void:
	if event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_LEFT:
		shift_click = event.pressed and event.shift_pressed


func _ready() -> void:
	add_child(cameos)
	cameos.party_portrait_ready.connect(_redraw)
	add_child(reticle)
	add_child(sheet)
	sheet.mouse_filter = Control.MOUSE_FILTER_IGNORE
	font = sheet.get_theme_default_font()
	sheet.draw.connect(_paint)
	# Retain unchanged commands between snapshots. Child order keeps the
	# owner badges above the rail and below tooltips, even on touch.
	sheet.add_child(rail)
	rail.draw.connect(_paint_bar.bind(rail, BAR.rail))
	for i in slots.size():
		sheet.add_child(slots[i])
		slots[i].draw.connect(_paint_bar.bind(slots[i], BAR.slot.bind(i)))
	sheet.add_child(purse)
	purse.draw.connect(_paint_bar.bind(purse, BAR.pack))
	sheet.add_child(overlay)
	overlay.draw.connect(_paint_overlay)
	for i in slots.size():
		var b := Button.new()
		hotkeys.append(b)
		_button(b, _activate.bind(i))
		b.gui_input.connect(_hover_skill.bind(i))
		b.button_down.connect(_hold.bind(i))
		b.button_up.connect(_release_skill.bind(i))
		b.mouse_exited.connect(_leave_skill.bind(i))
	for i in 3:
		var b := PARTY_FRAME.new()
		members.append(b)
		_button(b, b.handoff.bind(self, i))
		b.button_down.connect(b.begin.bind(self, i))
		_button(b.intercept, b.select_attacker.bind(self, i))
		b.intercept.button_down.connect(b.begin_intercept.bind(self, i))
		_button(b.mend, b.request_mend.bind(self, i))
		b.mend.button_down.connect(b.begin_mend.bind(self, i))
	_button(target, cycle_target.emit)
	_button(caster_button, _select_caster)
	caster_button.button_down.connect(func(): pressed_caster = FOCUS.selectable_cast(self).get("id", ""))
	_button(pursue, pursue_target)
	_button(light, cycle_light.emit)
	zoom.button_down.connect(func(): zoom_started = Time.get_ticks_msec())
	_button(zoom, func():
		if Time.get_ticks_msec() - zoom_started >= 550:
			photo_requested.emit()
		else:
			cycle_zoom.emit()
	)
	zoom.visible = touch
	_button(power_button, powers.emit)
	_button(talent_button, talents.emit)
	_button(march, _party_shortcut)
	_button(pack, _activate.bind(hotkeys.size()))
	pack.gui_input.connect(_hover_skill.bind(hotkeys.size()))
	pack.button_down.connect(_hold.bind(hotkeys.size()))
	pack.button_up.connect(_release_skill.bind(hotkeys.size()))
	pack.mouse_exited.connect(_leave_skill.bind(hotkeys.size()))
	_button(find_button, _open_find)
	find_button.button_down.connect(func(): pressed_find = find_id)
	_button(journal_button, journal.emit)
	_button(recipe_button, func():
		if info.get("recipe_plan"):
			inspect_recipe.emit(info.recipe_plan.id)
	)
	_button(route, route.follow.bind(self))
	_button(fold, _fold)
	_button(more_actions, _toggle_actions)
	_button(party_tip, party_help.emit)
	party_tip.accessibility_name = "Open party orders to let allies use class skills automatically"
	sheet.add_child(steps)
	steps.select_member.connect(select_member.emit)
	steps.preview_recruit.connect(review_recruit.emit)
	steps.preview_quest.connect(route.preview_quest.emit)
	steps.manual.connect(
		func():
			if steps.recruit_id:
				review_recruit.emit(steps.recruit_id)
				ordered.emit("guide:recruit:" + steps.recruit_id)
			elif steps.recruiting:
				recruit.emit()
			elif steps.advanced:
				journal.emit()
			else:
				manual.emit()
	)
	steps.dismiss.connect(
		func():
			if steps.recruit_id:
				ordered.emit("guide:recruit:" + steps.recruit_id)
			else:
				ordered.emit("guide:companions" if steps.recruiting else "guide:seen")
				if steps.quest_solo:
					journal.emit()
	)
	sheet.add_child(joystick)
	joystick.visible = false
	joystick.gui_input.connect(_move_stick)
	joystick.visibility_changed.connect(_release_stick)
	get_window().focus_exited.connect(_release_stick)
	get_viewport().size_changed.connect(_resize)
	_resize()


static func screen_width(window: Window) -> float:
	if OS.has_feature("web"):
		return float(JavaScriptBridge.get_interface("window").innerWidth)
	if OS.has_feature("android"):
		return window.size.x / maxf(1., DisplayServer.screen_get_dpi() / 160.)
	return window.size.x


func _resize() -> void:
	touch_width = screen_width(get_window())
	_layout()


func _button(b: Button, callback: Callable) -> void:
	sheet.add_child(b)
	b.visible = false
	b.focus_mode = Control.FOCUS_NONE
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	var empty := StyleBoxEmpty.new()
	for state in ["normal", "hover", "pressed", "disabled", "focus"]:
		b.add_theme_stylebox_override(state, empty)
	b.pressed.connect(callback)
	b.mouse_entered.connect(_redraw)
	b.mouse_exited.connect(_redraw)


func _select_caster() -> void:
	if pressed_caster and pressed_caster == FOCUS.selectable_cast(self).get("id", ""):
		select_caster.emit(pressed_caster)
	pressed_caster = ""


func _fold() -> void:
	collapsed = not collapsed
	_layout()


func movement_stick(enabled: bool, superseded := false) -> Vector2:
	if superseded and finger == -1:
		_pending_drag = Vector2.ZERO
	if not enabled and (finger != -1 or stick != Vector2.ZERO or _pending_drag != Vector2.ZERO):
		_release_stick()
	return stick if stick != Vector2.ZERO else _pending_drag


func stick_sent() -> void:
	_pending_drag = Vector2.ZERO
	_stick_sent = finger != -1 and stick != Vector2.ZERO


func _release_stick() -> void:
	_pending_drag = Vector2.ZERO
	_stick_sent = false
	stick = Vector2.ZERO
	finger = -1
	_redraw()


func _move_stick(event: InputEvent) -> void:
	if event is InputEventScreenTouch:
		if event.pressed and finger == -1:
			finger = event.index
			_pending_drag = Vector2.ZERO
			_stick_sent = false
		if event.index != finger:
			return
		if not event.pressed and OS.has_feature("web") and _pending_drag != Vector2.ZERO:
			var browser = JavaScriptBridge.get_interface("window")
			if browser.kithlandsTouchCanceled and browser.kithlandsTouchCanceled(finger):
				_release_stick()
				return
		if event.canceled:
			_release_stick()
			return
		if not event.pressed:
			finger = -1
			stick = Vector2.ZERO
			_redraw()
			return
	elif event is InputEventScreenDrag:
		if event.index != finger:
			return
	elif event.device == InputEvent.DEVICE_ID_EMULATION:
		return
	elif finger == -1 and event is InputEventMouseButton:
		if not event.pressed:
			_release_stick()
			return
	elif finger == -1 and event is InputEventMouseMotion:
		if not event.button_mask & MOUSE_BUTTON_MASK_LEFT:
			return
	else:
		return
	var offset: Vector2 = event.position - joystick.size * 0.5
	stick = offset.limit_length(46.0) / 46.0 if offset.length() > 9 else Vector2.ZERO
	if event is InputEventScreenDrag:
		if stick == Vector2.ZERO:
			_stick_sent = false
		if not _stick_sent:
			_pending_drag = stick
	_redraw()


func _hover_skill(event: InputEvent, i: int) -> void:
	# Closing a map or bag can uncover a button beneath a stationary
	# cursor. Keep the reward receipt visible until the player moves.
	if touch or hovered == i or not event is InputEventMouseMotion:
		return
	if event.relative != Vector2.ZERO:
		_preview(i)


func _leave_skill(i: int) -> void:
	if not touch and hovered == i:
		hovered = -1
		_redraw()


func _lineage_id() -> String:
	if incoming_hero:
		for hero in info.get("roster", []):
			if hero.id == incoming_hero:
				return hero.get("lineage_id", "")
		return ""
	return skills[8].id if skills.size() > 8 else ""


func _check_lineage() -> void:
	if held_skill == 9 or hovered == 9:
		if incoming_hero or skills.size() <= 9 or skills[9].id != maneuver_press:
			if held_skill == 9:
				_release_skill(9)
				inspecting = true
			if hovered == 9:
				hovered = -1
				touch_tip_left = 0.
				_redraw()
	if (held_skill != 8 and hovered != 8) or _lineage_id() == lineage_press:
		return
	if held_skill == 8:
		_release_skill(8)
		inspecting = true
	if hovered == 8:
		hovered = -1
		touch_tip_left = 0.
		_redraw()


func _preview(i: int) -> void:
	if i == 9:
		if incoming_hero or skills.size() <= 9:
			return
		maneuver_press = skills[9].id
	if i == 8:
		lineage_press = _lineage_id()
		if skills.size() <= 8 or skills[8].id != lineage_press:
			return
	hovered = i
	touch_tip_left = 2.7 if touch else 0.0
	_redraw()


func _hold(i: int) -> void:
	inspecting = false
	if i == 9 and skills.size() > 9:
		maneuver_press = skills[9].id
	if i == 8:
		lineage_press = _lineage_id()
	held_skill = i
	if touch:
		hovered = -1
		touch_tip_left = 0.
		_redraw()
		hold_serial += 1
		var serial := hold_serial
		await get_tree().create_timer(0.45).timeout
		var button: Button = pack if i == hotkeys.size() else hotkeys[i]
		if serial == hold_serial and button.is_pressed():
			_preview(i)
			inspecting = true


func _release_skill(i: int) -> void:
	if held_skill == i:
		held_skill = -1
		hold_serial += 1


func _advance_skill_tip(delta: float) -> void:
	if (bag_open or receipt_covered or not visible) and (hovered >= 0 or held_skill >= 0):
		hovered = -1
		held_skill = -1
		hold_serial += 1
		touch_tip_left = 0.
		inspecting = true
		_redraw()
		return
	if touch_tip_left <= 0. or (hovered >= 0 and hovered == held_skill):
		return
	touch_tip_left = maxf(0., touch_tip_left - delta)
	if touch_tip_left == 0.:
		hovered = -1
		_redraw()


func _activate(i: int) -> void:
	if inspecting:
		return
	if i == hotkeys.size():
		bag.emit()
		return
	use_slot(i, true)


func use_slot(i: int, check_lock := false) -> void:
	if i < 0 or i >= skills.size():
		return
	if i == 9 and incoming_hero:
		return
	if i == 8 and incoming_hero:
		var lineage := _lineage_id()
		if lineage:
			ordered.emit(lineage)
		return
	var skill: Dictionary = skills[i]
	if check_lock and skill.locked:
		notify(_requirement(skill))
	else:
		if skill.get("approach") and skill.reason == info.get("message"):
			notify(skill.reason)
		ordered.emit(skill.id)


func cancel_approach() -> void:
	arrival_id = ""
	if approach_id:
		approach_id = ""
		toast = ""
		toast_left = 0.
		_redraw()


func primary_action() -> Dictionary:
	if not options or (approach_id and toast_left > 0.):
		return {}
	return options[0]


func interaction_marker() -> String:
	if touch or info.get("combat") or options.size() < 2:
		return ""
	var id: String = primary_action().get("id", "")
	if id not in sites or sites[id].get("resource"):
		return ""
	for i in range(1, options.size()):
		if options[i].id in sites:
			return id
	return ""


func _offer_help(data: Dictionary) -> void:
	if options or data.get("combat") or data.get("gathering") or data.get("remaining", 0.) > 0.:
		return
	var closest := 8.0
	var action := {}
	for member in data.party:
		var state: String = member.get("aid", {}).get("state", "")
		if state == "help":
			options.append({"id": "help-up:" + member.hero_id, "label": "Help " + member.name + " up", "preview": member.aid.detail})
			return
		if state == "walk":
			var leader: Dictionary = data.party[int(data.leader)]
			var distance := Vector2(leader.x, leader.z).distance_to(Vector2(member.x, member.z))
			if distance <= closest:
				closest = distance
				action = {"id": "help-up:" + member.hero_id, "label": "Help " + member.name + " up", "preview": "Walk %.0f m to ally" % distance}
	if action:
		options.append(action)


func interact_first() -> void:
	var action := primary_action()
	if action:
		interact_option(action)


func _party_shortcut() -> void:
	if info.party.size() == 1:
		roster.emit()
	else:
		formation.emit()


func interact_option(option: Dictionary) -> void:
	cancel_approach()
	gather_focus.select(option)
	var id: String = option.id
	if option.get("trade_helper"):
		trade_lead.emit(option.trade_helper.hero)
	elif option.get("missing_trade"):
		review_gathering(option.id, option.missing_trade, info)
	elif id in ["@mail", "@vault"]:
		storage_requested.emit(2 if id == "@mail" else 3)
	elif id.begins_with("examine:") or id.begins_with("story:project:") or id.begins_with("help-up:"):
		ordered.emit(id)
	elif id.begins_with("@contract:"):
		review_contract.emit(id.trim_prefix("@contract:"))
	elif id == "@roster":
		recruit.emit()
	else:
		ordered.emit("use:" + id.trim_prefix("@resume:"))


func review_gathering(id: String, trade: String, data: Dictionary) -> void:
	gather_focus.study(id, trade, data.party[int(data.leader)])
	craft.emit(trade, gather_focus)


func _interact(i: int) -> void:
	# A moving party can change the nearest site during a press.
	var pressed_id: String = nearby[i].get_meta("pressed_id", "")
	for option in options:
		if option.id == pressed_id:
			interact_option(option)
			break


func _requirement(s: Dictionary) -> String:
	if s.owner >= info.party.size() and s.get("role", ""):
		if s.get("solo_locked"):
			return s.reason
		if s.get("reason", ""):
			return s.reason + ("   ·   Roster" if touch else "   ·   R   Roster")
	if s.get("reason", ""):
		return s.reason
	if s.locked:
		return "Unavailable"
	return "Ready"


func approach_site(site: Dictionary) -> void:
	var talk: bool = site.kind == "npc" or site.get("prop") == "npc"
	notify(("Move closer to talk to " if talk else "Move closer to ") + str(site.name))
	approach_id = site.id
	toast_left = 6.


func _check_approach(data: Dictionary) -> void:
	if not approach_id and not arrival_id:
		return
	var cancel: bool = data.get("combat") or data.get("world") or data.get("council") or data.get("gathering")
	var target := approach_id if approach_id else arrival_id
	var nearby: bool = not cancel and data.nearby and data.nearby.any(func(option): return option.id == target)
	if arrival_id:
		if not nearby:
			arrival_id = ""
		return
	if cancel or toast_left <= 0. or nearby:
		var arrived := nearby and toast_left > 0.
		cancel_approach()
		if arrived:
			arrival_id = target


func approach_hint() -> String:
	if not approach_id or not sites.has(approach_id) or not info.get("party"):
		return ""
	var site: Dictionary = sites[approach_id]
	var leader: Dictionary = info.party[int(info.leader)]
	var target := preload("res://field_journal.gd").site_point(info, approach_id, Vector2(site.x, site.z))
	var offset := target - Vector2(leader.x, leader.z)
	return route.bearing(offset) + ("  ·  Then tap again" if touch else "  ·  Then press F  ·  Esc to cancel")


func _prioritize_arrival() -> void:
	if not arrival_id or gather_focus.site_id:
		return
	for i in options.size():
		if options[i].id == arrival_id:
			options.push_front(options.pop_at(i))
			return


func notify(message: String) -> void:
	approach_id = ""
	arrival_id = ""
	toast = message
	toast_left = clampf(message.length() * .055, 3.4, 9.)
	_redraw()


func _notice(art: Texture2D, title: String, detail: String, color := GOLD) -> void:
	find_id = ""
	receipt_lines.clear()
	handoff_notice = false
	reward_art = art
	reward_title = title
	reward_detail = detail
	reward_color = color
	reward_duration = 2.8
	reward_left = reward_duration


func review_loot() -> void:
	if finds.last_loot.is_empty():
		return
	if reward_left > 0. and not receipt_lines.is_empty() and not finds.last_gear:
		reward_left = reward_duration
	else:
		reward_left = 0.
		_show_loot(finds.receipt(info), finds.last_piece(info))
		reward_title = "Last loot"
	_redraw()


func _receipt_start() -> int:
	return floori((reward_duration - reward_left) / RECEIPT_SECONDS) * RECEIPT_ROWS


func _show_loot(entries: Array, feature: Dictionary, lesson: Array = []) -> void:
	var elapsed := 0.
	if reward_left > 0. and not receipt_lines.is_empty():
		receipt_lines = receipt_lines.slice(_receipt_start())
		if receipt_lines.size() >= RECEIPT_ROWS:
			elapsed = fmod(reward_duration - reward_left, RECEIPT_SECONDS)
	else:
		_notice(ART.coffer, "Loot collected", "")
	if feature:
		find_id = feature.id
		find_button.accessibility_name = "View " + feature.name
		reward_art = RELICS.gear_icon(feature, ART.get(feature.icon, ART.bag))
		reward_color = Color(RARITY.get(feature.rarity, "f4d18c"))
	if lesson:
		entries = lesson + Array(receipt_lines) + entries
		receipt_lines.clear()
		elapsed = 0.
	var width := _reward_rect().size.x - 74
	for entry in entries:
		var remaining := str(entry).strip_edges()
		while not remaining.is_empty():
			var split := _lines(remaining, width, 14)
			receipt_lines.append(split[0])
			remaining = split[1]
	reward_duration = RECEIPT_SECONDS * ceilf(float(receipt_lines.size()) / RECEIPT_ROWS)
	reward_left = reward_duration - elapsed


func _completed_quest(data: Dictionary) -> Dictionary:
	var pending: Dictionary = {}
	for q in info.get("quests", []) if info.get("quests") else []:
		if not q.done:
			pending[q.id] = true
	for q in data.get("quests", []) if data.get("quests") else []:
		if q.done and pending.has(q.id):
			return q
	return {}


static func gained_level(previous: Dictionary, current: Dictionary) -> bool:
	if current.has("company_level"):
		return previous.has("company_level") and current.level > previous.level
	return current.level > previous.get("company_level", previous.level)


func _check_rescue(data: Dictionary) -> void:
	if info.is_empty() or data.has("world") or data.get("story", {}).get("id") != info.get("story", {}).get("id"):
		rescue_left = 0.
		return
	if data.leader == info.leader:
		if rescue_left > 0. and (not data.get("party") or data.party[int(data.leader)].name != rescue_name):
			rescue_left = 0.
		return
	rescue_left = 0.
	if not data.get("party") or data.party.size() != info.get("party", []).size():
		return
	var old: Dictionary = info.party[int(info.leader)]
	var former: Dictionary = data.party[int(info.leader)]
	var next: Dictionary = data.party[int(data.leader)]
	if old.get("hero_id") != former.get("hero_id") or former.get("hp", 1) > 0 or old.get("hp", 0) <= 0 or next.get("hp", 0) <= 0:
		return
	fallen_name = former.name
	rescue_name = next.name
	rescue_art = portrait(next.get("hero_id", ""), CRESTS[int(data.leader)])
	rescue_left = 2.8
	pressed_find = ""
	find_button.hide()


func showing_reward() -> bool:
	return rescue_left > 0. or reward_left > 0.


func _gain(data: Dictionary) -> String:
	_check_rescue(data)
	# Several nearby kills may pay out across successive server frames.
	if info.is_empty() or data.has("world"):
		reward_left = 0.
		gold_left = 0.0
		gold_gain = 0
	else:
		var coins := int(data.get("gold", 0)) - int(info.get("gold", 0))
		if coins > 0:
			gold_gain = coins + (gold_gain if gold_left > 0 else 0)
			gold_left = 2.5
		elif coins < 0:
			gold_left = 0.0
	var drops := finds.collect(info, data)
	if find_id and find_id not in finds.recent:
		find_id = ""
		if receipt_lines.is_empty():
			reward_left = 0
		else:
			reward_art = ART.coffer
			reward_color = GOLD
	if info.is_empty():
		return ""
	if (
		data.get("story", {}) != info.get("story", {})
		and (info.get("story", {}).get("id", "") != data.get("story", {}).get("id", ""))
	):
		reward_left = 0
	var feature: Dictionary = drops[0].item if drops else {}
	var names := PackedStringArray()
	for drop in drops:
		names.append("+%d %s" % [drop.count, drop.item.name])
	if data.has("world"):
		return ""
	var training := GUIDE.training_gains(info, data, touch)
	var rank := "Level %d" % data.level if gained_level(info, data) else ""
	var learned := GUIDE.gains(info, data)
	var live_receipt := reward_left > 0 and not receipt_lines.is_empty()
	var entries: Array = []
	var completed := _completed_quest(data)
	if data.get("loot_receipt"):
		finds.last_loot = data.loot_receipt.duplicate()
		var piece := finds.last_piece(data)
		if piece:
			feature = piece
		entries.append_array(finds.receipt(data))
	if live_receipt or learned or training or (completed and (rank or entries)):
		if completed:
			entries.append("Complete   ·   " + completed.name)
			if names.is_empty() and not data.get("loot_receipt"):
				entries.append(completed.reward.replace("\n", " · "))
		if not data.get("loot_receipt"):
			entries.append_array(Array(names))
		if finds.new_lesson and feature:
			entries.append("Lesson   ·   " + ("Bags › Crafting" if touch else "K   Crafting"))
	if learned:
		gains = learned
		glow = 3.0
	var mixed := live_receipt or not entries.is_empty()
	if entries or learned or training or (rank and live_receipt):
		if rank:
			entries.append(rank)
		var lesson: Array = []
		for slot in learned:
			var power: Dictionary = data.skills[slot]
			var label: String = power.name
			if power.get("follow_through") and not info.skills[slot].get("follow_through"):
				label = power.follow_through.get_slice(" · ", 0)
			elif not touch and slot < action_keys.length():
				label = "[%s] %s" % [action_keys[slot], label]
			var maneuver := str(power.get("id", "")).begins_with("art_")
			if maneuver and touch:
				var caption: String = power.short_name if power.get("short_name") else power.name
				label = "Tap " + caption + (" · " + label if caption != label else "")
			if GUIDE.owner_id(data, power):
				label = data.party[int(power.owner)].name + " · " + label
			if maneuver:
				var mastery: bool = power.get("upgraded") and info.skills[slot].get("learned")
				lesson = [label, power.upgrade_description if mastery else power.description]
			else:
				entries.append(label)
		entries.append_array(training)
		_show_loot(entries, feature, lesson)
		if not mixed:
			reward_title = ("Spellbook" if touch else "P   Spellbook") if learned else "Training"
			reward_art = ICONS.get(data.skills[learned[0]].get("icon", ""), SCROLL) if learned else SCROLL
		elif learned or training or completed or rank or (names and not data.get("loot_receipt")):
			reward_title = "Recent gains"
		return names[0] if names and not data.get("loot_receipt") and not completed else ""
	if rescue_left <= 0. and not live_receipt and data.leader != info.leader and data.party.size() == info.party.size():
		var m: Dictionary = data.party[int(data.leader)]
		var former: Dictionary = data.party[int(info.leader)]
		var orders := PARTY_FRAME.resumed_orders(former)
		var title := "%s leads  ·  %s" % [m.name, m.role]
		_notice(
			portrait(m.get("hero_id", ""), CRESTS[int(data.leader)]),
			title,
			"You control " + m.name if not orders else orders
		)
		handoff_notice = true
	if feature:
		var rarity: String = feature.rarity
		var caption: String = (
			rarity.capitalize() + "   ·   " + feature.role if feature.slot else "In your bags"
		)
		if rank:
			caption = "Party reached level %d" % data.level
		if finds.new_lesson:
			caption = "Lesson   ·   " + ("Bags › Crafting" if touch else "K   Crafting")
		elif names.size() > 1:
			caption += "   ·   +%d more" % (names.size() - 1)
		_notice(
			RELICS.gear_icon(feature, ART.get(feature.icon, ART.bag)),
			names[0],
			caption,
			Color(RARITY.get(rarity, "eee5d0"))
		)
	elif rank:
		_notice(SCROLL, rank, "Your party grows stronger")
	if completed:
		_notice(
			RELICS.gear_icon(feature, ART.get(feature.get("icon", ""), ART.charm)),
			"Complete   ·   " + completed.name,
			completed.reward.replace("\n", " · ") if names.is_empty() else "   ·   ".join(names)
		)
	if feature:
		find_id = feature.id
		if feature.slot:
			reward_duration = 5.0
			reward_left = reward_duration
		find_button.accessibility_name = "View " + feature.name
		if reward_title == names[0]:
			return reward_title
	return ""


func _frontier_active() -> bool:
	return info.get("frontier") != null and info.frontier.get("active", false)


static func leader_training(data: Dictionary) -> Dictionary:
	var id: String = data.party[int(data.leader)].get("hero_id", "")
	if id and data.get("roster"):
		for hero in data.roster:
			if hero.id == id and hero.get("talents"):
				return hero.talents
	return {}


func refresh(data: Dictionary) -> void:
	var pickup := _gain(data)
	if data.get("world") and data.world.get("sites"):
		for site in data.world.sites:
			sites[site.id] = site
	_check_approach(data)
	FOCUS.refresh_notice(self, data, pickup)
	if inspected_slot >= 0:
		var i := inspected_slot
		if (
			data.leader != info.leader
			or i >= data.party.size()
			or data.party[i].get("hero_id", data.party[i].id) != info.party[i].get("hero_id", info.party[i].id)
		):
			inspected_slot = -1
	var previous_foe := foe
	var same_leader: bool = info.get("leader", -1) == data.leader
	info = data
	var training := leader_training(data)
	training_points = int(training.get("available", 0))
	training_hint = training.get("training_hint", "")
	cameos.leader = data.party[int(data.leader)].get("hero_id", "")
	attackers = PARTY_FRAME.attackers(data, distant_attackers)
	tracked = preload("res://field_journal.gd").tracked(info)
	supply_label = preload("res://field_journal.gd").supply_label(info)
	foe = {}
	scout = {}
	var preview: String = data.get("scout_id", "")
	if preview or data.get("target"):
		for enemy in data.enemies if data.enemies else []:
			if preview and enemy.id == preview:
				scout = enemy
				break
			if enemy.id == data.target and enemy.hp > 0:
				foe = enemy
				break
	cleared_circle = (
		same_leader and data.get("combat", false) and data.party[int(data.leader)].hp > 0
		and FOCUS.left_circle(previous_foe, foe, int(data.leader), cleared_circle)
	)
	skills = data.skills
	options = []
	for option in data.nearby if data.nearby else []:
		if not sites.get(option.id, {}).get("resource", false) or (
			not data.combat and not data.get("gathering")
		):
			options.append(option)
	if not data.combat and tracked and not data.get("gathering"):
		for i in options.size():
			if _tracked_option(options[i]):
				options.push_front(options.pop_at(i))
				break
	gather_focus.prioritize(data, sites, options)
	_prioritize_arrival()
	var storage: Dictionary = data.get("storage", {})
	if storage.get("mailbox"):
		options.append({"id": "@mail", "label": "Town mailbox"})
	if storage.get("accessible"):
		options.append({"id": "@vault", "label": "Company vault"})
	if data.party.size() > 1 and data.get("can_swap", false):
		options.append(
			{"id": "@roster", "label": "+   Add hero" if data.party.size() < 3 else "Manage party"}
		)
	if data.get("interrupted") and options.size() < 3:
		var trip: Dictionary = data.interrupted
		options.append({"id": "@resume:" + trip.id, "label": trip.label})
	if data.get("camp_contract"):
		for job in data.contracts:
			if job.id == data.camp_contract:
				var title := "Accepted contract" if job.get("booked") else "Party contract"
				options.append({"id": "@contract:" + job.id, "label": "%s · Lv %d" % [title, job.level], "preview": job.name})
				break
	_offer_help(data)
	while nearby.size() < options.size():
		var b := Button.new()
		_button(b, _interact.bind(nearby.size()))
		b.button_down.connect(func(): b.set_meta("pressed_id", b.get_meta("site_id", "")))
		nearby.append(b)
	age = 0
	_layout()
	# A lethal snapshot can pause the world before the next _process.
	if is_instance_valid(reticle) and reticle.is_inside_tree():
		reticle.queue_redraw()


func _place(b: Button, x: float, y: float, w: float, h: float, tip: String) -> void:
	b.position = Vector2(x, y).round()
	b.size = Vector2(w, h).round()
	b.accessibility_name = tip
	b.tooltip_text = "" if b == journal_button or b == route or b is PARTY_FRAME else tip
	b.visible = true


static func guide_clearance(home: Rect2, faces: Array[Rect2], limit: float, current: float, steady := false) -> float:
	if steady and current > 0. and home.end.y + current <= limit:
		var placed := Rect2(home.position + Vector2.DOWN * current, home.size)
		var clear := true
		for face in faces:
			if placed.intersects(face):
				clear = false
				break
		if clear:
			return current
	var candidate := home
	var available := floorf(limit - home.end.y)
	for pass_index in faces.size() + 1:
		var top := candidate.position.y
		for face in faces:
			if candidate.intersects(face.grow(8. if current > 0. and pass_index == 0 else 0.)):
				top = maxf(top, face.end.y + 6.)
		if top == candidate.position.y:
			return top - home.position.y
		var shift := minf(available, maxf(current, ceilf((top - home.position.y) / 48.) * 48.))
		if shift < top - home.position.y:
			return 0.
		candidate.position.y = home.position.y + shift
	return 0.


func reserve_enemy(camera: Camera3D, ray: Vector4) -> void:
	if ray.w <= 0.:
		return
	var chest := Vector3(ray.x, ray.y, ray.z)
	if camera.is_position_behind(chest):
		return
	var center := camera.unproject_position(chest)
	var edge := camera.unproject_position(chest + camera.global_basis.y * ray.w)
	var radius := clampf(center.distance_to(edge), 16., get_viewport().get_visible_rect().size.y * .18)
	var bounds := Rect2(center, Vector2.ZERO).grow_individual(.72 * radius, radius, .72 * radius, radius)
	var local := sheet.get_global_transform_with_canvas().affine_inverse() * bounds
	if local.position.x < route.tracker_width + 28. and local.end.x > 0.:
		guide_faces.append(local.grow(6.))


func position_guide() -> void:
	if info.is_empty() or (guide_faces.is_empty() and guide_offset == 0. and not guide_tucked):
		return
	var home := Rect2(16., journal_button.position.y - guide_offset, route.tracker_width + 2., maxf(route.tap, guide_bottom - journal_button.position.y))
	var limit := joystick.position.y - 8. if touch else sheet.size.y - 153.
	if separate_tutorial:
		limit = minf(limit, steps.position.y - 8.)
	var leader: Dictionary = info.party[int(info.leader)]
	var view := Vector3(leader.x, route.view_bearing, leader.z)
	var steady: bool = not info.combat and view.is_equal_approx(guide_view)
	guide_view = Vector3.INF if info.combat else view
	var shift := guide_clearance(home, guide_faces, limit, guide_offset, steady)
	var tuck := false
	if info.combat and shift == 0. and not tracked.get("wave") and not steps.visible and not party_tip.visible:
		for face in guide_faces:
			if home.intersects(face.grow(12. if guide_tucked else 0.)):
				tuck = true
				break
	if shift != guide_offset or tuck != guide_tucked:
		guide_tucked = tuck
		guide_bottom += shift - guide_offset
		guide_offset = shift
		_layout()


static func phone_shortcut(view: Vector2, width: float, offset: float, orders: bool) -> Rect2:
	var height := ceilf(44. * view.x / maxf(1., width))
	return Rect2(161. if orders else 8., view.y - offset - 116. - height, 145., height)


func focus_heritage(active: bool) -> void:
	if heritage_focus != active:
		heritage_focus = active
		_layout()


func _puzzle_active() -> bool:
	return info.has("trial") or (heritage_focus and not info.combat and info.has("legacy") and not info.legacy.complete)


func _return_instruction() -> PackedStringArray:
	if tracked.get("name"):
		return PackedStringArray(["Step outside to resume", tracked.name])
	return PackedStringArray(["Step outside to leave.", "Your progress is saved."])


func _layout_tracker(y: float, phone_units: float, compact: bool) -> void:
	var dy := y + guide_offset
	route.size_tracker(phone_units)
	var side := route.tap
	var title_width := route.tracker_width - side - 4.
	_place(journal_button, 17, dy, title_width, side, "Open the journal  [J]")
	_place(fold, 21 + title_width, dy, side, side, "Show guidance" if collapsed else "Hide guidance")
	journal_button.visible = not compact or tracked.get("wave") != null
	fold.visible = journal_button.visible
	fold.refresh_hint()
	if _puzzle_active():
		journal_button.visible = not info.has("trial")
		fold.visible = journal_button.visible
		route.hide()
		route.pressed_order = ""
		if route.secondary:
			route.secondary.hide()
			route.held_action = ""
		separate_tutorial = false
		steps.hide()
		recipe_button.hide()
		party_tip.hide()
		return
	route.refresh(self, dy + side + 4.)
	var next := _tracker_end()
	steps.refresh(self, Vector2(16, next))
	var tutorial_scale := 1.
	if phone_units and steps.visible:
		tutorial_scale = minf(route.tracker_width / steps.size.x, (joystick.position.y - next - 6.) / steps.size.y)
	steps.scale = Vector2.ONE * maxf(1., tutorial_scale)
	separate_tutorial = false
	if phone_units and steps.visible and info.get("first_steps") and not steps.recruiting:
		var dock := joystick.position.y - steps.get_rect().size.y - 16.
		if dock >= next - guide_offset + 180. and dock >= next:
			steps.position.y = dock
			separate_tutorial = true
	route.context_button(self, next)
	_layout_recipe(next)
	if guide_tucked and info.combat:
		journal_button.size.x = minf(title_width, route.point * 7.)
		fold.hide()


func _tracker_end() -> float:
	return journal_button.position.y + route.tap + route.goal_height + 11.


func _layout() -> void:
	var view := get_viewport().get_visible_rect().size
	var portrait := view.y > view.x * 1.25
	# Keep the right-aligned enemy plaque clear of the touch handoff targets.
	var scale_factor := minf(1.86, view.x / 672.) if portrait else 1.0
	if not is_equal_approx(sheet.scale.x, scale_factor):
		sheet.scale = Vector2.ONE * scale_factor
		for child in steps.get_children():
			if child is Label or child is Button:
				child.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_DISABLED
				child.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	sheet.size = view / sheet.scale
	var w := sheet.size.x
	var h := sheet.size.y
	if info.is_empty():
		return
	var length := 0
	for i in mini(hotkeys.size(), skills.size()):
		if skills[i].get("learned", true):
			length += 1
	var phone := touch and h >= w * 1.65 and touch_width <= 540
	var columns := mini(length + 1, 6 if length == 10 else 5) if phone else length + 1
	var stacked_bar := columns < length + 1
	var pitch := minf(100., (w - 12.) / columns) if phone else minf(72, (w - (40 if portrait else 580)) / float(columns))
	bar_offset = (150. if stacked_bar else 22.) if phone else 0.
	var row := 94 if phone else 70
	var party_end := 0
	var targeted_heal := false
	if touch and info.party.size() > 1:
		for skill in info.skills:
			if skill.id == "mend" and skill.learned and skill.get("basic", false):
				targeted_heal = true
	for i in members.size():
		if i >= info.party.size():
			members[i].intercept.hide()
			members[i].mend.hide()
			members[i].hide()
			continue
		var m: Dictionary = info.party[i]
		var threats: Array = attackers.get(m.id, [])
		var distant: Array = distant_attackers.get(m.id, [])
		var intercept := members[i].intercept
		var stacked := targeted_heal and portrait and not phone
		var row_y := party_end
		var extra := PARTY_FRAME.effect_height(m)
		party_end += row + extra
		if m.hp > 0 and (threats or distant):
			var hint: String = members[i].configure_intercept(m.name, threats, distant)
			var left := 312 if targeted_heal and not portrait else 266
			if phone:
				_place(intercept, 360 if targeted_heal else 268, row_y + 15, 88, 88, hint)
			else:
				_place(intercept, left, (15 if stacked else 25) + row_y, 44, 31 if stacked else 44, hint)
			if touch:
				intercept.tooltip_text = ""
		else:
			intercept.hide()
		var heal := members[i].mend
		if targeted_heal and m.hp > 0 and (m.hp < m.max_hp or info.get("combat", false)):
			heal.disabled = m.hp >= m.max_hp
			var label: String = m.name + " at full health" if heal.disabled else "Heal " + m.name
			if m.get("mend_preview", ""):
				if PARTY_FRAME.mend_blocked(m):
					label = "Inspect " + m.name
				label += " · " + m.mend_preview
			if phone:
				_place(heal, 268, row_y + 15, 88, 88, label)
			else:
				_place(heal, 265, (48 if stacked else 25) + row_y, 44, 31 if stacked else 44, label)
			heal.tooltip_text = ""
		else:
			heal.hide()
		var hint := PARTY_FRAME.hint(
			m, i == info.leader, i, touch, info.party.size(), threats, distant
		)
		if not touch and m.hp > 0 and info.party.size() > 1:
			for skill in info.skills:
				if skill.id == "mend" and skill.learned and m.hp < m.max_hp and not PARTY_FRAME.mend_blocked(m):
					hint += "\nShift-click to request " + skill.name
					if not skill.get("basic", false):
						hint += " (group)"
					break
		_place(members[i], 16, 15 + row_y, 248, row - 6 + extra, hint)
	_place(power_button, 14, 58 + party_end, 143 if training_points else 251, 32, "Review abilities and unlocks")
	if training_points:
		var tip := "Choose a talent and train at camp" if info.get("can_swap") else "Preview talents and find a camp"
		_place(talent_button, 157, 58 + party_end, 108, 32, (training_hint if training_hint else tip) + "  [N]")
	var shortcut := preload("res://formation_diagrams.gd").shortcut(info.get("formation", "wedge"))
	var key := "Shift+F"
	if info.party.size() == 1:
		key = "R"
		shortcut = "Choose a companion or start a recruitment story" if info.get("can_swap") else "View heroes and their stories. Recruit at camp or an inn."
	_place(march, 18, 16 + party_end, 152, 39, shortcut + "  [" + key + "]")
	_place(light, 175, march.position.y, 118, 39, "Almanac, weather and field notes  [L]")
	if touch:
		_place(march, 18, march.position.y, 113, 44, shortcut)
		_place(light, 136, march.position.y, 87, 44, "Almanac, weather and field notes")
		_place(zoom, 228, march.position.y, 65, 44, "Tap to zoom. Hold and release for a clear view. Tap anywhere to return.")
	march.refresh_hint()
	var compact: bool = portrait and info.combat
	power_button.visible = not compact
	talent_button.visible = not compact and training_points > 0
	joystick.visible = touch
	joystick.size = Vector2.ONE * 144
	joystick.position = Vector2(34, h - bar_offset - (322 if portrait else 201))
	if phone:
		var save_area := phone_shortcut(sheet.size, touch_width, bar_offset, false)
		joystick.position.y = minf(joystick.position.y, save_area.position.y - joystick.size.y - 8.)
	var tx := (w - 344) * 0.5
	if portrait:
		tx = w - 362
	elif info.party.size() > 1:
		tx = maxf(360 if targeted_heal else 314, tx)
	var focus_y := 128 if portrait else 14
	if portrait and compass:
		focus_y = maxi(focus_y, ceili((compass.portrait_bottom() + 8.) / sheet.scale.y))
	FOCUS.layout(self, tx, maxi(focus_y, party_end + 16) if phone else focus_y)
	var dy := march.position.y + (48 if compact else 79)
	if phone and target.visible:
		dy = maxf(dy, FOCUS.below_target(self))
	_layout_tracker(dy, w / maxf(1., touch_width) if phone else 0., compact)
	# Preserve bindings as new abilities appear. Unlearned powers stay in the guide.
	bar_start = (w - pitch * columns) * .5
	var slot := 0
	var top := h - 104 - bar_offset
	for i in hotkeys.size():
		var b := hotkeys[i]
		if i >= skills.size() or not skills[i].get("learned", true):
			if hovered == i:
				hovered = -1
			b.hide()
			continue
		var x := bar_start + (slot % columns) * pitch
		_place(b, x, top + (128. if slot >= columns else 0.), pitch - 6, pitch - 6, "")
		b.accessibility_name = (
			skills[i].name + "  [" + action_keys[i] + "] " + _requirement(skills[i])
		)
		var owner := BAR.portrait_slot(skills[i])
		if owner >= 0 and owner < info.party.size():
			var actor: Dictionary = info.party[owner]
			var cost := PARTY_FRAME.mana_cost(skills[i], owner, actor)
			if cost > 0:
				b.accessibility_name += " · %s · %d mana · %s" % [actor.name, cost, PARTY_FRAME.mana_label(actor.mana, cost)]
		slot += 1
	var bag_x := bar_start + (columns - 1) * pitch + 4
	_place(pack, bag_x, top + (128. if stacked_bar else 0.), pitch - 6, pitch - 6, "")
	var free := BAR.company_free(info)
	pack.accessibility_name = "Bags  [B]"
	if supply_label:
		pack.accessibility_name += "  " + supply_label
	if free >= 0:
		pack.accessibility_name += "  %d free company gear slots" % free
	prompt_scale = clampf(w / maxf(1., touch_width), 1., (w - joystick.get_rect().end.x - 32.) / 265.) if phone else 1.
	_layout_actions(w, h - bar_offset - (226 if portrait else 18))
	_layout_loot()
	sheet.queue_redraw()
	overlay.queue_redraw()
	_refresh_bar()


func _refresh_bar() -> void:
	var layout := [sheet.size, bar_start, bar_offset, pack.get_rect(), high_contrast]
	if layout != _rail_layout:
		_rail_layout = layout
		rail.queue_redraw()
	var bag_display := [pack.get_rect(), touch, high_contrast, BAR.company_free(info), info.gold, gold_gain, gold_left > 0., supply_label]
	if bag_display != _purse_display:
		_purse_display = bag_display
		purse.queue_redraw()
	for i in slots.size():
		var button := hotkeys[i]
		var display := []
		if button.visible and i < skills.size():
			var skill: Dictionary = skills[i]
			if skill.remaining > 0. or skill.get("mana_in", 0.) > 0. or GUIDE.link_left(skill, 0.) > 0. or skill.get("counter") or (glow > 0 and i in gains):
				_slot_display[i] = null
				slots[i].queue_redraw()
				continue
			var owner := BAR.portrait_slot(skill)
			var face: Texture2D
			if info.party.size() > 1 and owner >= 0 and owner < info.party.size():
				face = portrait(info.party[owner].get("hero_id", ""), CRESTS[owner])
			display = [
				button.get_rect(), bar_start, touch, high_contrast, action_keys[i], info.leader, face,
				skill.id, owner, skill.icon, skill.locked, skill.name, skill.get("short_name"),
				skill.get("approach"), skill.potion.count if skill.has("potion") else null
			]
		if display != _slot_display[i]:
			_slot_display[i] = display
			slots[i].queue_redraw()


func _tracked_option(option: Dictionary) -> bool:
	return tracked.get("action") == "use:" + option.id or tracked.get("next_site") == option.id


func _action_context() -> String:
	if options and _tracked_option(options[0]):
		return "objective:" + options[0].id
	if foe:
		return foe.id
	if touch and prompt_scale > 1. and options.size() >= 3:
		return "nearby:" + str(options[0].id)
	return ""


func _can_fold_actions() -> bool:
	if not _action_context() or info.combat or options.size() < 2 or approach_id or arrival_id or gather_focus.site_id:
		return false
	for i in range(1, options.size()):
		var option: Dictionary = options[i]
		if (
			option.get("inspection") or option.get("trial") or option.get("travel")
			or option.get("preview") or option.get("work_seconds")
			or option.get("trade_helper") or option.get("missing_trade")
		):
			return false
		if _tracked_option(option):
			return false
		if option.id in ["@roster", "@mail", "@vault"]:
			continue
		if sites.get(option.id, {}).get("kind") not in ["gather", "plant", "rest", "fish", "herbs", "mine"]:
			return false
	return true


func _toggle_actions() -> void:
	expanded_actions = "" if expanded_actions else _action_context()
	_layout()


func visible_actions() -> int:
	return 1 if more_actions.visible and not expanded_actions else options.size()


func _layout_actions(w: float, base: float) -> void:
	var bottom := base
	var compact := _can_fold_actions()
	if not compact or expanded_actions != _action_context():
		expanded_actions = ""
	for i in nearby.size():
		var button := nearby[i]
		if i >= options.size() or (i > 0 and compact and not expanded_actions):
			button.hide()
			continue
		button.set_meta("site_id", options[i].id)
		var label := preload("res://site_prompt.gd").describe(options[i], sites, info.get("frontier", {}))
		if info.get("choir", {}).get("valve") and options[i].id == info.choir.shelter:
			label = preload("res://choir.gd").cue(info.choir)
		elif options[i].get("preview"):
			label += "\n" + options[i].preview
		var height := ceilf((45 + maxi(0, label.count("\n") - 1) * 20) * prompt_scale)
		base -= height + 4 * prompt_scale
		var width := 265
		if compact and i == 0:
			var line_width := 180 if touch else 145
			if label.contains("\n") or font.get_string_size(label, HORIZONTAL_ALIGNMENT_LEFT, -1, 15).x > line_width:
				compact = false
				expanded_actions = ""
			else:
				width = 189
				var toggle := "Hide" if expanded_actions else "More +%d" % (options.size() - 1)
				_place(more_actions, w - 18 - 72 * prompt_scale, base, 72 * prompt_scale, height, "")
				more_actions.accessibility_name = toggle
		_place(button, w - 18 - 265 * prompt_scale, base, width * prompt_scale, height, "")
		button.accessibility_name = label
	prompt_height = bottom - base
	if not compact:
		more_actions.hide()


func _layout_loot() -> void:
	if not loot_button or not loot_button.visible:
		return
	var size := loot_button.size
	var x := (sheet.size.x - size.x) * .5
	var bottom := sheet.size.y - 120.
	if sheet.size.y > sheet.size.x * 1.25:
		bottom = sheet.size.y - bar_offset - 304.
	for button in nearby:
		if button.visible and x + size.x > button.position.x - 10.:
			bottom = minf(bottom, button.position.y - 10.)
	loot_button.scale = sheet.scale
	loot_button.position = (Vector2(x, bottom - size.y) * sheet.scale).round()


func _redraw() -> void:
	_rail_layout.clear()
	_purse_display.clear()
	_slot_display.fill(null)
	sheet.queue_redraw()
	rail.queue_redraw()
	for slot in slots:
		slot.queue_redraw()
	purse.queue_redraw()
	overlay.queue_redraw()


func _advance_reward(delta: float) -> void:
	if rescue_left > 0.:
		if not receipt_covered and not bag_open and hovered < 0 and sheet.is_visible_in_tree():
			rescue_left = maxf(0., rescue_left - delta)
			overlay.queue_redraw()
		return
	if reward_left <= 0.:
		return
	if not receipt_lines.is_empty() and (receipt_covered or bag_open or hovered >= 0 or not sheet.is_visible_in_tree()):
		return
	reward_left = maxf(0., reward_left - delta)
	overlay.queue_redraw()


func _advance_party_hover(delta: float) -> void:
	var slot := -1
	if visible and not bag_open and not receipt_covered and hovered < 0:
		var control := get_viewport().gui_get_hovered_control()
		if control is PARTY_FRAME and not control.is_pressed():
			slot = members.find(control)
	if slot != _portrait_hover:
		if inspected_slot == _portrait_hover and inspected_slot >= 0:
			inspected_slot = -1
			overlay.queue_redraw()
		_portrait_hover = slot
		_portrait_delay = .25
	if slot < 0:
		return
	_portrait_delay -= delta
	if _portrait_delay <= 0.:
		if inspected_slot != slot:
			inspected_slot = slot
			overlay.queue_redraw()
		inspection_left = 3.5


func _process(delta: float) -> void:
	if gold_left > 0:
		gold_left = maxf(0.0, gold_left - delta)
		if gold_left == 0:
			_purse_display.clear()
			purse.queue_redraw()
	var gaining := glow > 0
	glow = maxf(0, glow - delta)
	var previous := age
	age = frame_age.call(info, previous, delta) if frame_age.is_valid() else previous + delta
	if age < previous:
		_redraw()
	if not touch:
		_advance_party_hover(delta)
	var preview := not touch and _portrait_hover >= 0 and Input.is_key_pressed(KEY_SHIFT)
	if preview != preview_mend:
		preview_mend = preview
		sheet.queue_redraw()
	if inspected_slot >= 0:
		if not members[inspected_slot].is_pressed() and not members[inspected_slot].mend.is_pressed():
			inspection_left -= delta
		if inspection_left <= 0 or bag_open or receipt_covered or not visible or hovered >= 0:
			inspected_slot = -1
			overlay.queue_redraw()
	_advance_skill_tip(delta)
	_advance_reward(delta)
	if rescue_left <= 0. and reward_left > 0 and find_id:
		find_button.position = _reward_rect().position + Vector2(4, 4)
		find_button.size = Vector2(58, 66)
		find_button.visible = _find_available()
	elif find_button.visible:
		find_button.hide()
	if toast_left > 0:
		toast_left -= delta
		if toast_left <= 0:
			if approach_id:
				cancel_approach()
			overlay.queue_redraw()
	if info.is_empty() or (age == previous and not gaining):
		return
	if (
		foe.get("cast", "") or info.has("caster") or foe.get("stun_left", 0.) > previous
		or info.get("reinforcements", {}).get("remaining", 0.) > previous
	):
		sheet.queue_redraw()
	for member in info.party:
		if member.get("tactic", {}).has("channel") or member.get("impact", 0.) > previous or member.get("auto_heal_in", 0.) > previous:
			sheet.queue_redraw()
			break
	if info.cast or info.get("incoming", {}).get("remaining", 0.) > previous or info.get("secondary_cast", {}).get("remaining", 0.) > previous or foe.get("remaining", 0.) > previous:
		overlay.queue_redraw()
	# Test at the start of the interval so the last frame clears the
	# sweep, recovery lock, counter rim and combo label on expiry.
	for i in mini(skills.size(), slots.size()):
		var skill: Dictionary = skills[i]
		if (
			skill.remaining > previous or skill.get("mana_in", 0.) > previous or skill.get("link_time", 0.) > previous
			or (skill.get("counter", false) and foe.get("remaining", 0.) > previous)
			or (gaining and i in gains)
		):
			slots[i].queue_redraw()
			if touch and info.party.size() > 1 and skill.remaining > previous and skill.get("basic", false) and skill.id == "mend":
				sheet.queue_redraw()
			if hovered == i:
				overlay.queue_redraw()


func _box(r: Rect2, edge: Color = BRASS, bg: Color = INK, cut := 6.0) -> void:
	if high_contrast:
		bg.a = 1.0
		if edge == BRASS:
			edge = GOLD
	panels.draw(canvas, r, edge, bg, int(cut))


func _clear_labels() -> void:
	_labels.clear()


func _fit_label(message: String, pt: int, width: float) -> String:
	var label: Variant = _labels.get(message)
	if label and label[0] == pt and label[1] == width:
		return label[2]
	var line := message
	if font.get_string_size(line, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > width:
		while (
			line.length() > 1
			and font.get_string_size(line + "…", HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > width
		):
			line = line.left(-1)
		line += "…"
	if _labels.size() >= FIT_LIMIT:
		_labels.clear()
	_labels[message] = [pt, width, line]
	return line


func _text(
	r: Rect2, message: String, pt: int, ink := LIGHT, align := HORIZONTAL_ALIGNMENT_CENTER
) -> void:
	var pos := (
		Vector2(r.position.x, r.get_center().y + font.get_ascent(pt) - font.get_height(pt) * 0.5)
		. round()
	)
	var line := _fit_label(message, pt, r.size.x)
	canvas.draw_string_outline(
		font,
		pos,
		line,
		align,
		r.size.x,
		pt,
		4,
		DARK,
		3,
		TextServer.DIRECTION_AUTO,
		TextServer.ORIENTATION_HORIZONTAL,
		1.5
	)
	canvas.draw_string(
		font,
		pos,
		line,
		align,
		r.size.x,
		pt,
		ink,
		3,
		TextServer.DIRECTION_AUTO,
		TextServer.ORIENTATION_HORIZONTAL,
		1.5
	)


func _bar(r: Rect2, value: float, limit: float, fill: Color) -> void:
	canvas.draw_rect(r.grow(1), DARK)
	canvas.draw_rect(r, fill.darkened(0.79))
	r.size.x *= clampf(value / maxf(limit, 0.01), 0, 1)
	if r.size.x <= 0:
		return
	canvas.draw_rect(r, fill)
	r.size.y *= 0.36
	canvas.draw_rect(r, Color("ffffff35"))


func _scrolls(r: Rect2, edge: float) -> void:
	var half := edge / 2
	var y := r.get_center().y - half
	canvas.draw_texture_rect(SCROLL, Rect2(r.position.x - edge + 3, y, edge, edge), false)
	canvas.draw_texture_rect(SCROLL, Rect2(r.end.x - 3, y, -edge, edge), false)


func _member(i: int) -> void:
	var m: Dictionary = info.party[i]
	var b := members[i]
	var r := b.get_rect()
	var extra := PARTY_FRAME.effect_height(m)
	var x := r.position.x
	var y := r.position.y + (r.size.y - extra - 64.) * .5
	var accent: Color = ACCENTS[i]
	var leading: bool = info.leader == i
	var full_party: bool = info.party.size() > 1
	var ground := Color("112f34f5") if leading and full_party else INK
	_box(r, GOLD if b.is_hovered() or leading else BRASS, ground)
	var relay: Dictionary = info.get("relay", {})
	if relay.get("phase") in ["switch", "back"] and relay.slot == i:
		canvas.draw_rect(r.grow(2), GOLD, false, 3.)
	if extra:
		PARTY_FRAME.draw_effects(self, r, m, extra)
		r.size.y -= extra
	if full_party:
		b.badge(self, m, leading, extra)
	if b.intercept.visible:
		b.draw_intercept(self, m)
	if b.mend.visible and b.mend.disabled:
		var slot := b.mend.get_rect()
		_box(slot, Color("526565"), Color("0f222dec"), 5)
		var center := slot.get_center()
		var tint := Color("739a91")
		sheet.draw_rect(Rect2(center - Vector2(9, 3), Vector2(18, 6)), tint)
		sheet.draw_rect(Rect2(center - Vector2(3, 9), Vector2(6, 18)), tint)
	elif b.mend.visible:
		if m.get("mend_preview", ""):
			PARTY_FRAME.draw_mend(self, b.mend.get_rect(), m, b.mend.size.y < 40.)
		else:
			BAR._icon(self, b.mend, "mend", false)
		for skill in info.skills:
			if skill.id == "mend" and skill.remaining > age and skill.cooldown > 0:
				var left: float = skill.remaining - age
				BAR._cooldown(self, b.mend.get_rect(), minf(1, left / skill.cooldown), left)
	var crest := Rect2(x + 6, y + 6, 52, 52)
	sheet.draw_texture_rect(portrait(m.get("hero_id", ""), CRESTS[i]), crest, false)
	var tip := crest.get_center()
	Frames.roundel(sheet, tip, 26, GOLD if info.leader == i else BRASS, true)
	if full_party and (not touch or (not leading and m.hp > 0)):
		var badge := Rect2(x - 3, y + 45, 32 if touch else 26, 20)
		_box(badge, GOLD if leading else BRASS, INK, 3)
		_text(badge, "Tap" if touch else "F%d" % (i + 1), 13, GOLD if leading else LIGHT)
	if info.leader == i:
		var center := tip + Vector2(0, -26)
		var crown := PackedVector2Array(
			[
				Vector2(-11, -6),
				Vector2(-5, -1),
				Vector2(0, -8),
				Vector2(5, -1),
				Vector2(11, -6),
				Vector2(8, 4),
				Vector2(-8, 4)
			]
		)
		for j in crown.size():
			crown[j] += center
		sheet.draw_colored_polygon(crown, GOLD)
		Frames.roundel(sheet, center, 2.4, Color("993022"))
		sheet.draw_colored_polygon(
			PackedVector2Array(
				[
					tip + Vector2(-29, -7),
					tip + Vector2(-21, 0),
					tip + Vector2(-29, 7),
					tip + Vector2(-36, 0)
				]
			),
			GOLD
		)
		Frames.roundel(sheet, tip + Vector2(-28, 0), 3, accent)
	var phone := r.size.y >= 88.
	var header_y := r.position.y + 3 if phone else y
	_text(Rect2(x + 65, header_y + 1, 88, 23), m.name, 20 if phone else 17, LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
	FOCUS.condition(self, m, x, header_y, accent)
	if m.get("aid"):
		PARTY_FRAME.draw_recovery(self, Rect2(x + 65, y + 26, 114, 32), m.aid)
		return
	var bar_width := 114 if full_party else 173
	var plan: Dictionary = m.get("tactic", {})
	var spell: Dictionary = plan.get("channel", {})
	if info.has("caster") and info.caster == m.get("hero_id", ""):
		spell = info
	for resource in 2:
		var life := resource == 0
		var bar := Rect2(x + 65, header_y + 26 + resource * (28 if phone else 17), bar_width, 25 if phone else 15)
		if not life and not spell.is_empty():
			PARTY_FRAME.draw_channel(self, bar, m, spell)
			continue
		var amount: int = m.hp if life else m.mana
		var limit: int = m.max_hp if life else m.max_mana
		var health := Color("aa4637") if m.get("wound", 0.0) > 0.0 else Color("218554")
		_bar(bar, amount, limit, health if life else Color("2467ae"))
		if life:
			PARTY_FRAME.draw_health(self, bar, m)
		else:
			var cost := 0
			if hovered >= 0 and hovered < skills.size() and not bag_open and not receipt_covered:
				cost = PARTY_FRAME.mana_cost(skills[hovered], i, m)
			PARTY_FRAME.draw_mana(self, bar, m, cost)


func _cast_rect(title: String) -> Rect2:
	var size := sheet.size
	var narrow := size.x < 940.
	var available := size.x - (332. if narrow else 676.)
	var wanted := ceilf(font.get_string_size(title, HORIZONTAL_ALIGNMENT_LEFT, -1, 15).x) + 76.
	var width := clampf(wanted, 306., clampf(available, 306., 424.))
	var x := size.x - width - 16. if narrow else floorf((size.x - width) * .5)
	var rect := Rect2(x, size.y - bar_offset - 155., width, 25.)
	if loot_button and loot_button.visible and sheet.scale.x > 0. and sheet.scale.y > 0.:
		var loot := Rect2(loot_button.position / sheet.scale, loot_button.size)
		if rect.end.x > loot.position.x and rect.position.x < loot.end.x:
			rect.position.y = minf(rect.position.y, loot.position.y - rect.size.y - 8.)
	return rect


func _cast(r: Rect2, from: Dictionary, fill: Color) -> void:
	if not from.cast or from.duration <= 0:
		return
	overlay_areas.append(r)
	_box(r)
	var remaining := maxf(0, float(from.remaining) - age)
	var track := r.grow(-3)
	var timer := Rect2(track.end.x - 52., track.position.y, 52., track.size.y)
	track.size.x -= timer.size.x + 1.
	_bar(track, from.duration - remaining, from.duration, fill)
	var edge := track.position.x + track.size.x * clampf(1. - remaining / from.duration, 0., 1.)
	canvas.draw_line(Vector2(edge, track.position.y), Vector2(edge, track.end.y), fill.lightened(.7), 2.)
	var label := track.grow_individual(-7., 0., -5., 0.)
	var pt := 15
	while pt > 13 and font.get_string_size(from.cast, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > label.size.x:
		pt -= 1
	_text(label, from.cast, pt, Color.WHITE, HORIZONTAL_ALIGNMENT_LEFT)
	canvas.draw_rect(timer, DARK)
	_text(timer, BAR.countdown(remaining) + " s", 15, GOLD)


func pursue_target() -> void:
	if foe:
		ordered.emit("engage:" + foe.id)


func _lines(text: String, width: float, pt: int) -> PackedStringArray:
	var rest := ""
	while (
		text.contains(" ")
		and font.get_string_size(text, HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > width
	):
		var split := text.rfind(" ")
		rest = text.substr(split) + rest
		text = text.left(split)
	return PackedStringArray([text, rest.strip_edges()])


func _draw_stick() -> void:
	draw_stick(sheet, joystick.get_rect().get_center())


func draw_stick(surface: Control, c: Vector2) -> void:
	Frames.roundel(surface, c, 67, Color("0c101884"))
	surface.draw_arc(c, 66, 0, TAU, 48, Color("eac27faa"), 2.0, true)
	var knob := c + stick * 42
	Frames.roundel(surface, knob, 24, Color("12343aca"))
	Frames.roundel(surface, knob, 24, GOLD, true)


# Use the empty journal hint strip only while camp controls are available.
# The timer counts visible play, never a loading screen, menu or combat.
func coach_party(delta: float, field_open: bool, orders_open: bool) -> void:
	if party_tip_left <= 0 or info.is_empty():
		return
	var group: bool = info.party.size() > 1
	if group and (orders_open or (tip_leader >= 0 and tip_leader != info.leader)):
		party_tip_left = 0
	var at := Vector2(journal_button.position.x, _tracker_end())
	var limit := joystick.position.y if touch else sheet.size.y - 188
	var show_tip: bool = (
		group
		and field_open
		and not _puzzle_active()
		and party_tip_left > 0
		and not info.get("relay")
		and foe.is_empty()
		and info.get("can_swap", false)
		and not info.combat
		and not collapsed
		and not info.get("hide_objective", false)
		and not steps.visible
		and not recipe_button.visible
		and not (route.secondary and route.secondary.visible)
		and not _frontier_active()
		and at.y + 97 < limit
		and info.party.all(func(m): return m.tactic.get("switch", "preset") == "preset")
	)
	if show_tip:
		tip_leader = info.leader
		party_tip_left = maxf(0, party_tip_left - delta)
		party_tip.position = at
		party_tip.size = Vector2(276, 88)
	var active: bool = show_tip and party_tip_left > 0
	if party_tip.visible != active:
		party_tip.visible = active
		_redraw()


func _party_lesson() -> void:
	var rect := party_tip.get_rect()
	_box(rect, GOLD if party_tip.is_hovered() else BRASS, Color("0c1b25f5"))
	var row := Rect2(rect.position + Vector2(5, 6), Vector2(266, 24))
	var how := "Tap a portrait to switch mid-fight."
	if not touch:
		how = "F1–F%d   ·   Switch heroes mid-fight" % info.party.size()
	_text(row, how, 15, LIGHT)
	row.position.y += 24
	_text(row, "Auto lets allies use class skills.", 15, Color("9edebe"))
	row.position.y += 26
	_text(row, "Open party orders   ›" if touch else "Party orders   ·   T   ›", 16, GOLD)


func _layout_recipe(y: float) -> void:
	recipe_button.hide()
	if collapsed or info.combat or info.get("hide_objective") or not info.get("recipe_plan") or _frontier_active():
		return
	if route.secondary and route.secondary.visible:
		y = route.secondary.get_rect().end.y + 5
	var plan: Dictionary = info.recipe_plan
	var height := 34 + 21 * mini(3, plan.lines.size())
	var limit := joystick.position.y if touch else sheet.size.y - 153
	if steps.visible:
		y = maxf(y, steps.get_rect().end.y + 5)
	if y + height > limit:
		return
	_place(recipe_button, 17, y, 276, height, "Open recipe   ·   " + plan.name)
	recipe_button.refresh_hint()


func _draw_recipe() -> void:
	if not recipe_button.visible:
		return
	var plan: Dictionary = info.recipe_plan
	var area := recipe_button.get_rect()
	guide_bottom = maxf(guide_bottom, area.end.y)
	_box(area, GOLD if recipe_button.is_hovered() else BRASS)
	var row := Rect2(area.position + Vector2(11, 4), Vector2(226, 22))
	_text(row, plan.name, 16, GOLD, HORIZONTAL_ALIGNMENT_LEFT)
	_text(Rect2(area.end.x - 34, area.position.y + 3, 26, 25), "›", 22, GOLD)
	row.size.x = 254
	for i in mini(3, plan.lines.size()):
		row.position.y += 21
		var line: String = plan.lines[i]
		if i == 2 and plan.lines.size() > 3:
			line = "+ %d more ingredients" % (plan.lines.size() - 2)
		_text(row, line, 15, LIGHT, HORIZONTAL_ALIGNMENT_LEFT)


func _wave_header(header: Rect2, wave: Dictionary) -> void:
	var label := ("J  ·  " if not touch else "") + "Wave %d/%d" % [wave.number, wave.total]
	var status := "Incoming" if wave.incoming else "%d left" % wave.left
	var ink := Color("ffba7a") if wave.incoming else LIGHT
	var row := header.grow_individual(-12, -2, -12, -9)
	_text(row, label, route.point + 1, GOLD, HORIZONTAL_ALIGNMENT_LEFT)
	_text(row, status, route.point, ink, HORIZONTAL_ALIGNMENT_RIGHT)
	var width := (row.size.x + 4.) / float(wave.total)
	for i in int(wave.total):
		var fill := Color("345060")
		if i + 1 < wave.number:
			fill = Color("65cfac")
		elif i + 1 == wave.number:
			fill = ink if wave.incoming else GOLD
		canvas.draw_rect(Rect2(row.position.x + i * width, row.end.y, width - 4., 4), fill)


func _watch_hint(relay: Dictionary) -> PackedStringArray:
	var lead: String = relay.title
	match relay.phase:
		"switch", "back":
			lead = "Tap the gold portrait" if touch else "F%d   ·   %s" % [int(relay.slot) + 1, lead]
		"open", "act":
			for i in mini(skills.size(), action_keys.length()):
				if skills[i].id == relay.skill:
					lead = "Tap " + skills[i].name if touch else action_keys[i] + "   ·   " + lead
					break
		"recruit":
			lead = "Tap Roster" if touch else "R   ·   Roster"
	var hint := PackedStringArray([lead])
	var rest: String = relay.cue
	while not rest.is_empty():
		var lines := _lines(rest, 260., 15)
		hint.append(lines[0])
		rest = lines[1]
	return hint


func _guide() -> void:
	var area := journal_button.get_rect()
	var header := area
	if guide_tucked and info.combat:
		_box(header, GOLD if journal_button.is_hovered() else BRASS)
		_text(header, "Journal" if touch else "J  ·  Journal", route.point, GOLD)
		return
	guide_bottom = header.end.y
	_box(header, GOLD if journal_button.is_hovered() else BRASS)
	_box(fold.get_rect(), GOLD if fold.is_hovered() else BRASS)
	_text(fold.get_rect(), "+" if collapsed else "−", maxi(20, route.point + 5), GOLD)
	if heritage_focus and _puzzle_active() and not collapsed:
		var room_title := "Optional · " + str(info.legacy.name)
		var room_size := route.point
		while room_size > route.point - 3 and font.get_string_size(room_title, HORIZONTAL_ALIGNMENT_LEFT, -1, room_size).x > header.size.x - 8:
			room_size -= 1
		_text(header.grow(-4), room_title, room_size, GOLD)
		if not info.get("hide_objective", false):
			var note := Rect2(header.position + Vector2(0, route.tap + 5.), Vector2(route.tracker_width, route.goal_height))
			_box(note, BRASS)
			var lines := _return_instruction()
			note = note.grow(-4.)
			note.size.y *= .5
			_text(note, lines[0], route.point, LIGHT)
			note.position.y += note.size.y
			_text(note, lines[1], route.point, LIGHT)
			guide_bottom = note.end.y + 4.
		return
	var caption := "Journal"
	var tint := GOLD
	if not tracked.is_empty() and not collapsed:
		caption = preload("res://field_journal.gd").ranked_name(tracked)
		if tracked.get("level", 0) > 0:
			tint = preload("res://field_journal.gd").level_color(tracked.level, info.level)
	var guide := preload("res://field_journal.gd").party_guide(tracked) if not collapsed else ""
	if guide:
		caption = tracked.name
	var title := ("J  ·  " if not touch else "") + caption
	var size := route.point
	while size > route.point - 3 and font.get_string_size(title, HORIZONTAL_ALIGNMENT_LEFT, -1, size).x > header.size.x - 8:
		size -= 1
	if tracked.get("wave") and not collapsed and not info.get("hide_objective", false):
		_wave_header(header, tracked.wave)
	elif guide:
		var row := header.grow_individual(-4., 0., -4., 0.)
		row.size.y *= .5
		_text(row, title, size, GOLD)
		row.position.y += row.size.y
		_text(row, "Lv %d  ·  %s" % [tracked.level, guide], route.point - 2, tint)
	else:
		_text(header.grow(-4), title, size, tint)
	if collapsed or info.get("hide_objective", false) or (info.combat and (sheet.scale.x > 1 or route.tap > 39.)):
		return
	var objective: String = info.objective
	if not tracked.is_empty():
		objective = preload("res://field_journal.gd").tracker_line(tracked, info)
	area = Rect2(area.position + Vector2(0, route.tap + 5.), Vector2(route.tracker_width, route.point + 7.))
	if route.visible:
		guide_bottom = route.get_rect().end.y
		route.draw_goal(self, preload("res://amber_court.gd").tracker(info, tracked, objective))
	else:
		var lines := _lines(objective, area.size.x - 16, route.point)
		var row := route.point + 6.
		var box := Rect2(area.position, Vector2(area.size.x, row * (2 if lines[1] else 1) + 10.))
		guide_bottom = box.end.y
		_box(box, BRASS)
		area = area.grow_individual(-8, -4, -8, 4)
		for line in lines:
			_text(area, line, route.point, LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
			area.position.y += row
	area.position.y = _tracker_end()
	if steps.visible:
		if not separate_tutorial:
			guide_bottom = steps.get_rect().end.y
		return
	if route.secondary and route.secondary.visible:
		guide_bottom = route.secondary.get_rect().end.y
		route.draw_context(self)
		return
	if recipe_button.visible:
		return
	if party_tip.visible:
		guide_bottom = party_tip.get_rect().end.y
		_party_lesson()
		return
	var hint := PackedStringArray()
	var opener := FOCUS.first_heal(info, skills, action_keys, touch)
	if info.get("relay"):
		hint = _watch_hint(info.relay)
	elif _frontier_active() and info.frontier.get("crew"):
		var crew: Dictionary = info.frontier.crew
		hint.append("%s   ·   %.1f m" % [info.frontier.escort, crew.range])
		hint.append("Hauling " + crew.supply if crew.hauling else "Protection within 6 m")
		if not crew.committed:
			hint.append("Journal   ·   Choose escort duty" if touch else "J   Choose escort duty")
	elif _frontier_active() and not foe:
		var id: String = info.frontier.next_site
		if sites.has(id):
			hint.append(sites[id].name)
		var keys := "M   Map    ·    J   Expedition journal"
		hint.append("Open the map to track the route." if touch else keys)
	elif not opener.is_empty():
		hint = opener
	elif (touch or foe) and not info.get("first_steps", false):
		# Keep the objective and escort orders. The journal retains the controls.
		return
	elif info.get("story") and info.story.get("id", "") and not foe:
		hint.append("Journal   ·   Guide" if touch else "?   Field guide")
	elif foe:
		if touch:
			hint.append("Tap a foe to focus attacks.")
			hint.append(
				(
					"Tap a portrait to lead."
					if info.party.size() > 1
					else "Hold a skill to inspect it."
				)
			)
		else:
			hint.append("Tab   Next foe      Esc   Clear target")
			if info.party.size() > 1:
				hint.append("F1–F%d   Lead      T   Party orders" % info.party.size())
			else:
				for i in skills.size():
					var skill: Dictionary = skills[i]
					if skill.get("basic") and skill.get("learned"):
						hint.append("%s   %s" % [action_keys[i], skill.name])
						break
		hint.append("Attacks start in range.")
	elif touch:
		hint.append("Drag the stick or tap to travel.")
		hint.append("Tap plants or ore to gather.")
		if info.party.size() > 1:
			hint.append("Tap a hero to lead. Hold for tactics.")
		else:
			hint.append("Tap the map or bag to explore.")
	else:
		hint.append("M  Map   ·   B  Bags   ·   ?  Guide")
	# A single scrim under the visible lines keeps bright terrain from
	# obscuring the lesson without adding another outlined control.
	var rows := hint.size()
	if touch:
		rows = mini(rows, floori((joystick.position.y - 4 - area.position.y) / 22.0))
	if rows <= 0:
		return
	var bounds := Rect2(header.position.x, area.position.y, 276, 22 * rows)
	guide_bottom = bounds.end.y
	sheet.draw_rect(bounds, INK if high_contrast else Color("081421cc"))
	sheet.draw_rect(Rect2(bounds.position, Vector2(2, bounds.size.y)), BRASS)
	area.position.x = bounds.position.x + 10
	area.size.x = bounds.size.x - 16
	for i in rows:
		_text(area, hint[i], 15, LIGHT if i else GOLD, HORIZONTAL_ALIGNMENT_LEFT)
		area.position.y += 22


func set_bag_open(value: bool) -> void:
	bag_open = value
	if value:
		pressed_find = ""
		find_button.hide()
	overlay.queue_redraw()


func _find_available() -> bool:
	if rescue_left > 0. or bag_open or hovered >= 0 or info.get("combat", false) or finger != -1:
		return false
	# Only the icon is interactive. Never take a press from a field control.
	var hit := find_button.get_rect()
	for button in sheet.get_children():
		if (
			button is Control and button != find_button and button.visible
			and button.mouse_filter != Control.MOUSE_FILTER_IGNORE
			and hit.intersects(button.get_rect())
		):
			return false
	return true


func _open_find() -> void:
	if find_id and pressed_find == find_id and reward_left > 0 and _find_available():
		if receipt_lines.size() <= RECEIPT_ROWS:
			reward_left = 0
		pressed_find = ""
		find_button.hide()
		overlay.queue_redraw()
		view_find.emit(find_id)


func _reward_rect() -> Rect2:
	# Never cover the action rail, interaction prompts, casts or the centre of the field.
	var size := sheet.size
	var extra := 0 if rescue_left > 0. else clampi(receipt_lines.size() - 2, 0, 2) * 19
	if (handoff_notice or rescue_left > 0.) and foe and size.x < 940 and size.y > size.x * 1.25 and size.y >= 930.:
		return Rect2(16, size.y - bar_offset - 418, 282, 76)
	if touch or size.x < 940:
		return Rect2(size.x - 300, 278 if size.y > size.x * 1.25 else 244, 282, 76 + extra)
	var width := minf(314., size.x * .5 - 177.)
	var area := Rect2(16, size.y - 222 - extra, width, 76 + extra)
	if steps.visible and steps.get_rect().intersects(area.grow(8.)):
		return Rect2(size.x - width - 16, 244, width, area.size.y)
	return area


func _receipt_heading(width: float) -> String:
	if not find_id or find_id != finds.last_gear or receipt_lines.size() > RECEIPT_ROWS:
		return reward_title
	var item := finds.last_piece(info)
	if not item or not item.has("change") or item.get("requirement"):
		return reward_title
	var label: String
	match Finds.compare_ratings(item):
		Finds.Comparison.GAIN:
			label = "Upgrade"
		Finds.Comparison.TRADEOFF:
			label = "Trade-off"
		Finds.Comparison.LOSS:
			label = "Downgrade"
		_:
			label = "No stat change"
	for member in info.get("party", []):
		if member.role == item.role:
			var full := "%s for %s" % [label, member.name]
			return full if font.get_string_size(full, HORIZONTAL_ALIGNMENT_LEFT, -1, 15).x <= width else label
	return label


func _receipt_gain(width: float) -> String:
	if receipt_lines.size() != 1 or not find_id or find_id != finds.last_gear:
		return ""
	var item := finds.last_piece(info)
	if item.get("equipped") or item.get("requirement") or Finds.compare_ratings(item) != Finds.Comparison.GAIN:
		return ""
	var gain := " · ".join(Finds.rating_changes(item.change, 1))
	return gain if font.get_string_size(gain, HORIZONTAL_ALIGNMENT_LEFT, -1, 14).x <= width else ""


func _receipt_caption(width: float) -> String:
	var heading := _receipt_heading(width)
	if not find_id or find_id != finds.last_gear or reward_title == "Recent gains" or receipt_lines.size() > RECEIPT_ROWS:
		return heading
	var rarity: String = finds.last_piece(info).get("rarity", "")
	if rarity not in RARITY:
		return heading
	var caption := rarity.capitalize() + " · " + heading
	return caption if font.get_string_size(caption, HORIZONTAL_ALIGNMENT_LEFT, -1, 15).x <= width else heading


func _reward() -> void:
	var r := _reward_rect()
	if rescue_left > 0.:
		_box(r, GOLD)
		canvas.draw_texture_rect(rescue_art, Rect2(r.position + Vector2(9, 14), Vector2(48, 48)), false)
		var label := Rect2(r.position + Vector2(66, 12), Vector2(r.size.x - 74, 22))
		_text(label, fallen_name + " fell", 15, GOLD, HORIZONTAL_ALIGNMENT_LEFT)
		label.position.y += 25
		_text(label, "You control " + rescue_name, 15, LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
		return
	if not find_button.visible and receipt_lines.is_empty():
		r.position.y += clampf((reward_left - 2.54) / 0.26, 0, 1) * 8
	_box(r, reward_color)
	if find_button.visible:
		var b := find_button.get_rect()
		_box(b, GOLD if find_button.is_hovered() else reward_color, Color("152537"), 5)
		canvas.draw_texture_rect(reward_art, Rect2(b.position + Vector2(8, 2), Vector2(42, 42)), false)
		_text(Rect2(b.position + Vector2(0, 42), Vector2(58, 22)), "View", 14, GOLD)
	else:
		canvas.draw_texture_rect(reward_art, Rect2(r.position + Vector2(9, 14), Vector2(48, 48)), false)
	var body := Rect2(r.position + Vector2(66, 5), Vector2(r.size.x - 74, 21))
	if not receipt_lines.is_empty():
		var first := _receipt_start()
		var pages := ceili(float(receipt_lines.size()) / RECEIPT_ROWS)
		var title := _receipt_caption(body.size.x)
		if pages > 1:
			title += "   %d/%d" % [1 + floori(float(first) / RECEIPT_ROWS), pages]
		_text(body, title, 15, GOLD, HORIZONTAL_ALIGNMENT_LEFT)
		for i in range(first, mini(first + RECEIPT_ROWS, receipt_lines.size())):
			body.position.y += 19
			_text(body, receipt_lines[i], 14, reward_color, HORIZONTAL_ALIGNMENT_LEFT)
		var gain := _receipt_gain(body.size.x)
		if gain:
			body.position.y += 19
			_text(body, gain, 14, Color("8de0b2"), HORIZONTAL_ALIGNMENT_LEFT)
		return
	var lines := _lines(reward_title, body.size.x, 15)
	if lines[1].is_empty():
		body.position.y += 10
	_text(body, lines[0], 15, reward_color, HORIZONTAL_ALIGNMENT_LEFT)
	if lines[1]:
		body.position.y += 19
		_text(body, lines[1], 15, reward_color, HORIZONTAL_ALIGNMENT_LEFT)
	body.position.y += 21
	_text(body, reward_detail, 13, LIGHT, HORIZONTAL_ALIGNMENT_LEFT)
	canvas.draw_line(
		r.position + Vector2(6, 74),
		r.position + Vector2(6 + (r.size.x - 12) * reward_left / reward_duration, 74),
		reward_color,
		2
	)


func _prompt(i: int) -> void:
	var b := nearby[i]
	var r := b.get_rect()
	var shortcut := i == 0 and not touch and not primary_action().is_empty()
	var highlight := shortcut and visible_actions() > 1
	_box(r, GOLD if highlight or b.is_hovered() else BRASS)
	if shortcut:
		var key := Rect2(r.position + Vector2(8, (r.size.y - 27) * .5), Vector2(27, 27))
		_box(key, GOLD if highlight else BRASS, GOLD if highlight else INK)
		_text(key, "F", 15, INK if highlight else GOLD)
		r.position.x += 35
		r.size.x -= 35
	var label := b.accessibility_name
	var size := roundi(15 * prompt_scale)
	var lines := label.split("\n") if label.contains("\n") else _lines(label, r.size.x - 10, size)
	var line := Rect2(r.position + Vector2(5, 2 * prompt_scale), Vector2(r.size.x - 10, 20 * prompt_scale))
	if lines[1].is_empty():
		line.position.y += 10 * prompt_scale
	_text(line, lines[0], size, GOLD if options[i].get("missing_trade") else LIGHT)
	for j in range(1, lines.size()):
		line.position.y += line.size.y
		var pt := size
		while pt > roundi(12 * prompt_scale) and font.get_string_size(lines[j], HORIZONTAL_ALIGNMENT_LEFT, -1, pt).x > line.size.x:
			pt -= 1
		_text(line, lines[j], pt, GOLD if j == 2 else LIGHT)


func _paint() -> void:
	if info.is_empty():
		if toast:
			_text(Rect2(20, 40, sheet.size.x - 40, 42), toast, 18, GOLD)
		return
	for i in info.party.size():
		_member(i)
	for b in [march, light]:
		_box(b.get_rect(), GOLD if b.is_hovered() else BRASS)
	var shortcut := ("" if touch else "Shift+F · ") + str(info.formation).capitalize()
	if info.party.size() == 1:
		shortcut = ("" if touch else "R  ·  ") + ("Recruit" if info.get("can_swap") else "Roster")
	_text(march.get_rect(), shortcut, 15, GOLD if info.party.size() == 1 and info.get("can_swap") else LIGHT)
	_text(light.get_rect(), "Almanac" if touch else "L  ·  Almanac", 15)
	if touch:
		_box(zoom.get_rect(), BRASS)
		var cell := zoom.get_rect()
		cell.size.y *= .5
		_text(cell, "Zoom", 15, GOLD)
		cell.position.y += cell.size.y
		_text(cell, "Hold to hide", 11, LIGHT)
	FOCUS.draw(self)
	if power_button.visible:
		_draw_experience()
	if journal_button.visible:
		_guide()
	else:
		guide_bottom = march.get_rect().end.y
	_draw_recipe()
	if touch:
		_draw_stick()
	for i in visible_actions():
		_prompt(i)
	if more_actions.visible:
		var toggle := more_actions.get_rect()
		_box(toggle, GOLD if more_actions.is_hovered() else BRASS)
		_text(toggle, more_actions.accessibility_name, roundi(15 * prompt_scale), GOLD)


func _draw_experience() -> void:
	var area := Rect2(14, march.position.y + 48, 141 if training_points else 170, 25)
	# A veteran catching up to the company trains on an individual XP track.
	var leader: Dictionary = info.party[int(info.leader)]
	var level := int(leader.get("level", info.level))
	var earned := int(info.xp)
	var needed := int(info.get("next_level_xp", 0))
	if level < info.level:
		earned = int(leader.get("veteran_xp", 0))
		needed = int(leader.get("veteran_next", 0))
	var xp := "%d/%d" % [earned, needed] if needed > 0 else str(earned)
	var bank := int(leader.get("rested_xp", 0))
	var tint := Color("94e6ff") if bank else GOLD
	_text(area, "Lv %d  ·  %s XP" % [level, xp], 13 if training_points else 15, tint, HORIZONTAL_ALIGNMENT_LEFT)
	if bank:
		var width := area.size.x * clampf(float(bank) / maxf(1, leader.rested_cap), 0, 1)
		sheet.draw_rect(Rect2(area.position.x, area.end.y, width, 2), tint)
	if talent_button.visible:
		var badge := talent_button.get_rect().grow(-2.)
		_box(badge, GOLD, Color("462615"))
		var label := "Talents  +%d" if touch else "N  Talents  +%d"
		_text(badge, label % training_points, 13, GOLD)
	else:
		_text(Rect2(184, march.position.y + 45, 83, 29), "Powers  ›", 15, LIGHT)


func _paint_bar(layer: Node2D, paint: Callable) -> void:
	if info.is_empty():
		return
	canvas = layer
	paint.call(self)
	canvas = sheet


func _tow_gauge(tow: Dictionary) -> void:
	var r := _cast_rect("Pole Reach")
	r.size.y = 47.
	_box(r)
	overlay_areas.append(r)
	var wet := int(tow.wet)
	var line := "%s ×%d   ·   %d/%d ashore" % [tow.cargo, tow.load, tow.delivered, tow.target]
	_text(Rect2(r.position + Vector2(6, 2), Vector2(r.size.x - 12., 20.)), line, 15, GOLD)
	var gauge := Rect2(r.position + Vector2(8, 25), Vector2(r.size.x - 16., 16.))
	_bar(gauge, wet, 100., Color("bc4934") if wet >= 80 else Color("207a97"))
	_text(gauge, ("Bail now" if wet >= 80 else "Water") + "  %d%%" % wet, 13)


func _launch_gauge(run: Dictionary) -> void:
	var cue: String = run.get("cue", "")
	var risk := int(run.get("risk", 0))
	var r := _cast_rect(cue)
	var lines := _lines(cue, r.size.x - 12., 15)
	var extra := 0. if lines[1].is_empty() else 18.
	r.size.y = 47. + extra
	r.position.y -= extra
	_box(r)
	overlay_areas.append(r)
	for i in lines.size():
		if lines[i]:
			_text(Rect2(r.position + Vector2(6, 2 + 18 * i), Vector2(r.size.x - 12., 20.)), lines[i], 15, GOLD)
	var gauge := Rect2(r.position + Vector2(8, 25 + extra), Vector2(r.size.x - 16., 16.))
	_bar(gauge, risk, 100., Color("bc4934") if risk >= 75 else Color("207a97"))
	var label := "Water in hold" if run.get("cargo") == 1 else "Stretcher strain"
	_text(gauge, "Cargo delivered" if run.get("delivered") else "%s  %d%%" % [label, risk], 13)


func _paint_overlay() -> void:
	overlay_areas.clear()
	if info.is_empty() or bag_open or FOCUS.selectable_cast(self).is_empty():
		caster_button.hide()
		warning_source = ""
	if info.is_empty():
		return
	canvas = overlay
	if separate_tutorial and steps.visible:
		overlay_areas.append(steps.get_rect())
	var apparatus: Dictionary = info.get("nine", info.get("lamps", {}))
	if not bag_open and not info.cast and not info.combat and not apparatus.is_empty():
		var cue: String = apparatus.cue
		if apparatus.has("rescued"):
			cue = "%d/9  ·  %s" % [int(apparatus.rescued), cue]
		var duration := float(apparatus.get("duration", 0.))
		var remaining := float(apparatus.get("seconds", 0.))
		if duration > 0.:
			cue += "   %.1f s" % remaining
		var rect := _cast_rect(cue)
		var lines := PackedStringArray()
		while not cue.is_empty():
			var split := _lines(cue, rect.size.x - 12., 15)
			lines.append(split[0])
			cue = split[1]
		var extra := 18. * maxi(0, lines.size() - 1)
		rect.size.y += extra
		rect.position.y -= extra
		_box(rect)
		overlay_areas.append(rect)
		if float(apparatus.get("held", 0.)) > 0.:
			_bar(rect.grow(-3.), float(apparatus.held), 1., Color("176342"))
		elif duration > 0.:
			_bar(rect.grow(-3.), remaining, duration, Color("ab4925") if remaining <= 2. else Color("216578"))
		for i in lines.size():
			if lines[i]:
				_text(Rect2(rect.position + Vector2(6, 2 + 18 * i), Vector2(rect.size.x - 12., 20.)), lines[i], 15, GOLD)
	var launch: Dictionary = info.get("launch", {})
	if not bag_open and not info.cast and not info.combat and launch.get("boating"):
		_launch_gauge(launch)
	var tow: Dictionary = info.get("basin", {}).get("tow", {})
	if not bag_open and not info.cast and not info.combat and int(tow.get("load", 0)) > 0:
		_tow_gauge(tow)
	var ember: Dictionary = info.get("side", {}).get("side_cinder", {})
	if not bag_open and not info.cast and not info.combat and int(ember.get("heat", 0)) > 0:
		var heat := int(ember.heat)
		var gauge := _cast_rect("Live coal")
		_box(gauge)
		overlay_areas.append(gauge)
		_bar(gauge.grow(-4.), heat, float(ember.limit), Color("ab4925"))
		_text(gauge, "Live coal   ·   %d m left" % heat, 16, GOLD)
	if info.cast:
		_cast(_cast_rect(info.cast), info, Color("947035") if info.get("gathering") else Color("346ab3"))
	var warning: String = foe.get("drill_hint", foe.get("cast_warning", "")) if foe.get("remaining", 0.) > age else ""
	if warning and not touch and foe.get("warning_skill") and not foe.get("drill_hint"):
		warning = FOCUS.bound_warning(warning, foe.warning_skill, skills, action_keys)
	var active_circle: bool = (foe.has("exposed") or cleared_circle) and foe.get("remaining", 0.) > age
	if not bag_open and (active_circle or warning or FOCUS.selectable_cast(self) or (toast_left > 0 and toast and hovered < 0 and not FOCUS.spotting(self))):
		FOCUS.draw_notice(self, warning)
	if not bag_open and not info.get("combat") and not warning and not active_circle:
		preload("res://amber_court.gd").guide(self, sheet.size.x)
	if not bag_open and showing_reward() and hovered < 0:
		_reward()
	if inspected_slot >= 0 and not bag_open and not receipt_covered and hovered < 0:
		PARTY_FRAME.draw_inspection(self, inspected_slot)
	BAR.tooltip(self)
	canvas = sheet
