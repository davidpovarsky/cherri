import hashlib
import json
from pathlib import Path
import os
import shutil
import subprocess
import sys
import tempfile
import unittest

import build_documentation_index as docs


class DocumentationIndexTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name) / "docs"
        self.root.mkdir()
        self.git("init", "-q")
        self.git("config", "user.name", "Documentation test")
        self.git("config", "user.email", "test@example.invalid")
        self.git("config", "core.autocrlf", "false")
        self.git("remote", "add", "origin", docs.REPO)
        self.manifest = {"languageVersion": "2.0", "docsRepo": docs.REPO,
                         "compilerRepo": docs.REPO, "schemaFingerprint": "b" * 64,
                         "macroFingerprint": "c" * 64}
        for path in docs.SOURCES:
            self.write(path, "# Current section\n\nCurrent V2 prose.\n")
        self.write("docs/language-v2/language-guide.md", self.read("docs/language-v2/language-guide.md") +
                   '\n## Unicode & code\n\n```cherri\nlet שלום = "👩‍💻"\n// # This is code\nshow(שלום)\n```\n')
        self.write("docs/language-v2/actions-reference.md", self.read("docs/language-v2/actions-reference.md") +
                   "\n**Schema Fingerprint:** `" + "b" * 64 + "`\n" +
                   "**Compiler Macro Fingerprint:** `" + "c" * 64 + "`\n" +
                   "\n### `show`\n\nShow Result.\n\n```cherri\nshow(input: Any)\n```\n")
        self.write("docs/language-v2/migration.md", self.read("docs/language-v2/migration.md") +
                   '\n```cherri-legacy\n@old = "Migration only"\n```\n')
        self.write("language/obsolete.md", "# OBSOLETE_ONLY_SENTINEL\nLegacy page.")
        self.commit()

    def git(self, *args):
        return docs.git(self.root, *args)

    def write(self, path, text):
        target = self.root / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(text.encode("utf-8"))

    def read(self, path):
        return (self.root / path).read_bytes().decode("utf-8")

    def commit(self):
        self.git("add", ".")
        self.git("commit", "-qm", "Synthetic documentation fixture")
        self.manifest["compilerCommit"] = self.manifest["docsCommit"] = self.git("rev-parse", "HEAD").decode().strip()

    def build(self):
        docs.check_checkout(self.root, self.manifest["docsCommit"])
        return docs.build_index_from_sources({p: (self.root / p).read_bytes() for p in docs.SOURCES}, self.manifest)

    def testExactCodeAndSourceBinding(self):
        index = self.build()
        section = next(row for row in index["sections"] if row["title"] == "Unicode & code")
        self.assertEqual(section["blocks"][-1]["text"],
                         'let שלום = "👩‍💻"\n// # This is code\nshow(שלום)')
        self.assertEqual({r["path"] for r in index["sourceFiles"]}, set(docs.SOURCES))
        for row in index["sourceFiles"]:
            self.assertEqual(row["sha256"], hashlib.sha256((self.root / row["path"]).read_bytes()).hexdigest())
        self.assertEqual(index["docsCommit"], self.manifest["docsCommit"])

    def testTriggerReferenceIsBundledAndLinksToItsPinnedSource(self):
        self.write("docs/language-v2/triggers-reference.md", self.read("docs/language-v2/triggers-reference.md") +
                   "\n## notification\n\nNative identifier: `WFNotificationTrigger`.\n")
        self.write("docs/language-v2/language-guide.md", self.read("docs/language-v2/language-guide.md") +
                   "\nSee [triggers](triggers-reference.md).\n")
        self.commit()
        index = self.build()
        self.assertEqual(len(index["sourceFiles"]), 5)
        self.assertTrue(any(row["sourcePath"] == "docs/language-v2/triggers-reference.md"
                            and row["title"] == "notification" for row in index["sections"]))
        expected = "https://github.com/davidpovarsky/cherri/blob/" + self.manifest["docsCommit"] + "/docs/language-v2/triggers-reference.md"
        self.assertIn(expected, json.dumps(index))

    def testMissingTriggerSourceFailsClosed(self):
        sources = {path: self.git("show", "HEAD:" + path) for path in docs.SOURCES}
        del sources["docs/language-v2/triggers-reference.md"]
        with self.assertRaisesRegex(ValueError, "source scope mismatch"):
            docs.build_index_from_sources(sources, self.manifest)

    def testHistoricalDocumentsNeverEnterCurrentIndex(self):
        self.assertNotIn("OBSOLETE_ONLY_SENTINEL", json.dumps(self.build()))

    def testDeterministicOutput(self):
        self.assertEqual(self.build(), self.build())

    def testCanonicalSourceHelperUsesExactScopeAndStableOrder(self):
        sources = {path: self.git("show", "HEAD:" + path) for path in docs.SOURCES}
        expected = self.build()
        reordered = dict(reversed(list(sources.items())))
        self.assertEqual(docs.build_index_from_sources(reordered, self.manifest), expected)
        missing = dict(sources)
        missing.pop(docs.SOURCES[-1])
        historical = dict(sources, **{"language/obsolete.md": b"Historical"})
        for damaged in (missing, historical):
            with self.subTest(keys=list(damaged)):
                with self.assertRaisesRegex(ValueError, "source scope mismatch"):
                    docs.build_index_from_sources(damaged, self.manifest)
        nonbytes = dict(sources)
        nonbytes[docs.SOURCES[0]] = nonbytes[docs.SOURCES[0]].decode("utf-8")
        with self.assertRaisesRegex(ValueError, "exact bytes"):
            docs.build_index_from_sources(nonbytes, self.manifest)

    def testDirtyTrackedSourceRejected(self):
        self.write("docs/language-v2/language-guide.md", self.read("docs/language-v2/language-guide.md") + "\nTampered")
        with self.assertRaisesRegex(ValueError, "dirty"):
            self.build()

    def testUntrackedSourceRejectedAndNeverReset(self):
        self.write("docs/language-v2/canary.txt", "preserve this unrelated work")
        with self.assertRaisesRegex(ValueError, "dirty"):
            self.build()
        self.assertEqual(self.read("docs/language-v2/canary.txt"), "preserve this unrelated work")

    def testWrongRevisionRejected(self):
        self.manifest["docsCommit"] = "d" * 40
        with self.assertRaisesRegex(ValueError, "revision mismatch"):
            self.build()

    def testCompilerOriginForms(self):
        for base in ("https://github.com/davidpovarsky/cherri",
                     "git@github.com:davidpovarsky/cherri",
                     "ssh://git@github.com/davidpovarsky/cherri"):
            for suffix in ("", "/", ".git", ".git/"):
                with self.subTest(origin=base + suffix):
                    self.git("remote", "set-url", "origin", base + suffix)
                    self.build()
            for invalid in (base + "//", base + ".git//", base + ".git.git",
                            base.replace("github.com", "github.com.example.invalid"),
                            base.replace("davidpovarsky", "another"), base + "-other"):
                with self.subTest(origin=invalid):
                    self.git("remote", "set-url", "origin", invalid)
                    with self.assertRaisesRegex(ValueError, "origin mismatch"):
                        self.build()

    def testWrongOriginRejected(self):
        self.git("remote", "set-url", "origin", "https://example.invalid/docs.git")
        with self.assertRaisesRegex(ValueError, "origin mismatch"):
            self.build()

    def testSchemaMismatchRejectedEvenInCleanCommit(self):
        self.write("docs/language-v2/actions-reference.md", self.read("docs/language-v2/actions-reference.md").replace("b" * 64, "e" * 64))
        self.commit()
        with self.assertRaisesRegex(ValueError, "Schema Fingerprint mismatch"):
            self.build()

    def testMacroMismatchRejectedEvenInCleanCommit(self):
        self.write("docs/language-v2/actions-reference.md", self.read("docs/language-v2/actions-reference.md").replace("c" * 64, "e" * 64))
        self.commit()
        with self.assertRaisesRegex(ValueError, "Macro Fingerprint mismatch"):
            self.build()

    def testBorrowedObjectStoreRejected(self):
        alternate = self.root / ".git/objects/info/alternates"
        alternate.write_bytes(b"/missing/borrowed/objects\n")
        with self.assertRaisesRegex(ValueError, "Borrowed"):
            self.build()

    def testMigrationExamplesExplicitlyMarked(self):
        sections = self.build()["sections"]
        migration = [s for s in sections if s["migrationOnly"]]
        self.assertTrue(migration)
        self.assertTrue(all(s["sourcePath"] == "docs/language-v2/migration.md" for s in migration))
        self.assertFalse(any(block["language"] == "cherri-legacy"
                             for s in sections if not s["migrationOnly"] for block in s["blocks"]))

    def testLegacyCodeOutsideMigrationRejected(self):
        self.write("docs/language-v2/language-guide.md", self.read("docs/language-v2/language-guide.md").replace("```cherri", "```cherri-legacy"))
        self.commit()
        with self.assertRaisesRegex(ValueError, "Legacy example outside"):
            self.build()

    def testLegacyFenceInfoCannotBypassMigrationPolicy(self):
        original = self.read("docs/language-v2/language-guide.md")
        for info in ["cherri-legacy title=example", "ChErRi-LeGaCy", "cherri-legacy{.example}"]:
            with self.subTest(info=info):
                self.write("docs/language-v2/language-guide.md", original.replace("```cherri", "```" + info))
                self.commit()
                with self.assertRaisesRegex(ValueError, "Legacy example outside|Unsupported code-fence"):
                    self.build()

    def testUnterminatedFenceRejected(self):
        self.write("docs/language-v2/language-guide.md", self.read("docs/language-v2/language-guide.md") + "\n```cherri\nbroken\n")
        self.commit()
        with self.assertRaisesRegex(ValueError, "Unterminated code fence"):
            self.build()

    def testDuplicateManifestKeysRejected(self):
        path = Path(self.temp.name) / "manifest.json"
        path.write_bytes(b'{"docsCommit":"first","docsCommit":"second"}')
        with self.assertRaisesRegex(ValueError, "Duplicate JSON key"):
            docs.validate_metadata(json.loads(path.read_bytes(), object_pairs_hook=docs.unique_object))

    def testNativeBuildRejectsStaleOrDamagedGeneratedResource(self):
        raw = (json.dumps(self.build(), ensure_ascii=False, indent=2) + "\n").encode("utf-8")
        output, receipt = Path(self.temp.name) / "index.json", Path(self.temp.name) / "receipt.json"
        output.write_bytes(raw)
        receipt.write_bytes(json.dumps({"sha256": hashlib.sha256(raw).hexdigest(), "bytes": len(raw),
                                        "docsCommit": self.manifest["docsCommit"],
                                        "compilerCommit": self.manifest["compilerCommit"],
                                        "sourceFiles": len(docs.SOURCES), "sections": len(self.build()["sections"])}).encode())
        self.assertEqual(docs.verify_output(output, receipt, self.manifest)["status"],
                         "VERIFIED_BUNDLED_DOCUMENTATION")
        changed = dict(self.manifest, compilerCommit="f" * 40)
        with self.assertRaisesRegex(ValueError, "Stale generated documentation"):
            docs.verify_output(output, receipt, changed)
        output.write_bytes(raw.replace(b"Current V2 prose", b"Changed V2 prose"))
        with self.assertRaisesRegex(ValueError, "digest mismatch"):
            docs.verify_output(output, receipt, self.manifest)
        output.write_bytes(raw)
        bad_receipt = json.loads(receipt.read_bytes())
        bad_receipt["sections"] += 1
        receipt.write_bytes(json.dumps(bad_receipt).encode())
        with self.assertRaisesRegex(ValueError, "metadata mismatch"):
            docs.verify_output(output, receipt, self.manifest)

    def testFloatingManifestRevisionRejected(self):
        path = Path(self.temp.name) / "manifest.json"
        self.manifest["docsCommit"] = "main"
        path.write_bytes(json.dumps(self.manifest).encode())
        with self.assertRaisesRegex(ValueError, "non-immutable docsCommit"):
            docs.validate_metadata(json.loads(path.read_bytes(), object_pairs_hook=docs.unique_object))


