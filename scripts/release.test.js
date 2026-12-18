const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const {
  PLUGIN_MANIFESTS,
  RPK_MANIFEST,
  updatePluginManifests,
  updateRpkManifest,
} = require('./release.js');

function createTempRepo(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'gt-release-test-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  return dir;
}

test('updatePluginManifests and updateRpkManifest sync all multi-host manifests and plugin:bundle version', t => {
  const dir = createTempRepo(t);
  for (const relativePath of PLUGIN_MANIFESTS) {
    const filePath = path.join(dir, relativePath);
    fs.mkdirSync(path.dirname(filePath), { recursive: true });
    fs.writeFileSync(filePath, JSON.stringify({ name: 'gitee', version: '0.2.0' }, null, 2) + '\n');
  }

  const rpkPath = path.join(dir, RPK_MANIFEST);
  fs.mkdirSync(path.dirname(rpkPath), { recursive: true });
  fs.writeFileSync(
    rpkPath,
    JSON.stringify(
      {
        schemaVersion: 1,
        capabilities: [
          { id: 'lint:go', inputs: {} },
          { id: 'plugin:bundle', inputs: { name: 'gitee', version: '0.2.0' } },
        ],
      },
      null,
      2
    ) + '\n'
  );

  updatePluginManifests('0.3.0', dir);
  assert.equal(updateRpkManifest('0.3.0', dir), true);

  for (const relativePath of PLUGIN_MANIFESTS) {
    const updated = JSON.parse(fs.readFileSync(path.join(dir, relativePath), 'utf8'));
    assert.equal(updated.version, '0.3.0');
  }

  const rpkManifest = JSON.parse(fs.readFileSync(rpkPath, 'utf8'));
  assert.equal(rpkManifest.capabilities[1].inputs.version, '0.3.0');
});

test('updateRpkManifest handles missing file and malformed capability inputs safely', t => {
  const dir = createTempRepo(t);
  assert.equal(updateRpkManifest('0.3.0', dir), false);

  const rpkPath = path.join(dir, RPK_MANIFEST);
  fs.mkdirSync(path.dirname(rpkPath), { recursive: true });

  fs.writeFileSync(rpkPath, 'null\n');
  assert.equal(updateRpkManifest('0.3.0', dir), false);

  const arrayInputsPayload = JSON.stringify({ capabilities: [{ id: 'plugin:bundle', inputs: [] }] }, null, 2) + '\n';
  fs.writeFileSync(rpkPath, arrayInputsPayload);
  assert.equal(updateRpkManifest('0.3.0', dir), false);
  assert.equal(fs.readFileSync(rpkPath, 'utf8'), arrayInputsPayload);
});
