#!/usr/bin/env python3
"""Build a self-contained, offline Devcheck directory. Preparation only."""
import argparse
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parent
MANIFEST = "bundle.json"

def load(path):
    return json.loads(path.read_text(encoding="utf-8"))

def digest(path):
    h = hashlib.sha256()
    with path.open("rb") as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b""):
            h.update(chunk)
    return h.hexdigest()

def split(values):
    return list(dict.fromkeys(x.strip() for v in (values or []) for x in v.split(",") if x.strip()))

def configuration(args, config):
    chosen = {}
    if args.profile and args.os:
        raise ValueError("Choose --profile or --os, not both")
    if args.os:
        for name in split(args.os):
            name = config["aliases"].get(name, name)
            if name not in config["platforms"] and name not in ("routers", "rescue"):
                raise ValueError("Unknown platform: " + name)
            chosen[name] = ["native"] if name == "android-native" else [name] if name in ("routers","rescue") else ["system","hardware","network"]
    else:
        for name in args.profile or ["full"]:
            name = config["aliases"].get(name, name)
            if name not in config["profiles"]:
                raise ValueError("Unknown profile: " + name)
            for platform, modules in config["profiles"][name].items():
                chosen.setdefault(platform, [])
                chosen[platform] = list(dict.fromkeys(chosen[platform] + modules))
    requested = split(args.modules)
    if requested:
        if set(requested) - set(config["modules"]):
            raise ValueError("Unknown module: " + ", ".join(sorted(set(requested) - set(config["modules"]))))
        chosen = {name: requested for name in chosen}
    arches = split(args.arch)
    if set(arches) - {"386","amd64","arm64","armv7"}:
        raise ValueError("Unknown architecture")
    return chosen, arches

def make_plan(config, dependencies, chosen, arches):
    catalog = {(t,e["name"]):e for e in dependencies["tools"] for t in e["targets"]}
    plan = {"targets": [], "blockers": [], "limitations": []}
    for name, modules in chosen.items():
        p = config["platforms"].get(name)
        if p is None or p.get("reason"):
            plan["blockers"].append(f"{name}: {p['reason'] if p else 'module not implemented'}")
            continue
        selected = [a for a in p["architectures"] if not arches or a in arches]
        if not selected:
            plan["blockers"].append(f"{name}: no compatible architecture selected")
            continue
        for arch in selected:
            target = p["goos"] + "-" + arch
            tools = set()
            available = []
            for module in modules:
                required = p["modules"].get(module)
                if required is None:
                    plan["blockers"].append(f"{name}/{arch}: module {module} not implemented")
                    continue
                missing = [t for t in required if (target,t) not in catalog]
                if missing:
                    plan["blockers"].append(f"{name}/{arch}: {module} unavailable: {', '.join(missing)}")
                    continue
                available.append(module)
                tools.update(required)
            if not available:
                continue
            plan["targets"].append({"platform":name,"target":target,"modules":available,"tools":sorted(tools)})
            if name == "linux" and any(catalog[target,t]["method"]=="deb" and t!="busybox" for t in tools):
                plan["limitations"].append(f"{name}/{arch}: Debian tools may require compatible system libraries; universal portability unverified")
            plan["limitations"].extend(p.get("limitations",[]))
    plan["limitations"] = list(dict.fromkeys(plan["limitations"]))
    return plan

def safe_member(root, rel):
    p = PurePosixPath(rel)
    if not p.parts or p.is_absolute() or ".." in p.parts or any("\\" in s or ":" in s for s in p.parts):
        raise ValueError("Unsafe path: " + rel)
    result = root.joinpath(*p.parts)
    if not result.resolve().is_relative_to(root.resolve()) or result.is_symlink():
        raise ValueError("Unsafe file: " + rel)
    return result

