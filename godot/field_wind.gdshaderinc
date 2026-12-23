vec3 plant_motion(mat3 model, vec3 point, float height, float seconds, float strength, float sway, bool woody){
	float gust=sin(seconds*1.5+point.z*1.7+point.x);
	float flex=woody ? 0. : smoothstep(.04,.54,height)*(1.-smoothstep(.9,1.6,height));
	float crown=sway*smoothstep(1.,4.,height)*.048;
	float eddy=sin(seconds*3.8+point.x*3.);
	float force=.64+.42*gust+.13*eddy;
	float drift=strength*(.042*flex+crown)*force;
	vec3 wind=vec3(drift,0.,drift*.45)*length(model[1]);
	return inverse(model)*wind;
}
