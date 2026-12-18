const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const test = require("node:test");

const {
  DownloadError,
  UsageError,
  collectOpenApiOperations,
  compareApiDocs,
  createDefaultConfig,
  fetchOfficialOpenApiJson,
  formatFindings,
  getLiveOpenApiUrl,
  getLiveOpenApiUrlFromNetwork,
  loadConfig,
  normalizeGoPath,
  normalizeOpenApiPath,
  schemaPropertyNames,
} = require("./compare-api-docs");

test("normalizes OpenAPI and Go endpoint templates into comparable paths", () => {
  const config = createDefaultConfig();

  assert.deepEqual(normalizeOpenApiPath("/v5/repos/{owner}/{repo}/issues", config), {
    normalizedPath: "/repos/{param1}/{param2}/issues",
    params: ["owner", "repo"],
  });

  assert.deepEqual(normalizeGoPath("/repos/%s/%s/issues"), {
    normalizedPath: "/repos/{param1}/{param2}/issues",
    params: ["arg1", "arg2"],
  });
});

test("collects OpenAPI operations with sorted parameters", () => {
  const config = createDefaultConfig();
  const spec = {
    paths: {
      "/v5/repos/{owner}/{repo}/issues": {
        get: {
          parameters: [
            { name: "repo", in: "path" },
            { name: "owner", in: "path" },
            { name: "state", in: "query" },
          ],
        },
      },
    },
  };

  assert.deepEqual(collectOpenApiOperations(spec, config), [
    {
      method: "GET",
      normalizedPath: "/repos/{param1}/{param2}/issues",
      originalPath: "/v5/repos/{owner}/{repo}/issues",
      parameters: [
        { in: "path", name: "owner" },
        { in: "path", name: "repo" },
        { in: "query", name: "state" },
      ],
      pathParams: ["owner", "repo"],
    },
  ]);
});

test("filters configured OpenAPI parameters that are handled outside request structs", () => {
  const config = createDefaultConfig();
  const spec = {
    paths: {
      "/v5/user": {
        get: {
          parameters: [
            { name: "access_token", in: "query" },
            { name: "page", in: "query" },
          ],
        },
      },
    },
  };

  assert.deepEqual(collectOpenApiOperations(spec, config), [
    {
      method: "GET",
      normalizedPath: "/user",
      originalPath: "/v5/user",
      parameters: [{ in: "query", name: "page" }],
      pathParams: [],
    },
  ]);
});

test("compares endpoints and parameters deterministically", () => {
  const config = createDefaultConfig();
  const openApi = {
    paths: {
      "/v5/repos/{owner}/{repo}/issues": {
        get: {
          parameters: [
            { name: "owner", in: "path" },
            { name: "repo", in: "path" },
            { name: "state", in: "query" },
          ],
        },
      },
    },
  };
  const go = {
    endpoints: [
      {
        group: "Issues",
        action: "List",
        method: "POST",
        path: "/repos/%s/%s/issues",
      },
      {
        group: "Extra",
        action: "List",
        method: "GET",
        path: "/extra",
      },
    ],
    requestStructs: {
      ListIssuesOptions: {
        fields: [{ name: "Page", paramName: "page" }],
      },
    },
    directCalls: [{ file: "pkg/api/issue.go", line: 10, method: "GET", path: "path" }],
  };

  const findings = compareApiDocs(openApi, go, config);

  assert.deepEqual(
    findings.different.map((finding) => finding.code),
    ["endpoint.method"],
  );
  assert.deepEqual(
    findings.missing.map((finding) => finding.code),
    ["parameter.query"],
  );
  assert.deepEqual(
    findings.extra.map((finding) => `${finding.method} ${finding.path}`),
    ["GET /extra", "POST /repos/{param1}/{param2}/issues"],
  );
  assert.deepEqual(
    findings.unknown.map((finding) => finding.code),
    ["go.direct_call"],
  );

  assert.match(formatFindings(findings), /endpoint\.method/);
  assert.match(formatFindings(findings), /parameter\.query/);
});