def check_tool(path, target, entry):
    meta = load(path / "manifest.json")
    if meta["name"] != entry["name"] or meta["target"] != target:
        raise ValueError("Tool manifest identity mismatch")
    if entry.get("version") and meta.get("version") != entry["version"]:
        raise ValueError("Tool version mismatch")
    if entry.get("sha256") and meta.get("archive_sha256","").lower() != entry["sha256"].lower():
        raise ValueError("Tool archive checksum mismatch")
    expected = Path(entry["binary"]).name
    if expected not in meta["files"]:
        raise ValueError("Executable absent from manifest")
    actual = {p.relative_to(path).as_posix() for p in path.rglob("*") if p.is_file()} - {"manifest.json"}
    if actual != set(meta["files"]):
        raise ValueError("Tool file inventory mismatch")
    for rel, sha in meta["files"].items():
        file = safe_member(path,rel)
        if not file.is_file() or digest(file) != sha:
            raise ValueError("Tool file missing or changed: " + rel)
    return meta

def run(args, **kwargs):
    subprocess.run(args, check=True, **kwargs)

def prepare_tool(target, entry, args):
    source = ROOT/"tools"/target/entry["name"]
    if not (source/"manifest.json").is_file():
        if args.offline:
            raise ValueError("Not in local tool cache (offline preparation)")
        cmd = [sys.executable,str(ROOT/"download-tools.py"),"--target",target,"--tool",entry["name"]]
        if args.allow_unpinned:
            cmd.append("--allow-unpinned")
        for value in args.sha256:
            cmd.extend(["--sha256",value])
        run(cmd,cwd=ROOT)
    check_tool(source,target,entry)
    return source

def compile_target(item, dest, args):
    target = item["target"]
    system, arch = target.split("-",1)
    ext = ".exe" if system == "windows" else ""
    file = dest/"bin"/("devcheck-"+target+ext)
    file.parent.mkdir(parents=True,exist_ok=True)
    env = dict(os.environ, CGO_ENABLED="0", GOOS=system, GOARCH="arm" if arch=="armv7" else arch, GOARM="7", GOPROXY="off" if args.offline else os.environ.get("GOPROXY","https://proxy.golang.org,direct"), GOTOOLCHAIN="local")
    run(["go","build","-trimpath","-o",str(file),"."],cwd=ROOT,env=env)
    return file

def launchers(root, items):
    for platform in sorted({i["platform"] for i in items}):
        dest = root/platform
        targets = [i for i in items if i["platform"]==platform]
        mobile = any("android" in i["modules"] for i in targets)
        names = ["diagnostic.sh"] if platform=="linux" else ["diagnostic.bat","diagnostic.ps1"]
        if mobile:
            names.append("android.sh" if platform=="linux" else "android.bat")
        for name in names:
            shutil.copy2(ROOT/name,dest/name)
        (dest/"reports").mkdir(exist_ok=True)

def inventory(root):
    return {p.relative_to(root).as_posix():digest(p) for p in sorted(root.rglob("*")) if p.is_file() and p.relative_to(root).as_posix()!=MANIFEST}

def verify(root):
    manifest = load(root/MANIFEST)
    if manifest.get("schema") != 1:
        raise ValueError("Unknown bundle schema")
    errors = []
    for rel,sha in manifest["files"].items():
        p = safe_member(root,rel)
        if not p.is_file() or digest(p)!=sha:
            errors.append("Missing/modified: "+rel)
    if not manifest["files"]:
        errors.append("Empty inventory")
    for item in manifest["targets"]:
        for rel in item["required_files"]:
            if rel not in manifest["files"]:
                errors.append("Required file not in inventory: "+rel)
    errors.extend(manifest["blockers"])
    if manifest["status"]!="files-complete":
        errors.append("Bundle was not completed")
    for message in errors:
        print("ERROR",message,file=sys.stderr)
    for message in manifest.get("limitations",[]):
        print("LIMITATION",message)
    print("Verified file integrity" if not errors else "Bundle verification failed")
    return int(bool(errors))

