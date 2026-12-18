#!/usr/bin/env node
const { execFileSync } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');

const DEFAULT_REPO_ROOT = path.join(__dirname, '..');
const SEMVER_PATTERN = /^\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$/;
const ROOT_GO_VERSION_PATTERN = /var version = "([^"]*)"/;

const PLUGIN_MANIFESTS = [
  path.join('.codex-plugin', 'plugin.json'),
  path.join('.claude-plugin', 'plugin.json'),
  path.join('.gemini-plugin', 'plugin.json'),
];

const RPK_MANIFEST = path.join('.pkb', 'rpk', 'manifest.json');

function validateVersion(version) {
  if (typeof version !== 'string' || !SEMVER_PATTERN.test(version)) {
    throw new Error(
      `Invalid version "${version}". Expected strict semver without leading "v" (e.g. 0.3.0 or 1.0.0-rc.1).`
    );
  }
  return version;
}

function getVersion(argv = process.argv.slice(2)) {
  const args = argv.filter(arg => !arg.startsWith('--'));
  if (args.length === 0) {
    throw new Error('Usage: node scripts/release.js <version>');
  }
  return validateVersion(args[0]);
}

function assertCleanWorktree(repoRoot = DEFAULT_REPO_ROOT) {
  const status = execFileSync('git', ['status', '--porcelain'], {
    cwd: repoRoot,
    encoding: 'utf8',
  }).trim();
  if (status) {
    throw new Error(
      'Working tree is not clean. Commit or stash existing changes before releasing.'
    );
  }
}

function updatePackageJson(version, repoRoot = DEFAULT_REPO_ROOT) {
  validateVersion(version);
  const pkgPath = path.join(repoRoot, 'package.json');
  const pkg = JSON.parse(fs.readFileSync(pkgPath, 'utf8'));
  pkg.version = version;
  fs.writeFileSync(pkgPath, JSON.stringify(pkg, null, 2) + '\n');
  console.log(`Updated package.json to ${version}`);
}

function updateRootGo(version, repoRoot = DEFAULT_REPO_ROOT) {
  validateVersion(version);
  const rootGoPath = path.join(repoRoot, 'internal', 'cmd', 'root.go');
  const content = fs.readFileSync(rootGoPath, 'utf8');
  if (!ROOT_GO_VERSION_PATTERN.test(content)) {
    throw new Error('Could not find version variable in internal/cmd/root.go');
  }
  const updated = content.replace(ROOT_GO_VERSION_PATTERN, `var version = "${version}"`);
  fs.writeFileSync(rootGoPath, updated);
  console.log(`Updated internal/cmd/root.go to ${version}`);
}

function updatePluginManifests(version, repoRoot = DEFAULT_REPO_ROOT) {
  validateVersion(version);
  for (const relativePath of PLUGIN_MANIFESTS) {
    const manifestPath = path.join(repoRoot, relativePath);
    const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
    manifest.version = version;
    fs.writeFileSync(manifestPath, JSON.stringify(manifest, null, 2) + '\n');
    console.log(`Updated ${relativePath} to ${version}`);
  }
}

function updateRpkManifest(version, repoRoot = DEFAULT_REPO_ROOT) {
  validateVersion(version);
  const manifestPath = path.join(repoRoot, RPK_MANIFEST);
  if (!fs.existsSync(manifestPath)) {
    return false;
  }
  const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
  if (!manifest || typeof manifest !== 'object') {
    return false;
  }
  const capabilities = Array.isArray(manifest.capabilities) ? manifest.capabilities : [];
  let updated = false;
  for (const capability of capabilities) {
    if (
      capability &&
      capability.id === 'plugin:bundle' &&
      capability.inputs &&
      typeof capability.inputs === 'object' &&
      !Array.isArray(capability.inputs)
    ) {
      capability.inputs.version = version;
      updated = true;
    }
  }
  if (updated) {
    fs.writeFileSync(manifestPath, JSON.stringify(manifest, null, 2) + '\n');
    console.log(`Updated ${RPK_MANIFEST} to ${version}`);
  }
  return updated;
}

function readVersions(repoRoot = DEFAULT_REPO_ROOT) {
  const versions = [];

  const pkgPath = path.join(repoRoot, 'package.json');
  const pkg = JSON.parse(fs.readFileSync(pkgPath, 'utf8'));
  versions.push({ file: 'package.json', version: pkg.version });

  const rootGoRel = 'internal/cmd/root.go';
  const rootGoContent = fs.readFileSync(path.join(repoRoot, rootGoRel), 'utf8');
  const rootGoMatch = rootGoContent.match(ROOT_GO_VERSION_PATTERN);
  if (!rootGoMatch) {
    throw new Error('Could not find version variable in internal/cmd/root.go');
  }
  versions.push({ file: rootGoRel, version: rootGoMatch[1] });

  for (const relativePath of PLUGIN_MANIFESTS) {
    const manifestPath = path.join(repoRoot, relativePath);
    const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
    versions.push({
      file: relativePath.replace(/\\/g, '/'),
      version: manifest.version,
    });
  }

  const rpkPath = path.join(repoRoot, RPK_MANIFEST);
  if (fs.existsSync(rpkPath)) {
    const rpkManifest = JSON.parse(fs.readFileSync(rpkPath, 'utf8'));
    const capabilities = Array.isArray(rpkManifest?.capabilities) ? rpkManifest.capabilities : [];
    for (const capability of capabilities) {
      if (
        capability &&
        capability.id === 'plugin:bundle' &&
        capability.inputs &&
        typeof capability.inputs === 'object' &&
        !Array.isArray(capability.inputs) &&
        typeof capability.inputs.version === 'string'
      ) {
        versions.push({
          file: RPK_MANIFEST.replace(/\\/g, '/'),
          version: capability.inputs.version,
        });
      }
    }
  }

  return versions;
}

