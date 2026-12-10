#!/usr/bin/env python3
"""Preparation only. No package installation, no elevation, no downloaded code execution."""
import argparse
import hashlib
import json
import os
import pathlib
import platform
import shutil
import stat
import subprocess
import sys
import tempfile
import urllib.request
import zipfile

ROOT = pathlib.Path(__file__).resolve().parent
TOOLS = ROOT / "tools"
ARCH = {"x86_64":"amd64","amd64":"amd64","i386":"386","i686":"386","x86":"386",
        "aarch64":"arm64","arm64":"arm64","armv7l":"armv7"}
DEB_ARCH = {"amd64":"amd64","386":"i386","arm64":"arm64","armv7":"armhf"}

def digest(path):
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1024*1024), b""):
            h.update(chunk)
    return h.hexdigest()

def run(*args, cwd=None):
    subprocess.run(args, cwd=cwd, check=True, timeout=180)

def copy_file(source, dest):
    if not source.is_file():
        raise FileNotFoundError(source)
    shutil.copyfile(source, dest)
    dest.chmod(0o755 if dest.name.endswith(".exe") or "." not in dest.name else 0o644)

def fetch(entry, dest, allow_unpinned, expected_override=None):
    expected = expected_override or entry.get("sha256")
    if not expected and not allow_unpinned:
        raise ValueError("No pinned SHA-256; provide --sha256 TOOL=HASH or --allow-unpinned")
    request = urllib.request.Request(entry["url"], headers={"User-Agent":"devcheck-tools"})
    with urllib.request.urlopen(request, timeout=25) as response, dest.open("wb") as out:
        if not response.geturl().startswith("https://"):
            raise ValueError("Non-HTTPS redirect")
        shutil.copyfileobj(response, out)
    got = digest(dest)
    if expected and got.lower() != expected.lower():
        raise ValueError(f"SHA-256 mismatch: expected {expected}, got {got}")
    return got, bool(expected)

def unpack_zip(archive, dest, entry):
    prefix = entry["member_root"] + "/"
    with zipfile.ZipFile(archive) as z:
        for member in z.infolist():
            if not member.filename.startswith(prefix) or member.is_dir():
                continue
            relative = pathlib.PurePosixPath(member.filename[len(prefix):])
            if not relative.parts or relative.is_absolute() or ".." in relative.parts or any("\\" in p or ":" in p for p in relative.parts):
                raise ValueError("Unsafe ZIP path")
            if stat.S_ISLNK(member.external_attr >> 16):
                raise ValueError("ZIP symlink not supported")
            target = dest.joinpath(*relative.parts)
            target.parent.mkdir(parents=True, exist_ok=True)
            with z.open(member) as src, target.open("wb") as out:
                shutil.copyfileobj(src, out)
            target.chmod(0o755 if member.external_attr >> 16 & 0o111 or target.name == entry["binary"] else 0o644)
    if not (dest / entry["binary"]).is_file():
        raise ValueError("Expected executable not found")

