const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const test = require("node:test");

const {
  formatOpenApiJson,
  helpText,
  parseArgs,
  syncOpenApiJson,
  writeFileAtomically,
  writeIfChanged,
} = require("./sync-openapi-json");
const { DownloadError, UsageError } = require("./compare-api-docs");

test("parseArgs supports config, root, and output overrides [tc-010-1]", () => {
  const parsed = parseArgs(["--config", "custom.json", "--root", "repo", "--output", "spec.json"]);

  assert.deepEqual(parsed, {
    configPath: "custom.json",
    root: "repo",
    outputPath: "spec.json",
  });
});

test("parseArgs handles help flag and rejects missing values or unknown flags [tc-010-2]", () => {
  assert.equal(parseArgs(["-h"]).help, true);
  assert.equal(parseArgs(["--help"]).help, true);
  assert.match(helpText(), /Usage: node scripts\/sync-openapi-json\.js/);

  for (const args of [["--config"], ["--root"], ["--output"], ["--unknown"]]) {
    assert.throws(() => parseArgs(args), UsageError);
  }
});

test("formatOpenApiJson produces stable pretty JSON with trailing newline [tc-010-1]", () => {
  assert.equal(
    formatOpenApiJson({ swagger: "2.0", info: { title: "demo" } }),
    '{\n  "swagger": "2.0",\n  "info": {\n    "title": "demo"\n  }\n}\n',
  );
});

test("writeIfChanged only rewrites files when content changes [tc-010-1]", (t) => {
  const tempDir = fs.mkdtempSync(path.join(os.tmpdir(), "sync-openapi-write-"));
  t.after(() => fs.rmSync(tempDir, { recursive: true, force: true }));
  const filePath = path.join(tempDir, "api.json");

  assert.equal(writeIfChanged(filePath, "first\n"), true);
  assert.equal(writeIfChanged(filePath, "first\n"), false);
  assert.equal(writeIfChanged(filePath, "second\n"), true);
  assert.equal(fs.readFileSync(filePath, "utf8"), "second\n");
  assert.deepEqual(fs.readdirSync(tempDir), ["api.json"]);
});

test("writeFileAtomically cleans up temp file when rename fails [tc-010-3]", (t) => {
  const tempDir = fs.mkdtempSync(path.join(os.tmpdir(), "sync-openapi-atomic-"));
  t.after(() => fs.rmSync(tempDir, { recursive: true, force: true }));

  // 目标路径设为已存在的非空目录，触发 renameSync 失败并验证无临时文件残留。
  const blockingDir = path.join(tempDir, "api.json");
  fs.mkdirSync(blockingDir);
  fs.writeFileSync(path.join(blockingDir, "keep"), "1");

  assert.throws(() => writeFileAtomically(blockingDir, '{"swagger":"2.0"}\n'));
  assert.deepEqual(fs.readdirSync(tempDir), ["api.json"]);
});

test("syncOpenApiJson writes the fetched spec to configured localPath [tc-010-1]", async (t) => {
  const tempDir = fs.mkdtempSync(path.join(os.tmpdir(), "sync-openapi-run-"));
  t.after(() => fs.rmSync(tempDir, { recursive: true, force: true }));
  const expected = { swagger: "2.0", paths: { "/v5/user": { get: {} } } };

  const result = await syncOpenApiJson({
    rootDir: tempDir,
    loadConfig: () => ({
      openapi: { localPath: "data/api-1.json" },
    }),
    fetchOpenApiJson: async () => expected,
  });

  assert.equal(result.updated, true);
  assert.equal(result.outputPath, path.join(tempDir, "data", "api-1.json"));
  assert.deepEqual(JSON.parse(fs.readFileSync(result.outputPath, "utf8")), expected);

  const second = await syncOpenApiJson({
    rootDir: tempDir,
    loadConfig: () => ({
      openapi: { localPath: "data/api-1.json" },
    }),
    fetchOpenApiJson: async () => expected,
  });

  assert.equal(second.updated, false);

  const customOut = await syncOpenApiJson({
    rootDir: tempDir,
    outputPath: "custom/spec.json",
    loadConfig: () => ({
      openapi: { localPath: "data/api-1.json" },
    }),
    fetchOpenApiJson: async () => expected,
  });
  assert.equal(customOut.updated, true);
  assert.equal(customOut.outputPath, path.join(tempDir, "custom", "spec.json"));
});

test("syncOpenApiJson propagates fetch error without creating target file [tc-010-3]", async (t) => {
  const tempDir = fs.mkdtempSync(path.join(os.tmpdir(), "sync-openapi-err-"));
  t.after(() => fs.rmSync(tempDir, { recursive: true, force: true }));
  const targetPath = path.join(tempDir, "data", "api-1.json");

  await assert.rejects(
    () =>
      syncOpenApiJson({
        rootDir: tempDir,
        loadConfig: () => ({
          openapi: { localPath: "data/api-1.json" },
        }),
        fetchOpenApiJson: async () => {
          throw new DownloadError("network timeout");
        },
      }),
    (error) => error instanceof DownloadError && /network timeout/.test(error.message),
  );
  assert.equal(fs.existsSync(targetPath), false);
});

test("syncOpenApiJson rejects non-2xx, invalid JSON, and missing paths from remote fetch without clobbering existing file [tc-010-3]", async (t) => {
  const tempDir = fs.mkdtempSync(path.join(os.tmpdir(), "sync-openapi-badjson-"));
  t.after(() => fs.rmSync(tempDir, { recursive: true, force: true }));

  const targetPath = path.join(tempDir, "data", "api-1.json");
  fs.mkdirSync(path.dirname(targetPath), { recursive: true });
  const baseline = '{"swagger":"2.0","paths":{}}\n';
  fs.writeFileSync(targetPath, baseline);

  const configPath = path.join(tempDir, "config.json");
  fs.writeFileSync(
    configPath,
    JSON.stringify({
      openapi: {
        localPath: "data/api-1.json",
        live: { directUrl: "https://gitee.com/api/v5/swagger_doc.json" },
      },
    }),
  );

  const originalFetch = global.fetch;
  t.after(() => {
    global.fetch = originalFetch;
  });

  // HTTP 503，同时校验 fetch 传入超时 AbortSignal
  let receivedSignal;
  global.fetch = async (_url, init) => {
    receivedSignal = init?.signal;
    return { ok: false, status: 503 };
  };
  await assert.rejects(
    () => syncOpenApiJson({ rootDir: tempDir, configPath }),
    (error) => error instanceof DownloadError && /HTTP 503/.test(error.message),
  );
  assert.ok(receivedSignal instanceof AbortSignal);

  // 非法 JSON 响应
  global.fetch = async () => ({
    ok: true,
    status: 200,
    json: async () => {
      throw new SyntaxError("Unexpected token < in JSON");
    },
  });
  await assert.rejects(
    () => syncOpenApiJson({ rootDir: tempDir, configPath }),
    (error) => error instanceof DownloadError && /did not return valid OpenAPI JSON/.test(error.message),
  );

  // 缺少顶层 paths 对象
  global.fetch = async () => ({
    ok: true,
    status: 200,
    json: async () => ({ swagger: "2.0" }),
  });
  await assert.rejects(
    () => syncOpenApiJson({ rootDir: tempDir, configPath }),
    (error) => error instanceof DownloadError && /missing top-level paths object/.test(error.message),
  );

  assert.equal(fs.readFileSync(targetPath, "utf8"), baseline);
});
