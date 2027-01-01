"""Offline UI regression checks. Build the embedded UI before running this file."""
import sys
import time
from pathlib import Path
from playwright.sync_api import sync_playwright

HTML = (Path(__file__).resolve().parents[1] / "desktop/index.html").read_text(encoding="utf8")
ORIGIN = "http://void.test"
# Record the first painted frame of each distinct state, including transient
# light content under the closing mask. A screenshot after the fade misses it.
PROBE = """
() => {
  const root = document.documentElement
  const frames = new Map()
  window.transitions = frames
  const sample = () => {
    const mode = root.dataset.surface
    const node = document.querySelector('.islandPanel,.quick,.headsUp.expandedCap,#root > .cap')
    if (mode && node) {
      const css = getComputedStyle(node)
      const row = {
        mode, tone: root.dataset.tone, kind: node.classList[0],
        root: getComputedStyle(root).backgroundColor,
        body: getComputedStyle(document.body).backgroundColor,
        fill: css.backgroundColor, edge: css.borderLeftColor,
        scheme: css.colorScheme,
        closing: document.querySelector('.closingCap') !== null
      }
      frames.set(JSON.stringify(row),row)
    }
    requestAnimationFrame(sample)
  }
  sample()
}
"""


def make_page(browser, inset, reduced=False, drop_idle=False, action=None):
    small = {"width": 360 if inset else 192, "height": inset+6 if inset else 34}
    page = browser.new_page(viewport=small, reduced_motion="reduce" if reduced else "no-preference")
    page.set_default_timeout(6500)
    state = {"Role": "A", "Mode": "write", "Connected": True, "paired": True,
             "online": True, "peerMode": "write", "Update": {}, "Project": {}, "Chat": {},
             "events": [{"seq": 1, "kind": "chat", "body": "Local test", "sender": "B",
                         "uid": "example", "created": 1798000000000}], "Through": 1}
    layouts, errors = [], []
    page.on("pageerror", lambda error: errors.append(str(error)))

    def route(r):
        if r.request.url == ORIGIN + "/local":
            req = r.request.post_data_json
            if action:
                action(req)
            if req["op"] == "layout":
                layouts.append((req["mode"], req.get("idle")))
                if drop_idle and layouts.count(("mini", True)) == 1 and req.get("idle"):
                    return r.fulfill(status=503, body="")
            return r.fulfill(json=state if req["op"] in ("state", "peek") else True)
        if r.request.url.startswith(ORIGIN + "/?"):
            return r.fulfill(body=HTML, content_type="text/html;charset=utf-8")
        r.abort()

    page.route("**/*", route)
    page.goto(f"{ORIGIN}/?island=1&cap={small['width']}&inset={inset}&openInset={inset}")
    page.locator("#root > .cap").wait_for()
    return page, small, state, layouts, errors


