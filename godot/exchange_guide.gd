extends RefCounted
## Interpret the active station and merchant quotes supplied by the field.


static func workshop(bag, e: Dictionary, lines: PackedStringArray) -> void:
	if bag.category == 2:
		lines.append(e.specialty)
		if e.get("choice"):
			var prefix: String = "school:" + e.name + ":"
			if e.path != "Maker":
				bag._action(prefix + "maker", "Train Maker")
			if e.path != "Broker":
				bag._alternate(prefix + "broker", "Train Broker")
		lines.append("[color=#f3ce87]Recipes[/color]")
		for recipe in bag._array("recipes"):
			if recipe.profession == e.name:
				lines.append("Lv %d    %s" % [recipe.level, recipe.name])
		return
	if e.get("description"):
		lines.append(e.description)
	lines.append("[color=#f3ce87]Ingredients[/color]\n" + e.ingredients)
	for profession in bag._array("professions"):
		if profession.name == e.profession:
			lines.append("Your %s level    %d" % [e.profession, profession.level])
	if e.station != bag.state.get("station", ""):
		lines.append("Visit %s to make this recipe." % e.station_name)
	bag._action("make:" + e.id, "Craft" if e.can_make else "Requirements unmet", e.can_make)


static func trade(bag, e: Dictionary, lines: PackedStringArray) -> void:
	if bag.category == 2:
		bag._surplus(lines)
		return
	var state: Dictionary = bag.state
	if bag.category == 3:
		lines.append("[color=#f3ce87]Reward[/color]   " + e.reward)
		lines.append("Guild seals held   %d" % state.get("seals", 0))
		bag._action("order:" + e.id, "Exchange" if e.ready else e.progress, e.ready)
		return
	var buy: bool = bag.category == 0
	var merchant: bool = state.get("vendor", false)
	lines.append(state.get("market", "Visit a merchant to trade."))
	if not buy:
		lines.append("Carry   %d" % e.quantity)
	bag._action(
		("buy:" if buy else "sell:") + e.id,
		("Buy" if buy else "Sell one") + "    ·    %d gold" % e.value,
		merchant and not state.combat and (not buy or state.gold >= e.value)
	)
