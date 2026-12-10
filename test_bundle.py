import argparse
import contextlib
import io
import json
from pathlib import Path
import tempfile
import unittest
import bundle

class BundleTests(unittest.TestCase):
    def setUp(self):
        self.config = bundle.load(bundle.ROOT/"profiles.json")
        self.deps = bundle.load(bundle.ROOT/"dependencies.json")

    def options(self, **kw):
        return argparse.Namespace(**dict({"profile":None,"os":None,"arch":None,"modules":None},**kw))

    def test_windows_aliases_deduplicated(self):
        selected, arches = bundle.configuration(self.options(os=["windows10,windows11"],arch=["amd64"]),self.config)
        self.assertEqual(list(selected),["windows-modern"])
        self.assertEqual(arches,["amd64"])

    def test_full_does_not_hide_unimplemented_targets(self):
        chosen, arches = bundle.configuration(self.options(profile=["full"]),self.config)
        plan = bundle.make_plan(self.config,self.deps,chosen,arches)
        self.assertTrue(any("windows7" in s for s in plan["blockers"]))
        self.assertTrue(any("ios" in s for s in plan["blockers"]))
        self.assertTrue(any("android-native" in s for s in plan["blockers"]))

    def test_native_minimal_plan(self):
        chosen, arches = bundle.configuration(self.options(profile=["linux"],arch=["amd64"],modules=["system"]),self.config)
        plan = bundle.make_plan(self.config,self.deps,chosen,arches)
        self.assertEqual(plan["blockers"],[])
        self.assertEqual(plan["targets"][0]["tools"],["busybox"])

    def test_missing_adb_architecture_is_blocker(self):
        chosen, arches = bundle.configuration(self.options(os=["linux"],arch=["arm64"],modules=["android"]),self.config)
        plan = bundle.make_plan(self.config,self.deps,chosen,arches)
        self.assertEqual(plan["targets"],[])
        self.assertTrue(plan["blockers"])

    def test_integrity(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp)
            (root/"payload").write_text("ok")
            manifest={"schema":1,"status":"files-complete","targets":[{"required_files":["payload"]}],
                      "files":bundle.inventory(root),"blockers":[]}
            (root/bundle.MANIFEST).write_text(json.dumps(manifest))
            with contextlib.redirect_stdout(io.StringIO()),contextlib.redirect_stderr(io.StringIO()):
                self.assertEqual(bundle.verify(root),0)
                (root/"payload").write_text("modified")
                self.assertEqual(bundle.verify(root),1)
                (root/"payload").unlink()
                self.assertEqual(bundle.verify(root),1)

    def test_incomplete_is_never_verified(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp)
            (root/"payload").write_text("ok")
            manifest={"schema":1,"status":"incomplete","targets":[{"required_files":["payload"]}],
                      "files":bundle.inventory(root),"blockers":["missing dependency"]}
            (root/bundle.MANIFEST).write_text(json.dumps(manifest))
            with contextlib.redirect_stdout(io.StringIO()),contextlib.redirect_stderr(io.StringIO()):
                self.assertEqual(bundle.verify(root),1)

    def test_no_path_traversal(self):
        with tempfile.TemporaryDirectory() as tmp:
            with self.assertRaises(ValueError):
                bundle.safe_member(Path(tmp),"../payload")

if __name__=="__main__":
    unittest.main()
