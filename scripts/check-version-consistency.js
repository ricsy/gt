#!/usr/bin/env node
const path = require('node:path');
const { verifyVersionConsistency } = require('./release.js');

function parseArgs(argv = process.argv.slice(2)) {
  const options = {
    repoRoot: path.join(__dirname, '..'),
    expectedTag: undefined,
    expectedVersion: undefined,
    help: false,
  };

  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    if (arg === '--root') {
      const value = argv[++i];
      if (!value) {
        throw new Error('--root requires a directory path');
      }
      options.repoRoot = path.resolve(value);
    } else if (arg === '--tag') {
      const value = argv[++i];
      if (!value) {
        throw new Error('--tag requires a release tag (e.g. v0.2.0)');
      }
      options.expectedTag = value;
    } else if (arg === '--version') {
      const value = argv[++i];
      if (!value) {
        throw new Error('--version requires a semver string (e.g. 0.2.0)');
      }
      options.expectedVersion = value;
    } else if (arg === '--help' || arg === '-h') {
      options.help = true;
    } else {
      throw new Error(`Unknown argument: ${arg}`);
    }
  }

  return options;
}

function main(argv = process.argv.slice(2)) {
  const options = parseArgs(argv);
  if (options.help) {
    console.log(
      [
        'Usage: node scripts/check-version-consistency.js [options]',
        '',
        'Options:',
        '  --root <path>       Repository root (default: repo root)',
        '  --tag <vX.Y.Z>      Require all version files to match this release tag',
        '  --version <X.Y.Z>   Require all version files to match this version',
        '  -h, --help          Show this help',
      ].join('\n')
    );
    return 0;
  }

  const result = verifyVersionConsistency({
    repoRoot: options.repoRoot,
    expectedTag: options.expectedTag,
    expectedVersion: options.expectedVersion,
  });
  console.log(
    `Version consistency verified (${result.version}) across ${result.files.length} files.`
  );
  return 0;
}

if (require.main === module) {
  try {
    process.exitCode = main();
  } catch (error) {
    console.error(`Version consistency check failed: ${error.message}`);
    process.exitCode = 1;
  }
}

module.exports = { main, parseArgs };
