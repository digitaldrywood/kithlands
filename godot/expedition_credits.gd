extends RichTextLabel
## Use the running engine's own notices so platform changes travel with it.


func _ready() -> void:
	hide()
	selection_enabled = true
	add_theme_color_override("default_color", Color("f0e5ce"))
	add_theme_constant_override("line_separation", 3)


func open() -> void:
	show()
	if text.is_empty():
		text = notices()
	scroll_to_line(0)


static func notices() -> String:
	var lines := PackedStringArray(
		[
			"K I T H L A N D S     /     E X P E D I T I O N",
			"",
			"Built with Godot, Blender and Go.",
			"Original music    ·    Between the Reeds",
			"",
			"TYPEFACE    ·    CINZEL",
			preload("res://type/cinzel_notice.gd").OFL,
			"Godot Engine   " + Engine.get_version_info().string,
			"https://godotengine.org/license/",
			"",
			Engine.get_license_text(),
			"",
			"ENGINE COMPONENTS"
		]
	)
	for component in Engine.get_copyright_info():
		lines.append("\n" + component.name)
		for part in component.parts:
			for author in part.copyright:
				lines.append("Copyright " + author)
			lines.append("License    " + part.license)
	lines.append("\nLICENSE TEXTS")
	var licenses := Engine.get_license_info()
	for key in licenses:
		lines.append("\n" + key + "\n")
		lines.append(licenses[key])
	return "\n".join(lines)
