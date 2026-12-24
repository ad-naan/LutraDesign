"""Offline two-profile release acceptance via installed Codex registration."""
import json
import os
from pathlib import Path
import subprocess
import time
import sys
from tempfile import TemporaryDirectory
from zipfile import ZipFile

ROOT = Path(__file__).resolve().parents[1]
WINDOWS = "LutraDesign-Windows-x64.exe"
MAC = "LutraDesign.app/Contents/MacOS/LutraDesign"
FILES = {WINDOWS, MAC, "LutraDesign.app/Contents/Info.plist", "先读我.txt",
         "THIRD_PARTY_NOTICES.txt", "Team.lutradesign.json", "LutraDesign.team.json"}
STEPS = {"01-安装智能体连接器": b"guided-setup", "02-打开Figma插件目录": b"plugin-folder",
         "03-检查连接": b"connection-check"}
FILES.update(name + ext for name in STEPS for ext in (".cmd", ".command"))


def run(home, exe, cmd, data=None):
    env = dict(os.environ, USERPROFILE=str(home), HOME=str(home), CODEX_HOME=str(home / ".codex"))
    proc = subprocess.run([str(exe), cmd], cwd=home, env=env, timeout=115, capture_output=True, input=data)
    if proc.returncode:
        raise RuntimeError(proc.stderr.decode(errors="replace")[-500:])
    return proc.stdout


def route(home, tool, **args):
    exe = home / ".codex/lutradesign/current.exe"
    request = json.dumps(dict(tool="lutradesign_" + tool, arguments=args)).encode()
    return json.loads(run(home, exe, "route", request))["result"]


def install(kit, home):
    home.mkdir()
    with ZipFile(kit) as z:
        assert len(z.namelist()) == len(FILES) and set(z.namelist()) == FILES
        assert z.getinfo(MAC).external_attr >> 16 & 0o111
        for name, action in STEPS.items():
            assert action in z.read(name + ".cmd")
            assert action in z.read(name + ".command")
            assert z.getinfo(name + ".command").external_attr >> 16 & 0o111
        assert z.read(WINDOWS) == (ROOT / "dist" / WINDOWS).read_bytes()
        assert z.read(MAC) == (ROOT / "build" / MAC).read_bytes()
        z.extractall(home / "installer")
    run(home, home / "installer" / WINDOWS, "install")
    skill = home / ".agents/skills/lutradesign"
    assert (skill / "references/rules.md").is_file()
    pack = skill / "assets/fonts.zip"
    assert not pack.exists()
    assert (skill / "references/typography.md").is_file()
    result = route(home, "rules")
    assert result["fullInstaller"]
    print(home.name, "installed R", result["version"], "no bundled fonts", flush=True)
    return result


def exercise(base):
    with TemporaryDirectory(dir=ROOT / "build", prefix="team-test-") as tmp:
        a, b = Path(tmp) / "designer A", Path(tmp) / "designer B"
        initial = install(base, a)
        assert initial["version"] == 0 and not initial["rules"]
        card = dict(scope="活动海报", name="主按钮圆角", value="12 px")
        first = route(a, "release", action="publish", revision=initial["revision"],
                      edits=[dict(op="add", rule=card)])
        assert first["version"] == 1 and Path(first["installer"]).is_relative_to(a)
        received = install(first["installer"], b)
        assert received["rules"] == [card]
        card["value"] = "16 px"
        second = route(b, "release", action="publish", revision=received["revision"],
                       edits=[dict(op="replace", rule=card)])
        assert second["version"] == 2 and Path(second["installer"]).is_relative_to(b)
        with ZipFile(second["installer"]) as z:
            assert set(z.namelist()) == FILES
            assert json.loads(z.read("Team.lutradesign.json"))["rules"] == [card]
            assert z.read(WINDOWS) == (ROOT / "dist" / WINDOWS).read_bytes()
            assert z.read(MAC) == (ROOT / "build" / MAC).read_bytes()
        with ZipFile(second["update"]) as z:
            assert z.namelist() == ["Team.lutradesign.json"]
        check = route(a, "release", action="preview", path=second["installer"], revision=first["revision"])
        assert check["incoming"]["rules"] == [card] and check["version"] == 1
        final = route(a, "release", action="import", path=second["update"], revision=first["revision"])
        assert final["version"] == 2 and final["rules"] == [card] and not final["pending"]
        for profile in (a, b):
            (profile / ".codex/config.toml").unlink()
        time.sleep(1.2)
        print("R0 -> A R1 -> B R2 -> A R2. Both binaries preserved without fonts.", flush=True)


if __name__ == "__main__":
    if sys.platform != "win32":
        raise SystemExit("Windows native installer test")
    exercise(Path(sys.argv[1]).resolve())
