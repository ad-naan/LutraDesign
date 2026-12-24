"""Build native installers and portable distribution archives."""
import hashlib
import json
import os
import plistlib
from pathlib import Path
import struct
import subprocess
import sys
from zipfile import ZipFile, ZipInfo, ZIP_DEFLATED

ROOT = Path(__file__).resolve().parents[1]
DIST = ROOT / "dist"
BUILD = ROOT / "build"
APP = BUILD / "LutraDesign.app"
BIN = APP / "Contents/MacOS/LutraDesign"
WINDOWS = DIST / "LutraDesign-Windows-x64.exe"
MAC = DIST / "LutraDesign-macOS-Universal.zip"


def compile_for(system, arch, dest):
    env = dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0")
    flags = "-s -w" + (" -H=windowsgui" if system == "windows" else "")
    subprocess.run(["go", "build", "-mod=readonly", "-tags=production,purego", "-trimpath", "-buildvcs=false",
                    "-ldflags", flags, "-o", str(dest), "./cmd/lutradesign"], env=env, check=True)


def universal():
    # Preserve Go's Mach-O slices verbatim, including the arm64 ad-hoc signature.
    data = bytearray(16384)
    struct.pack_into(">II", data, 0, 0xCAFEBABE, 2)
    for i, (arch, cpu) in enumerate((("amd64", 0x1000007), ("arm64", 0x100000C))):
        path = BUILD / ("lutradesign-" + arch)
        compile_for("darwin", arch, path)
        part = path.read_bytes()
        magic, kind, sub = struct.unpack_from("<III", part)
        if (magic, kind) != (0xFEEDFACF, cpu):
            raise ValueError("Wrong Mach-O architecture")
        data.extend(bytes(-len(data) % 16384))
        struct.pack_into(">IIIII", data, 8 + i * 20, cpu, sub, len(data), len(part), 14)
        data.extend(part)
    BIN.parent.mkdir(parents=True, exist_ok=True)
    BIN.write_bytes(data)
    BIN.chmod(0o755)


