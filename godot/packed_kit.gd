extends Button

var ids := PackedStringArray()
var detail := ""
var blocked := false


func refresh(inventory: Array, who: String, names: Dictionary) -> void:
	ids.clear()
	var slots := {}
	blocked = false
	for item in inventory:
		if item.get("pack_id", "") != who:
			continue
		ids.append(item.id)
		if slots.has(item.slot):
			blocked = true
		slots[item.slot] = names.get(item.slot, item.slot)
	visible = not ids.is_empty()
	text = "Swap kit · %d" % ids.size()
	detail = "Equip the pieces in your pack and store what they replace. Other slots stay as they are."
	if blocked:
		detail = "Two or more spares share a slot. Return extras to the company satchel before switching."
	detail += "\n\n" + ", ".join(slots.values())
	tooltip_text = detail
