const test = require('node:test');
const assert = require('node:assert/strict');
const { execFileSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const {
  PLUGIN_MANIFESTS,
  RPK_MANIFEST,
  assertCleanWorktree,
  getVersion,
  runRelease,
  updatePluginManifests,
  updateRootGo,
  updateRpkManifest,
  validateVersion,
  verifyVersionConsistency,
} = require('./release.js');
const { main: checkVersionMain } = require('./check-version-consistency.js');

function createTempDir(t, prefix = 'gt-release-test-') {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), prefix));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  return dir;
}

function writeRepoFixture(dir, version = '0.2.0', { includeRpk = true } = {}) {
  fs.writeFileSync(
    path.join(dir, 'package.json'),
    JSON.stringify({ name: 'gt', version }, null, 2) + '\n'
  );

  const rootGoPath = path.join(dir, 'internal', 'cmd', 'root.go');
  fs.mkdirSync(path.dirname(rootGoPath), { recursive: true });
  fs.writeFileSync(rootGoPath, `package cmd\n\nvar version = "${version}"\n`);

  for (const relativePath of PLUGIN_MANIFESTS) {
    const filePath = path.join(dir, relativePath);
    fs.mkdirSync(path.dirname(filePath), { recursive: true });
    fs.writeFileSync(filePath, JSON.stringify({ name: 'gitee', version }, null, 2) + '\n');
  }

  if (includeRpk) {
    const rpkPath = path.join(dir, RPK_MANIFEST);
    fs.mkdirSync(path.dirname(rpkPath), { recursive: true });
    fs.writeFileSync(
      rpkPath,
      JSON.stringify(
        {
          schemaVersion: 1,
          capabilities: [
            { id: 'lint:go', inputs: {} },
            { id: 'plugin:bundle', inputs: { name: 'gitee', version } },
          ],
        },
        null,
        2
      ) + '\n'
    );
  }
}

function git(cwd, args) {
  return execFileSync('git', args, { cwd, encoding: 'utf8' }).trim();
}

function createTempGitRepoWithRemote(t, version = '0.2.0') {
  const sandbox = createTempDir(t, 'gt-release-git-');
  const remoteDir = path.join(sandbox, 'remote.git');
  const repoDir = path.join(sandbox, 'repo');
  const emptyHooksDir = path.join(sandbox, 'empty-hooks');

  fs.mkdirSync(remoteDir, { recursive: true });
  fs.mkdirSync(repoDir, { recursive: true });
  fs.mkdirSync(emptyHooksDir, { recursive: true });

  git(remoteDir, ['init', '--bare', '--initial-branch=main']);
  git(repoDir, ['init', '--initial-branch=main']);
  git(repoDir, ['config', 'user.name', 'Release Test']);
  git(repoDir, ['config', 'user.email', 'release-test@example.com']);
  git(repoDir, ['config', 'commit.gpgsign', 'false']);
  git(repoDir, ['config', 'tag.gpgsign', 'false']);
  // 隔离宿主机全局 Git hooks，确保端到端测试确定性运行。
  git(repoDir, ['config', 'core.hooksPath', emptyHooksDir]);
  git(repoDir, ['remote', 'add', 'origin', remoteDir]);

  writeRepoFixture(repoDir, version);
  git(repoDir, ['add', '.']);
  git(repoDir, ['commit', '-m', 'chore: initial fixture']);
  git(repoDir, ['push', '-u', 'origin', 'main']);

  return { repoDir, remoteDir };
}

test('validateVersion enforces strict semver without leading v prefix', () => {
  for (const valid of ['0.2.0', '1.2.3', '2.0.0-rc.1', '1.0.0-alpha.beta.1']) {
    assert.equal(validateVersion(valid), valid);
    assert.equal(getVersion([valid]), valid);
  }

  for (const invalid of [
    '',
    'v0.2.0',
    'V1.0.0',
    '0.2',
    '0.2.0.1',
    '0.2.0+build.1',
    '0.2.0; echo pwned',
    'not-a-version',
  ]) {
    assert.throws(() => validateVersion(invalid), /Invalid version/);
  }

  assert.throws(() => getVersion([]), /Usage:/);
});

test('updatePluginManifests and updateRpkManifest sync all multi-host manifests and plugin:bundle version', t => {
  const dir = createTempDir(t);
  writeRepoFixture(dir, '0.2.0');

  updatePluginManifests('0.3.0', dir);
  assert.equal(updateRpkManifest('0.3.0', dir), true);

  for (const relativePath of PLUGIN_MANIFESTS) {
    const updated = JSON.parse(fs.readFileSync(path.join(dir, relativePath), 'utf8'));
    assert.equal(updated.version, '0.3.0');
  }

  const rpkManifest = JSON.parse(fs.readFileSync(path.join(dir, RPK_MANIFEST), 'utf8'));
  assert.equal(rpkManifest.capabilities[1].inputs.version, '0.3.0');
});

test('updateRpkManifest handles missing file and malformed capability inputs safely', t => {
  const dir = createTempDir(t);
  assert.equal(updateRpkManifest('0.3.0', dir), false);

  const rpkPath = path.join(dir, RPK_MANIFEST);
  fs.mkdirSync(path.dirname(rpkPath), { recursive: true });

  fs.writeFileSync(rpkPath, 'null\n');
  assert.equal(updateRpkManifest('0.3.0', dir), false);

  const arrayInputsPayload =
    JSON.stringify({ capabilities: [{ id: 'plugin:bundle', inputs: [] }] }, null, 2) + '\n';
  fs.writeFileSync(rpkPath, arrayInputsPayload);
  assert.equal(updateRpkManifest('0.3.0', dir), false);
  assert.equal(fs.readFileSync(rpkPath, 'utf8'), arrayInputsPayload);
});