def test_colors(browser, inset, reduced=False):
    page, small, state, layouts, errors = make_page(browser, inset, reduced)
    page.evaluate(PROBE)
    page.locator("#root > .cap").hover()
    page.locator(".quick").wait_for(state="attached")
    page.set_viewport_size({"width": 484, "height": 476+inset})
    page.mouse.move(118, 110)
    page.wait_for_timeout(365)
    page.locator(".workspaceLink").click()
    page.set_viewport_size({"width": 1180, "height": 816+inset})
    page.mouse.move(600, 300)
    page.wait_for_timeout(375)
    page.keyboard.press("Escape")
    page.locator("#root > .cap").wait_for()
    page.set_viewport_size(small)
    state["NewChat"] = 1
    state["Alert"] = {"Seq": 2, "At": round(time.time()*1000), "Kind": "chat", "Sender": "B"}
    page.locator(".headsUp.expandedCap").wait_for(state="attached")
    page.set_viewport_size({"width": max(344, small["width"]), "height": 64+inset})
    page.locator(".headsUp").hover()
    page.wait_for_timeout(400)
    page.mouse.move(1, 1)
    page.locator("#root > .cap").wait_for()
    # Keep the pointer still inside the replacement capsule. Replacing a
    # notification must not count as a new hover and open the editor.
    page.wait_for_timeout(350)
    frames = page.evaluate("Array.from(transitions.values())")
    page.close()
    assert not errors, errors
    assert {f["mode"] for f in frames} == {"mini", "chat", "alert", "panel"}, frames
    assert reduced or any(f["closing"] for f in frames), "missing close animation"
    assert layouts[-1] == ("mini", True), layouts
    panel = [f for f in frames if f["mode"] == "panel"]
    assert all(f["tone"] == "light" and f["fill"] == "rgb(249, 251, 254)" for f in panel), panel
    island = [f for f in frames if f["mode"] != "panel"]
    wrong = [f for f in island if f["tone"] != "dark" or f["scheme"] != "dark"
             or any(f[k] != "rgb(0, 0, 0)" for k in ("root", "body", "fill"))]
    assert not wrong, wrong
    assert len({f["edge"] for f in island}) == 1, island


def test_hover_return(browser):
    page, small, _, layouts, errors = make_page(browser, 34, drop_idle=True)
    page.evaluate(PROBE)
    page.locator("#root > .cap").click()
    page.locator(".quick").wait_for(state="attached")
    large = {"width": 484, "height": 510}
    page.set_viewport_size(large)
    page.mouse.move(105, 122)
    page.wait_for_timeout(405)
    assert layouts[-1] == ("chat", False), layouts
    page.locator(".sender textarea").fill("未发送的草稿")
    page.evaluate("document.documentElement.dispatchEvent(new PointerEvent('pointerleave'))")
    page.locator("#root > .cap").wait_for()
    page.set_viewport_size(small)
    page.wait_for_timeout(400)
    assert layouts[-1] == ("mini", False), layouts
    page.locator("#root > .cap").click()
    page.locator(".quick").wait_for(state="attached")
    page.set_viewport_size(large)
    page.mouse.move(101, 119)
    assert page.locator(".sender textarea").input_value() == "未发送的草稿"
    page.locator(".sender textarea").fill("")
    page.keyboard.press("Escape")
    page.locator("#root > .cap").wait_for()
    page.wait_for_timeout(600)
    frames = page.evaluate("Array.from(transitions.values())")
    page.close()
    assert layouts[-1] == ("mini", True), layouts
    assert not errors, errors
    assert any(f["closing"] and f["kind"] == "quick" for f in frames), frames
    assert all(f["tone"] == "dark" and f["fill"] == "rgb(0, 0, 0)" for f in frames), frames


