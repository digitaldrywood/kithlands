// Orthographic panels baked by art/mill_reflections.gd. Use explicit LOD:
// neighboring rays can hit different planes, especially under the bridge.
uniform sampler2D millrace : source_color, repeat_disable, filter_linear_mipmap;
uniform vec2 axle = vec2(1., 0.);
uniform vec3 lanterns[3];
uniform float lamp_power;

vec4 mill_image(vec3 p, vec3 ray, float lod) {
	vec4 image = vec4(0.);
	if (ray.x > .035) {
		// On the far bank, a timber-framed gable stands behind the wheel.
		vec3 wall = p + ray * ((1.75 - p.x) / ray.x);
		vec2 uv = vec2(wall.z + 8., 5.5 - wall.y) / 8.;
		if (uv.x > .01 && uv.x < .99 && uv.y > .01 && uv.y < .74) {
			image = textureLod(millrace, vec2(.5 + uv.x * .5, uv.y), lod);
		}
	}
	// Intersect the visible rim, then undo rotation about the world X axis.
	float rim = ray.x > 0. ? .82 : 1.58;
	float distance_x = (rim - p.x) * sign(ray.x) / max(abs(ray.x), .035);
	if (distance_x > 0. && distance_x < 5.) {
		vec2 offset = p.yz + ray.yz * distance_x - vec2(1.14, -4.);
		if (dot(offset, offset) < 2.2) {
			vec2 local = vec2(dot(offset, axle), dot(offset, vec2(-axle.y, axle.x)));
			vec2 uv = vec2(.25, .5) + vec2(local.y, -local.x) / vec2(6.4, 3.2);
			vec4 wood = textureLod(millrace, uv, lod + .7);
			wood.a *= smoothstep(.04, .21, abs(ray.x));
			image.rgb = mix(image.rgb, wood.rgb, wood.a);
			image.a += wood.a * (1. - image.a);
		}
	}
	// The near rail cuts across the mill image from either approach.
	if (abs(p.z) > 1.1 && p.z * ray.z < 0.) {
		float travel = (abs(p.z) - 1.12) / max(.04, abs(ray.z));
		vec3 rail = p + ray * travel;
		if (abs(rail.x) < 2.36 && rail.y < 1.05) {
			vec2 uv = vec2(.75 + rail.x / 12., .75 + (1.1 - rail.y) / 6.);
			vec4 beam = textureLod(millrace, uv, lod);
			image.rgb = mix(image.rgb, beam.rgb, beam.a);
			image.a += beam.a * (1. - image.a);
		}
	}
	return image;
}