test('updateRootGo replaces version variable and throws when pattern is missing', t => {
  const dir = createTempDir(t);
  const rootGoPath = path.join(dir, 'internal', 'cmd', 'root.go');
  fs.mkdirSync(path.dirname(rootGoPath), { recursive: true });

  fs.writeFileSync(rootGoPath, 'package cmd\n\nvar version = "0.2.0"\n');
  updateRootGo('0.3.0', dir);
  assert.equal(fs.readFileSync(rootGoPath, 'utf8'), 'package cmd\n\nvar version = "0.3.0"\n');

  fs.writeFileSync(rootGoPath, 'package cmd\n\nconst appVersion = "0.2.0"\n');
  assert.throws(() => updateRootGo('0.3.0', dir), /Could not find version variable/);
});

test('verifyVersionConsistency checks all manifests, root.go, and optional release tag', t => {
  const dir = createTempDir(t);
  writeRepoFixture(dir, '0.2.0');

  const ok = verifyVersionConsistency({ repoRoot: dir, expectedTag: 'v0.2.0' });
  assert.equal(ok.version, '0.2.0');
  assert.equal(ok.files.length, 6);
  assert.equal(checkVersionMain(['--root', dir, '--tag', 'v0.2.0']), 0);

  // Tag 与文件版本不一致
  assert.throws(
    () => verifyVersionConsistency({ repoRoot: dir, expectedTag: 'v0.2.1' }),
    /Version mismatch \(expected 0\.2\.1\)/
  );

  // 非法 tag 格式
  assert.throws(
    () => verifyVersionConsistency({ repoRoot: dir, expectedTag: '0.2.0' }),
    /Invalid release tag/
  );

  // 插件清单版本漂移
  const geminiPath = path.join(dir, '.gemini-plugin', 'plugin.json');
  fs.writeFileSync(geminiPath, JSON.stringify({ name: 'gitee', version: '0.1.9' }, null, 2) + '\n');
  assert.throws(
    () => verifyVersionConsistency({ repoRoot: dir }),
    /\.gemini-plugin\/plugin\.json/
  );

  // root.go 版本漂移
  fs.writeFileSync(geminiPath, JSON.stringify({ name: 'gitee', version: '0.2.0' }, null, 2) + '\n');
  fs.writeFileSync(
    path.join(dir, 'internal', 'cmd', 'root.go'),
    'package cmd\n\nvar version = "0.1.0"\n'
  );
  assert.throws(() => verifyVersionConsistency({ repoRoot: dir }), /internal\/cmd\/root\.go/);
});

test('runRelease rejects dirty working tree and invalid version before mutating files', t => {
  const { repoDir, remoteDir } = createTempGitRepoWithRemote(t, '0.2.0');
  const headBefore = git(repoDir, ['rev-parse', 'HEAD']);

  // 非法版本拒绝
  assert.throws(() => runRelease('v0.3.0', { repoRoot: repoDir }), /Invalid version/);

  // 脏工作区拒绝（未追踪文件）
  fs.writeFileSync(path.join(repoDir, 'scratch.txt'), 'dirty\n');
  assert.throws(() => assertCleanWorktree(repoDir), /Working tree is not clean/);
  assert.throws(() => runRelease('0.3.0', { repoRoot: repoDir }), /Working tree is not clean/);

  // 确认未改动任何版本文件，也未创建本地或远端 tag
  assert.equal(JSON.parse(fs.readFileSync(path.join(repoDir, 'package.json'), 'utf8')).version, '0.2.0');
  assert.equal(git(repoDir, ['rev-parse', 'HEAD']), headBefore);
  assert.equal(git(remoteDir, ['tag', '-l']), '');
});

test('runRelease bumps all versions, commits, tags, and pushes both branch HEAD and tag without divergence', t => {
  const { repoDir, remoteDir } = createTempGitRepoWithRemote(t, '0.2.0');

  const result = runRelease('0.3.0-rc.1', { repoRoot: repoDir });
  assert.equal(result.version, '0.3.0-rc.1');
  assert.equal(result.tag, 'v0.3.0-rc.1');
  assert.equal(result.committed, true);
  assert.equal(result.rpkUpdated, true);

  // 所有受检文件版本严格一致
  const verified = verifyVersionConsistency({
    repoRoot: repoDir,
    expectedTag: 'v0.3.0-rc.1',
  });
  assert.equal(verified.version, '0.3.0-rc.1');

  // 提交后工作区干净
  assertCleanWorktree(repoDir);

  // 远端分支 HEAD 与本地 HEAD、远端 annotated tag 指向同一提交（无分叉）
  const localHead = git(repoDir, ['rev-parse', 'HEAD']);
  const remoteMain = git(remoteDir, ['rev-parse', 'refs/heads/main']);
  const remoteTagCommit = git(remoteDir, ['rev-parse', 'refs/tags/v0.3.0-rc.1^{commit}']);
  const commitSubject = git(repoDir, ['log', '-1', '--pretty=%s']);

  assert.equal(commitSubject, 'release: bump version to 0.3.0-rc.1');
  assert.equal(remoteMain, localHead);
  assert.equal(remoteTagCommit, localHead);
});
