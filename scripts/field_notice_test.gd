extends SceneTree
## A snapshot may contain the previous command message for many seconds.
const FOCUS := preload("res://battle_focus.gd")
var info := {"target": "fox"}
var skills := [{"id": "a", "approach": "2 m", "reason": "Advance two"}]
var toast := ""
var toast_left := 0.
var collapsed := false


func notify(value: String) -> void:
	toast = value
	toast_left = 3.4


func _initialize() -> void:
	var closer := {"id": "a", "approach": "1 m", "reason": "Advance one"}
	var update := {"message": "Advance two", "target": "fox", "skills": [closer]}
	FOCUS.refresh_notice(self, update)
	assert(toast == "Advance one")
	info = update.duplicate(true)
	skills = update.skills
	toast_left = 1.6
	update.skills = [{"id": "a", "reason": ""}]
	FOCUS.refresh_notice(self, update)
	assert(toast == "" and toast_left == 1.6)
	toast = "Advance one"
	update.target = "wolf"
	update.skills = skills
	FOCUS.refresh_notice(self, update)
	assert(toast == "")
	update.message = "A new discovery"
	FOCUS.refresh_notice(self, update)
	assert(toast == update.message)
	update.story = {"id": "port", "name": "Harbour", "objective": "Visit the quay"}
	update.message = "Harbour  •  Visit the quay"
	FOCUS.refresh_notice(self, update)
	assert(toast.is_empty())
	update.message = "You learned fishing  •  Visit the quay"
	FOCUS.refresh_notice(self, update)
	assert(toast == "You learned fishing")
	collapsed = true
	FOCUS.refresh_notice(self, update)
	assert(toast == update.message)
	collapsed = false
	update.hide_objective = true
	FOCUS.refresh_notice(self, update)
	assert(toast == update.message)
	update.court = "The Heartwood Den"
	update.message = update.court
	FOCUS.refresh_notice(self, update)
	assert(toast.is_empty())
	update.message = "Victory"
	FOCUS.refresh_notice(self, update)
	assert(toast == "Victory")
	print("Field notice follows approach, arrival, target changes and story messages")
	quit()