test("default config keeps repository-specific live URLs outside comparison logic", () => {
  const config = createDefaultConfig();

  assert.equal(config.openapi.localPath, "data/api-1.json");
  assert.equal(config.openapi.basePathPrefix, "/v5");
  assert.equal(config.openapi.live.pageUrl, "");
  assert.equal(config.openapi.live.downloadSelector, "");
  assert.equal(config.openapi.live.directUrl, "");
  assert.deepEqual(config.openapi.ignoredParameters, ["access_token"]);
  assert.equal(config.go.endpointFile, "pkg/api/endpoint.go");
  assert.deepEqual(config.go.endpointGlobs, ["pkg/api/endpoint.go", "pkg/api/openapi_coverage.go"]);
  assert.equal(config.go.coverageEndpointFile, "pkg/api/openapi_coverage.go");
  assert.equal(config.go.compatibilityOptionsFile, "pkg/api/response/openapi_compatibility.go");
  assert.equal(config.go.compatibilityOptionsType, "OpenAPICompatibilityOptions");
  assert.equal(config.go.endpointGroupType, "EndpointGroup");
  assert.deepEqual(config.go.requestStructSuffixes, ["Options", "Request"]);
  assert.equal(config.go.parameterNameCase, "snake_case");
});

test("loadConfig merges project config over generic defaults and rejects malformed openapi.live", () => {
  const tempDir = fs.mkdtempSync(path.join(os.tmpdir(), "api-doc-diff-"));
  try {
    const configPath = path.join(tempDir, "config.json");
    fs.writeFileSync(
      configPath,
      JSON.stringify({
        openapi: { basePathPrefix: "/api" },
        go: {
          endpointFile: "src/endpoints.go",
          endpointGroupType: "RouteGroup",
        },
      }),
    );

    const config = loadConfig(configPath);

    assert.equal(config.openapi.localPath, "data/api-1.json");
    assert.equal(config.openapi.basePathPrefix, "/api");
    assert.equal(config.go.endpointFile, "src/endpoints.go");
    assert.equal(config.go.endpointGroupType, "RouteGroup");
    assert.deepEqual(config.go.requestStructSuffixes, ["Options", "Request"]);

    for (const invalidLive of [null, "https://gitee.com/api/v5/swagger_doc.json", []]) {
      const badLivePath = path.join(tempDir, "bad-live.json");
      fs.writeFileSync(badLivePath, JSON.stringify({ openapi: { live: invalidLive } }));
      assert.throws(
        () => loadConfig(badLivePath),
        (error) => error instanceof UsageError && /openapi\.live/.test(error.message),
      );
    }

    for (const badField of [
      { directUrl: null },
      { directUrl: 123 },
      { pageUrl: false },
      { downloadSelector: [] },
    ]) {
      const badFieldPath = path.join(tempDir, "bad-live-field.json");
      fs.writeFileSync(badFieldPath, JSON.stringify({ openapi: { live: badField } }));
      assert.throws(
        () => loadConfig(badFieldPath),
        (error) => error instanceof UsageError && /must be a string/.test(error.message),
      );
    }
  } finally {
    fs.rmSync(tempDir, { recursive: true, force: true });
  }
});

test("live OpenAPI URL prefers directUrl, falls back to static selector, and fails clearly on invalid or missing config", async () => {
  const directConfig = {
    openapi: {
      live: {
        directUrl: "  https://gitee.com/api/v5/swagger_doc.json  ",
        pageUrl: "https://gitee.com/api/v5/swagger",
        downloadSelector: ".download-button",
      },
    },
  };
  assert.equal(getLiveOpenApiUrl("<html></html>", directConfig), "https://gitee.com/api/v5/swagger_doc.json");
  assert.equal(await getLiveOpenApiUrlFromNetwork(directConfig), "https://gitee.com/api/v5/swagger_doc.json");

  const scrapeConfig = {
    openapi: {
      live: {
        directUrl: "   ",
        pageUrl: "https://example.com/docs/v5",
        downloadSelector: ".download-button",
      },
    },
  };
  assert.equal(
    getLiveOpenApiUrl('<html><a class="btn download-button" href="/spec.json">Download</a></html>', scrapeConfig),
    "https://example.com/spec.json",
  );
  assert.equal(getLiveOpenApiUrl("<html></html>", createDefaultConfig()), "");

  const originalFetch = global.fetch;
  try {
    global.fetch = async () => ({
      ok: true,
      status: 200,
      text: async () => '<html><a class="download-button" href="/v5/spec.json">Spec</a></html>',
    });
    assert.equal(await getLiveOpenApiUrlFromNetwork(scrapeConfig), "https://example.com/v5/spec.json");

    global.fetch = async () => ({
      ok: true,
      status: 200,
      text: async () => '<div id="app"></div>',
    });
    await assert.rejects(
      () => getLiveOpenApiUrlFromNetwork(scrapeConfig),
      (error) => error instanceof DownloadError && /Unable to find \.download-button/.test(error.message),
    );
  } finally {
    global.fetch = originalFetch;
  }

  for (const unconfigured of [
    createDefaultConfig(),
    { openapi: { live: { directUrl: "", pageUrl: "https://gitee.com/api/v5/swagger", downloadSelector: "" } } },
    { openapi: { live: { directUrl: "", pageUrl: "", downloadSelector: ".download-button" } } },
  ]) {
    await assert.rejects(
      () => getLiveOpenApiUrlFromNetwork(unconfigured),
      (error) => error instanceof UsageError && /openapi\.live\.directUrl/.test(error.message),
    );
  }

  for (const malformed of [
    null,
    { openapi: { live: null } },
    { openapi: { live: { directUrl: 123 } } },
    { openapi: { live: { directUrl: null, pageUrl: "https://example.com", downloadSelector: ".btn" } } },
  ]) {
    assert.throws(() => getLiveOpenApiUrl("<html></html>", malformed), UsageError);
    await assert.rejects(() => getLiveOpenApiUrlFromNetwork(malformed), UsageError);
  }
});