def test_workspaces(browser):
    calls = []
    spaces = [
        {"ID": "void", "Name": "VOID Control", "Short": "灵动岛",
         "Repository": "ryanlovec/aitalk", "Summary": "两台电脑的项目聊天与协作。",
         "Folder": "/local/aitalk", "Source": True, "Thread": True, "Auto": True, "Unread": 0},
        {"ID": "live", "Name": "老板看台", "Short": "直播",
         "Repository": "ryanlovec/boss-Dashboard", "Summary": "录制直播、转写与复盘。",
         "Folder": "/local/test", "Suggested": "/local/boss-Dashboard", "Source": False, "Unread": 1},
    ]

    def action(req):
        calls.append(req)
        if req["op"] == "selectWorkspace":
            state.update(Workspace=req["target"])
            state["events"] = [{"seq": 2, "kind": "chat", "body": req["target"] + " history",
                                "uid": "message-2", "sender": "B", "created": 1798000000000}]
        if req["op"] == "bindSource":
            spaces[1].update(Folder=req["folder"], Source=True)
        if req["op"] == "shareFocus":
            spaces[1]["Focus"] = req["body"]

    page, _, state, _, errors = make_page(browser, 34, action=action)
    state.update(Workspace="void", Workspaces=spaces, Folder="/local/aitalk",
                 peerVersion="0.9.0", peerUpdate="current", peerAutoUpdate=True)
    page.locator("#root > .cap").click()
    page.locator(".quick").wait_for(state="attached")
    page.set_viewport_size({"width": 484, "height": 510})
    page.mouse.move(107, 117)
    page.wait_for_timeout(480)
    box = page.locator(".sender textarea")
    picker = page.locator(".workspaceStrip select")
    box.fill("仅灵动岛草稿")
    picker.select_option("live")
    page.get_by_text("live history", exact=True).wait_for()
    assert not box.input_value()
    box.fill("直播草稿")
    picker.select_option("void")
    page.get_by_text("void history", exact=True).wait_for()
    assert box.input_value() == "仅灵动岛草稿"
    for width, height in [(342, 446), (390, 470), (484, 510)]:
        page.set_viewport_size({"width": width, "height": height})
        page.wait_for_timeout(160)
        assert page.evaluate("""() => ['.quick','.workspaceStrip','.quickHead','.sender','.routes']
          .every(sel=>{const el=document.querySelector(sel); return el.scrollWidth <= el.clientWidth + 1})"""), width
        assert page.locator(".send").evaluate("el=>el.getBoundingClientRect().bottom<=innerHeight")
    page.locator(".workspaceStrip .compactManage").click()
    page.set_viewport_size({"width": 1180, "height": 840})
    page.mouse.move(540, 260)
    page.locator("dialog[open] .projectRepo").wait_for()
    assert page.locator(".projectRepo").inner_text() == "ryanlovec/aitalk"
    page.locator(".spaceOption").filter(has_text="老板看台").click()
    page.locator(".projectRepo").filter(has_text="boss-Dashboard").wait_for()
    page.locator(".projectRepo").click()
    assert any(r["op"] == "openRepository" and r["target"] == "live" for r in calls)
    page.get_by_role("button", name="绑定目录").click()
    page.locator(".folderBox").get_by_text("已绑定").wait_for()
    page.locator("#workspaceFocus").fill("检查抽帧时间轴")
    page.get_by_role("button", name="共享重点").click()
    page.wait_for_timeout(220)
    assert [r["workspace"] for r in calls if r["op"] == "shareFocus"] == ["live"]
    assert page.locator(".spaceDialog").evaluate("e=>e.scrollWidth<=e.clientWidth+1")
    page.keyboard.press("Escape")
    page.locator("dialog").wait_for(state="hidden")
    assert box.input_value() == "直播草稿"
    assert page.locator(".projectRow").count() == 2
    page.locator(".projectRow").filter(has_text="VOID Control").click()
    page.get_by_text("void history", exact=True).wait_for()
    assert box.input_value() == "仅灵动岛草稿"
    assert not any(r["op"] in ("ask", "send", "projectContinue") for r in calls)
    assert not errors, errors
    page.close()


def test_layout_retry(browser):
    page, _, _, layouts, errors = make_page(browser, 0, drop_idle=True)
    page.wait_for_timeout(900)
    page.close()
    assert not errors, errors
    assert layouts.count(("mini", True)) == 2, layouts


if __name__ == "__main__":
    failures = []
    with sync_playwright() as pw:
        for name in sys.argv[1:] or ["chromium", "webkit"]:
            browser = getattr(pw, name).launch()
            for test, args in [(test_layout_retry, ()), (test_hover_return, ()), (test_workspaces, ()),
                               (test_colors, (0,)), (test_colors, (34,)), (test_colors, (34, True))]:
                try:
                    test(browser, *args)
                    print(name, test.__name__, args, "OK", flush=True)
                except Exception as err:
                    failures.append((name, test.__name__, args))
                    print(name, test.__name__, args, str(err)[:650], flush=True)
            browser.close()
    if failures:
        raise SystemExit(f"Failed checks: {failures}")