def notices():
    fmt = "{{if .Module}}{{.Module.Path}}|{{.Module.Dir}}{{end}}"
    rows = set()
    for system, arch in (("windows", "amd64"), ("darwin", "amd64"), ("darwin", "arm64")):
        deps = subprocess.check_output(
            ["go", "list", "-tags=production,purego", "-deps", "-f", fmt, "./cmd/lutradesign"],
            env=dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0"), encoding="utf-8")
        rows.update(deps.splitlines())
    goroot = subprocess.check_output(["go", "env", "GOROOT"], encoding="utf-8").strip()
    entries = ["Go\n" + (Path(goroot) / "LICENSE").read_text(encoding="utf-8")]
    entries.append((ROOT / "internal/figma/NOTICE.txt").read_text(encoding="utf-8"))
    for row in sorted(rows):
        name, _, folder = row.partition("|")
        if not name or name == "lutradesign":
            continue
        license_file = next(Path(folder) / f for f in ("LICENSE", "COPYING") if (Path(folder) / f).exists())
        entries.append(name + "\n" + license_file.read_text(encoding="utf-8"))
    return "\n\n".join(entries).encode()


def shortcuts(platform):
    steps = {"01-安装智能体连接器": "guided-setup",
             "02-打开Figma插件目录": "plugin-folder",
             "03-检查连接": "connection-check"}
    files = {}
    for name, action in steps.items():
        if platform in ("Windows-x64", "Team"):
            # Redirect both streams: the Windows executable uses the GUI subsystem.
            cmd = ('@echo off\nsetlocal DisableDelayedExpansion\nchcp 65001 >nul\n'
                   'set "LUTRA_EXE=%~dp0' + WINDOWS.name + '"\n'
                   'powershell.exe -NoProfile -Command "[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false); '
                   '& $env:LUTRA_EXE ' + action + ' 2>&1 | ForEach-Object { $_.ToString() }; exit $LASTEXITCODE"\n'
                   'set "result=%errorlevel%"\npause\nexit /b %result%\n')
            files[name + ".cmd"] = cmd.replace("\n", "\r\n").encode()
        if platform in ("macOS-Universal", "Team"):
            script = ('#!/bin/sh\ncd "$(dirname "$0")" || exit 1\n'
                      './LutraDesign.app/Contents/MacOS/LutraDesign ' + action + '\n'
                      'result=$?\nprintf "按回车键关闭…"\nread -r answer\nexit "$result"\n')
            files[name + ".command"] = script.encode()
    return files


def internal_packages(version, license_path):
    # Only ship build products. The paired plugin is personal to each install.
    guide = (ROOT / "docs/install.txt").read_text(encoding="utf-8")
    result = []
    for platform, installer in (("Windows-x64", WINDOWS.name), ("macOS-Universal", APP.name)):
        dest = DIST / f"LutraDesign-{version}-{platform}.zip"
        with ZipFile(dest, "w") as archive:
            def add(name, data, mode=0o644):
                item = ZipInfo(name)
                item.create_system = 3
                item.external_attr = (0o100000 | mode) << 16
                archive.writestr(item, data, compress_type=ZIP_DEFLATED)

            note = guide.replace("{version}", version).replace("{installer}", installer)
            add("先读我.txt", note.encode("utf-8-sig"))
            add(license_path.name, license_path.read_bytes())
            for name, data in shortcuts(platform).items():
                add(name, data, 0o755)
            if platform == "Windows-x64":
                add(WINDOWS.name, WINDOWS.read_bytes(), 0o755)
            else:
                with ZipFile(MAC) as source:
                    for path, mode in ((BIN, 0o755), (APP / "Contents/Info.plist", 0o644)):
                        name = path.relative_to(BUILD).as_posix()
                        add(name, source.read(name), mode)
        with ZipFile(dest) as check:
            if check.testzip() is not None:
                raise ValueError(f"Damaged internal archive {dest.name}")
        result.append(dest)
    return result


def team_package(version, license_path):
    """Bootstrap a portable release kit. Subsequent rules releases run entirely in LutraDesign."""
    guide = (ROOT / "docs/install.txt").read_text(encoding="utf-8").replace("{version}", version).replace("{installer}", "LutraDesign-Windows-x64.exe / LutraDesign.app").encode("utf-8-sig")
    files = {WINDOWS.name: WINDOWS, BIN.relative_to(BUILD).as_posix(): BIN,
             "LutraDesign.app/Contents/Info.plist": APP / "Contents/Info.plist",
             license_path.name: license_path, "先读我.txt": guide}
    files.update(shortcuts("Team"))
    manifest = {"runtime": version, "files": {}}
    initial = {"format": "lutradesign/rules/1", "parents": [], "rules": [], "digest": ""}
    initial["digest"] = hashlib.sha256(json.dumps(initial, separators=(",", ":")).encode()).hexdigest()
    archive = DIST / f"LutraDesign-{version}-Team.zip"
    temp = archive.with_suffix(".tmp")
    with ZipFile(temp, "w") as out:
        for name, src in files.items():
            data = src if isinstance(src, bytes) else src.read_bytes()
            manifest["files"][name] = hashlib.sha256(data).hexdigest()
            member = ZipInfo(name)
            member.create_system = 3
            member.external_attr = (0o100755 if name.endswith(".command") or name in (WINDOWS.name, BIN.relative_to(BUILD).as_posix()) else 0o100644) << 16
            out.writestr(member, data, compress_type=ZIP_DEFLATED, compresslevel=2)
        out.writestr(ZipInfo("LutraDesign.team.json"), json.dumps(manifest).encode())
        out.writestr(ZipInfo("Team.lutradesign.json"), json.dumps(initial).encode())
    with ZipFile(temp) as check:
        if check.testzip() is not None:
            raise ValueError("Invalid team kit")
    temp.replace(archive)
    return archive


def build():
    os.chdir(ROOT)
    DIST.mkdir(exist_ok=True)
    BUILD.mkdir(exist_ok=True)
    compile_for("windows", "amd64", WINDOWS)
    universal()
    native = WINDOWS if sys.platform == "win32" else BIN
    if sys.platform in ("win32", "darwin"):
        version = subprocess.check_output([str(native), "version"], encoding="utf-8").strip()
    else:
        raise SystemExit("Run the package verification on Windows or macOS.")
    info = dict(CFBundleExecutable="LutraDesign", CFBundleName="LutraDesign",
                CFBundleIdentifier="com.lutradesign.setup", CFBundlePackageType="APPL",
                CFBundleShortVersionString=version, CFBundleVersion=version,
                LSMinimumSystemVersion="12.0", NSHighResolutionCapable=True)
    plist = APP / "Contents/Info.plist"
    plist.write_bytes(plistlib.dumps(info))
    license_path = DIST / "THIRD_PARTY_NOTICES.txt"
    license_path.write_bytes(notices())
    with ZipFile(MAC, "w") as archive:
        for file, mode in ((BIN, 0o755), (plist, 0o644), (license_path, 0o644)):
            name = file.name if file == license_path else file.relative_to(BUILD).as_posix()
            item = ZipInfo(name)
            item.create_system = 3
            item.external_attr = (0o100000 | mode) << 16
            archive.writestr(item, file.read_bytes(), compress_type=ZIP_DEFLATED)
    with ZipFile(MAC) as zip_check:
        if zip_check.testzip() is not None:
            raise ValueError("Damaged macOS archive")
    artifacts = [WINDOWS, MAC, license_path]
    artifacts.extend(internal_packages(version, license_path))
    artifacts.append(team_package(version, license_path))
    if sys.platform == "darwin":
        subprocess.run(["lipo", "-verify_arch", "arm64", "x86_64", str(BIN)], check=True)
        dmg = DIST / "LutraDesign-macOS-Universal.dmg"
        subprocess.run(["hdiutil", "create", "-ov", "-volname", "LutraDesign",
                        "-srcfolder", str(APP), "-format", "UDZO", str(dmg)], check=True)
        artifacts.append(dmg)
    sums = [hashlib.sha256(p.read_bytes()).hexdigest() + "  " + p.name for p in artifacts]
    (DIST / "SHA256SUMS.txt").write_text("\n".join(sums) + "\n", encoding="utf-8")
    print("LutraDesign", version, "portable")
    print(*sums, sep="\n")


if __name__ == "__main__":
    build()
