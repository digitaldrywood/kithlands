import assert from "node:assert/strict";
import { mkdtemp, readFile, rmdir } from "node:fs/promises";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { chromium } from "@playwright/test";
import { closeProofBrowser } from "./expedition-cleanup.mjs";

const source = await readFile(
  new URL("../../godot/reef_current.gdshader", import.meta.url),
  "utf8",
);
const functions = source.match(
  /vec2 rise\([\s\S]*?(?=varying vec3 pigment)/,
)[0];
const steer = source.match(/vec2 climb =[\s\S]*?(?=ascent \+=)/)[0];
const dir = await mkdtemp(
  fileURLToPath(new URL("../tmp/shoal-", import.meta.url)),
);
const context = await chromium.launchPersistentContext(join(dir, "profile"), {
  headless: true,
  ...(process.platform === "darwin"
    ? { channel: "chrome", args: ["--use-angle=metal"] }
    : {}),
});
try {
  const page = await context.newPage();
  const data = await page.evaluate(
    ({ functions, steer }) => {
      const gl = document.createElement("canvas").getContext("webgl2");
      const program = gl.createProgram();
      function attach(type, body) {
        const part = gl.createShader(type);
        gl.shaderSource(
          part,
          "#version 300 es\nprecision highp float;\n" + body,
        );
        gl.compileShader(part);
        if (!gl.getShaderParameter(part, gl.COMPILE_STATUS))
          throw Error(gl.getShaderInfoLog(part));
        gl.attachShader(program, part);
      }
      attach(
        gl.VERTEX_SHADER,
        `void main(){
      gl_Position=vec4(gl_VertexID==1?3.:-1.,gl_VertexID==2?3.:-1.,0.,1.);
    }`,
      );
      attach(
        gl.FRAGMENT_SHADER,
        functions +
          `
      out vec4 sample_out;
      void main(){
        int row=int(gl_FragCoord.y);
        float x=(floor(gl_FragCoord.x)-100.)*.002;
        vec3 center=vec3(x,0.,1.), eye=vec3(0.,0.,10.), velocity=vec3(1.,0.,0.);
        vec4 a=vec4(-1.35,0.,0.,1.), b=vec4(1.35,0.,0.,1.);
        vec4 field_lead=row==0||row==2?a:vec4(0.);
        vec4 field_second=row==0?b:vec4(0.), field_third=vec4(0.), field_mark=vec4(0.);
        vec4 residents[2];
        a.w=row==1?.82:1.;
        b.w=a.w;
        residents[0]=a;
        residents[1]=b;
        int resident_count=row==1?2:0;
        float lift=1.6;
        ${steer}
        float left=row==1?clear_face(center,a,eye):lift*rise(center,velocity,field_lead,eye).x;
        float right=row==1?clear_face(center,b,eye):lift*rise(center,velocity,field_second,eye).x;
        float extra=lift*climb.x-max(left,right);
        sample_out=vec4(.5+.5*clamp(lift*climb.y,-.52,.52),extra*5.,extra<-.00001?1.:0.,1.);
      }`,
      );
      gl.linkProgram(program);
      if (!gl.getProgramParameter(program, gl.LINK_STATUS))
        throw Error(gl.getProgramInfoLog(program));
      gl.useProgram(program);
      gl.disable(gl.DITHER);
      gl.drawArrays(gl.TRIANGLES, 0, 3);
      const pixels = new Uint8Array(201 * 4 * 4);
      gl.readPixels(0, 0, 201, 4, gl.RGBA, gl.UNSIGNED_BYTE, pixels);
      if (gl.getError()) throw Error("WebGL readback failed");
      return Array.from(pixels);
    },
    { functions, steer },
  );
  for (const [row, label] of [
    "party",
    "residents",
    "solo",
    "clear",
  ].entries()) {
    const samples = data.slice(row * 804, (row + 1) * 804);
    const pitch = samples
      .filter((_, i) => i % 4 === 0)
      .map((v) => (Math.atan(v / 127.5 - 1) * 180) / Math.PI);
    const jump = Math.max(
      ...pitch.slice(1).map((v, i) => Math.abs(v - pitch[i])),
    );
    const extra = Math.max(...samples.filter((_, i) => i % 4 === 1)) / 1275;
    console.log(label, { jump, extra });
    assert(samples.every((v, i) => i % 4 !== 2 || v === 0));
    if (row < 2) {
      assert(pitch[0] < -15 && pitch.at(-1) > 15);
      assert(jump < 3);
      assert(extra > 0 && extra < 0.06);
    } else {
      assert.equal(extra, 0);
      if (row === 3) assert(Math.max(...pitch.map(Math.abs)) < 0.3);
    }
  }
} finally {
  await closeProofBrowser(context, dir);
  await rmdir(dir);
}