function verifyVersionConsistency(options = {}) {
  const repoRoot = options.repoRoot || DEFAULT_REPO_ROOT;
  const entries = readVersions(repoRoot);

  let targetVersion;
  if (options.expectedTag !== undefined) {
    if (typeof options.expectedTag !== 'string' || !options.expectedTag.startsWith('v')) {
      throw new Error(`Invalid release tag "${options.expectedTag}". Expected tag format vX.Y.Z.`);
    }
    targetVersion = validateVersion(options.expectedTag.slice(1));
  }
  if (options.expectedVersion !== undefined) {
    const validated = validateVersion(options.expectedVersion);
    if (targetVersion && targetVersion !== validated) {
      throw new Error(
        `Tag version "${targetVersion}" does not match expected version "${validated}".`
      );
    }
    targetVersion = validated;
  }
  if (!targetVersion) {
    targetVersion = validateVersion(entries[0].version);
  }

  const mismatches = entries.filter(entry => entry.version !== targetVersion);
  if (mismatches.length > 0) {
    const details = mismatches
      .map(entry => `  - ${entry.file}: ${JSON.stringify(entry.version)}`)
      .join('\n');
    throw new Error(`Version mismatch (expected ${targetVersion}):\n${details}`);
  }

  return {
    version: targetVersion,
    files: entries,
  };
}

function gitCommit(version, includeRpkManifest, repoRoot = DEFAULT_REPO_ROOT) {
  const status = execFileSync('git', ['status', '--porcelain'], {
    cwd: repoRoot,
    encoding: 'utf8',
  }).trim();
  if (status) {
    const files = [
      'package.json',
      'internal/cmd/root.go',
      ...PLUGIN_MANIFESTS.map(file => file.replace(/\\/g, '/')),
    ];
    if (includeRpkManifest) {
      files.push(RPK_MANIFEST.replace(/\\/g, '/'));
    }
    execFileSync('git', ['add', '--', ...files], { cwd: repoRoot, stdio: 'inherit' });
    execFileSync('git', ['commit', '-m', `release: bump version to ${version}`], {
      cwd: repoRoot,
      stdio: 'inherit',
    });
    console.log(`Committed version bump to ${version}`);
    return true;
  }
  console.log('No changes to commit, using existing commit');
  return false;
}

function assertNotDetachedHead(repoRoot = DEFAULT_REPO_ROOT) {
  try {
    const branch = execFileSync('git', ['symbolic-ref', '--quiet', '--short', 'HEAD'], {
      cwd: repoRoot,
      encoding: 'utf8',
    }).trim();
    if (!branch) {
      throw new Error('empty branch name');
    }
    return branch;
  } catch {
    throw new Error('Refusing to release from detached HEAD; checkout a branch first.');
  }
}

function gitTag(version, repoRoot = DEFAULT_REPO_ROOT) {
  validateVersion(version);
  const tag = `v${version}`;
  execFileSync('git', ['tag', '-a', tag, '-m', `Release ${tag}`], {
    cwd: repoRoot,
    stdio: 'inherit',
  });
  execFileSync('git', ['push', '--atomic', 'origin', 'HEAD', tag], {
    cwd: repoRoot,
    stdio: 'inherit',
  });
  console.log(`Pushed branch HEAD and tag ${tag} atomically`);
  return tag;
}

function runRelease(version, options = {}) {
  const repoRoot = options.repoRoot || DEFAULT_REPO_ROOT;
  validateVersion(version);
  assertNotDetachedHead(repoRoot);
  assertCleanWorktree(repoRoot);
  updatePackageJson(version, repoRoot);
  updateRootGo(version, repoRoot);
  updatePluginManifests(version, repoRoot);
  const rpkUpdated = updateRpkManifest(version, repoRoot);
  verifyVersionConsistency({ repoRoot, expectedVersion: version });
  const committed = gitCommit(version, rpkUpdated, repoRoot);
  const tag = gitTag(version, repoRoot);
  console.log(`\nRelease ${version} created successfully!`);
  return { version, tag, committed, rpkUpdated };
}

function run() {
  const version = getVersion();
  runRelease(version);
}

if (require.main === module) {
  try {
    run();
  } catch (error) {
    console.error(`Release failed: ${error.message}`);
    process.exitCode = 1;
  }
}

module.exports = {
  PLUGIN_MANIFESTS,
  ROOT_GO_VERSION_PATTERN,
  RPK_MANIFEST,
  SEMVER_PATTERN,
  assertCleanWorktree,
  getVersion,
  gitCommit,
  gitTag,
  readVersions,
  runRelease,
  updatePackageJson,
  updatePluginManifests,
  updateRootGo,
  updateRpkManifest,
  validateVersion,
  verifyVersionConsistency,
};