def prepare(entry, target, args, overrides):
    name = entry["name"]
    dest = TOOLS / target / name
    # Stage in the destination filesystem, so failed downloads never replace working tools.
    dest.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix=".prepare-", dir=dest.parent) as tmp:
        tmp = pathlib.Path(tmp)
        stage = tmp / "stage"
        stage.mkdir()
        method = entry["method"]
        metadata = {"name":name,"target":target,"method":method,"source":entry.get("url",entry.get("package")),"version":entry.get("version")}
        if method == "deb":
            if platform.system() != "Linux":
                raise ValueError("Debian package extraction requires Linux, apt-get and dpkg-deb")
            arch = DEB_ARCH[target.split("-",1)[1]]
            run("apt-get", "download", entry["package"] + ":" + arch, cwd=tmp)
            packages = list(tmp.glob("*.deb"))
            if len(packages) != 1:
                raise ValueError("Expected exactly one Debian package")
            package = packages[0]
            metadata["archive_sha256"] = digest(package)
            metadata["verification"] = "APT repository metadata"
            metadata["version"] = subprocess.check_output(["dpkg-deb","-f",str(package),"Version"],text=True).strip()
            extracted = tmp / "extracted"
            run("dpkg-deb", "-x", str(package), str(extracted))
            source = extracted / entry["binary"]
            # usrmerge layout varies between Debian releases.
            if not source.is_file() and entry["binary"].startswith("bin/"):
                source = extracted / "usr" / entry["binary"]
            copy_file(source, stage / source.name)
            for relative in entry.get("extra",[]):
                source = extracted / relative
                if source.is_file(): copy_file(source, stage / source.name)
            docs = extracted / "usr/share/doc" / entry["package"] / "copyright"
            if docs.is_file(): copy_file(docs, stage / "copyright")
        else:
            archive = tmp / ("archive.zip" if method == "zip" else "archive.exe")
            got, verified = fetch(entry, archive, args.allow_unpinned, overrides.get(name))
            metadata["archive_sha256"] = got
            metadata["verification"] = "pinned SHA-256" if verified else "HTTPS only; first download explicitly accepted"
            if method == "zip":
                unpack_zip(archive, stage, entry)
            elif method == "nsis":
                seven = shutil.which("7zz") or shutil.which("7z")
                if not seven:
                    raise ValueError("7-Zip (7z or 7zz) required to extract NSIS without installing")
                extracted = tmp / "extracted"
                run(seven,"x",str(archive),entry["binary"],*entry.get("extra",[]),"-y","-o"+str(extracted))
                for relative in [entry["binary"],*entry.get("extra",[])]:
                    source = extracted / relative
                    copy_file(source, stage / source.name)
            else:
                raise ValueError("Unknown preparation method")
        metadata["files"] = {p.relative_to(stage).as_posix():digest(p) for p in sorted(stage.rglob("*")) if p.is_file()}
        (stage/"manifest.json").write_text(json.dumps(metadata,indent=2)+"\n",encoding="utf-8")
        if dest.exists():
            if not args.refresh:
                raise ValueError("Already prepared; use --refresh to replace")
            backup = tmp / "previous"
            dest.rename(backup)
            try: stage.rename(dest)
            except Exception:
                backup.rename(dest)
                raise
        else:
            stage.rename(dest)
        print(f"OK {target}/{name}",flush=True)

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--target",action="append",help="e.g. linux-amd64 or windows-amd64")
    parser.add_argument("--tool",action="append",help="select tool, repeatable")
    parser.add_argument("--all",action="store_true",help="include optional tools")
    parser.add_argument("--list",action="store_true",help="show plan without downloading")
    parser.add_argument("--refresh",action="store_true")
    parser.add_argument("--allow-unpinned",action="store_true",help="explicitly allow HTTPS-only first download")
    parser.add_argument("--sha256",action="append",default=[],metavar="TOOL=HASH")
    args = parser.parse_args()
    overrides = dict(x.split("=",1) for x in args.sha256)
    if any(len(v)!=64 or any(c not in "0123456789abcdefABCDEF" for c in v) for v in overrides.values()):
        parser.error("Invalid SHA-256")
    manifest = json.loads((ROOT/"dependencies.json").read_text(encoding="utf-8"))
    native = platform.system().lower()+"-"+ARCH.get(platform.machine().lower(),"unknown")
    targets = args.target or [native]
    valid_targets = {t for e in manifest["tools"] for t in e["targets"]}
    if any(t not in valid_targets for t in targets):
        parser.error("Unknown or unsupported target")
    selected = [(t,e) for t in targets for e in manifest["tools"] if t in e["targets"] and
                (e["name"] in args.tool if args.tool else args.all or not e.get("optional"))]
    if not selected:
        parser.error("No matching tools")
    failures = 0
    for target,entry in selected:
        name = entry["name"]
        if args.list:
            print(f"{target:16} {name:12} {entry['method']:5} {entry.get('version','repository version'):18} {entry.get('url',entry.get('package'))}")
            continue
        if (TOOLS/target/name/"manifest.json").is_file() and not args.refresh:
            print(f"SKIP {target}/{name} (already prepared)",flush=True)
            continue
        try:
            prepare(entry,target,args,overrides)
        except Exception as exc:
            print(f"ERROR {target}/{name}: {exc}",file=sys.stderr,flush=True)
            failures += 1
    return int(bool(failures))

if __name__ == "__main__":
    sys.exit(main())
