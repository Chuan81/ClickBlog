// Record only a fresh local database. Never sign into a running blog.
const { chromium } = require("playwright-core");
const { GIFEncoder, quantize, applyPalette } = require("gifenc");
const { PNG } = require("pngjs");
const fs = require("node:fs"),
  path = require("node:path"),
  { spawn, execFileSync } = require("node:child_process");
const assert = require("node:assert/strict");
const { randomBytes } = require("node:crypto");
const root = path.resolve(__dirname, ".."),
  out = path.join(root, "docs/demo");
const dir = fs.mkdtempSync(
  path.join(require("node:os").tmpdir(), "clickblog-"),
);
const exe = path.join(dir, process.platform === "win32" ? "demo.exe" : "demo");
const delay = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
const addr = "127.0.0.1:19361",
  url = "http://" + addr;
async function run() {
  fs.mkdirSync(out, { recursive: true });
  assert.ok(
    fs.existsSync(path.join(root, "web/dist/index.html")),
    "Build web first",
  );
  execFileSync("go", ["build", "-o", exe, "."], { cwd: root });
  const password = randomBytes(18).toString("hex");
  const app = spawn(exe, [], {
    cwd: root,
    stdio: "ignore",
    env: {
      ...process.env,
      ADDR: addr,
      SITE_URL: url,
      GIN_MODE: "release",
      MYSQL_DSN: "",
      SQLITE_PATH: path.join(dir, "blog.db"),
      UPLOAD_DIR: path.join(dir, "uploads"),
      OWNER_USERNAME: "Demo",
      OWNER_PASSWORD: password,
      JWT_SECRET: "",
      ALLOW_REGISTRATION: "0",
      SEED_DEMO: "1",
      JISU_APPKEY: "",
    },
  });
  let browser;
  try {
    for (let i = 0; i < 60; i++) {
      await delay(150);
      assert.equal(app.exitCode, null, "Demo port unavailable");
      if (
        fs.existsSync(path.join(dir, "blog.db")) &&
        (await fetch(url + "/healthz")
          .then((r) => r.ok)
          .catch(() => false))
      )
        break;
    }
    browser = await chromium.launch({
      channel: process.env.BROWSER_CHANNEL || "msedge",
      headless: true,
    });
    const page = await browser.newPage({
      viewport: { width: 1080, height: 760 },
      locale: "zh-CN",
    });
    page.setDefaultTimeout(12000);
    const errors = [];
    page.on("pageerror", (e) => errors.push(e.message));
    let gif = GIFEncoder();
    async function shot(ms = 1250) {
      await delay(220);
      const { data, width, height } = PNG.sync.read(
        await page.screenshot({ animations: "disabled" }),
      );
      const palette = quantize(data, 192);
      gif.writeFrame(applyPalette(data, palette), width, height, {
        palette,
        delay: ms,
        repeat: 0,
      });
    }
    function save(name) {
      gif.finish();
      fs.writeFileSync(path.join(out, name + ".gif"), gif.bytes());
      gif = GIFEncoder();
      console.log(name, "OK");
    }
    const click = (label) =>
      page.getByRole("button", { name: label, exact: true }).click();
    const text = (value) => page.getByText(value, { exact: true });
    await page.goto(url);
    await page.locator(".cb-feature").waitFor();
    await shot(1950);
    await click("设计");
    await page.locator(".cb-story").first().waitFor();
    await shot();
    await click("全部");
    await page.getByLabel("搜索文章").fill("Gin");
    await page.locator(".cb-story").first().waitFor();
    await shot();
    await click("清空搜索");
    await page.locator(".cb-feature h1 button").click();
    await page.locator(".reading-body").waitFor();
    await shot(1700);
    await page.mouse.wheel(0, 390);
    await shot();
    await page.goto(url + "/archive");
    await text("文章归档").waitFor();
    await shot();
    save("read");
    await click("登录");
    await page.locator("[name=username]").fill("Demo");
    await page.locator("[name=password]").fill(password);
    await page.locator("dialog form button.primary").click();
    await click("写文章");
    await page.getByLabel("文章标题").fill("把第一个 Go 接口写成博客");
    await shot();
    await page.locator("#studio-tags").fill("Go, Gin");
    const body = page.getByLabel("文章正文");
    await body.fill(
      '## 从一条路由开始\n\n浏览器发来的每个请求，都有自己的目的地。\n\n```go\nr.GET("/posts/:id", controllers.Page)\n```\n\n## 记录变化\n\n给每个版本留下可以回看的笔记。',
    );
    await shot();
    await click("预览");
    await shot();
    await click("保存草稿");
    await page.waitForURL("**/manage");
    await text("草稿").first().waitFor();
    await shot(1700);
    assert.equal((await (await fetch(url + "/api/articles")).json()).length, 7);
    await page.locator(".entry a").first().click();
    await page.getByLabel("文章标题").waitFor();
    await shot();
    await click("发布文章");
    await page.waitForURL("**/posts/*");
    await page.locator(".reading-code").waitFor();
    await shot(1900);
    await page.locator(".reading-toc a").last().click();
    await shot();
    save("publish");
    const id = page.url().split("/").pop();
    for (const endpoint of ["rss.xml", "sitemap.xml", "posts/" + id]) {
      const html = await (await fetch(url + "/" + endpoint)).text();
      assert.ok(html.includes("/posts/" + id), endpoint);
    }
    const postURL = page.url();
    await page.getByLabel("评论内容").fill("能否再分享一下路由测试的写法？");
    await click("提交评论");
    await text("评论已提交，等待审核。").waitFor();
    await shot();
    const commentsURL = url + "/api/articles/" + id + "/comments";
    assert.deepEqual(await (await fetch(commentsURL)).json(), []);
    await page.goto(url + "/manage?tab=comments");
    await text("通过").waitFor();
    await shot(1600);
    await click("通过");
    await page.getByRole("button", { name: /已通过/ }).click();
    await text("能否再分享一下路由测试的写法？").waitFor();
    await shot();
    assert.equal((await (await fetch(commentsURL)).json()).length, 1);
    await page.goto(url + "/manage?tab=stats");
    await page.locator(".trend").waitFor();
    await shot(2000);
    await page.goto(postURL);
    await page.locator(".post-tags a").first().click();
    await page.getByLabel("搜索文章").fill("路由");
    await text("把第一个 Go 接口写成博客").first().waitFor();
    await shot(1800);
    save("community");
    await page.goto(postURL);
    await page.locator(".actions a").click();
    await page.locator("input[type=file]").setInputFiles({
      name: "cover.png",
      mimeType: "image/png",
      buffer: await page.screenshot({
        clip: { x: 0, y: 0, width: 240, height: 72 },
      }),
    });
    await page.waitForFunction(() =>
      document.querySelector(".studio-body")?.value.includes("/uploads/"),
    );
    await click("预览");
    await page.locator(".studio-render img").waitFor();
    assert.ok(
      await page
        .locator(".studio-render img")
        .evaluate((e) => e.naturalWidth > 0),
    );
    await page.goto(url + "/about");
    await text("FirstGinProj").waitFor();
    await shot();
    await click("FirstGinProj");
    await page.locator(".exchange small").waitFor();
    await shot(2000);
    await page.getByLabel("换算金额").fill("260");
    await shot();
    await click("互换币种");
    await page.locator(".exchange small").waitFor();
    await shot(1800);
    console.log(await page.locator(".exchange small").innerText());
    save("exchange");
    await page.setViewportSize({ width: 375, height: 812 });
    for (const route of [
      "/",
      "/posts/" + id,
      "/manage",
      "/manage?tab=comments",
      "/manage?tab=stats",
      "/?tag=Go",
      "/write",
      "/about",
    ]) {
      await page.goto(url + route);
      await page.waitForLoadState("networkidle");
      assert.ok(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
        route + " overflow",
      );
    }
    assert.deepEqual(errors, []);
    console.log("Mobile widths, upload and metadata OK");
  } finally {
    await browser?.close();
    app.kill();
    await delay(400);
    fs.rmSync(dir, { recursive: true, force: true });
  }
}
run().catch((e) => {
  console.error(e);
  process.exitCode = 1;
});