class CompilerDocumentationBuildTests(unittest.TestCase):
    def testAllIOSJobsUseGuestGoVersion(self):
        root = Path(__file__).resolve().parents[2]
        module = (root / "compat/cherri-2.4/go.mod").read_text(encoding="utf-8")
        guest = next(line.split()[1] for line in module.splitlines() if line.startswith("go "))
        workflow = (root / ".github/workflows/ios-build.yml").read_text(encoding="utf-8")
        steps = workflow.split("uses: actions/setup-go@")[1:]
        self.assertEqual(len(steps), 2)
        for step in steps:
            self.assertIn(f'go-version: "{guest}"', step.split("\n      - ", 1)[0])

    def testBuildUsesCompilerAlone(self):
        root = Path(__file__).resolve().parents[2]
        for name in ("ios/scripts/bootstrap.sh", "ios/project.yml", ".github/workflows/ios-build.yml",
                     "ios/scripts/build_documentation_index.py"):
            with self.subTest(name=name):
                text = (root / name).read_text(encoding="utf-8")
                self.assertNotRegex(text, r"cherrilang\.org|skills/cherri-shortcuts|CHERRI_DOCS_DIR|"
                                          r"CHERRI_DOCUMENTATION_MANIFEST|cherri-pinned-docs|--docs |--fetch\b")

    def testNewActionReachesOfflineAppAndStaleBundleFails(self):
        source = Path(__file__).resolve().parents[2]
        with tempfile.TemporaryDirectory() as folder:
            root = Path(folder).resolve()
            for name in docs.INPUTS:
                if (source / name).is_dir():
                    shutil.copytree(source / name, root / name)
                else:
                    (root / name).parent.mkdir(parents=True, exist_ok=True)
                    shutil.copyfile(source / name, root / name)
            docs.git(root, "init", "-q")
            docs.git(root, "config", "core.autocrlf", "false")
            docs.git(root, "remote", "add", "origin", docs.REPO)

            def commit():
                docs.git(root, "add", "--", *docs.INPUTS)
                docs.git(root, "-c", "user.name=Fixture", "-c", "user.email=test@example.invalid",
                         "commit", "--no-gpg-sign", "-qm", "Offline compiler fixture")
                return docs.git(root, "rev-parse", "HEAD").decode().strip()

            def run(*args, error=None):
                result = subprocess.run([sys.executable, "ios/scripts/build_documentation_index.py",
                                         "--metadata", "metadata.json", "--output", "index.json", *args],
                                        cwd=root, capture_output=True, timeout=210,
                                        env=dict(os.environ, GIT_ALLOW_PROTOCOL="file", GOPROXY="off"))
                if error:
                    self.assertNotEqual(result.returncode, 0)
                    self.assertIn(error, result.stderr)
                else:
                    self.assertEqual(result.returncode, 0, result.stderr)
                return result.stdout

            before = commit()
            receipt = root / "receipt.json"
            receipt.write_bytes(run())
            output = root / "index.json"
            original = json.loads(output.read_bytes())
            self.assertEqual(original["docsCommit"], before)
            verify = ("--verify-output", "--receipt", "receipt.json")
            run(*verify)

            registry = root / "internal/language/schema/generated_registry.go"
            marker = b"actions := []*ActionSchema{"
            extra = b'\n{ID:"appDocsProbe", CallableName:"appDocsProbe", AppleIdentifier:"test.doc.probe"},'
            self.assertNotIn(b"appDocsProbe", output.read_bytes())
            registry.write_bytes(registry.read_bytes().replace(marker, marker + extra, 1))
            run(error=b"inputs are dirty")
            after = commit()
            run(*verify, error=b"Stale generated documentation")
            receipt.write_bytes(run())
            current = json.loads(output.read_bytes())
            self.assertEqual(current["docsCommit"], after)
            self.assertEqual(current["compilerCommit"], after)
            self.assertNotEqual(current["schemaFingerprint"], original["schemaFingerprint"])
            self.assertIn("appDocsProbe", [s["title"] for s in current["sections"] if s["sourcePath"] == docs.ACTIONS])
            run(*verify)

            # A stale reference with a matching receipt must still fail fresh generation.
            payload = output.read_bytes().replace(b"appDocsProbe", b"oldDocsProbe")
            output.write_bytes(payload)
            updated = dict(json.loads(receipt.read_bytes()), bytes=len(payload), sha256=hashlib.sha256(payload).hexdigest())
            receipt.write_bytes(json.dumps(updated).encode())
            run(*verify, error=b"Stale generated documentation")
            docs.git(root, "update-index", "--skip-worktree", docs.GUIDE)
            (root / docs.GUIDE).unlink()
            run(error=b"Hidden or partial inputs")
            # Git can model a linked source even on hosts without symlink privileges.
            blob = docs.git(root, "rev-parse", "HEAD:" + docs.GUIDE).decode().strip()
            docs.git(root, "update-index", "--cacheinfo", "120000," + blob + "," + docs.GUIDE)
            tree = docs.git(root, "write-tree").decode().strip()
            with self.assertRaisesRegex(ValueError, "Linked or invalid"):
                docs.compiler_sources(root, tree, check_local=False)


if __name__ == "__main__":
    unittest.main()
