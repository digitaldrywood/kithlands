extends Button

var ids := PackedStringArray()
var detail := ""
var blocked := false


func refresh(inventory: Array, who: String, names: Dictionary) -> void:
	ids.clear()
	var slots := {}
	var problem := ""
	blocked = false
	for item in inventory:
		if item.get("pack_id", "") != who:
			continue
		ids.append(item.id)
		if item.get("requirement"):
			blocked = true
			problem = item.name + " · " + item.requirement
		if slots.has(item.slot):
			blocked = true
		slots[item.slot] = names.get(item.slot, item.slot)
	visible = not ids.is_empty()
	text = "Swap kit · %d" % ids.size()
	detail = "Equip the pieces in your pack and store what they replace. Other slots stay as they are."
	if problem:
		detail = problem + "\nReturn incompatible spares to the company before switching."
	elif blocked:
		detail = "Two or more spares share a slot. Return extras to the company satchel before switching."
	detail += "\n\n" + ", ".join(slots.values())
	tooltip_text = detail