def build(args, plan, dependencies):
    if plan["blockers"] and not args.allow_incomplete:
        raise ValueError("Plan incomplete. Use --plan to inspect or explicitly --allow-incomplete")
    out = Path(args.out).expanduser().resolve()
    if out.exists():
        raise ValueError("Output directory already exists; choose a new directory (no existing files are overwritten)")
    if out == ROOT or ROOT.is_relative_to(out) or any(out.is_relative_to(ROOT/p) for p in ("tools","reports","bin",".git")):
        raise ValueError("Unsafe output location")
    out.parent.mkdir(parents=True,exist_ok=True)
    catalog = {(t,e["name"]):e for e in dependencies["tools"] for t in e["targets"]}
    blockers = list(plan["blockers"])
    built = []
    with tempfile.TemporaryDirectory(prefix=".devcheck-build-",dir=out.parent) as temp:
        stage = Path(temp)/"bundle"
        stage.mkdir()
        for item in plan["targets"]:
            target = item["target"]
            dest = stage/item["platform"]
            try:
                file = compile_target(item,dest,args)
            except Exception as e:
                blockers.append(f"{target}: compilation failed: {e}")
                if not args.allow_incomplete:
                    raise
                continue
            required = [file.relative_to(stage).as_posix()]
            actual_tools = []
            for name in item["tools"]:
                try:
                    src = prepare_tool(target,catalog[target,name],args)
                    tool_dest = dest/"tools"/target/name
                    shutil.copytree(src,tool_dest)
                    required.extend(p.relative_to(stage).as_posix() for p in tool_dest.rglob("*") if p.is_file())
                    actual_tools.append(name)
                except Exception as e:
                    blockers.append(f"{target}/{name}: {e}")
                    if not args.allow_incomplete:
                        raise ValueError(blockers[-1]) from e
            built.append(dict(item,prepared_tools=actual_tools,required_files=required))
        if not built:
            raise ValueError("No runnable target could be built")
        launchers(stage,built)
        for item in built:
            dest=stage/item["platform"]
            item["required_files"].extend(p.relative_to(stage).as_posix() for p in dest.iterdir() if p.is_file())
        (stage/"README.txt").write_text(
            "Devcheck offline bundle\n"
            "Choose the OS directory, run diagnostic.sh or diagnostic.bat.\n"
            "For Android use android.sh or android.bat, if included.\n"
            "Reports are stored inside the chosen OS directory.\n"
            "No network downloads during diagnostics. See bundle.json for completeness and limitations.\n"
            "Do not elevate on writable/untrusted media. Android requires authorized ADB.\n"
            "File completeness is not a guarantee of OS/driver compatibility.\n",encoding="utf-8")
        manifest = {"schema":1,"status":"incomplete" if blockers else "files-complete","targets":built,
                    "blockers":blockers,"limitations":plan["limitations"],"files":inventory(stage)}
        (stage/MANIFEST).write_text(json.dumps(manifest,ensure_ascii=False,indent=2)+"\n",encoding="utf-8")
        if not blockers and verify(stage):
            raise ValueError("Staged bundle failed verification")
        if out.exists():
            raise ValueError("Output directory appeared during build")
        stage.rename(out)
    print("INCOMPLETE" if blockers else "FILES COMPLETE",out)
    return int(bool(blockers))

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--profile",action="append")
    parser.add_argument("--os",action="append")
    parser.add_argument("--arch",action="append")
    parser.add_argument("--modules",action="append")
    parser.add_argument("--out")
    parser.add_argument("--plan",action="store_true")
    parser.add_argument("--verify",metavar="DIR")
    parser.add_argument("--list",action="store_true")
    parser.add_argument("--offline",action="store_true",help="use cached tools and local compiler only")
    parser.add_argument("--allow-incomplete",action="store_true",help="publish incomplete bundle, exit nonzero")
    parser.add_argument("--allow-unpinned",action="store_true")
    parser.add_argument("--sha256",action="append",default=[])
    args=parser.parse_args()
    try:
        if args.verify:
            return verify(Path(args.verify).resolve())
        config=load(ROOT/"profiles.json")
        dependencies=load(ROOT/"dependencies.json")
        if args.list:
            print("\n".join(config["profiles"]))
            return 0
        chosen, arches=configuration(args,config)
        plan=make_plan(config,dependencies,chosen,arches)
        if args.plan:
            print(json.dumps(plan,ensure_ascii=False,indent=2))
            return 0
        if not args.out:
            parser.error("--out required for build; use --plan to preview")
        return build(args,plan,dependencies)
    except (ValueError,OSError,KeyError,subprocess.SubprocessError) as e:
        print("ERROR",e,file=sys.stderr)
        return 1

if __name__=="__main__":
    sys.exit(main())
