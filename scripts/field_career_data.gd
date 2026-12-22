extends RefCounted
## Fixture cards follow the same trait inheritance as the Go roster.
const SHARED := "res://../shared/"


const SLOTS := [
	"off_hand",
	"main_hand",
	"head",
	"shoulders",
	"waist",
	"legs",
	"feet",
	"neck",
	"wrists",
	"body",
	"hands",
	"cloak"
]


static func roster() -> Array:
	var folder := ProjectSettings.globalize_path(SHARED)
	return JSON.parse_string(FileAccess.get_file_as_string(folder.path_join("field_roster.json")))


static func classes(heroes: Array) -> Dictionary:
	var cards := {}
	for hero in heroes:
		cards[hero.trait] = hero
	var folder := ProjectSettings.globalize_path(SHARED)
	var variants: Array = JSON.parse_string(
		FileAccess.get_file_as_string(folder.path_join("field_classes.json"))
	)
	for variant in variants:
		var card: Dictionary = variant.duplicate()
		card.role = cards[variant.trait].role
		card.starter_armor = variant.get("starter_armor", variant.armor_type)
		cards[variant.id] = card
	return cards


static func fitted(card: Dictionary) -> Array:
	var kit := []
	for slot in SLOTS:
		kit.append(
			{
				"equipped": true,
				"slot": slot,
				"role": card.role,
				"level": 10,
				"rarity": "epic",
				"armor_type": card.starter_armor if slot != "neck" else ""
			}
		)
	return kit
