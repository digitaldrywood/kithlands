extends Button

var ids := PackedStringArray()
var review_ids := PackedStringArray()
var detail := ""
var blocked := false


func _piece(item: Dictionary) -> String:
	return item.name + (" +%d" % item.upgrade if item.get("upgrade") else "")


func refresh(inventory: Array, who: String, names: Dictionary, worn: Dictionary) -> void:
	ids.clear()
	var slots := {}
	review_ids.clear()
	var rows := PackedStringArray()
	var problems := PackedStringArray()
	blocked = false
	for item in inventory:
		if item.get("pack_id", "") != who:
			continue
		ids.append(item.id)
		var prior: Dictionary = worn.get(item.slot, {})
		review_ids.append(item.id)
		review_ids.append(prior.get("id", ""))
		var label: String = names.get(item.slot, item.slot)
		var row := label + "   ·   " + _piece(item)
		if item.get("requirement"):
			problems.append(_piece(item) + " · " + item.requirement)
		if slots.get(item.slot, 0) == 1:
			problems.append("Keep only one spare for " + label + ".")
		slots[item.slot] = slots.get(item.slot, 0) + 1
		if prior:
			row += "\nTo pack   ·   " + _piece(prior)
		rows.append(row)
	blocked = not problems.is_empty()
	visible = not ids.is_empty()
	text = "Swap kit · %d" % ids.size()
	detail = "Equip these pieces. Other slots stay unchanged."
	if blocked:
		detail = "\n".join(problems) + "\nReturn extras or incompatible pieces to company bags."
	tooltip_text = detail
	detail += "\n\n" + "\n\n".join(rows)
