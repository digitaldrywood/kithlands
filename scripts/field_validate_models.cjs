// Offline asset check. See docs/EXPEDITION_ART.md for the isolated installer.
const fs = require("node:fs");
const path = require("node:path");
const root = path.join(__dirname, "..");
const validator = require(
  path.join(root, "client/tmp/field-tools/node_modules/gltf-validator"),
);

async function check() {
  const dir = path.join(root, "godot/assets");
  const models = fs
    .readdirSync(dir)
    .filter((name) => name.endsWith(".glb"))
    .sort();
  if (!models.length) throw new Error("No GLBs found");
  let errors = 0,
    warnings = 0,
    bytes = 0;
  for (const name of models) {
    const glb = fs.readFileSync(path.join(dir, name));
    bytes += glb.length;
    const { issues } = await validator.validateBytes(glb, {
      uri: name,
      maxIssues: 0,
    });
    errors += issues.numErrors;
    warnings += issues.numWarnings;
    const first = new Map();
    for (const issue of issues.messages) {
      if (issue.severity < 2 && !first.has(issue.code))
        first.set(issue.code, issue);
    }
    for (const issue of first.values()) {
      console.log(
        name,
        issue.severity ? "warning" : "error",
        issue.code,
        issue.pointer,
        issue.message,
      );
    }
  }
  console.log({ models: models.length, bytes, errors, warnings });
  if (errors) process.exitCode = 1;
}
check().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