test("repository api-doc-diff.config.json is the single source of truth for official Gitee live swagger endpoints", () => {
  const configPath = path.join(__dirname, "api-doc-diff.config.json");
  const raw = JSON.parse(fs.readFileSync(configPath, "utf8"));

  // 直接校验原始 JSON 键，避免被 createDefaultConfig 合并遮蔽删键回归。
  assert.equal(raw.openapi?.live?.directUrl, "https://gitee.com/api/v5/swagger_doc.json");
  assert.equal(raw.openapi?.live?.pageUrl, "https://gitee.com/api/v5/swagger");
  assert.equal(raw.openapi?.live?.downloadSelector, undefined);

  const loaded = loadConfig(configPath);
  assert.equal(loaded.openapi.live.directUrl, "https://gitee.com/api/v5/swagger_doc.json");
  assert.equal(loaded.openapi.live.pageUrl, "https://gitee.com/api/v5/swagger");
  assert.equal(loaded.openapi.live.downloadSelector, "");
});

test("endpoint-level request struct bindings prevent OpenAPICompatibilityOptions from masking missing fields", () => {
  const config = createDefaultConfig();
  const openApi = {
    paths: {
      "/v5/repos/{owner}/issues/{number}": {
        patch: {
          parameters: [
            { name: "owner", in: "path" },
            { name: "number", in: "path" },
            { name: "title", in: "formData" },
            { name: "cve_id", in: "formData" },
          ],
        },
      },
      "/v5/repos/{owner}/{repo}/tarball": {
        get: {
          parameters: [
            { name: "owner", in: "path" },
            { name: "repo", in: "path" },
            { name: "expected_path", in: "query" },
          ],
        },
      },
    },
  };
  const go = {
    endpoints: [
      { group: "Issues", action: "Update", method: "PATCH", path: "/repos/%s/issues/%s" },
      { group: "OpenAPICoverage", action: "0", method: "GET", path: "/repos/%s/%s/tarball" },
    ],
    requestStructs: {
      UpdateIssueRequest: {
        fields: [{ name: "Title", paramName: "title" }],
      },
      OpenAPICompatibilityOptions: {
        fields: [
          { name: "Param001", paramName: "cve_id" },
          { name: "Param002", paramName: "expected_path" },
        ],
      },
    },
    endpointBindings: [
      {
        method: "PATCH",
        path: "/repos/%s/issues/%s",
        function: "UpdateIssue",
        file: "pkg/api/issue.go",
        line: 120,
        requestStructs: ["UpdateIssueRequest"],
      },
    ],
  };

  const findings = compareApiDocs(openApi, go, config);

  // 已绑定具体结构体的端点必须捕获缺失字段，不被 OpenAPICompatibilityOptions 遮蔽；未绑定的覆盖端点继续使用全局兼容表。
  assert.equal(findings.missing.length, 1);
  assert.equal(findings.missing[0].code, "parameter.formData");
  assert.equal(findings.missing[0].parameter, "cve_id");
  assert.deepEqual(findings.missing[0].requestStructs, ["UpdateIssueRequest"]);
});

