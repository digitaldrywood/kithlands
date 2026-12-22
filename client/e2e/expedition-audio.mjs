// Observe only the game tab's output. No microphone, host volume or mixer changes.
import assert from "node:assert/strict";

export async function meter(page) {
  await page.addInitScript(() => {
    const connect = AudioNode.prototype.connect;
    AudioNode.prototype.connect = function (target, ...args) {
      const result = connect.call(this, target, ...args);
      if (target === this.context.destination) {
        if (window.gameMeter?.context !== this.context) {
          window.gameMeter = this.context.createAnalyser();
          window.gameMeter.fftSize = 4096;
        }
        connect.call(this, window.gameMeter);
      }
      return result;
    };
  });
}

export async function checkAudio(page, shot) {
  const level = async (label, settle = 520) => {
    await page.waitForTimeout(settle);
    const reading = await page.evaluate(async () => {
      const tap = window.gameMeter;
      if (!tap) return { state: "missing" };
      const buffer = new Float32Array(tap.fftSize);
      let peak = 0,
        sum = 0;
      for (let i = 0; i < 12; i++) {
        await new Promise(requestAnimationFrame);
        tap.getFloatTimeDomainData(buffer);
        for (const n of buffer) {
          peak = Math.max(peak, Math.abs(n));
          sum += n * n;
        }
      }
      return {
        state: tap.context.state,
        peak,
        rms: Math.sqrt(sum / (12 * buffer.length)),
      };
    });
    console.log("mix", label, JSON.stringify(reading));
    assert.equal(reading.state, "running", label);
    return reading;
  };
  const sound = async (label) => {
    const reading = await level(label);
    assert(reading.rms > 0.0001 && reading.peak < 1, label);
  };
  const quiet = async (label) =>
    assert((await level(label, 1200)).peak < 0.0001, label);
  await page.keyboard.press("F9");
  await shot("settings");
  await sound("after keyboard input");
  const toggle = async (index) => {
    await page.mouse.click(701, 365 + index * 57);
  };
  await toggle(0);
  await quiet("master off");
  await toggle(0);
  await toggle(3);
  await toggle(1);
  await sound("ambience only");
  await toggle(2);
  await quiet("all three channels off");
  // Isolate the short tap when opening Credits. Use a longer analyser
  // history so a slow render frame does not swallow the entire transient.
  await toggle(3);
  await page.evaluate(() => {
    window.gameMeter.fftSize = 32768;
  });
  await quiet("effects at rest");
  await page.mouse.click(316, 68);
  const tap = await level("effects only", 180);
  assert(tap.peak > 0.0001 && tap.peak < 1, "credits tap");
  await shot("effects");
  await page.mouse.click(316, 68);
  await page.evaluate(() => {
    window.gameMeter.fftSize = 4096;
  });
  await toggle(3);
  await toggle(1);
  await sound("music only");
  await toggle(2);
  await toggle(3);
  await shot("restored");
  await page.keyboard.press("Escape");
  await sound("back in field");
  await page.keyboard.press("v");
  await quiet("field mute");
  await page.keyboard.press("v");
  await sound("field restored");
}