test("reports undeclared HTTP method on an existing OpenAPI path as endpoint.extra", () => {
  const config = createDefaultConfig();
  const openApi = {
    paths: {
      "/v5/repos/{owner}/{repo}/issues": {
        get: {
          parameters: [
            { name: "owner", in: "path" },
            { name: "repo", in: "path" },
          ],
        },
      },
    },
  };
  const go = {
    endpoints: [
      { group: "Issues", action: "List", method: "GET", path: "/repos/%s/%s/issues" },
      { group: "Issues", action: "Purge", method: "DELETE", path: "/repos/%s/%s/issues" },
    ],
    requestStructs: {},
    endpointBindings: [],
  };

  const findings = compareApiDocs(openApi, go, config);

  assert.equal(findings.missing.length, 0);
  assert.equal(findings.different.length, 0);
  assert.equal(findings.extra.length, 1);
  assert.equal(findings.extra[0].code, "endpoint.extra");
  assert.equal(findings.extra[0].method, "DELETE");
  assert.equal(findings.extra[0].path, "/repos/{param1}/{param2}/issues");
});

test("expands allOf, oneOf, and anyOf body schema properties recursively and detects missing fields", () => {
  const config = createDefaultConfig();
  const openApi = {
    definitions: {
      BasePayload: {
        type: "object",
        properties: {
          title: { type: "string" },
        },
      },
      RecursiveNode: {
        allOf: [
          { $ref: "#/definitions/RecursiveNode" },
          { properties: { recursive_field: { type: "string" } } },
        ],
      },
    },
    paths: {
      "/v5/repos/{owner}/{repo}/items": {
        post: {
          parameters: [
            { name: "owner", in: "path" },
            { name: "repo", in: "path" },
            {
              name: "body",
              in: "body",
              schema: {
                allOf: [
                  { $ref: "#/definitions/BasePayload" },
                  {
                    oneOf: [
                      { properties: { branch: { type: "string" } } },
                      { properties: { tag: { type: "string" } } },
                    ],
                  },
                  {
                    anyOf: [
                      { $ref: "#/definitions/BasePayload" },
                      { $ref: "#/definitions/RecursiveNode" },
                      { properties: { note: { type: "string" } } },
                    ],
                  },
                ],
              },
            },
          ],
        },
      },
    },
  };

  const bodySchema = openApi.paths["/v5/repos/{owner}/{repo}/items"].post.parameters[2].schema;
  assert.deepEqual(schemaPropertyNames(openApi, bodySchema), [
    "branch",
    "note",
    "recursive_field",
    "tag",
    "title",
  ]);

  const go = {
    endpoints: [
      { group: "Items", action: "Create", method: "POST", path: "/repos/%s/%s/items" },
    ],
    requestStructs: {
      CreateItemRequest: {
        fields: [
          { name: "Title", paramName: "title" },
          { name: "Branch", paramName: "branch" },
        ],
      },
    },
    endpointBindings: [
      {
        method: "POST",
        path: "/repos/%s/%s/items",
        function: "CreateItem",
        file: "pkg/api/item.go",
        line: 10,
        requestStructs: ["CreateItemRequest"],
      },
    ],
  };

  const findings = compareApiDocs(openApi, go, config);
  assert.deepEqual(
    findings.missing.map((finding) => `${finding.code}:${finding.parameter}`),
    [
      "parameter.body:note",
      "parameter.body:recursive_field",
      "parameter.body:tag",
    ],
  );
});

test("live OpenAPI fetch passes AbortSignal timeout to both page and spec requests", async () => {
  const originalFetch = global.fetch;
  const seenSignals = [];
  try {
    global.fetch = async (url, init) => {
      seenSignals.push({ url, signal: init?.signal });
      if (url === "https://example.com/docs/v5") {
        return {
          ok: true,
          status: 200,
          text: async () => '<html><a class="download-button" href="/v5/spec.json">Spec</a></html>',
        };
      }
      return {
        ok: true,
        status: 200,
        json: async () => ({ swagger: "2.0", paths: {} }),
      };
    };

    const spec = await fetchOfficialOpenApiJson({
      openapi: {
        live: {
          pageUrl: "https://example.com/docs/v5",
          downloadSelector: ".download-button",
        },
      },
    });
    assert.deepEqual(spec, { swagger: "2.0", paths: {} });
    assert.equal(seenSignals.length, 2);
    for (const entry of seenSignals) {
      assert.ok(entry.signal instanceof AbortSignal, `expected AbortSignal for ${entry.url}`);
    }
  } finally {
    global.fetch = originalFetch;
  }
});
